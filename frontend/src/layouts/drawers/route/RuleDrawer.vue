<template>
  <MDrawer
    :open="open"
    icon="rules"
    color="var(--amber)"
    :title="isNew ? $t('ui.ruleNew') : $t('ui.ruleEdit') + ' #' + (index + 1)"
    :sub="$t('ui.ruleSub')"
    :save-label="isNew ? $t('ui.create') : $t('actions.save')"
    :width="520"
    :loading="schemaLoading"
    @close="$emit('close')"
    @save="saveChanges"
  >
    <MHint v-if="!schema && !schemaLoading">{{ $t('coreSchema.unavailable') }}</MHint>
    <template v-if="schema">
    <!-- simple / logical -->
    <Segmented v-model="modeSeg" block :options="[['simple', $t('rule.simple')], ['logical', $t('rule.logical')]]" />

    <Field v-if="logical" :label="$t('rule.mode')">
      <Select v-model="form.mode">
        <option value="and">and</option>
        <option value="or">or</option>
      </Select>
    </Field>

    <!-- action / target -->
    <div class="grid2">
      <Field :label="$t('admin.action')">
        <Select v-model="form.action">
          <option v-for="a in actions" :key="a.value" :value="a.value">{{ a.title }}</option>
        </Select>
      </Field>
      <Field v-if="form.action === 'route'" :label="$t('objects.outbound')">
        <Select v-model="form.outbound">
          <option v-for="o in outTags" :key="o" :value="o">{{ o }}</option>
        </Select>
      </Field>
      <Field v-if="form.action === 'reject'" :label="$t('rule.method')">
        <Select v-model="rejectMethod">
          <option value="">{{ $t('ui.none') }}</option>
          <option value="default">Default</option>
          <option value="drop">Drop</option>
        </Select>
      </Field>
    </div>

    <!-- action extras -->
    <template v-if="form.action === 'route-options'">
      <div class="grid2">
        <Field :label="$t('types.direct.overrideAddr')">
          <input class="input mono" v-model="form.override_address" />
        </Field>
        <Field :label="$t('types.direct.overridePort')">
          <input class="input mono" type="number" min="0" max="65534" v-model.number="form.override_port" />
        </Field>
      </div>
      <Field :label="$t('rule.udpTimeout')">
        <input class="input mono" v-model="form.udp_timeout" />
      </Field>
      <div style="display: flex; gap: 24px; flex-wrap: wrap; margin-bottom: 15px;">
        <SwitchLabel :label="$t('rule.udpDisableDomainUnmapping')" :model-value="!!form.udp_disable_domain_unmapping" @update:model-value="form.udp_disable_domain_unmapping = $event" />
        <SwitchLabel :label="$t('rule.udpConnect')" :model-value="!!form.udp_connect" @update:model-value="form.udp_connect = $event" />
        <SwitchLabel :label="$t('rule.tlsFragment')" :model-value="!!form.tls_fragment" @update:model-value="form.tls_fragment = $event" />
        <SwitchLabel :label="$t('rule.tlsRecordFragment')" :model-value="!!form.tls_record_fragment" @update:model-value="form.tls_record_fragment = $event" />
      </div>
      <Field v-if="form.tls_fragment" :label="$t('rule.tlsFragmentFallbackDelay')">
        <input class="input mono" placeholder="500ms" v-model="tlsFragmentFallbackDelay" />
      </Field>
      <!-- The forged ClientHello needs elevated privileges and only works on
           Linux, macOS and Windows; the method decides how the real server
           rejects the forged segment. -->
      <div class="grid2">
        <Field :label="$t('rule.tlsSpoof')" :hint="$t('rule.tlsSpoofHint')">
          <input class="input mono" placeholder="example.com" v-model="tlsSpoof" />
        </Field>
        <Field v-if="tlsSpoof.length > 0" :label="$t('rule.tlsSpoofMethod')">
          <Select v-model="tlsSpoofMethod">
            <option value="">{{ $t('ui.none') }}</option>
            <option v-for="m in tlsSpoofMethods" :key="m" :value="m">{{ m }}</option>
          </Select>
        </Field>
      </div>
    </template>

    <div v-if="form.action === 'reject'" style="margin-bottom: 15px;">
      <SwitchLabel :label="$t('rule.noDrop')" :model-value="!!form.no_drop" @update:model-value="form.no_drop = $event" />
    </div>

    <template v-if="form.action === 'sniff'">
      <ChipSelect
        :label="$t('rule.sniffer')"
        :model-value="form.sniffer ?? []"
        :options="sniffers"
        style="margin-bottom: 15px;"
        @update:model-value="form.sniffer = $event"
      />
      <Field :label="$t('rule.timeout')">
        <input class="input mono" v-model="form.timeout" />
      </Field>
    </template>

    <template v-if="form.action === 'resolve'">
      <div class="grid2">
        <Field :label="$t('rule.strategy')">
          <Select v-model="resolveStrategy">
            <option value="">{{ $t('ui.none') }}</option>
            <option v-for="s in strategies" :key="s.value" :value="s.value">{{ s.title }}</option>
          </Select>
        </Field>
        <Field :label="$t('dns.server')">
          <input class="input mono" v-model="form.server" />
        </Field>
      </div>
    </template>

    <!-- match conditions -->
    <MHint v-if="logical" style="margin-bottom: 15px;">{{ $t('ui.logicalHint') }}</MHint>
    <MHint v-if="hasTextList" style="margin-bottom: 15px;">{{ $t('rule.etaHint') }}</MHint>

    <div
      v-for="(r, ri) in (logical ? form.rules : form.rules.slice(0, 1))"
      :key="seq + '-' + ri"
      :class="logical ? 'card' : undefined"
      :style="logical ? { background: 'var(--surface-2)', padding: '13px 14px', marginBottom: '12px' } : { marginBottom: '15px' }"
    >
      <div style="display: flex; align-items: center; margin-bottom: 10px;">
        <SectionLabel>{{ logical ? $t('objects.rule') + ' ' + (Number(ri) + 1) : $t('ui.matchers') }}</SectionLabel>
        <div style="flex: 1;" />
        <IconBtn v-if="logical && form.rules.length > 1" name="trash" danger :title="$t('actions.del')" @click="form.rules.splice(ri, 1)" />
      </div>
      <div style="display: flex; flex-direction: column; gap: 8px;">
        <div
          v-for="k in matcherKeys(r)"
          :key="k"
          style="display: grid; grid-template-columns: 150px 1fr 34px; gap: 8px; align-items: start;"
        >
          <Select style="height: 38px; font-size: 12.5px;" :model-value="k" @change="changeKey(r, k, $event)">
            <option v-for="mk in matchKeysFor(r)" :key="mk" :value="mk" :disabled="mk !== k && Object.hasOwn(r,mk)">{{ mk }}</option>
          </Select>

          <!-- value control by kind -->
          <ChipSelect
            v-if="kindOf(k) === 'tags' || kindOf(k) === 'multi'"
            :model-value="r[k] ?? []"
            :options="optionsFor(k)"
            @update:model-value="r[k] = $event"
          />
          <Select v-else-if="kindOf(k) === 'ipver'" style="height: 38px; font-size: 12.5px;" :model-value="String(r[k])" @change="r[k] = Number($event)">
            <option v-for="value in matchAccess?.choices(k) ?? []" :key="String(value)" :value="String(value)">{{ value }}</option>
          </Select>
          <div v-else-if="kindOf(k) === 'bool'" style="display: flex; align-items: center; height: 38px;">
            <SwitchLabel :label="BOOL_LABELS[k] ? $t(BOOL_LABELS[k]) : k" :model-value="!!r[k]" @update:model-value="r[k] = $event" />
          </div>
          <CoreExtraField v-else-if="kindOf(k) === 'native' && matcherExtra(r,k)" :data="r" :field="matcherExtra(r,k)!" @dirty="setDirty('matcher/' + matcherId(r) + '/' + k, $event)" />
          <textarea
            v-else
            class="input mono"
            spellcheck="false"
            dir="ltr"
            :rows="rowsFor(r, k)"
            style="height: auto; padding: 9px 11px; font-size: 12.5px; resize: vertical;"
            :value="csvGet(r, k)"
            :placeholder="PLACEHOLDER[k] ?? ''"
            @change="csvSet(r, k, ($event.target as HTMLTextAreaElement).value)"
          ></textarea>

          <button type="button" class="btn btn-subtle btn-icon" style="height: 38px; width: 34px;" @click="delMatcher(r, k)">
            <Ico name="close" :size="14" />
          </button>
        </div>
        <Btn variant="subtle" sm style="align-self: flex-start;" @click="addCondition(r)">
          <Ico name="plus" :size="14" /> {{ $t('ui.addMatcher') }}
        </Btn>
      </div>
    </div>

    <Btn v-if="logical" sm style="margin-bottom: 15px;" @click="form.rules.push({})">
      <Ico name="plus" :size="14" /> {{ $t('actions.add') + ' ' + $t('objects.rule') }}
    </Btn>

    <!-- invert -->
    <MSwitchRow :label="$t('rule.invert')" :model-value="!!form.invert" @update:model-value="form.invert = $event" />
    <details v-if="actionExtras.length" style="margin-top: 16px;">
      <summary>{{ $t('coreSchema.additional') }}</summary>
      <CoreExtraField v-for="extra in actionExtras" :key="form.action + extra.field.path" :data="form" :field="extra" @dirty="setDirty(extra.field.path, $event)" />
    </details>
    </template>
  </MDrawer>
