<template>
  <MDrawer
    :open="open"
    :icon="section === 'dns_rule' ? 'dns' : 'rules'"
    color="var(--cyan)"
    :title="title"
    :loading="loading"
    :width="520"
    @close="emit('close')"
    @save="save"
  >
    <p v-if="loading">{{ $t('outSchema.loading') }}</p>
    <p v-else-if="!schema" style="color:var(--rose)">
      {{ $t('outSchema.unavailable') }}
    </p>
    <SchemaField
      v-else
      :root="schema"
      :node="schema"
      v-model="form"
      :references="references"
      :primary="primary"
    />
  </MDrawer>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { push } from 'notivue'
import MDrawer from '@/components/ui/MDrawer.vue'
import Data from '@/store/modules/data'
import HttpUtils from '@/plugins/httputil'
import RandomUtil from '@/plugins/randomUtil'
import { migrateDownloadDetour } from '@/plugins/httpClient'
import SchemaField from './SchemaField.vue'
import { type Schema, issue } from './schema'

const props = defineProps<{
  open: boolean
  index: number
  data: string
  section: 'dns_rule' | 'route_rule' | 'rule_set'
}>()

const emit = defineEmits<{
  close: []
  save: [data: any]
}>()

const { t } = useI18n()

const schema = ref<Schema>()
const loading = ref(false)
const form = ref<Record<string, any>>({})

const title = computed(() => {
  const fresh = props.index === -1

  if (props.section === 'dns_rule')
    return t(fresh ? 'ui.dnsrNew' : 'objects.dnsrule')

  if (props.section === 'rule_set')
    return fresh ? t('ui.rsNew') : String(form.value.tag ?? '')

  return t(fresh ? 'ui.ruleNew' : 'ui.ruleEdit')
})

const primary = [
  'mode', 'rules', 'tag', 'format',
  'server', 'outbound',
  'domain', 'domain_suffix', 'rule_set',
  'query_type', 'network', 'protocol',
  'path', 'url', 'http_client',
  'update_interval', 'invert'
]

function tagsOf(items: any): string[] {
  return Array.isArray(items)
    ? items.flatMap(o =>
        Array.isArray(o?.tag) ? o.tag : [o?.tag]
      ).filter(
        (tag): tag is string =>
          typeof tag === 'string' && tag !== ''
      )
    : []
}

const references = computed(() => ({
  inbound: Data().inboundTags ?? [],
  outbound: Data().outboundTags ?? [],
  auth_user: Data().clients.map((c: any) => c.name),
  dns_server: tagsOf(Data().config?.dns?.servers),
  rule_set: tagsOf(Data().config?.route?.rule_set),
  endpoint: tagsOf(Data().endpoints),
  service: tagsOf(Data().services),
  http_client: tagsOf(Data().config?.http_clients),
  network_namespace:
    tagsOf(Data().config?.network_namespaces)
}))

function defaults(): Record<string, any> {
  switch (props.section) {
    case 'dns_rule':
      return {
        action: 'route',
        ...(references.value.dns_server[0]
          ? { server: references.value.dns_server[0] }
          : {})
      }

    case 'route_rule':
      return {
        action: 'route',
        ...(references.value.outbound[0]
          ? { outbound: references.value.outbound[0] }
          : {})
      }

    case 'rule_set':
      return {
        type: 'local',
        tag: 'rs-' + RandomUtil.randomSeq(3),
        format: 'binary'
      }
  }
}

let session = 0

watch(() => props.open, async open => {
  const current = ++session

  if (!open) {
    loading.value = false
    return
  }

  schema.value = undefined
  loading.value = true

  try {
    form.value = props.index === -1
      ? defaults()
      : JSON.parse(props.data)

    if (props.section === 'rule_set')
      migrateDownloadDetour(form.value)

    const result = await HttpUtils.get(
      `api/configSchema?section=${props.section}`
    )

    if (
      current === session &&
      result.success &&
      result.obj
    ) {
      schema.value = result.obj
    }
  } finally {
    if (current === session)
      loading.value = false
  }
}, { immediate: true })

function save() {
  if (
    !props.open ||
    loading.value ||
    !schema.value
  ) return

  const problem = issue(
    schema.value,
    schema.value,
    form.value
  )

  if (problem) {
    push.error({ message: problem })
    return
  }

  emit('save', form.value)
}
</script>
