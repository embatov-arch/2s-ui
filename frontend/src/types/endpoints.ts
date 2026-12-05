
export const EpTypes = {
  Wireguard: 'wireguard',
  Warp: 'warp',
  Tailscale: 'tailscale',
  OpenConnect: 'openconnect',
  OpenVPNClient: 'openvpn-client',
  OpenVPNServer: 'openvpn-server',
}

type EpType = typeof EpTypes[keyof typeof EpTypes]









export type Endpoint = { type: string; [key: string]: any }

// Create defaultValues object dynamically
const defaultValues: Record<EpType, Endpoint> = {
  // No `ext` here on purpose: EndpointDrawer seeds it at each use site, since an
  // endpoint loaded from the API may not carry one either.
  wireguard: { type: EpTypes.Wireguard, address: ['10.0.0.2/32','fe80::2/128'], private_key: '', listen_port: 0 },
  warp: { type: EpTypes.Warp, address: [], private_key: '', listen_port: 0, mtu: 1420, peers: [{ address: '', port: 0, public_key: ''}] },
  tailscale: { type: EpTypes.Tailscale, domain_resolver: 'local' },
  openconnect: { type: EpTypes.OpenConnect, server: '', flavor: 'anyconnect', tls_id: 0 },
  'openvpn-client': { type: EpTypes.OpenVPNClient, server: '', server_port: 1194, mode: 'tls', network: 'udp', tls_id: 0 },
  'openvpn-server': { type: EpTypes.OpenVPNServer, mode: 'tls', network: 'udp', address: ['10.8.0.1/24'], tls_id: 0 },
}

export function createEndpoint<T extends Endpoint>(type: string,json?: Partial<T>): Endpoint {
  // Deep copy: a shallow spread hands every new endpoint the very same nested
  // address and peers arrays, so filling in one form rewrites the defaults the
  // next one starts from. The clone is annotated because spreading JSON.parse's
  // `any` would make the literal `any` too and stop TypeScript from checking it.
  const base: Endpoint = JSON.parse(JSON.stringify(defaultValues[type] ?? {}))
  const defaultObject: Endpoint = { ...base, type, ...(json || {}) }
  return defaultObject
}