</template>

<script lang="ts" setup>
import { useNativeEditor } from '@/core-schema/inbound-fields'
import CoreExtraField from '@/core-schema/CoreExtraField.vue'
import { nativeExtraFields, ruleParts, matcherKind } from '@/core-schema/common-design.mjs'
import Select from '@/components/ui/Select.vue'
import { computed, ref, watch } from 'vue'
import MDrawer from '@/components/ui/MDrawer.vue'
import Segmented from '@/components/ui/Segmented.vue'
import Field from '@/components/ui/Field.vue'
import Btn from '@/components/ui/Btn.vue'
import Ico from '@/components/ui/Ico.vue'
import IconBtn from '@/components/ui/IconBtn.vue'
import ChipSelect from '@/components/ui/ChipSelect.vue'
import SwitchLabel from '@/components/ui/SwitchLabel.vue'
import SectionLabel from '@/components/ui/SectionLabel.vue'
import MSwitchRow from '@/components/ui/MSwitchRow.vue'
import MHint from '@/components/ui/MHint.vue'
import { rule } from '@/types/rules'

const props = defineProps<{
  open: boolean
  index: number
  data: string
  clients: string[]
  inTags: string[]
  outTags: string[]
  rsTags: string[]
}>()
const emit = defineEmits<{ close: []; save: [data: any] }>()

