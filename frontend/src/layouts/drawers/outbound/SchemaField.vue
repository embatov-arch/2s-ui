<template>
  <div class="schema-field">
    <template v-if="simpleAlpn">
      <Field :label="label || 'ALPN'">
        <MultiPick
          :model-value="alpnValues"
          :options="alpnChoices"
          @update:model-value="setAlpn" />
        <div class="schema-inline">
          <Pop :min-width="210">
            <template #trigger="{ toggle }">
              <Btn sm variant="subtle" @click="toggle">
                {{ $t('actions.add') }}
              </Btn>
            </template>
            <div class="schema-inline">
              <input v-model="customAlpn" class="input mono"
                placeholder="ALPN"
                @keydown.enter.prevent="addAlpn" />
              <Btn sm @click="addAlpn">+</Btn>
            </div>
          </Pop>
        </div>
      </Field>
    </template>
    <template v-else-if="options.length">
      <Field :label="label || $t('outSchema.variant')" :hint="$t('outSchema.variantHint')">
        <Select :model-value="selected" @update:model-value="changeVariant">
          <option v-for="(variant, i) in options" :key="i" :value="i">{{ variantLabel(root, variant) }}</option>
        </Select>
      </Field>
      <SchemaField v-if="options[selected]" :key="selected" :root="root" :node="options[selected]!" :model-value="modelValue"
        :references="references" :hidden="hidden" :primary="primary" :name="name" @update:model-value="update" />
    </template>
    <template v-else-if="n.type === 'object' && (modelValue === undefined || objectValue(modelValue))">
      <div v-if="label || optionKeys.length"
        class="schema-heading">
        <SectionLabel v-if="label">{{ label }}</SectionLabel>
        <div style="flex: 1;" />
        <Pop v-if="optionKeys.length" :min-width="210">
          <template #trigger="{ toggle }">
            <Btn variant="subtle" sm @click="toggle">
              {{ $t('rule.options') }}
            </Btn>
          </template>
          <div class="schema-option-list">
            <div v-for="k in optionKeys" :key="k" class="pop-item">
              <SwitchLabel
                :label="fieldLabel(k)"
                :model-value="own(obj, k)"
                @update:model-value="toggleParameter(k, $event)" />
            </div>
          </div>
        </Pop>
      </div>

      <div class="grid2 schema-grid">
        <template v-for="k in shown" :key="k">
          <div :class="{
            'endpoint-field': pairedEndpoint &&
              ['server', 'server_port'].includes(k)
          }">
            <SwitchLabel
              v-if="!own(obj, k) && !required.has(k) && complex(property(k))"
              :model-value="false"
              :label="fieldLabel(k)"
              @update:model-value="toggleParameter(k, $event)" />

            <MSwitchRow
              v-else-if="name === 'tls' && k === 'enabled' &&
                resolve(root, property(k)).type === 'boolean' &&
                !resolve(root, property(k)).enum &&
                !own(resolve(root, property(k)), 'const')"
              :model-value="obj[k] === true"
              :label="$t('ui.tlsTitle')"
              :desc="$t('ui.tlsDesc')"
              @update:model-value="set(k, $event)" />

            <SchemaField v-else
              :root="root"
              :node="property(k)"
              :model-value="obj[k]"
              :label="fieldLabel(k) + (required.has(k) ? ' *' : '')"
              :name="k"
              :references="references"
              @update:model-value="set(k, $event)" />
          </div>
        </template>

        <Field v-if="mapSchema" :label="$t('outSchema.addEntry')">
          <div class="schema-row">
            <input v-model="newKey" class="input mono schema-value" :placeholder="$t('outSchema.name')" @keydown.enter.prevent="addKey" />
            <Btn sm :disabled="!newKey.trim() || own(obj, newKey.trim())" @click="addKey">+</Btn>
          </div>
        </Field>
      </div>
    </template>
    <template v-else-if="n.type === 'array' && (modelValue === undefined || Array.isArray(modelValue)) && n.items">
      <Field :label="label" :mb="4" />
      <div class="schema-list">
        <div v-for="(item, i) in list" :key="i" class="schema-row">
          <div class="schema-value">
            <SchemaField :root="root" :node="n.items" :model-value="item" :references="references" :name="name" @update:model-value="setItem(i, $event)" />
          </div>
          <Btn sm variant="subtle" @click="setItem(i, undefined)">
            {{ $t('actions.del') }}
          </Btn>
        </div>
        <Btn sm @click="update([...list, initial(root, n.items!)])">+ {{ $t('actions.add') }}</Btn>
      </div>
    </template>
    <div v-else-if="n.type === 'boolean' && !n.enum && !own(n, 'const')"
      class="schema-bool">
      <SwitchLabel
        :label="label || name || ''"
        :model-value="modelValue === true"
        @update:model-value="update" />
      <small v-if="modelValue === undefined">
        {{ $t('outSchema.coreDefault') }}
      </small>
    </div>
    <Field v-else :label="label" :hint="hint" :mb="4">
      <input v-if="own(n, 'const')" class="input mono" readonly :value="String(n.const)" />
      <Select v-else-if="n.enum || n.type === 'boolean'" :model-value="choiceIndex" @update:model-value="setChoice">
        <option :value="-1">—</option>
        <option v-for="(choice, i) in choices" :key="i" :value="i">{{ String(choice) || $t('outSchema.emptyString') }}</option>
      </Select>
      <template v-else-if="n.type === 'string'">
        <Select v-if="referenceTags.length" :model-value="referenceIndex" @update:model-value="setReference">
          <option :value="-1">—</option>
          <option v-for="(tag, i) in referenceTags" :key="i" :value="i">{{ tag }}</option>
        </Select>
        <textarea v-else-if="multiline" class="input mono" rows="3" spellcheck="false" :value="modelValue ?? ''" @input="textInput" />
        <input v-else class="input mono" :type="secret ? 'password' : 'text'" :value="modelValue ?? ''" :placeholder="n.examples?.join(' / ')" @input="textInput" />
      </template>
      <input v-else-if="n.type === 'integer' || n.type === 'number'" class="input mono" type="number" :step="n.type === 'integer' ? 1 : 'any'"
        :min="n.minimum" :max="n.maximum" :value="modelValue ?? ''" @input="numberInput" />
      <textarea v-else class="input mono" rows="3" readonly :value="JSON.stringify(modelValue, null, 2)" />
    </Field>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Pop from '@/components/ui/Pop.vue'
