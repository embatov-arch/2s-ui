<template>
  <MDrawer
    :open="open"
    icon="tls"
    color="var(--amber)"
    :title="isNew ? $t('ui.certProviderNew') : form.tag"
    :sub="$t('tls.provider.sub')"
    :save-label="isNew ? $t('ui.create') : $t('actions.save')"
    :width="560"
    :loading="loading"
    @close="emit('close')"
    @save="saveChanges"
  >
    <p v-if="loading">{{ $t('outSchema.loading') }}</p>

    <p v-else-if="!schema">
      {{ $t('outSchema.unavailable') }}
    </p>

    <template v-else>
      <div class="grid2">
        <Field :label="$t('type')">
          <Select v-model="providerType">
            <option
              v-for="type in types"
              :key="type"
              :value="type"
            >
              {{ type }}
            </option>
          </Select>
        </Field>

        <Field :label="$t('objects.tag')" :hint="tagError">
          <input class="input mono" v-model="form.tag" />
        </Field>
      </div>

      <SchemaField
        v-if="active"
        :root="schema"
        :node="active"
        v-model="form"
        :hidden="['type', 'tag']"
        :primary="primary"
        :references="references"
      />

      <p v-else>{{ $t('outSchema.unsupported') }}</p>
    </template>
  </MDrawer>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue'
import { push } from 'notivue'
import MDrawer from '@/components/ui/MDrawer.vue'
import Field from '@/components/ui/Field.vue'
import Select from '@/components/ui/Select.vue'
import Data from '@/store/modules/data'
import RandomUtil from '@/plugins/randomUtil'
import HttpUtils from '@/plugins/httputil'
import { i18n } from '@/locales'
import type { certProvider } from '@/types/tls'
import SchemaField from '../outbound/SchemaField.vue'
import { type Schema, catalog, initial, issue } from '../outbound/schema'

const props = defineProps<{
  open: boolean
  index: number
  data: string
  tags: string[]
}>()

const emit = defineEmits<{
  close: []
  save: [data: certProvider]
}>()

const isNew = computed(() => props.index === -1)
const schema = ref<Schema>()
const loading = ref(false)

const form = ref<Record<string, any>>({
  type: 'acme',
  tag: ''
})

const variants = computed<Record<string, Schema[]>>(() =>
  schema.value ? catalog(schema.value) : {}
)

const types = computed(() =>
  [...new Set([
    ...Object.keys(variants.value),
    form.value.type
  ])].filter(type =>
    type && (
      type !== 'acme' ||
      Data().os !== 'windows' ||
      form.value.type === 'acme'
    )
  )
)

const active = computed<Schema | undefined>(() => {
  const options = variants.value[form.value.type]

  if (!options?.length) return undefined

  return options.length === 1
    ? options[0]
    : { oneOf: options }
})

const providerType = computed({
  get: () => form.value.type,

  set: (type: string) => {
    if (!schema.value || type === form.value.type) return

    const node = variants.value[type]?.[0]
    if (!node) return

    form.value = {
      ...initial(schema.value, node),
      type,
      tag: form.value.tag
    }
  }
})

const primary = [
  'domain',
  'email',
  'provider',
  'endpoint',
  'api_token',
  'data_directory',
  'dns01_challenge',
  'http_client',
  'request_type',
  'requested_validity'
]

function tagsOf(items: any): string[] {
  return Array.isArray(items)
    ? items.flatMap(item =>
        Array.isArray(item?.tag)
          ? item.tag : [item?.tag]
      ).filter(
        (tag): tag is string =>
          typeof tag === 'string' && tag !== ''
      )
    : []
}

const references = computed(() => ({
  endpoint: tagsOf(Data().endpoints),
  outbound: Data().outboundTags ?? [],
  dns_server: tagsOf(Data().config?.dns?.servers),
  http_client: tagsOf(Data().config?.http_clients),
  certificate_provider: props.tags
}))

const tagError = computed((): string => {
  const tag = form.value.tag?.trim() ?? ''

  if (!tag) {
    return i18n.global.t('error.invalidData')
      + ': ' + i18n.global.t('objects.tag')
  }

  const taken = isNew.value
    ? props.tags
    : props.tags.filter((_, i) => i !== props.index)

  if (taken.includes(tag)) {
    return i18n.global.t('error.dplData')
      + ': ' + i18n.global.t('objects.tag')
  }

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
    form.value = isNew.value
      ? {
          type: Data().os === 'windows'
            ? 'tailscale' : 'acme',
          tag: 'cert-' + RandomUtil.randomSeq(3)
        }
      : JSON.parse(props.data)

    const result = await HttpUtils.get(
      'api/configSchema?section=certificate_provider'
    )

    if (
      current === session &&
      result.success &&
      result.obj
    ) {
      schema.value = result.obj

      if (isNew.value && !active.value) {
        const first = Object.keys(variants.value)[0]
        if (first) providerType.value = first
      }
    }
  } finally {
    if (current === session) loading.value = false
  }
}, { immediate: true })

function saveChanges() {
  if (
    !props.open ||
    loading.value ||
    !schema.value ||
    !active.value
  ) return

  if (tagError.value) {
    push.error({ message: tagError.value })
    return
  }

  const data = {
    ...form.value,
    tag: form.value.tag.trim()
  }

  const problem = issue(
    schema.value,
    active.value,
    data
  )

  if (problem) {
    push.error({ message: problem })
    return
  }

  emit('save', data as certProvider)
}
</script>