const isNew = computed(() => props.index === -1)

// placeholders from design handoff (modals2.jsx MATCH_PLACEHOLDER)
const PLACEHOLDER: Record<string, string> = {
  domain: 'example.com', domain_suffix: '.ir', domain_keyword: 'google', domain_regex: '^stun\\..+',
  rule_set: 'geosite-ads', ip_cidr: '10.0.0.0/24', source_ip_cidr: '192.168.1.0/24',
  port: '443', port_range: '1000:2000', source_port: '5353', network: 'tcp', protocol: 'quic',
  process_name: 'chrome.exe', clash_mode: 'global',
}
// A bare switch beside a key name said nothing about what turning it on does.
const BOOL_LABELS: Record<string, string> = {
  ip_is_private: 'rule.privateIp',
  source_ip_is_private: 'rule.srcPrivateIp',
  rule_set_ip_cidr_match_source: 'rule.rulesetMatchSrc',
}
// A comma is legal regex syntax, so these split on newlines only: comma
// splitting tore a bounded repeat like `a{2,4}` into two entries that matched
// nothing, leaving no way to enter such a pattern at all.
const NEWLINE_ONLY_KEYS = ['domain_regex']

const actionLabels = [
  { title: 'Route', value: 'route' },
  { title: 'Route Options', value: 'route-options' },
  { title: 'Bypass', value: 'bypass' },
  { title: 'Reject', value: 'reject' },
  { title: 'Hijack DNS', value: 'hijack-dns' },
  { title: 'Sniff', value: 'sniff' },
  { title: 'Resolve', value: 'resolve' },
]
const tlsSpoofMethods = ['wrong-sequence', 'wrong-checksum', 'wrong-ack', 'wrong-md5', 'wrong-timestamp']

