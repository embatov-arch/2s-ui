<template>
  <DnsServerDrawer
    :open="dnsDrawer.open"
    :index="dnsDrawer.index"
    :data="dnsDrawer.data"
    :ts-tags="tsTags"
    :rslvd-tags="rslvdTags"
    :ocv-tags="ocvTags"
    @close="dnsDrawer.open = false"
    @save="saveDnsDrawer"
  />
  <NativeRuleDrawer
    section="dns_rule"
    :open="dnsRuleDrawer.open"
    :index="dnsRuleDrawer.index"
    :data="dnsRuleDrawer.data"
    @close="dnsRuleDrawer.open = false"
    @save="saveDnsRuleDrawer"
  />

  <!-- delete confirmation -->
  <DeleteConfirm :open="del.open" @close="del.open = false" @confirm="confirmDelete" />

  <div class="page-stack-lg fade-up">
    <!-- ===================== toolbar ===================== -->
    <div v-if="!failed" class="toolbar" style="justify-content: center;">
      <Btn variant="primary" sm @click="showDnsDrawer(-1)">
        <Ico name="plus" :size="15" /> {{ $t('ui.addDnsServer') }}
      </Btn>
      <Btn variant="primary" sm @click="showDnsRuleDrawer(-1)">
        <Ico name="plus" :size="15" /> {{ $t('ui.addDnsRule') }}
      </Btn>
      <Btn :variant="unchanged ? 'ghost' : 'primary'" sm :loading="loading" :disabled="unchanged" @click="saveConfig">
        <Ico name="check" :size="15" /> {{ $t('actions.save') }}
      </Btn>
    </div>

    <!-- No config arrived: say why instead of leaving a blank page under a
         spinning save button. -->
    <div v-if="failed" style="padding: 24px 0;">
      <EmptyState icon="link" :title="$t('ws.offlineTitle')" :desc="$t('ws.offlineDesc')" />
    </div>

    <template v-if="ready">

      <div>
        <SectionLabel>{{ $t('ui.basics') }}</SectionLabel>
        <div class="card" style="padding:18px;margin-top:10px">
          <SchemaField
            v-if="nativeSchema"
            :root="nativeSchema"
            :node="nativeSchema"
            v-model="dns"
            :hidden="['servers', 'rules']"
            :primary="nativePrimary"
            :references="nativeReferences"
          />
          <p v-else>
            {{ $t(nativeLoading
              ? 'outSchema.loading'
              : 'outSchema.unavailable') }}
          </p>
        </div>
      </div>

      <!-- ===================== dns servers ===================== -->
      <div>
        <SectionLabel>{{ $t('ui.dnsServers') }}</SectionLabel>
        <div class="entity-grid" style="margin-top: 10px;">
          <EntityCard
            v-for="(item, index) in dnsServers"
            :key="index"
            :title="item.tag"
            :type="item.type"
            :color="dnsColor(item.type)"
            icon="dns"
            :rows="[
              { k: $t('dns.server'), v: item.server ?? $t('ui.none'), mono: !!item.server },
              { k: $t('in.port'), v: item.server_port ?? $t('ui.none'), mono: !!item.server_port },
              {
                k: $t('objects.tls'),
                v: Object.hasOwn(item, 'tls') ? $t(item.tls?.enabled ? 'enable' : 'disable') : $t('ui.none'),
                color: item.tls?.enabled ? 'var(--emerald)' : undefined,
              },
            ]"
          >
            <template #actions>
              <CardBtn icon="edit" :title="$t('actions.edit')" @click="showDnsDrawer(index)" />
              <CardBtn icon="trash" border danger :title="$t('actions.del')" @click="askDelete('server', index)" />
            </template>
          </EntityCard>
        </div>
      </div>

      <!-- ===================== dns rules ===================== -->
      <div>
        <SectionLabel>{{ $t('ui.dnsRules') }}</SectionLabel>
        <div class="entity-grid" style="margin-top: 10px;">
          <div
            v-for="(item, index) in dnsRules"
            :key="index"
            style="display: flex;"
            draggable="true"
            @dragstart="onDragStart(index)"
            @dragover.prevent
            @drop="onDrop(index)"
          >
            <RuleCard
              style="flex: 1;"
              :n="index + 1"
              :logical="item.type === 'logical'"
              :mode="item.mode"
              :action="item.action"
              :target-key="$t('dns.server')"
              :target="item.server"
              :rules="matcherCount(item)"
              :invert="item.invert ?? false"
            >
              <template #actions>
                <CardBtn icon="edit" :title="$t('actions.edit')" @click="showDnsRuleDrawer(index)" />
                <button type="button" class="mv-btn" :disabled="index === 0" @click="moveRule(index, -1)">
                  <Ico name="chevronDown" :size="16" style="transform: rotate(180deg);" />
                </button>
                <button type="button" class="mv-btn" :disabled="index === dnsRules.length - 1" @click="moveRule(index, 1)">
                  <Ico name="chevronDown" :size="16" />
                </button>
                <CardBtn icon="trash" border danger :title="$t('actions.del')" @click="askDelete('rule', index)" />
              </template>
            </RuleCard>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script lang="ts" setup>

