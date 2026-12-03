<template>
  <MDrawer
    :open="open"
    icon="dns"
    :color="dnsColor(server.type)"
    :title="index === -1 ? $t('ui.dnssNew') : server.tag"
    :sub="$t('ui.dnssSub')"
    :loading="loading"
    :width="500"
    @close="emit('close')"
    @save="save"
  >
    <p v-if="loading">{{ $t('outSchema.loading') }}</p>
    <p v-else-if="!schema" style="color: var(--rose)">
      {{ $t('outSchema.unavailable') }}
    </p>
    <template v-else>
      <Field :label="$t('type')">
        <Select v-model="serverType">
          <option
            v-for="type in types"
            :key="type"
            :value="type"
          >
            {{ type }}
          </option>
        </Select>
      </Field>
      <SchemaField
        v-if="active"
        :root="schema"
        :node="active"
        v-model="server"
        :references="references"
        :primary="primary"
      />
      <p v-else style="color: var(--rose)">
        {{ $t('outSchema.unsupported') }}
      </p>
    </template>
  </MDrawer>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { push } from 'notivue'
import MDrawer from '@/components/ui/MDrawer.vue'
import Field from '@/components/ui/Field.vue'
import Select from '@/components/ui/Select.vue'
import SchemaField from '../outbound/SchemaField.vue'
import {
  type Schema,
  catalog,
  initial,
  issue,
  switchVariant
} from '../outbound/schema'
import Data from '@/store/modules/data'
import HttpUtils from '@/plugins/httputil'
import RandomUtil from '@/plugins/randomUtil'
import { dnsColor } from '@/plugins/colors'

const props = defineProps<{
  open: boolean
  index: number
  data: string
  tsTags: string[]
  rslvdTags: string[]
  ocvTags: string[]
}>()

const emit = defineEmits<{
  close: []
  save: [data: any]
}>()

const { t } = useI18n()

const schema = ref<Schema>()
const loading = ref(false)

const server = ref<Record<string, any>>({
  type: 'local',
  tag: ''
})

const variants = computed<Record<string, Schema[]>>(() =>
  schema.value ? catalog(schema.value) : {}
)

const types = computed(() =>
  [...new Set([
    ...Object.keys(variants.value),
    server.value.type
  ])].filter(Boolean).sort()
)

const active = computed<Schema | undefined>(() => {
  const options = variants.value[server.value.type]
  if (!options?.length) return undefined
  return options.length === 1
    ? options[0]
    : { oneOf: options }
})

const primary = [
  'tag',
  'server',
  'server_port',
  'path',
  'detour',
  'domain_resolver',
  'tls',
  'endpoint',
  'service'
]

const tagsOf = (items: any): string[] =>
  Array.isArray(items)
    ? items.map(o => o?.tag).filter(
        (tag): tag is string =>
          typeof tag === 'string' && tag !== ''
      )
    : []

const references = computed(() => ({
  outbound: Data().outboundTags ?? [],
  dns_server: tagsOf(Data().config?.dns?.servers)
    .filter(tag => tag !== server.value.tag),
  endpoint: tagsOf(Data().endpoints),
  service: tagsOf(Data().services),
  tailscale: props.tsTags,
  resolved: props.rslvdTags,
  openconnect: props.ocvTags,
  http_client: tagsOf(Data().config?.http_clients),
  network_namespace:
    tagsOf(Data().config?.network_namespaces)
}))

const serverType = computed({
  get: () => server.value.type,
  set: (type: string) => {
    if (!schema.value || type === server.value.type) return

    const options = variants.value[type]
    if (!options?.length) return

    const selected = options[0]!

    server.value = {
      ...initial(schema.value, selected),
      ...switchVariant(
        schema.value,
        selected,
        server.value
      ),
      type,
      tag: server.value.tag
    }
  }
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
    server.value = props.index === -1
      ? {
          type: 'local',
          tag: 'dns-' + RandomUtil.randomSeq(3)
        }
      : JSON.parse(props.data)

    const result = await HttpUtils.get(
      'api/configSchema?section=dns_server'
    )

    if (
      current === session &&
      result.success &&
      result.obj
    ) {
      schema.value = result.obj
    }
  } finally {
    if (current === session) loading.value = false
  }
}, { immediate: true })

function save() {
  if (
    loading.value ||
    !schema.value ||
    !active.value
  ) return

  if (!server.value.tag?.trim()) {
    push.error({ message: t('outSchema.tagRequired') })
    return
  }

  const problem = issue(
    schema.value,
    active.value,
    server.value
  )

  if (problem) {
    push.error({ message: problem })
    return
  }

  emit('save', server.value)
}
</script>
