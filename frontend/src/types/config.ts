import type { NativeOptions } from './nativeOptions'
import type { rule, ruleset } from './rules'
import { Inbound } from './inbounds'
import { Outbound } from './outbounds'
import { Dns } from './dns'

import { HttpClient } from './httpClient'

type Log = NativeOptions

export type Ntp = NativeOptions

type Route = NativeOptions & { rules: rule[]; rule_set: ruleset[] }

type Experimental = NativeOptions & { v2ray_api?: V2rayApi }

type V2rayApi = NativeOptions & { stats: V2rayApiStats }

export interface V2rayApiStats {
  enabled: boolean
  inbounds: string[]
  outbounds: string[]
  users: string[]
}

export interface Config {
  log: Log
  dns: Dns
  ntp?: Ntp
  // Shared HTTP clients, referenced by tag wherever sing-box downloads
  // something: remote rule-sets, the API dashboard, certificate providers.
  http_clients?: HttpClient[]
  inbounds: Inbound[]
  outbounds: Outbound[]
  route: Route
  experimental: Experimental
}