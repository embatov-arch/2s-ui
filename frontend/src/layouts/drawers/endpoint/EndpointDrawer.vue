<template>
  <MDrawer
    :open="visible"
    icon="endpoint"
    :color="endpoint.type === 'tailscale' ? 'var(--violet)' : 'var(--cyan)'"
    :title="isNew ? $t('ui.epNew') : endpoint.tag"
    :sub="isNew ? $t('ui.epSub') : endpoint.type"
    :save-label="isNew ? $t('ui.create') : $t('actions.save')"
    :width="500"
    :loading="loading || schemaLoading"
    @close="$emit('close')"
    @save="saveChanges"
  >
    <MHint v-if="!schema && !schemaLoading">{{ $t('coreSchema.unavailable') }}</MHint>
    <template v-if="schema">
    <Field :label="$t('ui.protocolType')">
      <Select class="mono" v-model="endpointType" :disabled="!isNew">
        <option v-if="!endpointTypes.includes(endpoint.type)" :value="endpoint.type" disabled>{{ endpoint.type }}</option>
        <option v-for="type in endpointTypes" :key="type" :value="type">{{ typeTitle(type) }}</option>
      </Select>
    </Field>

    <Field :label="$t('objects.tag')">
      <input class="input mono" v-model="endpoint.tag" />
    </Field>

    <template v-if="design?.listen">
      <Listen :data="endpoint" :in-tags="inTags" />
      <hr class="form-divider" />
    </template>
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
    <TailscaleVue v-if="endpoint.type == epTypes.Tailscale" :data="endpoint" />
    <OpenConnect v-if="endpoint.type == epTypes.OpenConnect" :data="endpoint" />
    <OpenVpn v-if="isOpenVpn" :data="endpoint" />
    <CoreExtraField v-for="extra in design?.primary ?? []" :key="endpoint.type + extra.field.path" :data="endpoint" :field="extra" @dirty="setDirty(extra.field.path, $event)" />
    <EndpointTls v-if="design?.tls" :endpoint="endpoint" :tls-configs="tlsConfigs" />
    <QuicFields v-if="design?.quic" :data="endpoint" quic />
    <UdpNat v-if="design?.udpNat" :data="endpoint" />
    <Dial v-if="design?.dialVisible" :dial="endpoint" />
    <Users v-if="hasUser" :clients="clients" :data="initUsers" />
    <details v-if="design?.extraFields.length" style="margin-top: 16px;">
      <summary>{{ $t('coreSchema.additional') }}</summary>
      <CoreExtraField v-for="extra in design.extraFields" :key="endpoint.type + extra.field.path" :data="endpoint" :field="extra" @dirty="setDirty(extra.field.path, $event)" />
    </details>
    </template>
  </MDrawer>
</template>

<script lang="ts" setup>
import { provide as provideProtocolEditor } from 'vue'
import { useNativeEditor } from '@/core-schema/inbound-fields'
import CoreExtraField from '@/core-schema/CoreExtraField.vue'
import { endpointPresentation } from '@/core-schema/common-design.mjs'
import MHint from '@/components/ui/MHint.vue'
import Select from '@/components/ui/Select.vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { push } from 'notivue'
import Users from '@/components/forms/in/Users.vue'
import { InitUsers, bindableClients, initUsersIncomplete, resolveInitUsers } from '@/types/clients'
import Data from '@/store/modules/data'
import HttpUtils from '@/plugins/httputil'
import RandomUtil from '@/plugins/randomUtil'
import { EpTypes, Endpoint, createEndpoint } from '@/types/endpoints'
import MDrawer from '@/components/ui/MDrawer.vue'
import Field from '@/components/ui/Field.vue'
import Listen from '@/components/forms/out/Listen.vue'
import QuicFields from '@/components/forms/out/QuicFields.vue'
import UdpNat from '@/components/forms/out/UdpNat.vue'
import Dial from '@/components/forms/out/Dial.vue'
import Wireguard from '@/components/forms/out/protocols/Wireguard.vue'
import Warp from '@/components/forms/out/protocols/Warp.vue'
import TailscaleVue from '@/components/forms/out/protocols/Tailscale.vue'
import OpenConnect from '@/components/forms/out/protocols/OpenConnect.vue'
import OpenVpn from '@/components/forms/out/protocols/OpenVpn.vue'
import EndpointTls from '@/components/forms/out/tls/EndpointTls.vue'

provideProtocolEditor('protocol-editor', true)

const props = defineProps<{
  visible: boolean
  id: number
  data: string
  tags?: string[]
  tlsConfigs?: any[]
}>()
const emit = defineEmits<{ close: [] }>()

const epTypes = EpTypes

const isOpenVpn = computed((): boolean =>
  [EpTypes.OpenVPNClient, EpTypes.OpenVPNServer].includes(endpoint.value.type))
