// Presentation slots shared by the Inbound, Outbound and Endpoint templates.
// A slot owns only the fields its existing widget can edit. It does not declare
// protocol support. Only the current core's resolved fields do that.
import { resolve, catalog } from './resolver.mjs'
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
