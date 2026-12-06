// Presentation slots shared by the Inbound, Outbound and Endpoint templates.
// A slot owns only the fields its existing widget can edit. It does not declare
// protocol support. Only the current core's resolved fields do that.
import { resolve, catalog, dereference } from './resolver.mjs'
import { fieldAccess } from './field-access.mjs'
import { hiddenProtocolFields } from './presentation-policy.mjs'
export const keys = {
  listen: ['listen','listen_port','bind_interface','reuse_addr','detour','tcp_fast_open','tcp_multi_path','udp_fragment','udp_timeout','disable_tcp_keep_alive','tcp_keep_alive','tcp_keep_alive_interval'],
  network: ['network'],
  quic: ['idle_timeout','keep_alive_period','stream_receive_window','connection_receive_window','max_concurrent_streams','initial_packet_size','disable_path_mtu_discovery'],
  udpNat: ['udp_mapping','udp_filtering','udp_nat_max'],
  server: ['server','server_port'],
}
const decode = s => s.replace(/~1/g,'/').replace(/~0/g,'~')
export function describeForm(root, config) {
  const {tree, diagnostics} = resolve(root, config)
  const fields = new Map(tree.fields.map(field => [decode(field.path.slice(1)), field]))
  const has = key => fields.has(key)
  const transport = fields.get('transport')
  const transportTypes = transport ? catalog(root, transport.schema) : []
  // QUIC-specific keys distinguish the flat QUIC group from HTTP/2 or
  // other protocols' idle_timeout. Ambiguous flat fields stay editable as
  // individual fields rather than guessing their meaning.
  const components = {
    listen: has('listen') && has('listen_port'),
    server: has('server') || has('server_port'),
    network: has('network'),
    tls: has('tls'),
    transport: transportTypes.length > 0,
    multiplex: has('multiplex'),
    quic: has('initial_packet_size') || has('disable_path_mtu_discovery'),
    udpNat: keys.udpNat.some(has),
    users: has('users'),
  }
  return {has, fields, components, transportTypes, state: tree.state, diagnostics}
}


export function dnsServerPresentation(access, type) {
  const owned = new Set(['type','tag','server','server_port','prefer_go','neighbor_domain','interface','inet4_range','inet6_range','headers','tls'])
  if (access.has('headers') || type === 'hosts') owned.add('path')
  if (type === 'hosts') owned.add('predefined')
  if (['tailscale','openconnect','openvpn'].includes(type)) owned.add('endpoint')
  if (type === 'resolved') owned.add('service')
  if (['tailscale','resolved','openconnect','openvpn'].includes(type)) {
    owned.add('accept_default_resolvers'); owned.add('accept_search_domain')
  }
  const dial = ['detour','bind_interface','inet4_bind_address','inet6_bind_address','bind_address_no_port','routing_mark','reuse_addr','connect_timeout','udp_fragment','domain_resolver']
  if (access.has('tcp_fast_open') && access.has('tcp_multi_path')) dial.push('tcp_fast_open','tcp_multi_path')
  if (['disable_tcp_keep_alive','tcp_keep_alive','tcp_keep_alive_interval'].every(access.has)) dial.push('disable_tcp_keep_alive','tcp_keep_alive','tcp_keep_alive_interval')
  const dialVisible = dial.some(access.has)
  if (dialVisible) for (const k of dial) owned.add(k)
  const extraFields = [...access.fields].filter(([key]) => !owned.has(key)).map(([key,field]) => ({key,field,choices:access.choices(key)}))
  return {dialVisible,extraFields}
}


export function nativeExtraFields(access, owned) {
  if (!access) return []
  const drawn = new Set(owned)
  return [...access.fields].filter(([key]) => !drawn.has(key)).map(([key,field]) => ({key,field,choices:access.choices(key)}))
}


