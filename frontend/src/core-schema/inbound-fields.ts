import { computed, inject, provide, type InjectionKey, type Ref } from 'vue'
import { fieldAccess, type FieldAccess } from './field-access.mjs'
import type { Schema } from './resolver.mjs'

type Context = { data: Ref<any>; access: Readonly<Ref<FieldAccess | undefined>> }
const key: InjectionKey<Context> = Symbol('inbound-native-fields')
export function provideInboundFields(data: Ref<any>, schema: Ref<Schema | null>) {
  provide(key, { data, access: computed(() => schema.value ? fieldAccess(schema.value, data.value) : undefined) })
}
// Shared widgets also render outbounds and generated client configs. Those
// callers retain their old behavior, even under the same InboundDrawer.
export function useInboundFields(data: () => any, prefix = '') {
  const ctx = inject(key, undefined)
  const current = computed(() => {
    if (!ctx) return undefined
    const parts = prefix ? prefix.split('/') : []
    let value = ctx.data.value
    let access = ctx.access.value
    for (const part of parts) { value = value?.[part]; access = access?.scope(part) }
    return value !== undefined && value === data() ? access : undefined
  })
  function locate(path: string) {
    const parts = path.split('/')
    const name = parts.pop()!
    let a = current.value
    for (const part of parts) a = a?.scope(part)
    return { a, name }
  }
  function coreHas(path: string): boolean {
    if (!current.value) return true
    const { a, name } = locate(path)
    return a?.has(name) ?? false
  }
  function coreValues<T extends string|number|boolean>(path: string, fallback: readonly T[]): T[] {
    const { a, name } = locate(path)
    return a?.values(name, fallback) ?? [...fallback]
  }
  function coreOptions<T extends {value: string|number|boolean; title: string}>(path: string, fallback: readonly T[], keepSimple = false) {
    const { a, name } = locate(path)
    const options = a?.options(name, fallback) ?? [...fallback]
    const simple = keepSimple ? fallback.find(x => x.value === '') : undefined
    return simple && !options.some(x => x.value === '') ? [simple, ...options] : options
  }
  function coreTypes(path: string, fallback: readonly string[]): string[] {
    const { a, name } = locate(path)
    if (!a) return [...fallback]
    const types = a.types(name)
    return [...fallback.filter(v => types.includes(v)), ...types.filter(v => !fallback.includes(v))]
  }
  return { coreHas, coreValues, coreOptions, coreTypes, hasNativeFields: computed(() => !!current.value) }
}
