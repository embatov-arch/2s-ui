import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describeInbound } from './inbound-design.mjs'
const string = {type:'string'}
const object = properties => ({type:'object',properties,additionalProperties:false})
const root = {oneOf:[object({type:{const:'vless'},listen:string,listen_port:{type:'integer'},tls:object({enabled:{type:'boolean'}}),transport:{oneOf:[object({type:{const:'ws'},path:string}),object({type:{const:'grpc'},service_name:string})]},future_flag:{type:'boolean'}}),object({type:{const:'mieru'},transport:{type:'string'}}),object({type:{const:'tun'},mtu:{type:'integer'}})]}
test('design follows core capabilities, not protocol names', () => {
 const a=describeInbound(root,{type:'vless'}), b=describeInbound(root,{type:'mieru'}), c=describeInbound(root,{type:'tun'})
 assert.ok(a.has('tls')); assert.ok(a.listenVisible); assert.deepEqual(a.transportTypes,['grpc','ws']); assert.deepEqual(a.extraFields.map(x=>x.key),['future_flag']); assert.deepEqual(b.transportTypes,[]); assert.ok(!c.listenVisible); assert.ok(!c.has('tls'))
})
test('real schema drives the existing drawer components', {skip:!process.env.CORE_SCHEMA_TEST_DIR}, () => {
 const s=JSON.parse(readFileSync(join(process.env.CORE_SCHEMA_TEST_DIR,'inbound.json'),'utf8'))
 const a=describeInbound(s,{type:'vless'}),b=describeInbound(s,{type:'hysteria2'}),c=describeInbound(s,{type:'tun'})
 assert.ok(a.has('tls') && a.has('multiplex') && a.listenVisible && a.transportTypes.includes('ws'))
 assert.ok(b.has('tls') && b.has('obfs') && !b.transportTypes.length)
 assert.ok(!c.listenVisible && !c.has('tls'))
 assert.ok(!b.extraFields.some(x=>['obfs','tls','users','listen_port'].includes(x.key)))
})


test('client assignment capability is taken from the selected native inbound schema', () => {
 const s={oneOf:[object({type:{const:'future-auth'},users:{type:'array',items:object({name:string,password:string})}}),object({type:{const:'future-local'},handshake:object({users:{type:'array',items:object({name:string})}})})]}
 assert.equal(describeInbound(s,{type:'future-auth'}).components.users,true)
 assert.equal(describeInbound(s,{type:'future-local'}).components.users,false)
})
