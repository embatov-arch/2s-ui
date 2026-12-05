import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describeForm } from './common-design.mjs'
import { describeInbound } from './inbound-design.mjs'
import { fieldAccess } from './field-access.mjs'
const string={type:'string'}, integer={type:'integer'}, boolean={type:'boolean'}
const obj=properties=>({type:'object',properties,additionalProperties:false})
const c=value=>({const:value})
const root={oneOf:[obj({type:c('future'),listen:string,listen_port:integer,network:string,tls:obj({enabled:boolean}),multiplex:obj({enabled:boolean}),initial_packet_size:integer,udp_mapping:string,novel:boolean}),obj({type:c('plain'),idle_timeout:string}),obj({type:c('mieru'),transport:{enum:['TCP','UDP']}}),obj({type:c('vless'),transport:{oneOf:[obj({type:c('ws'),path:string,novel:string}),obj({type:c('future_transport'),unique:integer})]}})]}
test('new protocol assembles the shared template without a protocol mapping',()=>{
 const p=describeInbound(root,{type:'future'})
 assert.equal(p.protocolLayout,undefined)
 assert.ok(p.components.listen && p.components.tls && p.components.multiplex)
 assert.deepEqual(p.shared,{network:true,quic:true,udpNat:true})
 assert.deepEqual(p.extraFields.map(f=>f.key),['novel'])
})
test('ambiguous flat names do not invent a QUIC component',()=>{
 const p=describeInbound(root,{type:'plain'})
 assert.ok(!p.components.quic && !p.components.listen && !p.components.tls)
 assert.deepEqual(p.extraFields.map(f=>f.key),['idle_timeout'])
})
test('scalar transport is not a V2Ray transport component',()=>assert.equal(describeForm(root,{type:'mieru'}).components.transport,false))
test('new fields inside existing and new transports appear once, only when active',()=>{
 const a={type:'vless',transport:{type:'ws'}}
 const before=JSON.stringify(a)
 const p=describeInbound(root,a)
 assert.deepEqual(p.extraFields,[])
 assert.deepEqual(p.nestedExtraFields.map(f=>f.path),['/transport/novel'])
 assert.equal(p.nestedExtraFields[0].data,a.transport)
 assert.equal(JSON.stringify(a),before)
 assert.deepEqual(describeInbound(root,{type:'vless',transport:{type:'future_transport'}}).nestedExtraFields.map(f=>f.path),['/transport/unique'])
 assert.deepEqual(describeInbound(root,{type:'vless'}).nestedExtraFields,[])
})
test('known design owns its fields once; new protocol fields are not suppressed',()=>{
 const s=obj({type:c('direct'),network:string,override_address:string,override_port:integer,future:integer})
 const p=describeInbound(s,{type:'direct'})
 assert.equal(p.protocolLayout,'direct');assert.equal(p.shared.network,false)
 assert.deepEqual(p.extraFields.map(f=>f.key),['future'])
})
test('unselected discriminator stays editable without activating alternatives',()=>{
 const s={oneOf:[obj({type:c('a'),version:c(5),one:string}),obj({type:c('a'),version:c(6),two:string})]}
 const a=fieldAccess(s,{type:'a'})
 assert.ok(a.has('version'));assert.deepEqual(a.choices('version'),[5,6]);assert.ok(!a.has('one')&&!a.has('two'))
})
test('automatic protocol layout keeps all version choices after selection',()=>{
 const s={oneOf:[obj({type:c('future'),version:c(5),one:string}),obj({type:c('future'),version:c(6),two:string})]}
 for(const config of [{type:'future'},{type:'future',version:6}]){
  const p=describeInbound(s,config)
  assert.deepEqual(p.extraFields.find(f=>f.key==='version').choices,[5,6])
 }
})
test('real schema uses common and individual blocks without protocol-support lists',{skip:!process.env.CORE_SCHEMA_TEST_DIR},()=>{
 const schema=JSON.parse(readFileSync(join(process.env.CORE_SCHEMA_TEST_DIR,'inbound.json'),'utf8'))
 const ss=describeInbound(schema,{type:'shadowsocks',method:'none'}),direct=describeInbound(schema,{type:'direct'}),hy=describeInbound(schema,{type:'hysteria2',obfs:{type:'gecko'}}),v=describeInbound(schema,{type:'vless',transport:{type:'ws'}})
 assert.ok(ss.components.listen && ss.components.network && ss.components.multiplex && !ss.components.tls)
 assert.equal(ss.protocolLayout,'shadowsocks');assert.equal(ss.shared.network,false)
 assert.ok(!ss.extraFields.some(f=>['managed','network','method','password'].includes(f.key)))
 assert.ok(direct.components.listen && direct.components.network && !direct.components.tls)
 assert.ok(hy.components.tls && hy.components.quic)
 assert.ok(!hy.nestedExtraFields.some(f=>['/obfs/min_packet_size','/obfs/password'].includes(f.path)))
 assert.ok(v.components.transport && v.components.tls && v.transportTypes.includes('ws'))
})