export function ruleParts(root, schema = root) {
  const node = dereference(root, schema)
  for (const variant of node?.oneOf ?? []) {
    const parts = (dereference(root, variant)?.allOf ?? []).map(part=>dereference(root,part))
    const match = parts.find(part=>Array.isArray(part?.properties?.type?.enum))
    const action = parts.find(part=>part?.oneOf?.some(v=>dereference(root,v)?.properties?.action))
    if (!match || !action) continue
    const branches = action.oneOf.map(v=>dereference(root,v))
    const entries = branches.flatMap(branch=>{
      const schema = dereference(root,branch.properties.action)
      const values = Object.hasOwn(schema,'const') ? [schema.const] : schema.enum ?? []
      return values.filter(v=>typeof v==='string' && v).map(value=>[value,branch])
    })
    const actions = new Map(entries)
    const actionKeys = new Set(branches.flatMap(branch=>Object.keys(branch.properties ?? {})))
    return {
      match: data=>fieldAccess(root,data,match),
      actions: [...actions.keys()], actionKeys,
      action: data=>actions.has(data.action ?? 'route') ? fieldAccess(root,data,actions.get(data.action ?? 'route')) : undefined,
    }
  }
  return undefined
}

// Determine the native field's editable shape. Listable strings/numbers
// retain the existing line editor, structured objects get the JSON editor.
export function matcherKind(root, field) {
  if (!field) return 'native'
  function kind(node) {
    const s = dereference(root,node)
    if (s?.type === 'boolean') return 'bool'
    if (s?.type === 'array') {
      const item = dereference(root,s.items)
      if (item?.type==='integer' || item?.type==='number') return 'nums'
      if (item?.type==='string') return 'csv'
    }
    for (const key of ['anyOf','oneOf']) if (Array.isArray(s?.[key])) {
      const found = s[key].map(kind).filter(v=>v==='csv'||v==='nums')
      if (found.length && found.every(v=>v===found[0])) return found[0]
    }
    return 'native'
  }
  return kind(field.schema)
}

export function nativeMatcherCount(root, access, rule) {
  if (Array.isArray(rule?.rules)) return rule.rules.length
  const field = access?.fields.get('rules')
  if (!root || !field) return '—'
  const items = dereference(root, field.schema)?.items
  const parts = items && ruleParts(root, items)
  if (!parts) return '—'
  const match = parts.match({})
  return Object.keys(rule ?? {}).filter(key => key !== 'type' && key !== 'invert' && match.has(key)).length
}

// Endpoint uses the same component slots as the Inbound editor. The existing
// specialised widgets own only the controls they already render.
export function endpointPresentation(root, config, widgetFields, dialFields) {
  const access = fieldAccess(root, config)
  const plan = describeForm(root, config)
  const owned = new Set(['type', 'tag', ...widgetFields])
  const {components} = plan
  const listen = components.listen && !owned.has('listen')
  if (listen) keys.listen.forEach(k => owned.add(k))
  const dial = dialFields.filter(k => !hiddenProtocolFields.has(k))
  // The TCP and keep-alive switches in Dial require their whole group.
  for (const group of [['tcp_fast_open','tcp_multi_path'], ['disable_tcp_keep_alive','tcp_keep_alive','tcp_keep_alive_interval']]) {
    if (!group.every(access.has)) for (const k of group) {
      const i = dial.indexOf(k)
      if (i >= 0) dial.splice(i, 1)
    }
  }
  const dialVisible = !listen && dial.some(k => access.has(k) && !owned.has(k))
  if (dialVisible) dial.forEach(k => owned.add(k))
  const quic = components.quic && !keys.quic.some(k => owned.has(k))
  const udpNat = components.udpNat && !keys.udpNat.some(k => owned.has(k))
  if (quic) keys.quic.forEach(k => owned.add(k))
  if (udpNat) keys.udpNat.forEach(k => owned.add(k))
  const tls = components.tls
  // A selected TLS template owns the TLS block. Otherwise the native inline
  // field remains editable; never discard saved inline settings.
  if (tls && config.tls_id > 0) owned.add('tls')
  const extras = nativeExtraFields(access, owned).filter(f => !hiddenProtocolFields.has(f.key))
  const primary = extras.filter(f => f.field.required || keys.server.includes(f.key))
  const extraFields = extras.filter(f => !primary.includes(f))
  return {listen, dialVisible, quic, udpNat, tls, primary, extraFields}
}