const endpoint = ref<Endpoint>(createEndpoint('wireguard', { tag: '' }))
const normalize = (value: any) => value.type === EpTypes.Warp ? {...value,type: 'wireguard'} : value
const { schema, schemaLoading, protocols, access, validType, dirty, setDirty } = useNativeEditor('endpoint', endpoint, () => props.visible, normalize)
const typeTitle = (type: string) => Object.entries(epTypes).find(([,value]) => value === type)?.[0] ?? type
const endpointTypes = computed(() => protocols.value.includes('wireguard') ? [...protocols.value, EpTypes.Warp] : protocols.value)
const dialFields = 'detour bind_interface inet4_bind_address inet6_bind_address bind_address_no_port routing_mark reuse_addr connect_timeout udp_fragment domain_resolver tcp_fast_open tcp_multi_path disable_tcp_keep_alive tcp_keep_alive tcp_keep_alive_interval'.split(' ')
const widgetFields: Record<string,string> = {"wireguard": "private_key udp_timeout workers mtu system peers listen_port name address udp_mapping udp_filtering udp_nat_max", "warp": "private_key udp_timeout workers mtu system peers listen_port name address", "tailscale": "auth_key control_url hostname state_directory exit_node relay_server_port system_interface system_interface_name system_interface_mtu listen_port ephemeral accept_routes exit_node_allow_lan_access advertise_exit_node advertise_routes relay_server_static_endpoints advertise_tags taildrop_directory ssh_server udp_timeout", "openconnect": "server flavor mtu username password auth_group cookie name system no_udp udp_timeout ipv6_disabled allow_insecure_crypto", "openvpn-client": "server server_port mode cipher data_ciphers data_ciphers_fallback network address static_key static_key_path mtu username password name auth key_direction system", "openvpn-server": "mode cipher data_ciphers data_ciphers_fallback network address static_key static_key_path mtu max_clients duplicate_cn system name auth key_direction"}
const design = computed(() => schema.value ? endpointPresentation(schema.value, normalize(endpoint.value), (widgetFields[endpoint.value.type] ?? '').split(' '), dialFields) : undefined)
const inTags = computed((): string[] => (Data().inbounds ?? []).filter((i: any) => i.node_id == null && i.enable !== false).map((i: any) => i.tag))

const loading = ref(false)

const isNew = computed(() => props.id === 0)
const { t } = useI18n({ useScope: 'global' })
const initUsers = ref<InitUsers>({ model: 'none', values: [] })
const clients = computed(() => bindableClients(Data().clients ?? []))
const hasUser = computed(() => isNew.value && ((access.value?.has('users') && endpoint.value.mode !== 'static_key') || (endpoint.value.type === EpTypes.Wireguard && endpoint.value.listen_port > 0)))

const updateData = async (id: number) => {
  initUsers.value = { model: 'none', values: [] }
  if (id > 0) {
    const newData = JSON.parse(props.data)
    endpoint.value = createEndpoint(newData.type, newData)
  } else {
    endpoint.value.type = 'wireguard'
    endpoint.value.listen_port = RandomUtil.randomIntRange(10000, 60000)
    await changeType()
  }
}

const changeType = async () => {
  // Tag change only in add endpoint
  const tag = endpoint.value.type + '-' + RandomUtil.randomSeq(3)

  // Use previous data. The TLS reference is kept only when the type being
  // switched to can still use one, so it does not linger as a dead column.
  const keepTls = access.value?.has('tls') ? endpoint.value.tls_id : undefined
  let prevConfig: Record<string,any> = { tag: tag }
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
  // Carry the selected TLS config across only while the new type can use one.
  if (keepTls != undefined) (<any>endpoint.value).tls_id = keepTls
}

const endpointType = computed({
  get: () => endpoint.value.type,
  set: (v: string | number) => {
    if (!endpointTypes.value.includes(String(v))) return
    dirty.value.clear()
    endpoint.value.type = String(v)
    changeType()
  },
})

const saveChanges = async () => {
  if (!props.visible || !validType() || dirty.value.size) return

  // check duplicate tag
  const isDuplicatedTag = Data().checkTag('endpoint', endpoint.value.id, endpoint.value.tag)
  if (isDuplicatedTag) return

  // save data
  loading.value = true
  if (hasUser.value && initUsersIncomplete(initUsers.value)) { push.error({message:t('error.pickClients')}); loading.value=false; return }
  const ids = hasUser.value ? resolveInitUsers(clients.value, initUsers.value) : []
  const success = await Data().save('endpoints', props.id == 0 ? 'new' : 'edit', endpoint.value, ids)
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

watch(() => props.visible, (v) => {
  if (v) updateData(props.id)
})
</script>
