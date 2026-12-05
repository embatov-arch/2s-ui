// Existing native-looking presentation. These entries describe what the old
// widgets already DRAW, not which settings a protocol supports.
import { describeForm, keys } from './common-design.mjs'
import { fieldAccess } from './field-access.mjs'
import { hiddenProtocolFields } from './presentation-policy.mjs'
const words = s => s.split(' ').filter(Boolean)
const layouts = {
  direct: 'network override_address override_port',
  shadowsocks: 'method password network managed',
  hysteria: 'up_mbps down_mbps obfs '+keys.quic.join(' '),
  hysteria2: 'up_mbps down_mbps ignore_client_bandwidth bbr_profile obfs masquerade realm '+keys.quic.join(' '),
  naive: 'network quic_congestion_control',
  shadowtls: 'version password wildcard_sni handshake handshake_for_server_name',
  tuic: 'congestion_control auth_timeout zero_rtt_handshake heartbeat '+keys.quic.join(' '),
  tun: 'address interface_name mtu udp_timeout stack auto_route auto_redirect strict_route exclude_mptcp auto_redirect_iproute2_fallback_rule_index dns_mode dns_address include_mac_address exclude_mac_address '+keys.udpNat.join(' '),
  anytls: 'padding_scheme',
  mieru: 'transport traffic_pattern user_hint_is_mandatory',
  snell: 'version psk obfs_mode mode',
  cloudflared: 'token protocol ha_connections edge_ip_version datagram_version region grace_period post_quantum',
  tproxy: 'network '+keys.udpNat.join(' '),
}
const decode = s => s.replace(/~1/g,'/').replace(/~0/g,'~')
// Child paths already drawn by the existing components. Unlisted child fields
// of these active objects are shown with the same generic field editor.
// Opaque map widgets (headers, handshakes) and panel-managed TLS/users are
// deliberately not decomposed here.
const transportLayout = {
  http: 'type host path method idle_timeout ping_timeout headers',
  ws: 'type path headers max_early_data early_data_header_name',
  grpc: 'type service_name idle_timeout ping_timeout permit_without_stream',
  httpupgrade: 'type host path headers',
  quic: 'type',
}
export function describeInbound(root, config) {
  const plan = describeForm(root, config)
  const {has, fields, components, transportTypes} = plan
  const protocolLayout = Object.hasOwn(layouts,config.type) ? config.type : undefined
  const drawn = new Set(words(protocolLayout ? layouts[protocolLayout] : ''))
  // Keep the existing locations of common widgets embedded in known layouts;
  // otherwise automatically supply the same shared widget in the template.
  const shared = {
    network: components.network && !drawn.has('network'),
    quic: components.quic && !keys.quic.some(k=>drawn.has(k)),
    udpNat: components.udpNat && !keys.udpNat.some(k=>drawn.has(k)),
  }
  const owned = new Set(['type','tag','users','tls','multiplex',...drawn])
  if(components.listen) keys.listen.forEach(k=>owned.add(k))
  if(components.transport) owned.add('transport')
  for(const name of Object.keys(shared)) if(shared[name]) keys[name].forEach(k=>owned.add(k))
  let access
  function choicesFor(field, path) {
    // Only finite choice fields need another probe. Plain numbers/strings and
    // compound objects keep their native schema without an invented enum.
    const nodes=[field.schema,field.activeSchema,...field.alternatives.map(v=>v.schema)]
    if(!nodes.some(n=>n&&typeof n==='object'&&(Object.hasOwn(n,'const')||Array.isArray(n.enum)))) return undefined
    access ??= fieldAccess(root,config)
    let scope=access
    const parts=path.split('/')
    const name=parts.pop()
    for(const part of parts) scope=scope?.scope(part)
    return scope?.choices(name)
  }
  const extraFields = [...fields].filter(([key])=>!owned.has(key)&&!hiddenProtocolFields.has(key)).map(([key,field])=>({key,field,choices:choicesFor(field,key)}))
  const nestedExtraFields = []
  function collect(path, known, childGroups = {}) {
    const parts = path.split('/')
    let field = fields.get(parts[0]), data = config[parts[0]]
    for (const part of parts.slice(1)) {
      field = field?.fields.find(f=>decode(f.path.slice(f.path.lastIndexOf('/')+1))===part)
      data = data?.[part]
    }
    if (!field || !data || typeof data !== 'object' || Array.isArray(data)) return
    const rendered = new Set(words(known))
    for(const child of field.fields){
      const key=decode(child.path.slice(child.path.lastIndexOf('/')+1))
      if(!rendered.has(key)&&!hiddenProtocolFields.has(key)) nestedExtraFields.push({key,field:child,path:child.path,data,choices:choicesFor(child,path+'/'+key)})
    }
    for(const [key,layout] of Object.entries(childGroups)) collect(path+'/'+key,layout)
  }
  if(components.transport && config.transport?.type) collect('transport',Object.hasOwn(transportLayout,config.transport.type)?transportLayout[config.transport.type]:'type')
  if(components.multiplex && config.multiplex?.enabled) collect('multiplex','enabled padding brutal',{brutal:'enabled up_mbps down_mbps'})
  if(protocolLayout==='hysteria2') {
    collect('obfs','type password min_packet_size max_packet_size')
    collect('masquerade','type directory url rewrite_host status_code content headers')
    collect('realm','server_url realm_id token stun_servers ip_version port_mapping',{port_mapping:'enabled timeout lifetime'})
  }
  return {...plan, listenVisible:components.listen, protocolLayout, shared, extraFields, nestedExtraFields}
}
