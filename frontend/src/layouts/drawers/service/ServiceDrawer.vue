<template>
  <MDrawer
    :open="visible"
    icon="services"
    color="var(--brand)"
    :title="isNew ? $t('ui.svcNew') : srv.tag"
    :sub="isNew ? $t('ui.svcSub') : srv.type"
    :save-label="isNew ? $t('ui.create') : $t('actions.save')"
    :width="500"
    :loading="loading"
    @close="$emit('close')"
    @save="saveChanges"
  >
    <p v-if="!nativeSchema">
      {{ $t(loading ? 'outSchema.loading' : 'outSchema.unavailable') }}
    </p>

    <template v-else>
      <div class="grid2">
        <Field :label="$t('type')">
          <Select v-model="srvType">
            <option v-for="type in serviceTypes" :key="type" :value="type">
              {{ type }}
            </option>
          </Select>
        </Field>
        <Field :label="$t('objects.tag')">
          <input class="input mono" v-model="srv.tag" />
        </Field>
      </div>

      <InTLS
        v-if="nativeHasTLS"
        :inbound="srv"
        :tls-configs="tlsConfigs"
      />

      <SchemaField
        v-if="activeSchema"
        :root="nativeSchema"
        :node="activeSchema"
        v-model="srv"
        :hidden="nativeHidden"
        :primary="nativePrimary"
        :references="nativeReferences"
      />
      <p v-else>{{ $t('outSchema.unsupported') }}</p>
    </template>
  </MDrawer>
</template>

<script lang="ts" setup>
import Select from '@/components/ui/Select.vue'
import { computed, ref, watch } from 'vue'
import Data from '@/store/modules/data'
import RandomUtil from '@/plugins/randomUtil'
import HttpUtils from '@/plugins/httputil'

import SchemaField from '../outbound/SchemaField.vue'
import {
  type Schema, catalog, initial, resolve
} from '../outbound/schema'

import MDrawer from '@/components/ui/MDrawer.vue'
import Field from '@/components/ui/Field.vue'
import InTLS from '@/components/forms/in/InTLS.vue'

const props = defineProps<{
  visible: boolean
  id: number
  data: string
  inTags?: string[]
  tsTags?: string[]
  ssTags?: string[]
  tlsConfigs?: any[]
}>()
const emit = defineEmits<{ close: [] }>()


const srv = ref<Record<string, any>>({
  type: 'derp',
  tag: '',
  tls_id: 0
})

const loading = ref(false)
const isNew = computed(() => props.id === 0)

const nativeSchema = ref<Schema>()

const nativeTypes = computed<Record<string, Schema[]>>(() =>
  nativeSchema.value ? catalog(nativeSchema.value) : {}
)

const activeSchema = computed<Schema | undefined>(() => {
  const options = nativeTypes.value[srv.value.type]
  if (!options?.length) return undefined
  return options.length === 1 ? options[0] : { oneOf: options }
})

const nativeHasTLS = computed(() => {
  if (!nativeSchema.value) return false
  return (nativeTypes.value[srv.value.type] ?? []).some(
    node => !!resolve(nativeSchema.value!, node).properties?.tls
  )
})

function nativeTags(items: any): string[] {
  return Array.isArray(items)
    ? items.flatMap(item =>
        Array.isArray(item?.tag) ? item.tag : [item?.tag]
      ).filter(
        (tag): tag is string =>
          typeof tag === 'string' && tag !== ''
      )
    : []
}

const nativeReferences = computed(() => ({
  inbound: Data().inboundTags ?? [],
  outbound: Data().outboundTags ?? [],
  endpoint: nativeTags(Data().endpoints),
  service: nativeTags(Data().services),
  dns_server: nativeTags(Data().config?.dns?.servers),
  http_client: nativeTags(Data().config?.http_clients),
  certificate_provider:
    nativeTags(Data().config?.certificate_providers),
  network_namespace:
    nativeTags(Data().config?.network_namespaces)
}))

const nativeHidden = computed(() => [
  'id', 'type', 'tag', 'tls_id', 'ext',
  ...(srv.value.tls_id > 0 ? ['tls'] : [])
])

const nativePrimary = [
  'listen', 'listen_port', 'server', 'server_port',
  'username', 'password', 'users', 'address',
  'network', 'mode', 'tls', 'detour'
]

const serviceTypes = computed(() =>
  [...new Set([
    ...Object.keys(nativeTypes.value),
    srv.value.type
  ])].filter(Boolean).sort()
)

function newService(type: string) {
  const options = nativeTypes.value[type]
  if (!nativeSchema.value || !options?.length) return

  const node = options[0]!
  const fields = resolve(nativeSchema.value, node).properties ?? {}

  const data = initial(nativeSchema.value, node)

  // API listeners default to loopback.
  if ('listen' in fields)
    data.listen = type === 'api' ? '127.0.0.1' : '::'

  if ('listen_port' in fields)
    data.listen_port = RandomUtil.randomIntRange(10000, 60000)

  srv.value = {
    ...data,
    type,
    tag: props.id ? srv.value.tag : type + '-' + RandomUtil.randomSeq(3),
    tls_id: 0
  }
}

const srvType = computed({
  get: () => srv.value.type,
  set: (type: string) => {
    if (type !== srv.value.type) newService(type)
  }
})

const saveChanges = async () => {
  if (!props.visible || loading.value || !activeSchema.value) return

  // check duplicate tag
  const isDuplicatedTag = Data().checkTag('service', props.id, srv.value.tag)
  if (isDuplicatedTag) return


  const payload: Record<string, any> = {
    ...srv.value,
    id: props.id
  }

  if (!nativeHasTLS.value) delete payload.tls_id

  // save data
  loading.value = true
  const success = await Data().save('services', props.id == 0 ? 'new' : 'edit', payload)
  if (success) emit('close')
  loading.value = false
}


let session = 0

watch(() => props.visible, async visible => {
  const current = ++session
  if (!visible) {
    loading.value = false
    return
  }

  nativeSchema.value = undefined
  loading.value = true

  try {
    srv.value = props.id
      ? JSON.parse(props.data)
      : { type: 'derp', tag: '', tls_id: 0 }

    const result = await HttpUtils.get(
      'api/configSchema?section=service'
    )

    if (current !== session || !result.success || !result.obj) return

    nativeSchema.value = result.obj

    if (!props.id) {
      newService(
        nativeTypes.value.derp
          ? 'derp'
          : Object.keys(nativeTypes.value)[0] ?? ''
      )
    }
  } finally {
    if (current === session) loading.value = false
  }
}, { immediate: true })
</script>