const text = (key: string) =>
  computed({
    get: (): string => form.value[key] ?? '',
    set: (v: string) => {
      const trimmed = (v ?? '').trim()
      if (trimmed) form.value[key] = trimmed
      else delete form.value[key]
    },
  })
const tlsSpoofRaw = text('tls_spoof')
const tlsSpoofMethod = text('tls_spoof_method')
// "spoof_method requires spoof" -- saveChanges drops the orphan anyway, this
// keeps the form itself from carrying one in the meantime.
const tlsSpoof = computed({
  get: (): string => tlsSpoofRaw.value,
  set: (v: string) => {
    tlsSpoofRaw.value = v
    if (tlsSpoofRaw.value.length === 0) delete form.value.tls_spoof_method
  },
})
const tlsFragmentFallbackDelay = text('tls_fragment_fallback_delay')

const sniffers = [
  { title: 'HTTP', value: 'http' },
  { title: 'TLS', value: 'tls' },
  { title: 'QUIC', value: 'quic' },
  { title: 'STUN', value: 'stun' },
  { title: 'DNS', value: 'dns' },
  { title: 'BitTorrent', value: 'bittorrent' },
  { title: 'DTLS', value: 'dtls' },
  { title: 'SSH', value: 'ssh' },
  { title: 'RDP', value: 'rdp' },
  { title: 'NTP', value: 'ntp' },
]
const strategies = [
  { title: 'Prefer IPv4', value: 'prefer_ipv4' },
  { title: 'Prefer IPv6', value: 'prefer_ipv6' },
  { title: 'IPv4 Only', value: 'ipv4_only' },
  { title: 'IPv6 Only', value: 'ipv6_only' },
]

const form = ref<any>({ type: 'simple', mode: 'and', rules: [{}], invert: false, action: 'route', outbound: 'direct' })
const { schema, schemaLoading, valid, dirty, setDirty } = useNativeEditor('route-rule', form, () => props.open)
const parts = computed(() => schema.value ? ruleParts(schema.value) : undefined)
const actions = computed(() => (parts.value?.actions ?? []).map(value => actionLabels.find(label=>label.value===value) ?? {title:value,value}))
const matchAccess = computed(() => parts.value?.match({}))
const MATCH_KEYS = computed(() => [...(matchAccess.value?.fields.keys() ?? [])].filter(k=>!['type','invert'].includes(k)))
const actionAccess = computed(() => parts.value?.action(form.value))
const actionExtras = computed(() => nativeExtraFields(actionAccess.value, Object.keys(actionPayload())))
const matcherIds = new WeakMap<object, number>()
let nextMatcherId = 0
const matcherId = (r: object) => { if (!matcherIds.has(r)) matcherIds.set(r, ++nextMatcherId); return matcherIds.get(r)! }
const matcherExtra = (r: any, key: string) => { const a=parts.value?.match(r); const field=a?.fields.get(key); return field ? {key,field,choices:a?.choices(key)} : undefined }

const seq = ref(0)