import SwitchLabel from '@/components/ui/SwitchLabel.vue'
import SectionLabel from '@/components/ui/SectionLabel.vue'
import MSwitchRow from '@/components/ui/MSwitchRow.vue'
import MultiPick from '@/components/ui/MultiPick.vue'
import { ALPN_OPTIONS } from '@/types/tls'
import Field from '@/components/ui/Field.vue'
import Select from '@/components/ui/Select.vue'
import Btn from '@/components/ui/Btn.vue'
import { type Schema, resolve, alternatives, choose, initial, switchVariant, variantLabel, matches, objectValue, own } from './schema'
const props = defineProps<{ root: Schema; node: Schema; modelValue?: any; label?: string; name?: string; hidden?: string[]; primary?: string[]; references: Record<string, string[]> }>()
const emit = defineEmits<{ 'update:modelValue': [value: any] }>()
const { t, te } = useI18n({ useScope: 'global' })
function fieldLabel(key: string) {
  const path = 'outSchema.fields.' + key
  return te(path) || te(path, 'en') ? t(path) : key
}
const update = (v: any) => emit('update:modelValue', v)
const n = computed(() => resolve(props.root, props.node))
const options = computed(() => alternatives(props.root, n.value))
const chosen = ref<number>()
const selected = computed(() => chosen.value !== undefined && options.value[chosen.value] && matches(props.root, options.value[chosen.value]!, props.modelValue)
  ? chosen.value : choose(props.root, options.value, props.modelValue))
