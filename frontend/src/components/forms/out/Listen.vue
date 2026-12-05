<template>
  <div style="margin-bottom: 15px;">
    <div style="display: flex; align-items: center; gap: 10px; margin-bottom: 12px;">
      <SectionLabel>{{ $t('objects.listen') }}</SectionLabel>
      <div style="flex: 1;" />
      <Pop :min-width="210" direction="down">
        <template #trigger="{ toggle }">
          <Btn variant="subtle" sm @click="toggle">{{ $t('listen.options') }}</Btn>
        </template>
        <div style="display: flex; flex-direction: column; gap: 2px; padding: 4px;">
          <div class="pop-item"><SwitchLabel v-if="coreHas('detour')" v-model="optionDetour" :label="$t('listen.detour')" /></div>
          <div v-if="coreHas('tcp_fast_open') || coreHas('tcp_multi_path')" class="pop-item"><SwitchLabel v-model="optionTCP" :label="$t('listen.tcpOptions')" /></div>
          <div v-if="coreHas('udp_fragment') || coreHas('udp_timeout')" class="pop-item"><SwitchLabel v-model="optionUDP" :label="$t('listen.udpOptions')" /></div>
          <div v-if="coreHas('disable_tcp_keep_alive') || coreHas('tcp_keep_alive') || coreHas('tcp_keep_alive_interval')" class="pop-item"><SwitchLabel v-model="optionTcpKeepAlive" :label="$t('listen.tcpKeepAlive')" /></div>
          <div v-if="hasNativeFields && coreHas('bind_interface')" class="pop-item"><SwitchLabel v-model="optionBindInterface" :label="$t('dial.bindIf')" /></div>
          <div v-if="hasNativeFields && coreHas('reuse_addr')" class="pop-item"><SwitchLabel v-model="reuseListenerAddress" :label="$t('dial.reuseAddr')" /></div>
          <div v-if="proxyProtocol || optionProxyProtocol" class="pop-item"><SwitchLabel v-model="optionProxyProtocol" :label="$t('listen.proxyProtocol')" /></div>
        </div>
      </Pop>
    </div>

    <div class="grid2">
      <Field v-if="coreHas('listen')" :label="$t('in.addr')">
        <input class="input mono" required v-model="data.listen" />
      </Field>
      <Field v-if="coreHas('listen_port')" :label="$t('in.port')">
        <input class="input mono" type="number" min="1" max="65535" required v-model.number="data.listen_port" />
      </Field>
      <Field v-if="hasNativeFields && coreHas('bind_interface') && optionBindInterface" :label="$t('dial.bindIf')">
        <input class="input mono" v-model="data.bind_interface" required />
      </Field>
      <Field v-if="(optionDetour) && coreHas('detour')" :label="$t('listen.detourText')">
        <Select v-model="data.detour">
          <option v-for="tag in inTags" :key="tag" :value="tag">{{ tag }}</option>
        </Select>
      </Field>
      <Field v-if="(optionUDP) && coreHas('udp_timeout')" :label="'UDP NAT expiration (' + $t('date.m') + ')'">
        <input class="input mono" type="number" min="1" v-model.number="udpTimeout" />
      </Field>
    </div>

    <MHint v-if="proxyProtocol && optionProxyProtocol" style="margin-bottom: 14px;">{{ $t('listen.proxyProtocolHint') }}</MHint>
    <!-- A relay on this host is refused a PROXY-enabled inbound's port by any
         name (core/proxyheader): on a port clients use, that is all their
         traffic to it through such a relay. -->
    <MHint v-if="proxyProtocol && optionProxyProtocol && CommonPorts.includes(Number(d().listen_port))" style="margin-bottom: 14px;">{{ $t('listen.proxyProtocolCommonPort', { port: d().listen_port }) }}</MHint>

    <div v-if="optionTCP || optionUDP" style="display: flex; gap: 20px; flex-wrap: wrap; margin-bottom: 14px;">
      <SwitchLabel v-if="(optionTCP) && coreHas('tcp_fast_open')" v-model="tcpFastOpen" label="TCP Fast Open" />
      <SwitchLabel v-if="(optionTCP) && coreHas('tcp_multi_path')" v-model="tcpMultiPath" label="TCP Multi Path" />
      <SwitchLabel v-if="(optionUDP) && coreHas('udp_fragment')" v-model="udpFragment" label="UDP Fragment" />
    </div>

    <template v-if="optionTcpKeepAlive">
      <div style="margin-bottom: 12px;">
        <SwitchLabel v-if="coreHas('disable_tcp_keep_alive')" v-model="disableTcpKeepAlive" :label="$t('listen.disableTcpKeepAlive')" />
      </div>
      <div class="grid2">
        <Field v-if="coreHas('tcp_keep_alive')" :label="$t('listen.tcpKeepAlive')">
          <input class="input mono" v-model="data.tcp_keep_alive" />
        </Field>
        <Field v-if="coreHas('tcp_keep_alive_interval')" :label="$t('listen.tcpKeepAliveInterval')">
          <input class="input mono" v-model="data.tcp_keep_alive_interval" />
        </Field>
      </div>
    </template>
  </div>