function init() {
  if (props.index !== -1) {
    const newData = JSON.parse(props.data)
    newData.action ??= 'route'
      if (newData.type === 'logical') {
      form.value = newData
    } else {
      const f: any = { type: 'simple', mode: 'and', rules: <rule[]>[{}] }
      Object.keys(newData).forEach((key) => {
        if (key === 'type') return
        if (key === 'invert' || parts.value?.actionKeys.has(key)) {
          f[key] = newData[key]
        } else {
          f.rules[0][key] = newData[key]
        }
      })
      form.value = f
    }
  } else {
    form.value = {
      type: 'simple',
      mode: 'and',
      rules: <rule[]>[{}],
      invert: false,
      action: 'route',
      outbound: props.outTags[0] ?? 'direct',
    }
  }
  seq.value++
}
watch([() => props.open, schema], ([open, native]) => { if (open && native) init() }, { immediate: true })

const logical = computed(() => form.value.type === 'logical')
const modeSeg = computed({
  get: () => (form.value.type === 'logical' ? 'logical' : 'simple'),
  set: (v) => { form.value.type = v === 'logical' ? 'logical' : 'simple' },
})
const rejectMethod = computed({
  get: () => form.value.method ?? '',
  set: (v: string) => { if (v.length > 0) form.value.method = v; else delete form.value.method },
})
const resolveStrategy = computed({
  get: () => form.value.strategy ?? '',
  set: (v: string) => { if (v.length > 0) form.value.strategy = v; else delete form.value.strategy },
})

// ---- matcher helpers ----
const matchKeysFor = (_r: any): string[] => MATCH_KEYS.value
const matcherKeys = (r: any): string[] => matchKeysFor(r).filter(k=>Object.hasOwn(r,k))

// Only worth explaining the one-per-line convention while a free-text list is on
// screen; a rule matching purely on chips and toggles has nothing to type into.
const hasTextList = computed(() =>
  (logical.value ? form.value.rules : form.value.rules.slice(0, 1)).some((r: any) =>
    matcherKeys(r).some((k) => kindOf(k) === 'csv' || kindOf(k) === 'nums'),
  ),
)

function kindOf(k: string): string {
  if (k === 'ip_version') return 'ipver'
  if (['inbound','auth_user','rule_set','preferred_by'].includes(k)) return 'tags'
  if (matchAccess.value?.listChoices(k)?.length) return 'multi'
  return schema.value ? matcherKind(schema.value, matchAccess.value?.fields.get(k)) : 'native'
}

function optionsFor(k: string): { title: string; value: string }[] {
  let items: string[] = []
  switch (k) {
    case 'inbound': items = props.inTags; break
    case 'auth_user': items = props.clients; break
    case 'rule_set': items = props.rsTags; break
    case 'preferred_by': items = props.outTags?.length ? props.outTags : props.inTags; break
    default: items = matchAccess.value?.listChoices(k) ?? []
  }
  return items.map((i) => ({ title: i, value: i }))
}

function defaultFor(k: string): any {
  if (k === 'ip_version') return 4
  if (k === 'protocol') return ['http']
  if (kindOf(k) === 'bool') return false
  return ['csv','nums','tags','multi'].includes(kindOf(k)) ? [] : undefined
}

function addMatcherKey(r: any, k: string) {
  if (k === 'rule_set') {
    r.rule_set = []
    r.rule_set_ip_cidr_match_source = false
    return
  }
  r[k] = defaultFor(k)
}

function delMatcher(r: any, k: string) {
  if (k === 'rule_set') {
    delete r.rule_set
    delete r.rule_set_ip_cidr_match_source
    return
  }
  delete r[k]
}

function changeKey(r: any, oldK: string, newK: string) {
  if (oldK === newK) return
  delMatcher(r, oldK)
  if (!Object.hasOwn(r,newK)) addMatcherKey(r, newK)
}

function addCondition(r: any) {
  const free = matchKeysFor(r).filter(k => !Object.hasOwn(r,k))
  if (free.length === 0) return
  addMatcherKey(r, free.includes('domain_suffix') ? 'domain_suffix' : free[0])
}

const csvGet = (r: any, k: string): string => (Array.isArray(r[k]) ? r[k].join('\n') : r[k] == null ? '' : String(r[k]))

