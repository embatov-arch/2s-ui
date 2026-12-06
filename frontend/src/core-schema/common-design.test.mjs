import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describeForm, dnsServerPresentation, nativeExtraFields, ruleParts, matcherKind, endpointPresentation } from './common-design.mjs'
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


test('DNS uses native fields and exposes new types without a support list',()=>{
 const s={oneOf:[obj({type:c('future-dns'),server:string,server_port:integer,tls:obj({enabled:boolean}),detour:string,novel:boolean}),obj({type:c('local'),prefer_go:boolean,neighbor_domain:string}),obj({type:c('partial-dial'),tcp_fast_open:boolean})]}
 const a=fieldAccess(s,{type:'future-dns'}), b=fieldAccess(s,{type:'local'}), c1=fieldAccess(s,{type:'partial-dial'})
 assert.ok(a.has('tls') && a.has('server'))
 assert.equal(dnsServerPresentation(a,'future-dns').dialVisible,true)
 assert.deepEqual(dnsServerPresentation(a,'future-dns').extraFields.map(f=>f.key),['novel'])
 assert.equal(dnsServerPresentation(b,'local').dialVisible,false)
 assert.deepEqual(dnsServerPresentation(c1,'partial-dial').extraFields.map(f=>f.key),['tcp_fast_open'])
})
test('real core DNS and TUN schema supply the catalogue and choices',{skip:!process.env.CORE_SCHEMA_TEST_DIR},()=>{
 const dns=JSON.parse(readFileSync(join(process.env.CORE_SCHEMA_TEST_DIR,'dns-server.json'),'utf8'))
 const tun=JSON.parse(readFileSync(join(process.env.CORE_SCHEMA_TEST_DIR,'inbound.json'),'utf8'))
 const https=fieldAccess(dns,{type:'https'}), local=fieldAccess(dns,{type:'local'}), t=fieldAccess(tun,{type:'tun'})
 assert.ok(https.has('server') && https.has('tls') && https.has('headers'))
 assert.ok(!local.has('tls'))
 assert.ok(t.values('stack',[]).includes('system'))
 assert.ok(t.values('dns_mode',[]).includes('hijack'))
})


test('rule matchers and actions are read from native allOf and oneOf',()=>{
 const s={oneOf:[{allOf:[obj({type:{enum:['default','']},domain:{type:'array',items:string},novel:boolean}),{oneOf:[obj({action:c('route'),outbound:string}),obj({action:c('future-action'),future_flag:boolean})]}]}]}
 const r=ruleParts(s)
 assert.deepEqual(r.actions,['route','future-action'])
 assert.ok(r.match({}).has('novel'))
 assert.equal(matcherKind(s,r.match({}).fields.get('domain')),'csv')
 assert.equal(matcherKind(s,r.match({}).fields.get('novel')),'bool')
 assert.deepEqual(nativeExtraFields(r.action({action:'future-action'}),['action']).map(f=>f.key),['future_flag'])
})


test('card matcher count follows core rule schema, not a local action list', async()=>{
 const {nativeMatcherCount}=await import('./common-design.mjs')
 const rule={oneOf:[{allOf:[obj({type:{enum:['default','']},domain:{type:'array',items:string},novel:boolean}),{oneOf:[obj({action:c('route'),outbound:string})]}]}]}
 const root=obj({rules:{type:'array',items:rule}})
 const access=fieldAccess(root,{})
 assert.equal(nativeMatcherCount(root,access,{action:'route',outbound:'direct',domain:['a'],novel:true,invert:true}),2)
 assert.equal(nativeMatcherCount(root,access,{type:'logical',rules:[{},{}]}),2)
 assert.equal(nativeMatcherCount(null,undefined,{}),'—')
})

test('Endpoint reuses Listen, TLS, QUIC and UDP NAT from native fields',()=>{
 const s={oneOf:[obj({type:c('future-server'),listen:string,listen_port:integer,tls:obj({enabled:boolean}),initial_packet_size:integer,udp_mapping:string,users:{type:'array',items:obj({username:string,password:string})},novel:boolean}),obj({type:c('future-client'),server:string,server_port:integer,tls:obj({enabled:boolean}),detour:string,novel:integer})]}
 const server=endpointPresentation(s,{type:'future-server',tls_id:1},[],['detour'])
 assert.ok(server.listen && server.tls && server.quic && server.udpNat)
 assert.equal(server.dialVisible,false)
 assert.deepEqual(server.extraFields.map(f=>f.key),['users','novel'])
 const client=endpointPresentation(s,{type:'future-client'},[],['detour'])
 assert.ok(client.tls && client.dialVisible && !client.listen)
 assert.deepEqual(client.primary.map(f=>f.key),['server','server_port'])
 assert.deepEqual(client.extraFields.map(f=>f.key),['tls','novel'])
})

test('Endpoint does not duplicate existing widgets or hide newly required fields',()=>{
 const s={...obj({type:c('wireguard'),listen_port:integer,udp_mapping:string,domain_resolver:string,novel:string}),required:['novel']}
 const cfg={type:'wireguard',listen_port:20,domain_resolver:'keep'}
 const before=JSON.stringify(cfg)
 const p=endpointPresentation(s,cfg,['listen_port','udp_mapping'],['domain_resolver'])
 assert.ok(!p.listen && !p.udpNat && !p.dialVisible)
 assert.deepEqual(p.primary.map(f=>f.key),['novel'])
 assert.deepEqual(p.extraFields,[])
 assert.equal(JSON.stringify(cfg),before)
})

test('real Endpoint schema drives TLS and listener layout',{skip:!process.env.CORE_SCHEMA_TEST_DIR},()=>{
 const s=JSON.parse(readFileSync(join(process.env.CORE_SCHEMA_TEST_DIR,'endpoint.json'),'utf8'))
 const wg=endpointPresentation(s,{type:'wireguard'},['listen_port','udp_mapping','udp_filtering','udp_nat_max'],['detour'])
 assert.ok(!wg.tls && !wg.listen && !wg.udpNat)
 const ov=endpointPresentation(s,{type:'openvpn-server',tls_id:1},[],['detour'])
 assert.ok(ov.listen && ov.tls)
 assert.ok(!ov.extraFields.some(f=>['listen','listen_port','tls'].includes(f.key)))
 assert.ok([...ov.primary,...ov.extraFields].some(f=>f.key==='users'))
})
