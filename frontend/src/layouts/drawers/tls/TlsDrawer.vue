<template>
  <MDrawer
    :open="visible"
    icon="tls"
    color="var(--brand)"
    :title="isNew ? $t('ui.tlsNew') : tlsData.name"
    :sub="$t('ui.tlsSub')"
    :save-label="isNew ? $t('ui.create') : $t('actions.save')"
    :width="560"
    :loading="loading || schemaLoading"
    @close="emit('close')"
    @save="saveChanges"
  >
    <Field :label="$t('client.name')">
      <input class="input mono" v-model="tlsData.name" />
    </Field>

    <p v-if="schemaLoading">{{ $t('outSchema.loading') }}</p>

    <p v-else-if="!serverSchema || !clientSchema">
      {{ $t('outSchema.unavailable') }}
    </p>

    <template v-else>
      <SectionLabel>{{ $t('ui.serverSide') }}</SectionLabel>

      <Field label="SNI">
        <input ref="sniInput" class="input mono"
          v-model="inTls.server_name" />
      </Field>

      <div style="display:flex;gap:8px;flex-wrap:wrap;margin-bottom:14px">
        <Btn sm variant="subtle" :loading="loading"
          v-if="!inTls.reality?.enabled && !inTls.certificate_provider"
          @click="genSelfSigned">
          TLS · {{ $t('actions.generate') }}
        </Btn>

        <Btn sm variant="subtle" :loading="loading"
          @click="generateReality">
          Reality · {{ $t('actions.generate') }}
        </Btn>

        <Btn sm variant="subtle"
          v-if="inTls.reality"
          @click="randomSID">
          Short ID · {{ $t('actions.generate') }}
        </Btn>
      </div>

      <SchemaField
        :root="serverSchema"
        :node="serverSchema"
        v-model="inTls"
        :hidden="['server_name']"
        :primary="serverPrimary"
        :references="references"
      />

      <hr class="form-divider" />

      <SectionLabel>{{ $t('ui.clientSide') }}</SectionLabel>

      <MHint style="margin-bottom:12px">
        {{ $t('tls.endpointHint') }}
      </MHint>

      <Btn sm variant="subtle" :loading="loading"
        style="margin-bottom:12px"
        @click="genClientCert">
        {{ $t('tls.clientCert') }} · {{ $t('actions.generate') }}
      </Btn>

      <SchemaField
        :root="clientSchema"
        :node="clientSchema"
        v-model="outTls"
        :hidden="['peer_fingerprint']"
        :primary="clientPrimary"
        :references="references"
      />

      <Field
        :label="$t('tls.peerFingerprint')"
        :hint="$t('tls.peerFingerprintHint')"
      >
        <input class="input mono" v-model.lazy="peerFingerprints" />
      </Field>

      <hr class="form-divider" />

      <SectionLabel>ECH</SectionLabel>

      <Btn v-if="!inTls.ech || !outTls.ech"
        sm variant="subtle" @click="prepareEch">
        ECH · {{ $t('actions.add') }}
      </Btn>

      <Ech v-else
        :iTls="inTls"
        :oTls="outTls"
        generator-only
      />
    </template>
  </MDrawer>
</template>

<script lang="ts" setup>
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { push } from 'notivue'
import Data from '@/store/modules/data'
import HttpUtils from '@/plugins/httputil'
import RandomUtil from '@/plugins/randomUtil'
import MDrawer from '@/components/ui/MDrawer.vue'
import Field from '@/components/ui/Field.vue'
import Btn from '@/components/ui/Btn.vue'
import MHint from '@/components/ui/MHint.vue'
import SectionLabel from '@/components/ui/SectionLabel.vue'
import Ech from '@/components/forms/out/tls/Ech.vue'
import SchemaField from '../outbound/SchemaField.vue'
import { type Schema } from '../outbound/schema'

const props = defineProps<{
  visible: boolean
  id: number
  data: string
  providers: string[]
}>()

const emit = defineEmits<{ close: [] }>()
const { t } = useI18n({ useScope: 'global' })

const tlsData = ref<{
  id: number
  name: string
  server: Record<string, any>
  client: Record<string, any>
}>({
  id: 0,
  name: '',
  server: { enabled: true },
  client: {}
})

const loading = ref(false)
const schemaLoading = ref(false)

const serverSchema = ref<Schema>()
const clientSchema = ref<Schema>()

const isNew = computed(() => props.id === 0)

const inTls = computed({
  get: () => tlsData.value.server,
  set: (value: Record<string, any>) => {
    tlsData.value.server = value
  }
})

const outTls = computed({
  get: () => tlsData.value.client,
  set: (value: Record<string, any>) => {
    tlsData.value.client = value
  }
})

const serverPrimary = [
  'enabled', 'certificate_provider',
  'certificate_path', 'key_path',
  'certificate', 'key', 'alpn',
  'min_version', 'max_version',
  'reality', 'ech'
]

const clientPrimary = [
  'disable_sni', 'insecure',
  'utls', 'reality', 'ech',
  'engine', 'fragment',
  'record_fragment', 'handshake_timeout'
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
  certificate_provider: props.providers,
  inbound: Data().inboundTags ?? [],
  outbound: Data().outboundTags ?? [],
  endpoint: tagsOf(Data().endpoints),
  dns_server: tagsOf(Data().config?.dns?.servers),
  http_client: tagsOf(Data().config?.http_clients),
  network_namespace:
    tagsOf(Data().config?.network_namespaces)
}))

const sniInput = ref<HTMLInputElement>()

