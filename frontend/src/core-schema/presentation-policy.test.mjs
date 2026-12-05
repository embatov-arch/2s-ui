import { test } from 'node:test'
import assert from 'node:assert/strict'
import { describeInbound } from './inbound-design.mjs'
import { fieldAccess } from './field-access.mjs'
import { tlsExtras } from './tls-design.mjs'
const text={type:'string'}, bool={type:'boolean'}, int={type:'integer'}
const obj=properties=>({type:'object',properties})
test('hide system and DNS controls, preserve their stored data, keep new fields',()=>{
 const s=obj({type:{const:'anytls'},listen:text,listen_port:int,bind_interface:text,reuse_addr:bool,routing_mark:int,netns:text,domain_resolver:text,future:bool})
 const d={type:'anytls',bind_interface:'ens3',reuse_addr:true,routing_mark:5,netns:'old',domain_resolver:'dns'}
 const before=JSON.stringify(d), p=describeInbound(s,d)
 assert.ok(p.has('routing_mark')&&p.has('domain_resolver'))
 assert.deepEqual(p.extraFields.map(f=>f.key),['future'])
 assert.equal(JSON.stringify(d),before)
})
test('listable enum derives choices from native refs and leaves unknown list types alone',()=>{
 const s={...obj({curve_preferences:{anyOf:[{$ref:'#/$defs/curve'},{type:'array',items:{$ref:'#/$defs/curve'}}]},unknown:{type:'array',items:text}}),$defs:{curve:{enum:['P256','X25519','FUTURE']}}}
 const a=fieldAccess(s,{})
 assert.deepEqual(a.listChoices('curve_preferences'),['P256','X25519','FUTURE'])
 assert.equal(a.listChoices('unknown'),undefined)
})
test('TLS known new options have their own presentation; engine and future fields remain',()=>{
 const s=obj({engine:{enum:['go','apple','windows']},curve_preferences:{type:'array',items:{enum:['P256']}},fragment:bool,fragment_fallback_delay:text,record_fragment:bool,kernel_tx:bool,kernel_rx:bool,future:bool})
 const d={engine:'go',fragment:false,kernel_tx:true,future:false}
 const before=JSON.stringify(d)
 assert.deepEqual(tlsExtras(fieldAccess(s,d),d,'client').map(f=>f.key),['engine','future'])
 assert.equal(JSON.stringify(d),before)
})
