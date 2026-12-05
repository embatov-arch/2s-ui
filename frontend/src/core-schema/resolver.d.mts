export type Schema = Record<string, any> | boolean
export interface ResolvedField {
  path: string
  required: boolean
  present: boolean
  schema: Schema
  fields: ResolvedField[]
  alternatives: { constants: Record<string, unknown>; schema: Schema }[]
  activeSchema?: Schema
  state: string
}
export function dereference(root: Schema, node: Schema, seen?: Set<string>): Schema
export function catalog(root: Schema, node?: Schema): string[]
export function resolve(root: Schema, config: unknown, options?: { maxDepth?: number; node?: Schema }): {
  tree: ResolvedField
  diagnostics: { path: string; kind: string; message?: string }[]
}
