import type { Schema, ResolvedField } from './resolver.mjs'
export const keys: Record<string, string[]>
export function describeForm(root: Schema, config: Record<string, any>): {
  has: (key: string) => boolean
  fields: Map<string, ResolvedField>
  components: Record<'listen'|'server'|'network'|'tls'|'transport'|'multiplex'|'quic'|'udpNat'|'users', boolean>
  transportTypes: string[]
  state: string
  diagnostics: {path:string;kind:string;message?:string}[]
}
