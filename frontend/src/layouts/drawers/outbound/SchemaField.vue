<template>
  <div>
    <Field v-if="simpleAlpn" :label="label || 'ALPN'">
      <MultiPick :model-value="list" :options="alpnChoices"
        @update:model-value="setList" />
      <Pop :min-width="210">
        <template #trigger="{ toggle }">
          <Btn sm variant="subtle" @click="toggle">{{ $t('actions.add') }}</Btn>
        </template>
        <div class="schema-row">
          <input v-model="customAlpn" class="input mono"
            placeholder="ALPN" @keydown.enter.prevent="addAlpn" />
          <Btn sm @click="addAlpn">+</Btn>
        </div>
      </Pop>
    </Field>

    <template v-else-if="listMode && arrayNode?.items">
      <Field :label="label" :mb="4" />
      <div v-for="(item, i) in list" :key="i" class="schema-row">
        <div class="schema-value">
          <SchemaField :root="root" :node="arrayNode!.items!"
            :model-value="item" :references="references" :name="name"
            @update:model-value="setItem(i, $event)" />
        </div>
        <Btn sm variant="subtle" @click="setItem(i, undefined)">
          {{ $t('actions.del') }}
        </Btn>
      </div>
      <Btn sm @click="setList([...list, initial(root, arrayNode!.items!)])">
        + {{ $t('actions.add') }}
      </Btn>
    </template>

    <template v-else-if="options.length">
      <Field :label="label || $t('outSchema.variant')"
        :hint="$t('outSchema.variantHint')">
        <Select :model-value="selected" @update:model-value="changeVariant">
          <option v-for="(variant, i) in options" :key="i" :value="i">
            {{ formatName(variant) }}
          </option>
        </Select>
      </Field>
      <SchemaField v-if="options[selected]" :key="selected"
        :root="root" :node="options[selected]!" :model-value="modelValue"
        :references="references" :hidden="hidden" :primary="primary"
        :name="name" @update:model-value="update" />
    </template>

    <template v-else-if="n.type === 'object' &&
      (modelValue === undefined || objectValue(modelValue))">

      <MSwitchRow v-if="tlsControl"
        :model-value="obj.enabled === true"
        :label="$t('ui.tlsTitle')" :desc="$t('ui.tlsDesc')"
        @update:model-value="set('enabled', $event)" />

      <div v-if="(!tlsControl && label) ||
        (showFields && optionKeys.length) || canReset"
        style="display:flex; align-items:center; gap:10px; margin-bottom:12px">
        <SectionLabel v-if="!tlsControl && label">{{ label }}</SectionLabel>
        <div style="flex:1" />
        <Pop v-if="(showFields && optionKeys.length) || canReset" :min-width="210">
          <template #trigger="{ toggle }">
            <Btn sm variant="subtle" @click="toggle">
              {{ $t(tlsControl ? 'tls.options' : 'outSchema.advanced') }}
            </Btn>
          </template>
          <div style="max-height:50vh; overflow-y:auto; padding:4px">
            <template v-if="showFields">
              <div v-for="k in optionKeys" :key="k" class="pop-item">
                <SwitchLabel :label="fieldLabel(k)"
                  :model-value="own(obj, k)"
                  @update:model-value="toggleParameter(k, $event)" />
              </div>
            </template>
            <Btn v-if="canReset" sm variant="subtle" @click="update(undefined)">
              {{ $t('outSchema.coreDefault') }}
            </Btn>
          </div>
        </Pop>
      </div>

      <div v-if="showFields" class="grid2">
        <div v-for="k in shown" :key="k"
          :style="wide(k) ? { gridColumn: '1 / -1' } : undefined">
          <SchemaField :root="root" :node="property(k)"
            :model-value="obj[k]" :name="k"
            :label="fieldLabel(k) + (required.has(k) ? ' *' : '')"
            :tls-control="tlsField(k)" :removable="!required.has(k)"
            :references="references" @update:model-value="set(k, $event)" />
        </div>
        <Field v-if="mapSchema" :label="$t('outSchema.addEntry')"
          style="grid-column:1 / -1">
          <div class="schema-row">
            <input v-model="newKey" class="input mono schema-value"
              :placeholder="$t('outSchema.name')" @keydown.enter.prevent="addKey" />
            <Btn sm :disabled="!newKey.trim() || own(obj, newKey.trim())"
              @click="addKey">+</Btn>
          </div>
        </Field>
      </div>
    </template>

    <div v-else-if="n.type === 'boolean' && !n.enum && !own(n, 'const')"
      style="margin-bottom:12px">
      <SwitchLabel :label="label || name || ''"
        :model-value="modelValue === true" @update:model-value="update" />
      <small v-if="modelValue === undefined" style="color:var(--text-3)">
        {{ $t('outSchema.coreDefault') }}
      </small>
    </div>

    <Field v-else :label="label" :hint="hint" :mb="4">
      <input v-if="own(n,'const')" class="input mono" readonly :value="String(n.const)" />
      <Select v-else-if="n.enum || n.type === 'boolean'"
        :model-value="choiceIndex" @update:model-value="setChoice">
        <option :value="-1">{{ name === 'network' ? 'TCP/UDP' : '—' }}</option>
        <option v-for="(choice,i) in choices" :key="i" :value="i">
          {{ name === 'network' ? String(choice).toUpperCase()
            : String(choice) || $t('outSchema.emptyString') }}
        </option>
      </Select>
      <template v-else-if="n.type === 'string'">
        <Select v-if="referenceTags.length" :model-value="referenceIndex"
          @update:model-value="setReference">
          <option :value="-1">—</option>
          <option v-for="(tag,i) in referenceTags" :key="i" :value="i">{{ tag }}</option>
        </Select>
        <textarea v-else-if="multiline" class="input mono" rows="3"
          spellcheck="false" :value="modelValue ?? ''" @input="textInput" />
        <input v-else class="input mono" :type="secret ? 'password' : 'text'"
          :value="modelValue ?? ''" :placeholder="n.examples?.join(' / ')"
          @input="textInput" />
      </template>
      <input v-else-if="n.type === 'integer' || n.type === 'number'"
        class="input mono" type="number" :step="n.type === 'integer' ? 1 : 'any'"
        :min="n.minimum" :max="n.maximum" :value="modelValue ?? ''"
        @input="numberInput" />
      <textarea v-else class="input mono" rows="3" readonly
        :value="JSON.stringify(modelValue,null,2)" />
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
import Field from '@/components/ui/Field.vue'
import Select from '@/components/ui/Select.vue'
import Btn from '@/components/ui/Btn.vue'
import { ALPN_OPTIONS } from '@/types/tls'
import { ruLabels } from './fieldLabels'
import { type Schema, resolve, alternatives, choose, initial, switchVariant,
  variantLabel, matches, issue, objectValue, own } from './schema'

