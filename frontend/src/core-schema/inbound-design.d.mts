import type { Schema, ResolvedField } from './resolver.mjs'
export function describeInbound(root: Schema, config: Record<string, any>): {
  has: (key: string) => boolean
  listenVisible: boolean
  transportTypes: string[]
  extraFields: {key: string; field: ResolvedField}[]
  state: string
}