import SchemaField from '@/layouts/drawers/outbound/SchemaField.vue'
import { type Schema, resolve } from '@/layouts/drawers/outbound/schema'
import HttpUtils from '@/plugins/httputil'

import { computed, onBeforeMount, ref, watch } from 'vue'
import Data from '@/store/modules/data'
import DnsServerDrawer from '@/layouts/drawers/dns/DnsServerDrawer.vue'
import NativeRuleDrawer from '@/layouts/drawers/outbound/NativeRuleDrawer.vue'
import { Config } from '@/types/config'
import { actionDnsRuleKeys, dnsRule } from '@/types/dns'
import { FindDiff } from '@/plugins/utils'
import { useReorder } from '@/plugins/useReorder'
import { dnsColor } from '@/plugins/colors'
import Btn from '@/components/ui/Btn.vue'
import Ico from '@/components/ui/Ico.vue'
import DeleteConfirm from '@/components/ui/DeleteConfirm.vue'
import SectionLabel from '@/components/ui/SectionLabel.vue'
import EntityCard from '@/components/ui/EntityCard.vue'
import RuleCard from '@/components/ui/RuleCard.vue'
import CardBtn from '@/components/ui/CardBtn.vue'
import EmptyState from '@/components/ui/EmptyState.vue'

const oldConfig = ref(<any>{})
const loading = ref(false)
const ready = ref(false)
const failed = ref(false)

const appConfig = computed((): Config => {
  return <Config>Data().config
})

const init = () => {
  // fix old configs
  if (!appConfig.value.dns) appConfig.value.dns = { servers: [], rules: [] }
  if (!appConfig.value.dns.servers) appConfig.value.dns.servers = []
  if (!appConfig.value.dns.rules) appConfig.value.dns.rules = []

  oldConfig.value = JSON.parse(JSON.stringify(Data().config))
  ready.value = true
  failed.value = false
  loading.value = false
}

onBeforeMount(async () => {
  loading.value = true
  // Never touch the config without real data: the "fix old configs" writes
  // below mutate the live object, so on an empty one they would seed a config
  // that a save then writes over the panel's real one.
  if (!await Data().waitReady()) {
    loading.value = false
    failed.value = true
    return
  }
  init()
})

// waitReady gives up after 15s, but the socket's reconnect backoff can put a
// successful attempt past that. Without this the page keeps claiming it cannot
// load the configuration while the rest of the panel is live again.
watch(() => Data().lastLoad, (lu) => { if (lu > 0 && failed.value) init() })

const unchanged = computed(() => FindDiff.deepCompare(appConfig.value.dns, oldConfig.value.dns))

const saveConfig = async () => {
  loading.value = true
  const success = await Data().save('config', 'set', appConfig.value)
  if (success) {
    oldConfig.value = JSON.parse(JSON.stringify(Data().config))
  }
  loading.value = false
}

const tsTags = computed((): string[] => {
  return Data().endpoints?.filter((e: any) => e.type == 'tailscale').map((e: any) => e.tag)
})

