import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { fieldAccess } from './field-access.mjs'
import { tlsExtras } from './tls-design.mjs'
const string = {type:'string'}, bool={type:'boolean'}
const obj = properties => ({type:'object',properties})
const schema = obj({enabled:bool,server_name:string,certificate:string,curve_preferences:{type:'array',items:{enum:['P256','X25519']}},future:bool,reality:obj({enabled:bool,private_key:string,handshake:obj({server:string,server_port:{type:'integer'},future_dial:string})}),ech:obj({enabled:bool,key:string,future_ech:bool})})
test('native TLS fields rendered once; future fields retained without mutation',()=>{
 const data={enabled:true,certificate:'test',future:false,ech:{enabled:true,key:'test'}}
 const before=JSON.stringify(data)
 const a=fieldAccess(schema,data)
 assert.deepEqual(tlsExtras(a,data,'server').map(x=>x.path).sort(),['/ech/future_ech','/future'])
 assert.equal(JSON.stringify(data),before)
})
test('Reality has nested handshake extras without replacing keys or TLS mode',()=>{
 const data={enabled:true,reality:{enabled:true,private_key:'test',handshake:{server:'example.com',server_port:443}}}
 assert.deepEqual(tlsExtras(fieldAccess(schema,data),data,'server',true).map(x=>x.path),['/reality/handshake/future_dial'])
})
test('native client and server schemas drive TLS editor', {skip:!process.env.CORE_SCHEMA_TEST_DIR},()=>{
 const read = section => JSON.parse(readFileSync(join(process.env.CORE_SCHEMA_TEST_DIR,section+'.json'),'utf8'))
 const server=fieldAccess(read('tls-server'),{enabled:true})
 const client=fieldAccess(read('tls-client'),{})
 for (const key of ['enabled','certificate','certificate_path','key','key_path','reality','ech','certificate_provider','curve_preferences']) assert.ok(server.has(key),key)
 assert.deepEqual(server.choices('min_version'),['1.0','1.1','1.2','1.3'])
 assert.ok(server.scope('reality').scope('handshake').has('server'))
 assert.ok(server.scope('reality').scope('handshake').has('server_port'))
 assert.ok(client.scope('utls').choices('fingerprint').includes('chrome_pq'))
 assert.ok(client.choices('spoof_method').includes('wrong-checksum'))
 assert.ok(client.has('engine'))
 assert.ok(!server.has('engine'))
 assert.ok(server.listChoices('curve_preferences')?.includes('X25519'))
 assert.ok(!tlsExtras(server,{},'server').some(x=>x.key==='curve_preferences'))
 assert.ok(client.listChoices('curve_preferences')?.includes('X25519'))
 assert.ok(!tlsExtras(client,{},'client').some(x=>['curve_preferences','fragment','fragment_fallback_delay','record_fragment','kernel_tx','kernel_rx'].includes(x.key)))
 assert.ok(tlsExtras(client,{},'client').some(x=>x.key==='engine'))
})