</template>

<script lang="ts" setup>
import { useInboundFields } from '@/core-schema/inbound-fields'
import Select from '@/components/ui/Select.vue'
import { computed } from 'vue'
import Field from '@/components/ui/Field.vue'
import Btn from '@/components/ui/Btn.vue'
import Pop from '@/components/ui/Pop.vue'
import SwitchLabel from '@/components/ui/SwitchLabel.vue'
import SectionLabel from '@/components/ui/SectionLabel.vue'
import MHint from '@/components/ui/MHint.vue'
import { optionField, valueField } from '@/plugins/formField'

// proxyProtocol: whether this inbound can read a PROXY header at all
// (ProxyProtocolTypes, and not over the QUIC transport). The switch is not
// offered otherwise -- except to turn it off where it is already on, which
// the save would refuse.
const props = defineProps<{ data: any; inTags?: string[]; proxyProtocol?: boolean }>()
const { coreHas, hasNativeFields } = useInboundFields(() => props.data)
// Ports clients ask for all the time -- the web's, and the ones Cloudflare
// proxies -- which a PROXY-enabled inbound should leave to its front.
const CommonPorts = [80, 443, 8080, 8443, 8880, 2052, 2053, 2082, 2083, 2086, 2087, 2095, 2096]

const d = () => props.data
const optionBindInterface = optionField(d, 'bind_interface', () => '', 'delete')
const reuseListenerAddress = computed({
  get: () => props.data.reuse_addr === true,
  set: (v: boolean) => { if (v) props.data.reuse_addr = true; else delete props.data.reuse_addr },
})

const udpTimeout = computed({
  get: () => props.data.udp_timeout ? parseInt(props.data.udp_timeout.replace('m', '')) : 5,
  set: (v: number) => { props.data.udp_timeout = v > 0 ? v + 'm' : '5m' },
})
const tcpFastOpen = valueField(d, 'tcp_fast_open', false)
const tcpMultiPath = valueField(d, 'tcp_multi_path', false)
const udpFragment = valueField(d, 'udp_fragment', false)
const disableTcpKeepAlive = valueField(d, 'disable_tcp_keep_alive', false)

const optionTCP = computed({
  get: (): boolean =>
    ['tcp_fast_open', 'tcp_multi_path'].filter(coreHas).every(k => props.data[k] !== undefined),
  set: (v: boolean) => {
    if (coreHas('tcp_fast_open')) props.data.tcp_fast_open = v ? false : undefined
    if (coreHas('tcp_multi_path')) props.data.tcp_multi_path = v ? false : undefined
  },
})
const optionUDP = computed({
  get: (): boolean =>
    ['udp_fragment', 'udp_timeout'].filter(coreHas).every(k => props.data[k] !== undefined),
  set: (v: boolean) => {
    if (coreHas('udp_fragment')) props.data.udp_fragment = v ? false : undefined
    if (coreHas('udp_timeout')) props.data.udp_timeout = v ? '5m' : undefined
  },
})
const optionDetour = computed({
  get: (): boolean => props.data.detour != undefined,
  set: (v: boolean) => { props.data.detour = v ? (props.inTags ?? [])[0] ?? '' : undefined },
})
// Present only while on: sing-box's own listener refuses the field outright,
// and only the panel's copies of these protocols take it back out (#260).
const optionProxyProtocol = computed({
  get: (): boolean => props.data.proxy_protocol == true,
  set: (v: boolean) => {
    if (v) props.data.proxy_protocol = true
    else delete props.data.proxy_protocol
  },
})
const optionTcpKeepAlive = computed({
  get: (): boolean =>
    props.data.disable_tcp_keep_alive != undefined ||
    props.data.tcp_keep_alive != undefined ||
    props.data.tcp_keep_alive_interval != undefined,
  set: (v: boolean) => {
    if (v) {
      if (coreHas('tcp_keep_alive')) props.data.tcp_keep_alive = '5m'
      if (coreHas('tcp_keep_alive_interval')) props.data.tcp_keep_alive_interval = '75s'
    } else {
      if (coreHas('disable_tcp_keep_alive')) delete props.data.disable_tcp_keep_alive
      if (coreHas('tcp_keep_alive')) delete props.data.tcp_keep_alive
      if (coreHas('tcp_keep_alive_interval')) delete props.data.tcp_keep_alive_interval
    }
  },
})
</script>
