import type { Schema, ResolvedField } from './resolver.mjs'
import type { describeForm } from './common-design.mjs'
export function describeInbound(root: Schema, config: Record<string, any>): ReturnType<typeof describeForm> & {
  listenVisible: boolean
  protocolLayout?: string
  shared: {network: boolean; quic: boolean; udpNat: boolean}
  extraFields: {key: string; field: ResolvedField; choices?: unknown[]}[]
  nestedExtraFields: {key: string; field: ResolvedField; path: string; data: Record<string, any>; choices?: unknown[]}[]
}
