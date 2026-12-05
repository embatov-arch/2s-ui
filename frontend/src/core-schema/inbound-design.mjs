// Presentation ownership only: fields already drawn by the existing widgets.
// This is not a registry of valid core fields, and never limits the catalog.
import { resolve, catalog } from './resolver.mjs'
const words = s => s.split(' ').filter(Boolean)
const listen = words('listen listen_port detour tcp_fast_open tcp_multi_path udp_fragment udp_timeout disable_tcp_keep_alive tcp_keep_alive tcp_keep_alive_interval')
const quic = 'idle_timeout keep_alive_period stream_receive_window connection_receive_window max_concurrent_streams initial_packet_size disable_path_mtu_discovery'
const nat = 'udp_mapping udp_filtering udp_nat_max'
const forms = {
  direct: 'network override_address override_port',
  shadowsocks: 'method password network managed',
  hysteria: 'up_mbps down_mbps obfs '+quic,
  hysteria2: 'up_mbps down_mbps ignore_client_bandwidth bbr_profile obfs masquerade realm '+quic,
  naive: 'network quic_congestion_control insecure_concurrency udp_over_tcp extra_headers',
  shadowtls: 'version password wildcard_sni handshake handshake_for_server_name',
  tuic: 'congestion_control auth_timeout zero_rtt_handshake heartbeat '+quic,
  tun: 'address interface_name mtu udp_timeout stack auto_route auto_redirect strict_route exclude_mptcp auto_redirect_iproute2_fallback_rule_index dns_mode dns_address include_mac_address exclude_mac_address '+nat,
  anytls: 'padding_scheme',
  mieru: 'transport traffic_pattern user_hint_is_mandatory',
  snell: 'version psk obfs_mode obfs_host mode',
  cloudflared: 'token protocol ha_connections edge_ip_version datagram_version region grace_period post_quantum',
  tproxy: 'network '+nat,
}
export function describeInbound(root, config) {
  const result = resolve(root, config)
  const fields = new Map(result.tree.fields.map(field => [field.path.slice(1).replace(/~1/g,'/').replace(/~0/g,'~'), field]))
  const has = key => fields.has(key)
  const listenVisible = has('listen') && has('listen_port')
  const transport = fields.get('transport')
  const transportTypes = transport ? catalog(root, transport.schema) : []
  const owned = new Set(['type','tag','users','tls','multiplex', ...(listenVisible ? listen : []), ...words(Object.hasOwn(forms,config.type) ? forms[config.type] : '')])
  if (transportTypes.length) owned.add('transport')
  return { has, listenVisible, transportTypes, extraFields: [...fields].filter(([key]) => !owned.has(key)).map(([key,field]) => ({key,field})), state: result.tree.state }
}