const props = defineProps<{
  root: Schema; node: Schema; modelValue?: any; label?: string; name?: string
  hidden?: string[]; primary?: string[]; references: Record<string,string[]>
  tlsControl?: boolean; removable?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [value:any] }>()
const { t, te, locale } = useI18n({ useScope:'global' })
const update = (v:any) => emit('update:modelValue',v)
const n = computed(() => resolve(props.root,props.node))
const options = computed(() => alternatives(props.root,n.value))
const chosen = ref<number>()
const selected = computed(() => chosen.value !== undefined &&
  options.value[chosen.value] &&
  matches(props.root,options.value[chosen.value]!,props.modelValue)
    ? chosen.value : choose(props.root,options.value,props.modelValue))
watch(() => props.node,() => { chosen.value = undefined })
function changeVariant(i:number) {
  const p = options.value[i]
  if (!p || (i === selected.value && matches(props.root,p,props.modelValue))) return
  chosen.value = i
  const next = switchVariant(props.root,p,props.modelValue)

  if (objectValue(next) && objectValue(props.modelValue)) {
    for (const key of ['id', 'tls_id', 'ext']) {
      if (
        props.hidden?.includes(key) &&
        own(props.modelValue, key)
      ) {
        next[key] = props.modelValue[key]
      }
    }

    // Keep an inline TLS block while a panel template hides it.
    if (
      props.hidden?.includes('tls') &&
      own(props.modelValue, 'tls')
    ) {
      next.tls = props.modelValue.tls
    }
  }

  update(next)
}
const nativeLabels: Record<string,string> = {
  type:'type', disable_sni:'tls.disableSni', min_version:'tls.minVer',
  max_version:'tls.maxVer', cipher_suites:'tls.cs', certificate_path:'tls.certPath',
  query_server_name:'tls.queryServerName', fragment:'tls.fragment',
  record_fragment:'tls.recordFragment', fragment_fallback_delay:'tls.fragmentDelay',
  // Keys already used by the original hand-made forms.
  uuid:'ui.uuid', flow:'types.vless.flow', packet_encoding:'types.vless.udpEnc',
  password:'types.pw', bbr_profile:'types.hy.bbrProfile', obfs:'types.hy.obfs',
  realm:'types.hy.realm', disable_chrome_parrot:'types.hy.disableChromeParrot',
  server_ports:'rule.portRange', hop_interval_max:'types.hy.hopIntervalMax', tag:'objects.tag'
}
function translated(key:string,fallback:string) {
  return te(key) || te(key,'en') ? t(key) : fallback
}
// New core fields still show up: readable English name instead of a raw key.
const humanize = (k:string) => {
  const s = k.replace(/_/g,' ')
  return s.charAt(0).toUpperCase() + s.slice(1)
}
const builtin = (k:string) => String(locale.value).startsWith('ru') && ruLabels[k] ? ruLabels[k]! : humanize(k)
const fieldLabel = (k:string) => translated('outSchema.fields.'+k,
  translated(nativeLabels[k] || 'outSchema.fields.'+k, builtin(k)))
