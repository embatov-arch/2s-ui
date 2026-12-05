<template>
  <Field :label="field.path ? field.path.slice(1).replaceAll('/', ' › ') : field.key">
    <Select v-if="enumValues.length" :model-value="currentChoice" @update:model-value="selectValue">
      <option value="unset">{{ $t('none') }}</option>
      <option v-for="(item, index) in enumValues" :key="index" :value="String(index)">{{ String(item) }}</option>
    </Select>
    <template v-else>
      <input v-if="kind === 'string'" class="input mono" :value="data[field.key] ?? ''" @change="setString" />
      <input v-else-if="kind === 'integer' || kind === 'number'" class="input mono" type="number" :value="data[field.key] ?? ''" @change="setNumber" />
      <Select v-else-if="kind === 'boolean'" :model-value="data[field.key] === undefined ? 'unset' : String(data[field.key])" @update:model-value="setBoolean">
        <option value="unset">{{ $t('none') }}</option><option value="true">true</option><option value="false">false</option>
      </Select>
      <template v-else>
        <textarea class="input mono" rows="3" v-model="draft" :placeholder="field.key + ' (JSON)'" />
        <Btn sm @click="applyJson">{{ $t('actions.save') }} JSON</Btn>
      </template>
      <Btn v-if="data[field.key] !== undefined" sm variant="subtle" @click="unset">{{ $t('actions.del') }}</Btn>
    </template>
    <MHint v-if="error">{{ error }}</MHint>
  </Field>
</template>
<script lang="ts" setup>
import { computed, ref, watch, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import Field from '@/components/ui/Field.vue'
import Select from '@/components/ui/Select.vue'
import Btn from '@/components/ui/Btn.vue'
import MHint from '@/components/ui/MHint.vue'
import type { ResolvedField } from './resolver.mjs'
const props = defineProps<{ data: Record<string, any>; field: { key: string; field: ResolvedField; path?: string; choices?: unknown[] } }>()
const emit = defineEmits<{ dirty: [value: boolean] }>()
onBeforeUnmount(() => emit('dirty', false))
const schema = computed<Record<string, any>>(() => { const s = props.field.field.activeSchema; return typeof s === 'object' && s !== null ? s : {} })
const kind = computed(() => schema.value.type)
const enumValues = computed(() => {
  if (props.field.choices !== undefined) return props.field.choices
  if (Array.isArray(schema.value.enum)) return schema.value.enum
  const variants = props.field.field.alternatives.map(v => v.schema)
  if (variants.length && variants.every(v => typeof v === 'object' && v !== null && Object.hasOwn(v,'const'))) {
    return [...new Set(variants.map(v => (v as Record<string, any>).const))]
  }
  return []
})
const currentChoice = computed(() => { const i = enumValues.value.findIndex((v: unknown) => Object.is(v, props.data[props.field.key])); return i < 0 ? 'unset' : String(i) })
const { t } = useI18n()
const error = ref('')
const draft = ref('')
const storedJson = computed(() => props.data[props.field.key] === undefined ? '' : JSON.stringify(props.data[props.field.key], null, 2))
watch(storedJson, v => { draft.value = v; error.value = '' }, { immediate: true })
watch(draft, v => emit('dirty', v !== storedJson.value))
function unset() { delete props.data[props.field.key]; draft.value = ''; error.value = ''; emit('dirty', false) }
function setString(e: Event) { props.data[props.field.key] = (e.target as HTMLInputElement).value }
function setNumber(e: Event) { const v = (e.target as HTMLInputElement).value; if (v === '') unset(); else if (Number.isFinite(Number(v))) props.data[props.field.key] = Number(v) }
function setBoolean(v: unknown) { if (v === 'unset') unset(); else props.data[props.field.key] = v === 'true' }
function selectValue(v: unknown) { if (v === 'unset') unset(); else if (Object.hasOwn(enumValues.value, String(v))) props.data[props.field.key] = enumValues.value[Number(v)] }
function applyJson() { try { props.data[props.field.key] = JSON.parse(draft.value); draft.value = storedJson.value; error.value = ''; emit('dirty', false) } catch { error.value = t('coreSchema.invalidJson'); emit('dirty', true) } }
</script>
