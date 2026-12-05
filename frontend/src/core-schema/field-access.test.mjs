import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { fieldAccess } from './field-access.mjs'
const obj=properties=>({type:'object',properties,additionalProperties:false})
const c=value=>({const:value})
const s={type:'string'}
const root={oneOf:[obj({type:c('a'),mode:{enum:['old','new']},transport:{$ref:'#/$defs/Transport'}}),obj({type:c('b'),mode:{enum:['other']}})],$defs:{Transport:{oneOf:[obj({type:c('ws'),path:s}),obj({type:c('grpc'),service_name:s}),obj({type:c('new'),new_field:s})]}}}
test('design field existence and core enum, without modifying config',()=>{const v={type:'a',mode:'old'};const a=fieldAccess(root,v);assert.equal(a.has('transport'),true);assert.deepEqual(a.values('mode',['old']),['old','new']);assert.deepEqual(v,{type:'a',mode:'old'});assert.equal(fieldAccess(root,{type:'b'}).has('transport'),false)})
test('nested variant capabilities and future type choices',()=>{const a=fieldAccess(root,{type:'a',transport:{type:'ws'}});assert.deepEqual(a.types('transport'),['ws','grpc','new']);assert.ok(a.scope('transport').has('path'));assert.ok(!a.scope('transport').has('service_name'));assert.deepEqual(a.scope('transport').choices('type'),['ws','grpc','new'])})
test('plain scalar has no invented enum, translated labels survive',()=>{const a=fieldAccess(obj({plain:s,mode:{enum:['x','y']}}),{});assert.equal(a.choices('plain'),undefined);assert.deepEqual(a.options('mode',[{value:'x',title:'Translated'}]),[{value:'x',title:'Translated'},{value:'y',title:'y'}])})
test('version variants are not restricted to the currently selected version',()=>{const a=fieldAccess({oneOf:[obj({type:c('snell'),version:c(5),obfs:s}),obj({type:c('snell'),version:c(6),mode:s})]},{type:'snell',version:6});assert.deepEqual(a.choices('version'),[5,6]);assert.ok(!a.has('obfs'));assert.ok(a.has('mode'))})
test('native inbound capabilities per selected transport and protocol',{skip:!process.env.CORE_SCHEMA_TEST_DIR},()=>{const schema=JSON.parse(readFileSync(join(process.env.CORE_SCHEMA_TEST_DIR,'inbound.json'),'utf8'));const v=fieldAccess(schema,{type:'vless',transport:{type:'ws'}});assert.ok(v.has('tls'));assert.ok(v.scope('transport').has('path'));assert.ok(!v.scope('transport').has('service_name'));assert.ok(v.types('transport').includes('grpc'));const h=fieldAccess(schema,{type:'hysteria2'});assert.ok(h.has('obfs'));assert.ok(!h.has('transport'));assert.ok(h.types('obfs').includes('salamander'));assert.ok(h.types('obfs').includes('gecko'))})