function requireSni(): boolean {
  if ((inTls.value.server_name ?? '').trim()) return true
  nextTick(() => sniInput.value?.focus())
  push.error({ message: t('tls.sniRequired') })
  return false
}

const peerFingerprints = computed({
  get: (): string =>
    Array.isArray(outTls.value.peer_fingerprint)
      ? outTls.value.peer_fingerprint.join(', ')
      : outTls.value.peer_fingerprint ?? '',

  set: (value: string) => {
    const list = value.split(/[\\s,]+/).filter(Boolean)

    if (list.length)
      outTls.value.peer_fingerprint = list
    else
      delete outTls.value.peer_fingerprint
  }
})

function randomSID() {
  if (inTls.value.reality)
    inTls.value.reality.short_id = RandomUtil.randomShortId()
}

function prepareEch() {
  inTls.value.ech ??= { enabled: true }
  outTls.value.ech ??= { enabled: true }
}

let session = 0

watch(() => props.visible, async visible => {
  const current = ++session

  if (!visible) {
    schemaLoading.value = false
    return
  }

  tlsData.value = isNew.value
    ? {
        id: 0,
        name: '',
        server: { enabled: true },
        client: {}
      }
    : JSON.parse(props.data)

  tlsData.value.server ??= { enabled: true }
  tlsData.value.client ??= {}

  serverSchema.value = undefined
  clientSchema.value = undefined
  schemaLoading.value = true

  try {
    const [server, client] = await Promise.all([
      HttpUtils.get('api/configSchema?section=tls_server'),
      HttpUtils.get('api/configSchema?section=tls_client')
    ])

    if (current !== session) return

    if (server.success && server.obj)
      serverSchema.value = server.obj

    if (client.success && client.obj)
      clientSchema.value = client.obj
  } finally {
    if (current === session)
      schemaLoading.value = false
  }
}, { immediate: true })

const splitPem = (lines: string[]): { key: string[]; cert: string[] } => {
  const key = <string[]>[]
  const cert = <string[]>[]
  let inKey = false
  let inCert = false
  lines.forEach((line: string) => {
    if (line === '-----BEGIN PRIVATE KEY-----') {
      inKey = true
      inCert = false
      key.push(line)
    } else if (line === '-----END PRIVATE KEY-----') {
      inKey = false
      key.push(line)
    } else if (line === '-----BEGIN CERTIFICATE-----') {
      inCert = true
      inKey = false
      cert.push(line)
    } else if (line === '-----END CERTIFICATE-----') {
      inCert = false
      cert.push(line)
    } else if (inKey) {
      key.push(line)
    } else if (inCert) {
      cert.push(line)
    }
  })
  return { key, cert }
}

const genSelfSigned = async () => {
  if (!requireSni()) return
  loading.value = true
  const msg = await HttpUtils.get('api/keypairs', { k: 'tls', o: inTls.value.server_name })
  loading.value = false
  // A failure is success:false, already shown by HttpUtils; success has lines.
  if (msg.success) {
    inTls.value.key_path = undefined
    inTls.value.certificate_path = undefined
    const { key, cert } = splitPem(msg.obj)
    inTls.value.key = key
    inTls.value.certificate = cert
  }
}

const genClientCert = async () => {
  loading.value = true
  const msg = await HttpUtils.get('api/keypairs', { k: 'tls-client', o: tlsData.value.name || 'client' })
  loading.value = false
  if (!msg.success) return
  const { key, cert } = splitPem(msg.obj ?? [])
  if (key.length === 0 || cert.length === 0) {
    push.error({ message: t('failed') + ': ' + msg.obj })
    return
  }
  delete outTls.value.client_certificate_path
  delete outTls.value.client_key_path
  outTls.value.client_certificate = cert
  outTls.value.client_key = key
}

const genRealityKey = async () => {
  loading.value = true
  const msg = await HttpUtils.get('api/keypairs', { k: 'reality' })
  loading.value = false
  if (msg.success) {
    msg.obj.forEach((line: string) => {
      if (inTls.value.reality && outTls.value.reality) {
        if (line.startsWith('PrivateKey')) {
          inTls.value.reality.private_key = line.substring(12)
        }
        if (line.startsWith('PublicKey')) {
          outTls.value.reality.public_key = line.substring(11)
        }
      }
    })
  }
}


async function generateReality() {
  if (loading.value) return

  // Keep the remaining TLS settings rather than rebuilding
  // both template objects from scratch.
  inTls.value.reality ??= {
    enabled: true,
    handshake: { server_port: 443 },
    short_id: RandomUtil.randomShortId()
  }

  outTls.value.reality ??= { enabled: true }

  await genRealityKey()
}
const saveChanges = async () => {
  if (!props.visible || loading.value ||
      schemaLoading.value || !serverSchema.value ||
      !clientSchema.value) return
  // The SNI goes into every share link and subscription. A pasted name keeps
  // its stray spaces, which the generated certificate does not have (the panel
  // trims before issuing), and a blank one -- the field switched on and left
  // empty, as requireSni does -- became sni= / servername: "". Send it trimmed,
  // or not at all. A copy, so a refused save leaves the form as the operator
  // left it: deleting the key would take the SNI field off screen. The panel
  // does the same on its side for every other writer.
  const data = JSON.parse(JSON.stringify(tlsData.value))
  const sni = data.server?.server_name?.trim()
  if (sni) data.server.server_name = sni
  else if (data.server) delete data.server.server_name
  loading.value = true
  const success = await Data().save('tls', tlsData.value.id > 0 ? 'edit' : 'new', data)
  if (success) emit('close')
  loading.value = false
}


</script>
