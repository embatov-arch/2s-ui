import type { Schema, ResolvedField } from './resolver.mjs'
export interface FieldAccess {
  has(key: string): boolean
  choices(key: string): unknown[] | undefined
  listChoices(key: string): string[] | undefined
  values<T extends string|number|boolean>(key: string, fallback: readonly T[]): T[]
  options<T extends {value: string|number|boolean; title: string}>(key: string, fallback: readonly T[]): {value: T['value'];title: string}[]
  scope(key: string): FieldAccess | undefined
  types(key: string): string[]
  fields: Map<string,ResolvedField>
}
export function fieldAccess(root: Schema, config: unknown, node?: Schema): FieldAccess