function formatName(p:Schema):string {
  const r = resolve(props.root,p)
  if (r.type === 'array' && r.items)
    return t('outSchema.listFormat',{item:formatName(r.items)})
  const name = variantLabel(props.root,p)
  return translated('outSchema.kind.'+name,name)
}

const obj = computed<Record<string,any>>(() =>
  objectValue(props.modelValue) ? props.modelValue : {})
const required = computed(() => new Set(n.value.required ?? []))
const mapSchema = computed(() => typeof n.value.additionalProperties === 'object'
  ? n.value.additionalProperties : undefined)
const property = (k:string):Schema => own(n.value.properties ?? {},k)
  ? n.value.properties![k]! : mapSchema.value ?? {}
const section = (k:string) => [resolve(props.root,property(k)),
  ...alternatives(props.root,property(k)).map(p => resolve(props.root,p))]
  .some(p => p.type === 'object')
function tlsField(k:string) {
  const p = resolve(props.root,property(k))
  const e = p.properties?.enabled && resolve(props.root,p.properties.enabled)
  return k === 'tls' && p.type === 'object' && e?.type === 'boolean' &&
    !e.enum && !own(e,'const') &&
    (obj.value[k] === undefined || objectValue(obj.value[k]))
}
const visible = (k:string) => !props.hidden?.includes(k) &&
  !(props.tlsControl && k === 'enabled') && !own(resolve(props.root,property(k)),'const')
const primary = ['enabled','server_name','password','public_key','short_id',
  'fingerprint','path','service_name','headers','version','protocol','server']
const shown = computed(() => [...new Set([
  ...(props.primary ?? primary).filter(k => own(n.value.properties ?? {},k)),
  ...required.value,...Object.keys(obj.value)
])].filter(k => visible(k) && (own(obj.value,k) || required.value.has(k) ||
  tlsField(k) || !section(k))))
// Short scalar fields sit two per row like the original forms; everything
// structured or long takes the full width.
const longName = /^(private_key|certificate|client_certificate|client_key|config|headers|path|alpn)$/
function wide(k:string) {
  const p = resolve(props.root,property(k))
  if (alternatives(props.root,p).length) return true
  if (!p.type || p.type === 'object' || p.type === 'array') return true
  return longName.test(k)
}
const optionKeys = computed(() => [...new Set([
  ...Object.keys(n.value.properties ?? {}),...Object.keys(obj.value)
])].filter(k => visible(k) && !required.value.has(k) && !tlsField(k)))
const showFields = computed(() => !props.tlsControl || obj.value.enabled === true)
const canReset = computed(() =>
  props.tlsControl && props.removable && props.modelValue !== undefined)
