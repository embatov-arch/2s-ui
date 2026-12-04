<template>
  <MDrawer
    :open="visible"
    icon="endpoint"
    :color="endpoint.type === 'tailscale' ? 'var(--violet)' : 'var(--cyan)'"
    :title="isNew ? $t('ui.epNew') : endpoint.tag"
    :sub="isNew ? $t('managedEndpoint.subtitle') : endpoint.type"
    :save-label="isNew ? $t('ui.create') : $t('actions.save')"
    :width="500"
    :loading="loading"
    @close="$emit('close')"
    @save="saveChanges"
  >
    <!-- type: switchable only while adding (legacy select was disabled on edit) -->
    <div v-if="isNew" style="margin-bottom: 15px;">
      <Segmented v-model="endpointType" block :options="typeOptions" />
    </div>
    <Field v-else :label="$t('type')">
      <Select v-model="endpoint.type" disabled>
        <option :value="endpoint.type">{{ endpoint.type }}</option>
      </Select>
    </Field>

    <Field :label="$t('objects.tag')">
      <input class="input mono" v-model="endpoint.tag" />
    </Field>

    <Wireguard
      v-if="endpoint.type == epTypes.Wireguard"
      :data="endpoint"
      @getWgPubKey="getWgPubKey"
      @newWgKey="newWgKey"
      @addPeer="addWgPeer"
      @delPeer="delWgPeer"
      @refreshPeerKey="refreshWgPeerKey"
    />
    <Warp v-if="endpoint.type == epTypes.Warp" :data="endpoint" />

    <Dial
      v-if="endpoint.type === 'wireguard' || endpoint.type === 'warp'"
      :dial="endpoint"
    />

    <template v-else>
      <EndpointTls
        v-if="HasTls.includes(endpoint.type)"
        :endpoint="endpoint"
        :tls-configs="tlsConfigs"
      />

      <p v-if="!nativeSchema">
        {{ $t(loading ? 'outSchema.loading' : 'outSchema.unavailable') }}
      </p>

      <SchemaField
        v-else-if="activeSchema"
        :root="nativeSchema"
        :node="activeSchema"
        v-model="endpoint"
        :hidden="nativeHidden"
        :primary="nativePrimary"
        :references="nativeReferences"
      />
      <p v-else>{{ $t('outSchema.unsupported') }}</p>
      <template v-if="endpoint.type === 'masque-server'">
        <SwitchLabel v-if="!wasManaged" v-model="managed" :label="$t('managedEndpoint.enable')" />
        <template v-if="managed">
          <Field :label="$t('managedEndpoint.publicServer')">
            <input class="input mono" v-model="publicServer" :placeholder="endpoint.tls?.server_name ?? ''" />
          </Field>
          <MHint>{{ $t('managedEndpoint.hint') }}</MHint>
          <Users :clients="clients" :data="initUsers" />
        </template>
      </template>
    </template>
  </MDrawer>
</template>

<script lang="ts" setup>
import Select from '@/components/ui/Select.vue'
import { computed, ref, watch } from 'vue'
import Data from '@/store/modules/data'
import HttpUtils from '@/plugins/httputil'
import RandomUtil from '@/plugins/randomUtil'
import { EpTypes, createEndpoint } from '@/types/endpoints'
import MDrawer from '@/components/ui/MDrawer.vue'
import Field from '@/components/ui/Field.vue'
import Segmented from '@/components/ui/Segmented.vue'
import Dial from '@/components/forms/out/Dial.vue'
import Wireguard from '@/components/forms/out/protocols/Wireguard.vue'
import Warp from '@/components/forms/out/protocols/Warp.vue'
import EndpointTls from '@/components/forms/out/tls/EndpointTls.vue'
import Users from '@/components/forms/in/Users.vue'
import SwitchLabel from '@/components/ui/SwitchLabel.vue'
import MHint from '@/components/ui/MHint.vue'
import { bindableClients, resolveInitUsers, initUsersIncomplete, type InitUsers } from '@/types/clients'
import { push } from 'notivue'
import { useI18n } from 'vue-i18n'


import SchemaField from '../outbound/SchemaField.vue'
import {
  type Schema, catalog, initial, resolve
} from '../outbound/schema'

const props = defineProps<{
  visible: boolean
  id: number
  data: string
  tags?: string[]
  tlsConfigs?: any[]
}>()
const emit = defineEmits<{ close: [] }>()

const epTypes = EpTypes
// Endpoints that terminate or present TLS can reuse a panel TLS config.
const HasTls: string[] = [EpTypes.OpenConnect, EpTypes.OpenVPNClient, EpTypes.OpenVPNServer, "masque-server"]
// openvpn-server listens rather than dials, so it takes no dialer options.

