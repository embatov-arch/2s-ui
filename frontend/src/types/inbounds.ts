import type { NativeOptions } from './nativeOptions'

import RandomUtil from "@/plugins/randomUtil"

export const InTypes = {
  Direct: 'direct',
  Mixed: 'mixed',
  SOCKS: 'socks',
  HTTP: 'http',
  Shadowsocks: 'shadowsocks',
  Snell: 'snell',
  VMess: 'vmess',
  Trojan: 'trojan',
  Naive: 'naive',
  Hysteria: 'hysteria',
  ShadowTLS: 'shadowtls',
  TUIC: 'tuic',
  Hysteria2: 'hysteria2',
  VLESS: 'vless',
  AnyTls: 'anytls',
  Mieru: 'mieru',
  Tun: 'tun',
  Redirect: 'redirect',
  TProxy: 'tproxy',
  Cloudflared: 'cloudflared',
}

type InType = typeof InTypes[keyof typeof InTypes]

// The inbounds that can read a PROXY protocol header (#260): the TCP protocols
// the panel carries its own copy of. Keep in step with proxyProtocolTypes in
// service/inboundProxyProtocol.go, which refuses the rest on save.
export const ProxyProtocolTypes: string[] = [InTypes.VLESS, InTypes.VMess, InTypes.Trojan, InTypes.AnyTls]

export interface Addr {
  server: string
  server_port: number
  tls?: boolean
  insecure?: boolean
  server_name?: string
  remark?: string
}

// Moves the Multi Domain rows that sit on an inbound's old listen port to its
// new one (#216). Such a row pointed straight at this listener, so leaving it
// behind sends every generated link to a closed port. A row on any other port
// is fronted by something else -- a CDN, a NAT forward -- and is the
// operator's to change. Loose equality on purpose: v-model.number leaves a
// string in the field when its input does not parse as a number.
export function followListenPort(addrs: Addr[] | undefined, oldPort: number | undefined, newPort: number | undefined): Addr[] | undefined {
  if (!Array.isArray(addrs) || !oldPort || !newPort || oldPort == newPort) return addrs
  return addrs.map(a => a && a.server_port == oldPort ? { ...a, server_port: newPort } : a)
}

export type Listen = NativeOptions

interface InboundBasics extends Listen {
  id: number
  type: InType
  tag: string
  // false keeps the inbound but runs nothing for it: it is out of the core and
  // its links are out of every subscription. Absent on a new one means on; an
  // edit that leaves it out keeps what is stored.
  enable?: boolean
  // The traffic cap and the server's counters (#289). Panel-only like the
  // fields above; a save never writes up/down.
  volume?: number
  up?: number
  down?: number
  tls_id: number
  // Set when this inbound is a read-only replica of one living on a node.
  node_id?: number
  addrs?: Addr[]
  out_json?: any
}

// Create interfaces dynamically based on InTypes keys
export type Inbound = InboundBasics & NativeOptions

// Create defaultValues object dynamically
const defaultValues: Record<InType, Inbound> = {
  direct: <Inbound>{ type: InTypes.Direct },
  mixed: <Inbound>{ type: InTypes.Mixed },
  socks: <Inbound>{ type: InTypes.SOCKS },
  http: <Inbound>{ type: InTypes.HTTP, tls_id: 0 },
  shadowsocks: <Inbound>{ type: InTypes.Shadowsocks, method: 'none' },
  snell: <Inbound>{ type: InTypes.Snell, version: 6 },
  vmess: <Inbound>{ type: InTypes.VMess, tls_id: 0, transport: {} },
  trojan: <Inbound>{ type: InTypes.Trojan, tls_id: 0, transport: {} },
  naive: <Inbound>{ type: InTypes.Naive, tls_id: 0 },
  hysteria: <Inbound>{ type: InTypes.Hysteria, up_mbps: 100, down_mbps: 100, tls_id: 0 },
  shadowtls: <Inbound>{ type: InTypes.ShadowTLS, version: 3, handshake: { server_port: 443 }, handshake_for_server_name: {} },
  tuic: <Inbound>{ type: InTypes.TUIC, congestion_control: "cubic", tls_id: 0 },
  hysteria2: <Inbound>{ type: InTypes.Hysteria2, tls_id: 0 },
  vless: <Inbound>{ type: InTypes.VLESS, tls_id: 0, transport: {} },
  anytls: <Inbound>{ type: InTypes.AnyTls, tls_id: 0, padding_scheme: [
    "stop=8",
    "0=30-30",
    "1=100-400",
    "2=400-500,c,500-1000,c,500-1000,c,500-1000,c,500-1000",
    "3=9-9,500-1000",
    "4=500-1000",
    "5=500-1000",
    "6=500-1000",
    "7=500-1000"
  ]},
  mieru: <Inbound>{ type: InTypes.Mieru, transport: "TCP" },
  tun: <Inbound>{ type: InTypes.Tun, mtu: 9000, stack: 'system', udp_timeout: '5m', auto_route: false },
  redirect: <Inbound>{ type: InTypes.Redirect },
  tproxy: <Inbound>{ type: InTypes.TProxy },
  cloudflared: <Inbound>{ type: InTypes.Cloudflared, token: '', protocol: 'auto' },
}

// Secrets sing-box requires on the inbound itself (as opposed to per-client
// credentials, which the client system fills in). They are generated whenever
// an inbound of that type is created so switching protocol never leaves an
// inbound that cannot start.
function generateSecrets(inbound: any) {
  switch (inbound.type) {
    case InTypes.Snell:
      // sing-box requires a psk of 12-255 bytes.
      if (!inbound.psk) inbound.psk = RandomUtil.randomSeq(32)
      break
    case InTypes.ShadowTLS:
      // Only v2 carries an inbound-level password; v3 uses users.
      if (inbound.version === 2 && !inbound.password) inbound.password = RandomUtil.randomSeq(16)
      break
  }
}

export function createInbound<T extends Inbound>(type: InType,json?: Partial<T>): Inbound {
  // Deep copy: a shallow spread hands every new inbound the very same nested
  // objects (handshake, transport, padding_scheme), so filling in one form
  // rewrites the defaults the next one starts from. The clone is annotated
  // because spreading JSON.parse's `any` would make the literal `any` too and
  // stop TypeScript from checking it.
  const base: Inbound = JSON.parse(JSON.stringify(defaultValues[type] ?? {}))
  const defaultObject: Inbound = { ...base, type, ...(json ?? {}) }
  generateSecrets(defaultObject)
  return defaultObject
}