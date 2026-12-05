<template>
  <MDrawer
    :open="visible"
    icon="outbound"
    :color="outColor(outbound.type)"
    :title="isNew ? $t('ui.outNew') : outbound.tag"
    :sub="isNew ? $t('ui.outSub') : subTitle"
    :save-label="isNew ? $t('ui.create') : $t('actions.save')"
    :width="500"
    :loading="loading || schemaLoading"
    @close="$emit('close')"
    @save="saveChanges"
  >
    <MHint v-if="!schema && !schemaLoading">{{ $t('coreSchema.unavailable') }}</MHint>
    <template v-if="schema">
    <Tabs v-model="tab" :tabs="tabs" />

    <!-- ===================== basics ===================== -->
    <div v-if="tab === 'basics'">
      <div class="grid2">
        <Field :label="$t('type')">
          <Select v-model="outboundType">
            <option v-if="!protocols.includes(outbound.type)" :value="outbound.type" disabled>{{ outbound.type }}</option>
            <option v-for="value in protocols" :key="value" :value="value">{{ typeTitle(value) }}</option>
          </Select>
        </Field>
        <Field :label="$t('objects.tag')">
          <input class="input mono" v-model="outbound.tag" />
        </Field>
      </div>

      <div v-if="(coreHas('server') || coreHas('server_port')) && !usesRealm" class="grid2">
        <Field v-if="coreHas('server')" :label="$t('out.addr')">
          <input class="input mono" v-model="outbound.server" />
        </Field>
        <Field v-if="coreHas('server_port')" :label="$t('out.port')">
          <input class="input mono" type="number" min="0" v-model.number="outbound.server_port" />
        </Field>
      </div>

      <Direct v-if="outbound.type == outTypes.Direct" :data="outbound" />
      <Socks v-if="outbound.type == outTypes.SOCKS" :data="outbound" />
      <Http v-if="outbound.type == outTypes.HTTP" :data="outbound" />
      <Shadowsocks v-if="outbound.type == outTypes.Shadowsocks" :data="outbound" />
      <Snell v-if="outbound.type == outTypes.Snell" direction="out" :data="outbound" />
      <Bridge v-if="outbound.type == outTypes.Bridge" direction="out" :data="outbound" />
      <Vmess v-if="outbound.type == outTypes.VMess" :data="outbound" />
      <Trojan v-if="outbound.type == outTypes.Trojan" :data="outbound" />
      <Hysteria v-if="outbound.type == outTypes.Hysteria" :data="outbound" />
      <Naive v-if="outbound.type == outTypes.Naive" :data="outbound" />
      <ShadowTls v-if="outbound.type == outTypes.ShadowTLS" :data="outbound" />
      <Vless v-if="outbound.type == outTypes.VLESS" :data="outbound" />
      <Tuic v-if="outbound.type == outTypes.TUIC" :data="outbound" />
      <Hysteria2 v-if="outbound.type == outTypes.Hysteria2" :data="outbound" />
      <AnyTls v-if="outbound.type == outTypes.AnyTls" :data="outbound" />
      <Tor v-if="outbound.type == outTypes.Tor" :data="outbound" />
      <Ssh v-if="outbound.type == outTypes.SSH" :data="outbound" />
      <Selector v-if="outbound.type == outTypes.Selector" :data="outbound" :tags="tags" />
      <UrlTest v-if="outbound.type == outTypes.URLTest" :data="outbound" :tags="tags" />

      <Transport v-if="transportTypes.length" :data="outbound" :available-types="transportTypes" />
      <OutTLS v-if="coreHas('tls')" :outbound="outbound" />
      <Multiplex v-if="coreHas('multiplex')" :data="outbound" />
      <Dial v-if="dialVisible" :dial="outbound" />
      <details v-if="extraFields.length" style="margin-top: 16px;">
        <summary>{{ $t('coreSchema.additional') }}</summary>
        <CoreExtraField v-for="extra in extraFields" :key="outbound.type + extra.field.path" :data="outbound" :field="extra" @dirty="setDirty(extra.field.path, $event)" />
      </details>
    </div>

    <!-- ===================== external link ===================== -->
    <div v-else>
      <Field :label="$t('client.external')">
        <input class="input mono" dir="ltr" v-model="link" />
      </Field>
      <div style="display: flex; justify-content: center; margin-bottom: 15px;">
        <Btn variant="primary" :loading="loading" @click="linkConvert">{{ $t('submit') }}</Btn>
      </div>
    </div>
    </template>
  </MDrawer>
