import { resolve, dereference } from './resolver.mjs'
const own = (o,k) => Object.hasOwn(o ?? {},k)
const object = v => v !== null && typeof v === 'object' && !Array.isArray(v)
const same = (a,b) => Object.is(a,b)
const decode = s => s.replace(/~1/g,'/').replace(/~0/g,'~')
// Only declared finite choices. Plain strings/numbers are not enumerations.
function finite(root,s) {
  const n=dereference(root,s)
  if (!object(n)) return undefined
  if (own(n,'const')) return [n.const]
  if (Array.isArray(n.enum)) return n.enum
  for (const key of ['oneOf','anyOf']) if (Array.isArray(n[key])) {
    const parts=n[key].map(x=>finite(root,x))
    if (parts.every(Array.isArray)) return [...new Set(parts.flat())]
  }
  if (Array.isArray(n.allOf)) {
    const parts=n.allOf.map(x=>finite(root,x)).filter(Array.isArray)
    if (parts.length) return parts.reduce((a,b)=>a.filter(v=>b.some(w=>same(v,w))))
  }
  return undefined
}
function listFinite(root,s) {
  const n=dereference(root,s)
  if (!object(n)) return undefined
  if (n.type==='array' && n.items) return finite(root,n.items)
  for (const key of ['oneOf','anyOf']) if (Array.isArray(n[key])) {
    const parts=n[key].map(x=>listFinite(root,x))
    if (parts.every(Array.isArray)) return [...new Set(parts.flat())]
  }
  return finite(root,n)
}
function mapFields(tree) { return new Map(tree.fields.map(f=>[decode(f.path.slice(f.path.lastIndexOf('/')+1)),f])) }
export function fieldAccess(root, config, node=root) {
  const value=object(config)?config:{}
  const fields=mapFields(resolve(root,value,{node}).tree)
  const choiceCache = new Map(), scopeCache = new Map()
  const has=key=>fields.has(key)
  function computeChoices(key) {
    // Ignore the field being edited to expose sibling discriminator variants,
    // but keep all other selected discriminators (e.g. protocol type).
    const probe={...value};delete probe[key]
    const result=resolve(root,probe,{node}).tree
    const candidates=result.alternatives.length?result.alternatives.map(x=>x.schema):result.activeSchema!==undefined?[result.activeSchema]:[]
    if (!candidates.length) return undefined
    const sets=candidates.map(candidate=>{
      const field=mapFields(resolve(root,probe,{node:candidate}).tree).get(key)
      return field?finite(root,field.schema):undefined
    })
    return sets.every(Array.isArray)?[...new Set(sets.flat())]:undefined
  }
  function choices(key) {
    if (!choiceCache.has(key)) choiceCache.set(key, computeChoices(key))
    return choiceCache.get(key)
  }
  function values(key,fallback) {
    const list=choices(key)
    // Empty string has a separate, translated unset entry in existing selects.
    if (list===undefined) return [...fallback]
    const allowed=list.filter(v=>v!==''||fallback.includes(''))
    return [...fallback.filter(v=>allowed.some(w=>same(v,w))), ...allowed.filter(v=>!fallback.some(w=>same(v,w)))]
  }
  function options(key,fallback) {
    return values(key,fallback.map(x=>x.value)).map(value=>fallback.find(x=>same(x.value,value))??{value,title:String(value)})
  }
  function scope(key) {
    if (!scopeCache.has(key)) { const field=fields.get(key);scopeCache.set(key,field?fieldAccess(root,value[key],field.schema):undefined) }
    return scopeCache.get(key)
  }
  function types(key) {
    const child=fields.get(key)
    if(!child)return []
    const c=scope(key)?.choices('type')
    return (c??[]).filter(v=>typeof v==='string')
  }
  function listChoices(key) {
    const field=fields.get(key)
    if (!field) return undefined
    const values=listFinite(root,field.schema)
    return values?.every(v=>typeof v==='string') ? values : undefined
  }
  return {has,choices,values,options,scope,types,fields,listChoices}
}