watch(() => props.node, () => { chosen.value = undefined })
function changeVariant(i: number) {
  const option = options.value[i]; if (!option || (i === selected.value && matches(props.root, option, props.modelValue))) return
  chosen.value = i; update(switchVariant(props.root, option, props.modelValue))
}
const obj = computed<Record<string, any>>(() => objectValue(props.modelValue) ? props.modelValue : {})
const list = computed<any[]>(() => Array.isArray(props.modelValue) ? props.modelValue : [])
const required = computed(() => new Set(n.value.required ?? []))
const mapSchema = computed(() => typeof n.value.additionalProperties === 'object' ? n.value.additionalProperties : undefined)
const property = (k: string): Schema => own(n.value.properties ?? {}, k) ? n.value.properties![k]! : mapSchema.value ?? {}
const complex = (p: Schema) => { const r = resolve(props.root, p); return r.type === 'object' || r.type === 'array' || alternatives(props.root, r).length > 0 }
const visible = (k: string) => !props.hidden?.includes(k) && !own(property(k), 'const')
const nestedPrimary = ['enabled', 'server_name', 'password', 'public_key', 'short_id', 'fingerprint', 'path', 'service_name', 'headers', 'version', 'protocol', 'server']
const shown = computed(() => [...new Set([...(props.primary ?? nestedPrimary).filter(k => own(n.value.properties ?? {}, k)), ...required.value, ...Object.keys(obj.value)])].filter(visible))
const pairedEndpoint = computed(() =>
  shown.value.includes('server') &&
  shown.value.includes('server_port')
)
const optionKeys = computed(() => [...new Set([
  ...Object.keys(n.value.properties ?? {}),
  ...Object.keys(obj.value)
])].filter(k => visible(k) && !required.value.has(k)))
function set(k: string, value: any) { const next = { ...obj.value }; if (value === undefined) delete next[k]; else Object.defineProperty(next, k, { value, enumerable: true, configurable: true, writable: true }); update(next) }
function toggleParameter(k: string, enabled: boolean) {
  if (!optionKeys.value.includes(k)) return
  if (!enabled) {
    set(k, undefined)
  } else if (!own(obj.value, k)) {
    set(k, initial(props.root, property(k)))
  }
}
const alpnArray = computed(() =>
  [n.value, ...options.value.map(p => resolve(props.root, p))]
    .find(p => p.type === 'array' && p.items &&
      resolve(props.root, p.items).type === 'string')
)
const simpleAlpn = computed(() =>
  props.name === 'alpn' && !!alpnArray.value &&
  (props.modelValue === undefined ||
    typeof props.modelValue === 'string' ||
    (Array.isArray(props.modelValue) &&
      props.modelValue.every(v => typeof v === 'string')))
)
const alpnValues = computed<string[]>(() =>
  Array.isArray(props.modelValue)
    ? props.modelValue
    : typeof props.modelValue === 'string'
      ? [props.modelValue] : []
)
const alpnChoices = computed(() => [...new Set([
  ...ALPN_OPTIONS, ...alpnValues.value
])].filter(v => !alpnArray.value?.items ||
  matches(props.root, alpnArray.value.items, v) ||
  alpnValues.value.includes(v)
))
function setAlpn(values: string[]) {
  if (typeof props.modelValue === 'string' &&
    values.length === 1 &&
    matches(props.root, n.value, values[0])) {
    update(values[0])
  } else if (matches(props.root, n.value, values)) {
    update(values)
  }
}
const customAlpn = ref('')
function addAlpn() {
  const value = customAlpn.value.trim()
  if (!value || alpnValues.value.includes(value)) return
  const next = [...alpnValues.value, value]
  if (matches(props.root, n.value, next)) {
    setAlpn(next)
    customAlpn.value = ''
  }
}
const newKey = ref('')
function addKey() { const k = newKey.value.trim(); if (k && !own(obj.value, k) && mapSchema.value) { set(k, initial(props.root, mapSchema.value)); newKey.value = '' } }
function setItem(i: number, v: any) { const next = [...list.value]; if (v === undefined) next.splice(i, 1); else next[i] = v; update(next) }
const choices = computed(() => { const items = n.value.enum ?? [true, false]; return props.modelValue !== undefined && !items.includes(props.modelValue) ? [...items, props.modelValue] : items })
const choiceIndex = computed(() => choices.value.findIndex(v => v === props.modelValue))
function setChoice(i: number) { update(i < 0 ? undefined : choices.value[i]) }
const referenceTags = computed(() => {
  const ref = n.value['x-tag-reference']; if (!ref || !props.references[ref]) return []
  return [...new Set([...props.references[ref]!, ...(typeof props.modelValue === 'string' && props.modelValue !== '' ? [props.modelValue] : [])])]
})
const referenceIndex = computed(() => referenceTags.value.indexOf(props.modelValue))
function setReference(i: number) { update(i < 0 ? undefined : referenceTags.value[i]) }
const secret = computed(() => /password|passphrase|psk|token|userkey|client_key$/.test(props.name ?? ''))
const multiline = computed(() => /^(private_key|certificate|client_certificate|client_key|config)$/.test(props.name ?? ''))
const hint = computed(() => n.value.deprecated ? t('outSchema.deprecated') : n.value.pattern ? t('outSchema.format') + ': ' + n.value.pattern : !n.value.type && !own(n.value, 'const') && !n.value.enum ? t('outSchema.preserved') : undefined)
function textInput(e: Event) { update((e.target as HTMLInputElement).value) }
function numberInput(e: Event) { const el = e.target as HTMLInputElement; update(el.validity.badInput ? null : el.value === '' ? undefined : el.valueAsNumber) }
</script>

<style scoped>
.schema-heading {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 12px;
}
.schema-grid > * {
  grid-column: 1 / -1;
  min-width: 0;
}
.schema-grid > .endpoint-field {
  grid-column: auto;
}
.schema-option-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 4px;
  max-height: 50vh;
  overflow-y: auto;
}
.schema-row, .schema-inline {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.schema-value {
  flex: 1;
  min-width: 0;
}
.schema-list {
  margin-bottom: 12px;
}
.schema-bool {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.schema-bool small {
  color: var(--text-3);
}
</style>