</template>

<script lang="ts" setup>
import { provide as provideProtocolEditor } from 'vue'
import { useNativeEditor } from '@/core-schema/inbound-fields'
import CoreExtraField from '@/core-schema/CoreExtraField.vue'
import { nativeExtraFields } from '@/core-schema/common-design.mjs'
import MHint from '@/components/ui/MHint.vue'
import Select from '@/components/ui/Select.vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Data from '@/store/modules/data'
import HttpUtils from '@/plugins/httputil'
import RandomUtil from '@/plugins/randomUtil'
import { outColor } from '@/plugins/colors'
import { OutTypes, Outbound, createOutbound } from '@/types/outbounds'
import { checkHopInterval } from '@/types/hysteria2'
import { push } from 'notivue'
import MDrawer from '@/components/ui/MDrawer.vue'
import Tabs from '@/components/ui/Tabs.vue'
import Field from '@/components/ui/Field.vue'
import Btn from '@/components/ui/Btn.vue'
import Dial from '@/components/forms/out/Dial.vue'
import Multiplex from '@/components/forms/out/Multiplex.vue'
import Transport from '@/components/forms/out/Transport.vue'
import OutTLS from '@/components/forms/out/OutTLS.vue'
import Direct from '@/components/forms/out/protocols/Direct.vue'
import Socks from '@/components/forms/out/protocols/Socks.vue'
import Snell from '@/components/forms/out/protocols/Snell.vue'
import Bridge from '@/components/forms/out/protocols/Bridge.vue'
import Http from '@/components/forms/out/protocols/Http.vue'
import Shadowsocks from '@/components/forms/out/protocols/Shadowsocks.vue'
import Vmess from '@/components/forms/out/protocols/Vmess.vue'
import Trojan from '@/components/forms/out/protocols/Trojan.vue'
import Hysteria from '@/components/forms/out/protocols/Hysteria.vue'
import Naive from '@/components/forms/out/protocols/Naive.vue'
import ShadowTls from '@/components/forms/out/protocols/OutShadowTls.vue'
import Vless from '@/components/forms/out/protocols/Vless.vue'
import Tuic from '@/components/forms/out/protocols/Tuic.vue'
import Hysteria2 from '@/components/forms/out/protocols/Hysteria2.vue'
import AnyTls from '@/components/forms/out/protocols/AnyTls.vue'
import Tor from '@/components/forms/out/protocols/Tor.vue'
import Ssh from '@/components/forms/out/protocols/Ssh.vue'
import Selector from '@/components/forms/out/protocols/Selector.vue'
import UrlTest from '@/components/forms/out/protocols/UrlTest.vue'

provideProtocolEditor('protocol-editor', true)

const props = defineProps<{
  visible: boolean
  id: number
  data: string
  tags: string[]
}>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n({ useScope: 'global' })

const outTypes = OutTypes

