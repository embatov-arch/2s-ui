<template>
  <MDrawer
    :open="open"
    icon="rules"
    color="var(--cyan)"
    :title="isNew ? $t('ui.httpClientNew') : client.tag"
    :sub="$t('httpClient.sub')"
    :save-label="isNew ? $t('ui.create') : $t('actions.save')"
    :width="520"
    :loading="loading"
    @close="emit('close')"
    @save="saveChanges"
  >
    <p v-if="loading">{{ $t('outSchema.loading') }}</p>

    <p v-else-if="!schema">
      {{ $t('outSchema.unavailable') }}
    </p>

    <template v-else>
      <Field :label="$t('objects.tag')" :hint="tagError">
        <input class="input mono" v-model="client.tag" />
      </Field>

      <SchemaField
        :root="schema"
        :node="schema"
        v-model="nativeClient"
        :hidden="hidden"
        :primary="primary"
        :references="references"
      />
    </template>
  </MDrawer>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue'
import { push } from 'notivue'
import MDrawer from '@/components/ui/MDrawer.vue'
import Field from '@/components/ui/Field.vue'
import Data from '@/store/modules/data'
import HttpUtils from '@/plugins/httputil'
import RandomUtil from '@/plugins/randomUtil'
import { i18n } from '@/locales'
import type { HttpClient } from '@/types/httpClient'
import SchemaField from '../outbound/SchemaField.vue'
import { type Schema, issue } from '../outbound/schema'

const props = defineProps<{
  open: boolean
  index: number
  data: string
  tags: string[]
}>()

const emit = defineEmits<{
  close: []
  save: [data: HttpClient]
}>()

const isNew = computed(() => props.index === -1)

const client = ref<Record<string, any>>({ tag: '' })
const schema = ref<Schema>()
const loading = ref(false)

const quicKeys = [
  'initial_packet_size',
  'disable_path_mtu_discovery'
]

const tuningKeys = [
  'idle_timeout',
  'keep_alive_period',
  'stream_receive_window',
  'connection_receive_window',
  'max_concurrent_streams',
  ...quicKeys
]

const nativeClient = computed({
  get: () => client.value,

  set: (value: Record<string, any>) => {
    const previousVersion = Number(client.value.version ?? 0)
    const nextVersion = Number(value.version ?? 0)

    if (previousVersion !== nextVersion) {
      if (nextVersion === 1) {
        tuningKeys.forEach(key => delete value[key])
      } else if (nextVersion !== 3) {
        quicKeys.forEach(key => delete value[key])
      }
    }

    client.value = {
      ...value,
      tag: client.value.tag
    }
  }
})

const hidden = computed(() => {
  const version = Number(client.value.version ?? 0)

  const unavailable = version === 1
    ? tuningKeys
    : version === 3 ? [] : quicKeys

  // Keep old incompatible fields visible so an imported
  // configuration can still be repaired by the operator.
  return [
    'tag',
    ...unavailable.filter(key => !(key in client.value))
  ]
})

const primary = [
  'version',
  'engine',
  'disable_version_fallback',
  'detour',
  'headers',
  'tls',
  'domain_resolver',
  'connect_timeout'
]

function tagsOf(items: any): string[] {
  return Array.isArray(items)
    ? items.map(item => item?.tag)
      .filter((tag): tag is string =>
        typeof tag === 'string' && tag !== '')
    : []
}

const references = computed(() => ({
  inbound: Data().inboundTags ?? [],
  outbound: Data().outboundTags ?? [],
  dns_server: tagsOf(Data().config?.dns?.servers),
  network_namespace: tagsOf(Data().config?.network_namespaces)
}))

const tagError = computed(() => {
  const tag = client.value.tag?.trim() ?? ''

  if (!tag)
    return i18n.global.t('error.invalidData')
      + ': ' + i18n.global.t('objects.tag')

  const taken = isNew.value
    ? props.tags
    : props.tags.filter((_, i) => i !== props.index)

  if (taken.includes(tag))
    return i18n.global.t('error.dplData')
      + ': ' + i18n.global.t('objects.tag')

  return ''
})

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
    client.value = isNew.value
      ? { tag: 'hc-' + RandomUtil.randomSeq(3) }
      : JSON.parse(props.data)

    const result = await HttpUtils.get(
      'api/configSchema?section=http_client'
    )

    if (current === session && result.success && result.obj)
      schema.value = result.obj
  } finally {
    if (current === session) loading.value = false
  }
}, { immediate: true })

function saveChanges() {
  if (!props.open || loading.value || !schema.value) return

  if (tagError.value) {
    push.error({ message: tagError.value })
    return
  }

  const data = {
    ...client.value,
    tag: client.value.tag.trim()
  }

  const problem = issue(schema.value, schema.value, data)

  if (problem) {
    push.error({ message: problem })
    return
  }

  emit('save', data as HttpClient)
}
</script>