// OpenConnect and OpenVPN DNS servers name the endpoint whose pushed
// resolvers they use, the same way the tailscale one does.
const ocvTags = computed((): string[] =>
  Data().endpoints?.filter((o: any) => ['openconnect', 'openvpn-client'].includes(o.type))?.map((o: any) => o.tag) ?? [])

const rslvdTags = computed((): string[] => {
  return Data().services?.filter((e: any) => e.type == 'resolved').map((e: any) => e.tag)
})




const dns = computed({
  get: (): any => appConfig.value.dns ?? {},
  set: (value: any) => {
    appConfig.value.dns = value
  }
})


const dnsServers = computed((): any[] => dns.value?.servers ?? [])

const dnsServerTags = computed((): string[] => {
  return dns.value?.servers?.filter((s: any) => s.tag && s.tag != '')?.map((s: any) => s.tag) ?? []
})

const dnsRules = computed((): any[] => dns.value?.rules ?? [])


/* ---------------- dns server / rule drawers ---------------- */
const matcherCount = (item: any): number =>
  item.rules ? item.rules.length : Object.keys(item).filter((r) => !actionDnsRuleKeys.includes(r)).length

const dnsDrawer = ref({ open: false, index: -1, data: '' })
const showDnsDrawer = (index: number) => {
  dnsDrawer.value.index = index
  dnsDrawer.value.data = index == -1 ? '' : JSON.stringify(dns.value.servers[index])
  dnsDrawer.value.open = true
}
const saveDnsDrawer = (data: any) => {
  if (dnsDrawer.value.index == -1) dns.value.servers.push(data)
  else dns.value.servers[dnsDrawer.value.index] = data
  dnsDrawer.value.open = false
}

const dnsRuleDrawer = ref({ open: false, index: -1, data: '' })
const showDnsRuleDrawer = (index: number) => {
  dnsRuleDrawer.value.index = index
  dnsRuleDrawer.value.data = index == -1 ? '' : JSON.stringify(dnsRules.value[index])
  dnsRuleDrawer.value.open = true
}
const saveDnsRuleDrawer = (data: dnsRule) => {
  if (dnsRuleDrawer.value.index == -1) dnsRules.value.push(data)
  else dnsRules.value[dnsRuleDrawer.value.index] = data
  dnsRuleDrawer.value.open = false
}

/* ---------------- delete confirmation ---------------- */
const del = ref<{ open: boolean; kind: 'server' | 'rule'; index: number }>({ open: false, kind: 'server', index: -1 })
const askDelete = (kind: 'server' | 'rule', index: number) => {
  del.value = { open: true, kind, index }
}
const confirmDelete = () => {
  if (del.value.kind === 'server') dns.value.servers.splice(del.value.index, 1)
  else dnsRules.value.splice(del.value.index, 1)
  del.value.open = false
}

/* ---------------- ordering (drag & drop + move buttons) ---------------- */
const { onDragStart, onDrop, move: moveRule } = useReorder(() => dnsRules.value)

const nativeSchema = ref<Schema>()
const nativeLoading = ref(false)

const nativePrimary = computed(() => nativeSchema.value
  ? Object.keys(resolve(
      nativeSchema.value,
      nativeSchema.value
    ).properties ?? {})
  : [])

function nativeTags(items: any): string[] {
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

const nativeReferences = computed(() => ({
  outbound: Data().outboundTags ?? [],
  inbound: Data().inboundTags ?? [],
  dns_server: nativeTags(Data().config?.dns?.servers),
  endpoint: nativeTags(Data().endpoints),
  service: nativeTags(Data().services),
  rule_set: nativeTags(Data().config?.route?.rule_set),
  http_client: nativeTags(Data().config?.http_clients),
  network_namespace:
    nativeTags(Data().config?.network_namespaces),
  auth_user: Data().clients.map((client: any) => client.name)
}))

watch(ready, async value => {
  if (!value || nativeSchema.value || nativeLoading.value) return

  nativeLoading.value = true

  try {
    const result = await HttpUtils.get(
      'api/configSchema?section=dns'
    )
    if (result.success && result.obj)
      nativeSchema.value = result.obj
  } finally {
    nativeLoading.value = false
  }
}, { immediate: true })

</script>