const outbound = ref<Outbound>(createOutbound('direct', { tag: '' }))
const { schema, schemaLoading, protocols, access, coreHas, validType, dirty, setDirty } = useNativeEditor('outbound', outbound, () => props.visible)
const typeTitle = (type: string) => Object.entries(outTypes).find(([,value]) => value === type)?.[0] ?? type
const dialFields = 'detour bind_interface inet4_bind_address inet6_bind_address bind_address_no_port routing_mark reuse_addr connect_timeout udp_fragment domain_resolver tcp_fast_open tcp_multi_path disable_tcp_keep_alive tcp_keep_alive tcp_keep_alive_interval'.split(' ')
const dialVisible = computed(() => dialFields.some(coreHas))
const transportTypes = computed(() => access.value?.types('transport') ?? [])
const widgetFields: Record<string,string> = {"direct": "override_address override_port network", "socks": "version username password network udp_over_tcp", "http": "path username password headers", "shadowsocks": "method password plugin plugin_opts network udp_over_tcp", "snell": "version psk userkey obfs_mode obfs_host mode", "bridge": "interface bridge_name iproute2_table_index iproute2_rule_index", "vmess": "uuid alter_id security packet_encoding global_padding authenticated_length network", "trojan": "password network", "hysteria": "obfs auth_str server_ports hop_interval down_mbps up_mbps down up network idle_timeout keep_alive_period stream_receive_window connection_receive_window max_concurrent_streams initial_packet_size disable_path_mtu_discovery", "naive": "username password quic udp_over_tcp quic_congestion_control insecure_concurrency extra_headers", "shadowtls": "version password", "vless": "uuid flow packet_encoding network", "tuic": "uuid password congestion_control udp_relay_mode udp_over_stream zero_rtt_handshake heartbeat network idle_timeout keep_alive_period stream_receive_window connection_receive_window max_concurrent_streams initial_packet_size disable_path_mtu_discovery", "hysteria2": "password obfs realm down_mbps up_mbps server_ports hop_interval hop_interval_max bbr_profile disable_chrome_parrot network idle_timeout keep_alive_period stream_receive_window connection_receive_window max_concurrent_streams initial_packet_size disable_path_mtu_discovery", "anytls": "password idle_session_check_interval idle_session_timeout min_idle_session", "tor": "executable_path data_directory torrc extra_args", "ssh": "private_key_path private_key private_key_passphrase user password host_key_algorithms client_version host_key cipher", "selector": "outbounds default interrupt_exist_connections", "urltest": "url outbounds interrupt_exist_connections interval tolerance idle_timeout"}
const extraFields = computed(() => nativeExtraFields(access.value, ['type','tag','server','server_port','tls','multiplex', ...(transportTypes.value.length ? ['transport'] : []), ...dialFields, ...(widgetFields[outbound.value.type] ?? '').split(' ')]).filter(f => !['routing_mark','netns','domain_resolver','stun_domain_resolver'].includes(f.key)))

// A hysteria2 outbound pointed at a realm learns the server's current address
// from it, and sing-box refuses the two together. Only that protocol has a
// realm, so the field is enough to recognise the case.
const usesRealm = computed(() => (<any>outbound.value).realm != undefined)
const tab = ref('basics')
const link = ref('')
const loading = ref(false)

const isNew = computed(() => props.id === 0)
const subTitle = computed(() =>
  outbound.value.type + (outbound.value.server ? ' · ' + outbound.value.server : ''))
const tabs = computed((): [string, string][] => [
  ['basics', t('client.basics')],
  ['external', t('client.external')],
])

const updateData = (id: number) => {
  if (id > 0) {
    const newData = JSON.parse(props.data)
    outbound.value = createOutbound(newData.type, newData)
  } else {
    outbound.value = createOutbound('direct', { tag: 'direct-' + RandomUtil.randomSeq(3) })
  }
  tab.value = 'basics'
  link.value = ''
}

// Tag change only in add outbound; keep previous basics (legacy changeType)
const outboundType = computed({
  get: () => outbound.value.type,
  set: (v: string) => {
    if (!protocols.value.includes(v)) return
    dirty.value.clear()
    outbound.value.type = v
    const tag = props.id > 0 ? outbound.value.tag : outbound.value.type + '-' + RandomUtil.randomSeq(3)
    const prevConfig = {
      id: outbound.value.id,
      tag: tag,
      listen: outbound.value.listen,
      listen_port: outbound.value.listen_port,
    }
    outbound.value = createOutbound(outbound.value.type, prevConfig)
  },
})

const saveChanges = async () => {
  if (!props.visible || !validType() || dirty.value.size) return
  // check duplicate tag
  const isDuplicatedTag = Data().checkTag('outbound', props.id, outbound.value.tag)
  if (isDuplicatedTag) return
  const hopError = checkHopInterval(outbound.value)
  if (hopError) {
    push.error({ message: t(hopError) })
    return
  }

  // save data
  loading.value = true
  const success = await Data().save('outbounds', props.id == 0 ? 'new' : 'edit', outbound.value)
  if (success) emit('close')
  loading.value = false
}

const linkConvert = async () => {
  if (link.value.length > 0) {
    loading.value = true
    const msg = await HttpUtils.post('api/linkConvert', { link: link.value })
    loading.value = false
    if (msg.success) {
      dirty.value.clear()
      outbound.value = msg.obj
      if (props.id > 0) outbound.value.id = props.id
      tab.value = 'basics'
      link.value = ''
    }
  }
}

watch(() => props.visible, (v) => {
  if (v) updateData(props.id)
})
</script>