// One entry per line is how these lists are pasted, and the single-line input
// silently ate the newlines (the HTML value sanitiser strips them), collapsing a
// pasted list into one unmatchable entry. Comma stays accepted so anything typed
// or stored the old way still parses.
function csvSet(r: any, k: string, v: string) {
  const sep = NEWLINE_ONLY_KEYS.includes(k) ? /\n+/ : /[\n,]+/
  const parts = [...new Set(v.split(sep).map((s) => s.trim()).filter((s) => s.length > 0))]
  if (kindOf(k) === 'nums') {
    r[k] = parts.length > 0 ? parts.map((s) => parseInt(s, 10)).filter((n) => !isNaN(n)) : []
  } else {
    r[k] = parts
  }
}

// Grow with the list so a long one is not read through a slit, with a ceiling so
// it cannot push the rest of the drawer out of reach.
const rowsFor = (r: any, k: string): number =>
  Math.min(Math.max((Array.isArray(r[k]) ? r[k].length : 0) + 1, 2), 12)

// ---- save (identical payload shaping to the legacy modal) ----
function actionPayload() {
  const newRule = <any>{
    action: form.value.action,
    invert: form.value.invert ? form.value.invert : undefined,
  }

  // Filter action data
  switch (newRule.action) {
    case 'route':
      newRule.outbound = form.value.outbound
      break
    case 'route-options':
      newRule.override_address = form.value.override_address?.length > 0 ? form.value.override_address : undefined
      newRule.override_port = form.value?.override_port > 0 ? form.value.override_port : undefined
      newRule.network_strategy = form.value.network_strategy?.length > 0 ? form.value.network_strategy : undefined
      newRule.fallback_delay = form.value.fallback_delay?.length > 0 ? form.value.fallback_delay : undefined
      newRule.udp_disable_domain_unmapping = form.value.udp_disable_domain_unmapping ? true : undefined
      newRule.udp_connect = form.value.udp_connect ? true : undefined
      newRule.udp_timeout = form.value.udp_timeout?.length > 0 ? form.value.udp_timeout : undefined
      newRule.tls_fragment = form.value.tls_fragment ? true : undefined
      newRule.tls_fragment_fallback_delay =
        form.value.tls_fragment && form.value.tls_fragment_fallback_delay?.length > 0
          ? form.value.tls_fragment_fallback_delay
          : undefined
      newRule.tls_record_fragment = form.value.tls_record_fragment ? true : undefined
      newRule.tls_spoof = form.value.tls_spoof?.length > 0 ? form.value.tls_spoof : undefined
      // The method describes how the forged segment is rejected, so it says
      // nothing without a spoof to reject.
      newRule.tls_spoof_method =
        form.value.tls_spoof?.length > 0 && form.value.tls_spoof_method?.length > 0
          ? form.value.tls_spoof_method
          : undefined
      break
    case 'reject':
      newRule.method = form.value.method?.length > 0 ? form.value.method : undefined
      newRule.no_drop = form.value.no_drop ? true : undefined
      break
    case 'sniff':
      newRule.sniffer = form.value.sniffer?.length > 0 ? form.value.sniffer : undefined
      newRule.timeout = form.value.timeout?.length > 0 ? form.value.timeout : undefined
      break
    case 'resolve':
      newRule.strategy = form.value.strategy?.length > 0 ? form.value.strategy : undefined
      newRule.server = form.value.server?.length > 0 ? form.value.server : undefined
      break
  }

  return newRule
}

function saveChanges() {
  if (!valid() || !actionAccess.value || dirty.value.size) return
  let newRule = actionPayload()
  for (const [key] of actionAccess.value.fields) {
    if (!Object.hasOwn(newRule,key) && form.value[key] !== undefined) newRule[key] = form.value[key]
  }
  // Add rules
  if (form.value.type === 'simple') {
    newRule = { ...form.value.rules[0], ...newRule }
  } else {
    newRule.type = 'logical'
    newRule.mode = form.value.mode
    newRule.rules = form.value.rules
  }
  emit('save', newRule)
}
</script>
