import type { NativeOptions } from './nativeOptions'
export type Dns = NativeOptions & { servers: DnsServer[]; rules: dnsRule[] }

// Native DNS protocol names and technical fields come from sing-box at runtime.
export type DnsServer = { type: string; [key: string]: any }

const defaultValues: Record<string, DnsServer> = {
  local: { type: 'local' },
  mdns: { type: 'mdns' },
  hosts: { type: 'hosts', path: ['/etc/hosts'] },
  tcp: { type: 'tcp', server_port: 53 },
  udp: { type: 'udp', server_port: 53 },
  tls: { type: 'tls', server_port: 853, tls: {} },
  quic: { type: 'quic', server_port: 853, tls: {} },
  https: { type: 'https', server_port: 443, tls: {}, headers: {} },
  h3: { type: 'h3', server_port: 443, tls: {}, headers: {} },
  predefined: { type: 'predefined', rcode: 'NOERROR' },
  dhcp: { type: 'dhcp' },
  fakeip: { type: 'fakeip', inet4_range: '198.18.0.0/15', inet6_range: 'fc00::/18' },
  tailscale: { type: 'tailscale' },
  resolved: { type: 'resolved' },
  openconnect: { type: 'openconnect' },
  openvpn: { type: 'openvpn' },
}
export function createDnsServer<T extends DnsServer>(type: string, json?: Partial<T>): DnsServer {
  // Deep copy: a shallow spread hands every new server the very same nested
  // objects (tls, headers, path), so filling in one form rewrites the defaults
  // the next one starts from. The clone is annotated because spreading
  // JSON.parse's `any` would make the literal `any` too and stop TypeScript
  // from checking it.
  const base: DnsServer = JSON.parse(JSON.stringify(defaultValues[type] ?? {}))
  const defaultObject: DnsServer = { ...base, type, ...(json || {}) }
  return defaultObject
}

export type dnsRule = NativeOptions & { action: string }
