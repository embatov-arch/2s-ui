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

export function dnsServerPresentation(access: import('./field-access.mjs').FieldAccess, type: string): { dialVisible: boolean; extraFields: { key: string; field: import('./resolver.mjs').ResolvedField; choices?: unknown[] }[] }

export function nativeExtraFields(access: import('./field-access.mjs').FieldAccess | undefined, owned: Iterable<string>): { key: string; field: import('./resolver.mjs').ResolvedField; choices?: unknown[] }[]

export function ruleParts(root: import('./resolver.mjs').Schema, schema?: import('./resolver.mjs').Schema): { match(data: any): import('./field-access.mjs').FieldAccess; actions: string[]; actionKeys: Set<string>; action(data: any): import('./field-access.mjs').FieldAccess | undefined } | undefined
export function matcherKind(root: import('./resolver.mjs').Schema, field?: import('./resolver.mjs').ResolvedField): string

export function nativeMatcherCount(root: import('./resolver.mjs').Schema | null, access: import('./field-access.mjs').FieldAccess | undefined, rule: any): number | string

export function endpointPresentation(root: Schema, config: Record<string, any>, widgetFields: Iterable<string>, dialFields: string[]): {
  listen: boolean; dialVisible: boolean; quic: boolean; udpNat: boolean; tls: boolean
  primary: { key: string; field: ResolvedField; choices?: unknown[] }[]
  extraFields: { key: string; field: ResolvedField; choices?: unknown[] }[]
}
