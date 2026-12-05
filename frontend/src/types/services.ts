import { Listen } from "./inbounds"


export const SrvTypes = {
  DERP: 'derp',
  Resolved: 'resolved',
  SSMAPI: 'ssm-api',
  OCM: 'ocm', 
  CCM: 'ccm', 
  API: 'api',
  OOMKiller: 'oom-killer',
  HysteriaRealm: 'hysteria-realm',
}

type SrvType = typeof SrvTypes[keyof typeof SrvTypes]

interface SrvBasics extends Listen {
  id: number
  type: SrvType
  tag: string
  tls_id: number
}










export type Srv = SrvBasics & Record<string, any>

const defaultValues: Record<SrvType, Srv> = {
  derp: <Srv>{ type: 'derp', config_path: '', tls_id:0 },
  resolved: <Srv>{ type: 'resolved', listen: '::', listen_port: 53 },
  'ssm-api': <Srv>{ type: 'ssm-api', tls_id: 0, servers: {} },
  ocm: { type: 'ocm', id: 0, tag: '', listen: '::', listen_port: 8080, tls_id: 0, users: [] } as Srv,
  ccm: { type: 'ccm', id: 0, tag: '', listen: '::', listen_port: 8080, tls_id: 0, users: [] } as Srv,
  api: <Srv>{ type: 'api', listen: '127.0.0.1', listen_port: 9090, tls_id: 0 },
  'oom-killer': <Srv>{ type: 'oom-killer' },
  'hysteria-realm': { type: 'hysteria-realm', id: 0, tag: '', listen: '::', listen_port: 8443, tls_id: 0, users: [] } as Srv,
}

export function createSrv<T extends Srv>(type: string, json?: Partial<T>): Srv {
  // Deep copy: a shallow spread hands every new service the very same nested
  // servers and users containers, so filling in one form rewrites the defaults
  // the next one starts from. The clone is annotated because spreading
  // JSON.parse's `any` would make the literal `any` too and stop TypeScript
  // from checking it.
  const base: Srv = JSON.parse(JSON.stringify(defaultValues[type] ?? {}))
  const defaultObject: Srv = { ...base, type, ...(json || {}) }
  return defaultObject
}