function set(k:string,value:any) {
  const next = { ...(objectValue(props.modelValue) ? obj.value : initial(props.root,n.value)) }
  if (value === undefined) delete next[k]
  else Object.defineProperty(next,k,{value,enumerable:true,configurable:true,writable:true})
  update(next)
}
function toggleParameter(k:string,enabled:boolean) {
  if (!optionKeys.value.includes(k)) return
  if (!enabled) set(k,undefined)
  else if (!own(obj.value,k)) set(k,initial(props.root,property(k)))
}
const newKey = ref('')
function addKey() {
  const k = newKey.value.trim()
  if (k && !own(obj.value,k) && mapSchema.value) {
    set(k,initial(props.root,mapSchema.value)); newKey.value = ''
  }
}

const arrayNode = computed<Schema | undefined>(() => {
  if (n.value.type === 'array' && n.value.items) return n.value
  const variants = options.value.map(p => resolve(props.root,p))
  if (variants.length !== 2 || !variants.some(p => p.type === 'string')) return
  return variants.find(p => p.type === 'array' && p.items &&
    resolve(props.root,p.items).type === 'string')
})
const listMode = computed(() => !!arrayNode.value &&
  (props.modelValue === undefined || Array.isArray(props.modelValue) ||
    (options.value.length > 0 && typeof props.modelValue === 'string')))
const list = computed<any[]>(() => Array.isArray(props.modelValue)
  ? props.modelValue : typeof props.modelValue === 'string' ? [props.modelValue] : [])
function setList(values:any[]) {
  update(typeof props.modelValue === 'string' && values.length === 1 &&
    matches(props.root,n.value,values[0]) ? values[0] : values)
}
function setItem(i:number,v:any) {
  const next = [...list.value]
  if (v === undefined) next.splice(i,1)
  else next[i] = v
  setList(next)
}
const simpleAlpn = computed(() => props.name === 'alpn' && listMode.value &&
  !!arrayNode.value?.items &&
  resolve(props.root,arrayNode.value.items).type === 'string' &&
  list.value.every(v => typeof v === 'string'))
const alpnChoices = computed<string[]>(() => [...new Set([
  ...ALPN_OPTIONS,...list.value
])].filter(v => list.value.includes(v) ||
  !issue(props.root,arrayNode.value!.items!,v)))
const customAlpn = ref('')
function addAlpn() {
  const v = customAlpn.value.trim()
  if (!v || list.value.includes(v) || !arrayNode.value?.items ||
    issue(props.root,arrayNode.value.items,v)) return
  setList([...list.value,v]); customAlpn.value = ''
}
const choices = computed(() => {
  const values = n.value.enum ?? [true,false]
  return props.modelValue !== undefined && !values.includes(props.modelValue)
    ? [...values,props.modelValue] : values
})
const choiceIndex = computed(() => choices.value.indexOf(props.modelValue))
const setChoice = (i:number) => update(i < 0 ? undefined : choices.value[i])
const referenceTags = computed(() => {
  const key = n.value['x-tag-reference']
  if (!key || !props.references[key]) return []
  return [...new Set([...props.references[key]!,
    ...(typeof props.modelValue === 'string' && props.modelValue ? [props.modelValue] : [])])]
})
const referenceIndex = computed(() => referenceTags.value.indexOf(props.modelValue))
const setReference = (i:number) => update(i < 0 ? undefined : referenceTags.value[i])
const secret = computed(() => /password|passphrase|psk|token|userkey|client_key$/.test(props.name ?? ''))
const multiline = computed(() => /^(private_key|certificate|client_certificate|client_key|config)$/.test(props.name ?? ''))
const hint = computed(() => n.value.deprecated ? t('outSchema.deprecated')
  : n.value.pattern ? t('outSchema.format')+': '+n.value.pattern
  : !n.value.type && !own(n.value,'const') && !n.value.enum ? t('outSchema.preserved') : undefined)
function textInput(e:Event) { update((e.target as HTMLInputElement).value) }
// Like the original forms: 0 or empty bandwidth means "not set" (core default,
// BBR for Hysteria2), so the key is removed instead of saved as 0.
const zeroUnsets = /^(up_mbps|down_mbps)$/
function numberInput(e:Event) {
  const el = e.target as HTMLInputElement
  if (el.validity.badInput) return update(null)
  if (el.value === '' || (zeroUnsets.test(props.name ?? '') && el.valueAsNumber === 0)) return update(undefined)
  update(el.valueAsNumber)
}
</script>

<style scoped>
.schema-row { display:flex; align-items:center; gap:8px; margin-bottom:8px; }
.schema-value { flex:1; min-width:0; }
</style>
