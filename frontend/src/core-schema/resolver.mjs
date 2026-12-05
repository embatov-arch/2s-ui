// Pure schema interpretation. No UI, mutations, protocol lists or defaults.
const own = (o, k) => Object.hasOwn(o ?? {}, k)
const obj = v => v !== null && typeof v === 'object' && !Array.isArray(v)
const eq = (a, b) => JSON.stringify(a) === JSON.stringify(b)
const ptr = s => s.replace(/~/g, '~0').replace(/\//g, '~1')

export function dereference(root, node, seen = new Set()) {
  if (!obj(node) || !node.$ref) return node
  const ref = node.$ref
  if (!ref.startsWith('#/') || seen.has(ref)) throw Error(`Unresolved or recursive reference: ${ref}`)
  const target = ref.slice(2).split('/').reduce((n, k) => own(n, k.replace(/~1/g,'/').replace(/~0/g,'~')) ? n[k.replace(/~1/g,'/').replace(/~0/g,'~')] : undefined, root)
  if (target === undefined) throw Error(`Missing reference: ${ref}`)
  const siblings = Object.fromEntries(Object.entries(node).filter(([k]) => !['$ref','$defs','$schema','$id'].includes(k)))
  // Sibling constraints are intersections, never silently overwritten.
  const resolved = dereference(root, target, new Set([...seen, ref]))
  return Object.keys(siblings).length ? { allOf: [resolved, siblings] } : resolved
}

// Expand only top-level alternatives; do not expand nested properties.
function variants(root, node, depth = 0) {
  if (depth > 40) throw Error('Schema composition depth exceeded')
  const n = dereference(root, node)
  if (!obj(n)) return [n]
  const unions = ['oneOf','anyOf'].filter(k => Array.isArray(n[k]))
  if (unions.length > 1) throw Error('Multiple union keywords need explicit support')
  if (n.allOf) {
    // Keep intersections intact rather than accidentally widening constraints.
    return [n]
  }
  if (!unions.length) return [n]
  const k = unions[0]
  const base = Object.fromEntries(Object.entries(n).filter(([key]) => key !== k && key !== '$defs' && key !== '$schema' && key !== '$id'))
  return n[k].flatMap(b => variants(root,b,depth+1).map(v => Object.keys(base).length ? {allOf:[base,v]} : v))
}
function fixed(root, n) {
  if (!obj(n)) return {}
  if (n.allOf) return Object.assign({}, ...n.allOf.map(x=>fixed(root,dereference(root,x))))
  return Object.fromEntries(Object.entries(n.properties ?? {}).flatMap(([k,p])=>{const s=dereference(root,p);return own(s,'const')?[[k,s.const]]:[]}))
}
function shape(root,n,v) {
  if (n === false) return false
  if (n === true || !obj(n) || v === undefined) return true
  if (n.allOf) return n.allOf.every(x=>shape(root,dereference(root,x),v))
  if (own(n,'const') && !eq(n.const,v)) return false
  if (n.enum && !n.enum.some(x=>eq(x,v))) return false
  const type = Array.isArray(v)?'array':v===null?'null':typeof v==='number'&&Number.isInteger(v)?'integer':typeof v
  const types = Array.isArray(n.type)?n.type:n.type?[n.type]:[]
  if (types.length && !types.includes(type) && !(type==='integer'&&types.includes('number'))) return false
  // Missing values are not mismatches: forms can be incomplete.
  if (!obj(v)) return true
  if (own(v,'type') && n.properties?.type && !shape(root,dereference(root,n.properties.type),v.type)) return false
  return Object.entries(fixed(root,n)).every(([k,x])=>!own(v,k)||eq(v[k],x))
}
function fields(root,n) {
  if (!obj(n)) return new Map()
  const out = new Map(Object.entries(n.properties??{}).map(([k,s])=>[k,{schema:s,required:(n.required??[]).includes(k)}]))
  for (const part of n.allOf??[]) for(const [k,f] of fields(root,dereference(root,part))) {
    const old=out.get(k);out.set(k,old?{schema:{allOf:[old.schema,f.schema]},required:old.required||f.required}:f)
  }
  return out
}
export function catalog(root, node = root) {
  const list = variants(root,node)
  const names = new Set()
  for(const branch of list){
    const t=fixed(root,branch).type
    if(typeof t==='string' && t)names.add(t)
    const typeField=fields(root,branch).get('type')
    const values=typeField ? dereference(root,typeField.schema)?.enum : undefined
    for(const value of values??[]) if(typeof value==='string' && value)names.add(value)
  }
  return [...names].sort()
}

// Optional objects are available, but their child controls are not active until
// the administrator supplies an object. Unresolved alternatives expose a choice,
// never fields belonging exclusively to an arbitrary first branch.
export function resolve(root, config, {maxDepth=32,node=root}={}) {
  const diagnostics=[]
  function walk(schema,value,path,required,depth) {
    const result={path,required,present:value!==undefined,schema,fields:[],alternatives:[],state:'available'}
    if(depth>maxDepth){result.state='unresolved';diagnostics.push({path,kind:'depth-limit'});return result}
    let choices
    try { choices=variants(root,schema) } catch(e){result.state='unresolved';diagnostics.push({path,kind:'schema-error',message:e.message});return result}
    const matching=choices.filter(n=>shape(root,n,value))
    if(!matching.length){result.state='incompatible';diagnostics.push({path,kind:'no-compatible-variant'});return result}
    if(choices.length>1){result.alternatives=matching.map(n=>({constants:fixed(root,n),schema:n}));if(matching.length>1)result.state='choice-required'}
    const maps=matching.map(n=>fields(root,n))
    // Common fields must have identical constraints. Never merge alternatives.
    const common=[...maps[0]].flatMap(([k,f])=>{
      if(!maps.every(m=>m.has(k))) return []
      if(maps.every(m=>eq(m.get(k),f))) return [[k,f]]
      const sameName=maps.map(m=>m.get(k))
      const alternatives=sameName.map(x=>dereference(root,x.schema))
      if(alternatives.every(x=>obj(x)&&own(x,'const'))) {
        return [[k,{schema:{anyOf:alternatives},required:sameName.every(x=>x.required)}]]
      }
      return []
    })
    if(obj(value)||required&&value===undefined){
      result.fields=common.map(([k,f])=>walk(f.schema,obj(value)&&own(value,k)?value[k]:undefined,`${path}/${ptr(k)}`,f.required,depth+1))
    }
    if(obj(value)){
      const union=new Set(maps.flatMap(m=>[...m.keys()]))
      // Dynamic map keys are legitimate, not unknown fields.
      if(matching.every(n=>n?.additionalProperties===false)) for(const k of Object.keys(value)) if(!union.has(k))diagnostics.push({path:`${path}/${ptr(k)}`,kind:'not-in-active-schema'})
    }
    if(Array.isArray(value)&&matching.length===1&&matching[0]?.items)result.fields=value.map((v,i)=>walk(matching[0].items,v,`${path}/${i}`,true,depth+1))
    result.activeSchema=matching.length===1?matching[0]:undefined
    return result
  }
  return {tree:walk(node,config,'',true,0),diagnostics}
}