const endpoint = ref<any>(createEndpoint('wireguard', { tag: '' }))
const { t } = useI18n({useScope:'global'})
const managed = ref(false)
const wasManaged = ref(false)
const publicServer = ref('')
const initUsers = ref<InitUsers>({model:'none',values:[]})
const clients = computed(() => bindableClients(Data().clients ?? []))
function loadAccess() {
  const ext = endpoint.value.ext ?? {}
  wasManaged.value = Array.isArray(ext.managed_clients)
  managed.value = wasManaged.value
  publicServer.value = ext.public_server ?? ''
  initUsers.value = {model: ext.managed_clients?.length ? 'client' : 'none', values: (ext.managed_clients ?? []).filter((id:number) => clients.value.some((c:any) => c.id === id))}
}
const loading = ref(false)

const isNew = computed(() => props.id === 0)

const nativeSchema = ref<Schema>()

const nativeTypes = computed<Record<string, Schema[]>>(() =>
  nativeSchema.value ? catalog(nativeSchema.value) : {}
)

const activeSchema = computed<Schema | undefined>(() => {
  const options = nativeTypes.value[endpoint.value.type]
  if (!options?.length) return undefined
  return options.length === 1 ? options[0] : { oneOf: options }
})

const nativeHasTLS = computed(() => {
  if (!nativeSchema.value) return false
  return (nativeTypes.value[endpoint.value.type] ?? []).some(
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
  ...(endpoint.value.tls_id > 0 ? ['tls'] : []),
  ...(endpoint.value.type === 'masque-server' && managed.value ? ['users'] : [])
])

const nativePrimary = [
  'listen', 'listen_port', 'server', 'server_port',
  'username', 'password', 'users', 'address', 'version',
  'network', 'mode', 'tls', 'detour'
]

const typeOptions = computed((): [string | number, string][] =>
  [...new Set([
    ...Object.keys(nativeTypes.value),
    'warp',
    endpoint.value.type
  ])].filter(Boolean).map(type => [
    type,
    Object.entries(EpTypes).find(([, v]) => v === type)?.[0] ?? type
  ])
)

const updateData = async (id: number) => {
  if (id > 0) {
    const newData = JSON.parse(props.data)
    endpoint.value = ['wireguard', 'warp'].includes(newData.type)
      ? createEndpoint(newData.type, newData)
      : newData
    loadAccess()
  } else {
    endpoint.value.type = 'wireguard'
    endpoint.value.listen_port = RandomUtil.randomIntRange(10000, 60000)
    await changeType()
  }
}

const changeType = async () => {
  // Tag change only in add endpoint
  const tag = endpoint.value.type + '-' + RandomUtil.randomSeq(3)


  if (!['wireguard', 'warp'].includes(endpoint.value.type)) {
    const type = endpoint.value.type
    const node = nativeTypes.value[type]?.[0]
    if (!nativeSchema.value || !node) return

    const data = initial(nativeSchema.value, node)
    const fields = resolve(nativeSchema.value, node).properties ?? {}

    if ('listen' in fields) data.listen = '::'
    if ('listen_port' in fields)
      data.listen_port = RandomUtil.randomIntRange(10000, 60000)

    endpoint.value = { ...data, type, tag }
    loadAccess()
    if (type === 'masque-server') {
      endpoint.value.version = [1,2,3]
      managed.value = true
    }
    return
  }

  // Use previous data. The TLS reference is kept only when the type being
  // switched to can still use one, so it does not linger as a dead column.
  const keepTls = HasTls.includes(endpoint.value.type) ? (<any>endpoint.value).tls_id : undefined
  let prevConfig = {}
  switch (endpoint.value.type) {
    case EpTypes.Wireguard: {
      const wgKeys = await genWgKey()
      const randomIPoctet = RandomUtil.randomIntRange(1, 255)
      prevConfig = {
        tag: tag,
        listen_port: endpoint.value.listen_port ?? RandomUtil.randomIntRange(10000, 60000),
        address: ['10.0.0.' + randomIPoctet.toString() + '/32', 'fe80::' + randomIPoctet.toString(16) + '/128'],
        private_key: wgKeys.private_key,
        peers: [],
        ext: {
          public_key: wgKeys.public_key,
          keys: [],
        },
      }
      break
    }
    case EpTypes.Warp:
      prevConfig = { tag: tag }
      break
    case EpTypes.Tailscale:
      prevConfig = { tag: tag }
      break
    case EpTypes.OpenConnect:
    case EpTypes.OpenVPNClient:
      prevConfig = { tag: tag }
      break
    case EpTypes.OpenVPNServer: {
      // `> 0`, not `??`: wireguard's default listen_port is 0, and nullish
      // coalescing would carry that straight through as the listen port.
      const previousPort = (<any>endpoint.value).listen_port
      prevConfig = {
        tag: tag,
        listen: '::',
        listen_port: previousPort > 0 ? previousPort : RandomUtil.randomIntRange(10000, 60000),
      }
      break
    }
  }
  endpoint.value = createEndpoint(endpoint.value.type, prevConfig)
  loadAccess()
  // Carry the selected TLS config across only while the new type can use one.
  if (keepTls != undefined) (<any>endpoint.value).tls_id = keepTls
}

const endpointType = computed({
  get: () => endpoint.value.type,
  set: (v: string | number) => {
    endpoint.value.type = String(v)
    changeType()
  },
})

const saveChanges = async () => {
  if (!props.visible || loading.value) return
  if (!['wireguard', 'warp'].includes(endpoint.value.type)
      && !activeSchema.value) return

  // check duplicate tag
  const isDuplicatedTag = Data().checkTag('endpoint', props.id, endpoint.value.tag)
  if (isDuplicatedTag) return

  // save data
  loading.value = true
  const data = { ...endpoint.value, id: props.id }
  if (data.type === 'masque-server' && managed.value) {
    if (initUsersIncomplete(initUsers.value)) {
      push.error({message:t('error.pickClients')}); loading.value=false; return
    }
    data.ext = {...(data.ext ?? {}), managed_clients: resolveInitUsers(clients.value,initUsers.value), public_server: publicServer.value.trim()}
  }
  const success = await Data().save('endpoints', props.id == 0 ? 'new' : 'edit', data)
  if (success) emit('close')
  loading.value = false
}

const genWgKey = async (): Promise<{ private_key: string; public_key: string }> => {
  loading.value = true
  const msg = await HttpUtils.get('api/keypairs', { k: 'wireguard' })
  loading.value = false
  const result = { private_key: '', public_key: '' }
  if (msg.success) {
    msg.obj.forEach((line: string) => {
      if (line.startsWith('PrivateKey')) {
        result.private_key = line.substring(12)
      }
      if (line.startsWith('PublicKey')) {
        result.public_key = line.substring(11)
      }
    })
  }
  // A failure is already on screen: HttpUtils shows the server's message.
  return result
}

const newWgKey = async () => {
  loading.value = true
  const newKeys = await genWgKey()
  endpoint.value.private_key = newKeys.private_key
  if (!endpoint.value.ext) endpoint.value.ext = { keys: [] }
  endpoint.value.ext.public_key = newKeys.public_key
  loading.value = false
}

const getWgPubKey = async (private_key: string) => {
  if (!endpoint.value.ext) endpoint.value.ext = { keys: [] }
  loading.value = true
  const msg = await HttpUtils.get('api/keypairs', { k: 'wireguard', o: private_key })
  if (msg.success) {
    endpoint.value.ext.public_key = msg.obj[0]
  }
  loading.value = false
}

const addWgPeer = async () => {
  if (endpoint.value.type != EpTypes.Wireguard) return
  loading.value = true
  const newKeys = await genWgKey()
  if (!endpoint.value.ext) endpoint.value.ext = { keys: [] }
  endpoint.value.ext.keys.push(newKeys)
  endpoint.value.peers.push({
    public_key: newKeys.public_key,
    allowed_ips: [findFreeIP()],
  })
  loading.value = false
}

const findFreeIP = (): string => {
  const peerAllowedIPs = endpoint.value.peers.map((peer: any) => peer.allowed_ips).flat()
  for (let i = 2; i < 255; i++) {
    const newIP = '10.0.1.' + i.toString() + '/32'
    if (!peerAllowedIPs.includes(newIP)) return newIP
  }
  return '0.0.0.0/0'
}

const delWgPeer = (index: number) => {
  if (endpoint.value.type != EpTypes.Wireguard) return
  endpoint.value.ext.keys = endpoint.value.ext.keys.filter(
    (key: any) => key.public_key != endpoint.value.peers[index].public_key)
  endpoint.value.peers.splice(index, 1)
}

const refreshWgPeerKey = async (index: number) => {
  loading.value = true
  const newKeys = await genWgKey()
  if (!endpoint.value.ext) endpoint.value.ext = { keys: [] }
  const indexKeys = endpoint.value.ext.keys.findIndex(
    (key: any) => key.public_key == endpoint.value.peers[index].public_key)
  endpoint.value.ext.keys[indexKeys == -1 ? endpoint.value.ext.keys.length : indexKeys] = newKeys
  endpoint.value.peers[index].public_key = newKeys.public_key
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
    const result = await HttpUtils.get(
      'api/configSchema?section=endpoint'
    )

    if (current !== session) return

    if (result.success && result.obj)
      nativeSchema.value = result.obj

    await updateData(props.id)
  } finally {
    if (current === session) loading.value = false
  }
}, { immediate: true })
</script>
