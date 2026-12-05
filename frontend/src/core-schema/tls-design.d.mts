import type { FieldAccess } from './field-access.mjs'
import type { ResolvedField } from './resolver.mjs'
export function tlsExtras(access: FieldAccess, data: object, side: 'server' | 'client', realityMode?: boolean): {key: string; field: ResolvedField; path: string; data: Record<string, any>; choices?: unknown[]}[]
