import {test} from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {join} from 'node:path'
import {catalog,resolve} from './resolver.mjs'
const str={type:'string'}, num={type:'integer'}, constant=constValue=>({const:constValue})
const object=(properties,required=[])=>({type:'object',properties,required,additionalProperties:false})
const root={$ref:'#/$defs/Inbound',$defs:{Inbound:{oneOf:[object({type:constant('vless'),tag:str,transport:{$ref:'#/$defs/Transport'}},['type']),object({type:constant('hysteria2'),tag:str,obfs:object({type:str,password:str})},['type']),object({type:constant('future'),new_field:num},['type'])]},Transport:{oneOf:[object({type:constant('ws'),path:str},['type']),object({type:constant('grpc'),service_name:str},['type'])]}}}
const paths=node=>[node.path,...node.fields.flatMap(paths)]
const show=(schema,value)=>paths(resolve(schema,value).tree)
test('catalog is derived from core, including new protocol',()=>assert.deepEqual(catalog(root),['future','hysteria2','vless']))
test('selected protocol only',()=>{assert.deepEqual(show(root,{type:'hysteria2'}),['','/type','/tag','/obfs'])})
test('optional component does not activate children',()=>assert.ok(!show(root,{type:'vless'}).includes('/transport/path')))
test('selected nested variant',()=>{const p=show(root,{type:'vless',transport:{type:'ws'}});assert.ok(p.includes('/transport/path'));assert.ok(!p.includes('/transport/service_name'));assert.ok(!p.includes('/obfs'))})
test('ambiguous variant does not select first',()=>{const t=resolve(root,{type:'vless',transport:{}}).tree.fields.find(f=>f.path==='/transport');assert.equal(t.state,'choice-required');assert.equal(t.alternatives.length,2);assert.ok(!paths(t).includes('/transport/path'))})
test('unknown stored data is reported without mutation',()=>{const v={type:'vless',transport:{type:'ws',service_name:'old'}};const before=JSON.stringify(v);const r=resolve(root,v);assert.ok(r.diagnostics.some(x=>x.path==='/transport/service_name'));assert.equal(JSON.stringify(v),before)})
test('future field discovered without mapping',()=>assert.ok(show(root,{type:'future'}).includes('/new_field')))
test('unknown protocol is not guessed',()=>assert.equal(resolve(root,{type:'not-a-protocol'}).tree.state,'incompatible'))
test('false is distinct from absent',()=>{const s=object({flag:{type:'boolean'}});assert.equal(resolve(s,{flag:false}).tree.fields[0].present,true)})
test('allOf keeps both property sets and intersection constraints',()=>{const s={allOf:[{type:'object',properties:{a:str}},{type:'object',properties:{b:num}}]};assert.deepEqual(show(s,{}),['','/a','/b'])})
for(const section of ['inbound','outbound'])test(`real embedded ${section} schema`,{skip:!process.env.CORE_SCHEMA_TEST_DIR},()=>{
 const s=JSON.parse(readFileSync(join(process.env.CORE_SCHEMA_TEST_DIR,section+'.json'),'utf8'))
 const types=catalog(s);assert.ok(types.includes('vless'));assert.ok(types.includes('hysteria2'));assert.ok(types.includes('direct'))
 const a=show(s,{type:'vless'}),b=show(s,{type:'hysteria2'});assert.ok(a.includes('/transport'));assert.ok(b.includes('/obfs'));assert.ok(!a.includes('/obfs'))
 if(section==='inbound')assert.ok(a.includes('/listen_port'));else assert.ok(a.includes('/server_port'))
 const ws=show(s,{type:'vless',transport:{type:'ws'}});assert.ok(ws.includes('/transport/path'));assert.ok(!ws.includes('/transport/service_name'))
 console.log(`${section}: ${types.join(', ')}`)
})
