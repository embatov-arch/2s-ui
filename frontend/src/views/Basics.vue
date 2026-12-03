<template>
  <div class="page-stack fade-up" style="gap: 14px; max-width: 880px;">
    <!-- toolbar -->
    <div v-if="!failed" class="toolbar" style="justify-content: center;">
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
      <p v-if="schemaLoading">{{ $t('outSchema.loading') }}</p>

      <MHint v-else-if="!nativeConfigSchema">
        {{ $t('outSchema.unavailable') }}
      </MHint>

      <template v-else>
        <div
          v-for="section in nativeSections"
          :key="section.key"
          class="card panel"
        >
          <div class="panel-head">{{ $t(section.title) }}</div>
          <div class="panel-body">
            <SchemaField
              :root="nativeConfigSchema"
              :node="section.node"
              :model-value="appConfig[section.key]"
              :primary="section.primary"
              :references="nativeReferences"
              @update:model-value="setNativeSection(section.key, $event)"
            />

            <MHint
              v-if="section.key === 'experimental' && debugListenPublic"
              style="margin-top:12px"
            >
              {{ $t('basic.exp.debugPublic') }}
            </MHint>
          </div>
        </div>
      </template>

      <!-- ================ HTTP clients ================ -->
      <!-- Shared transports for everything sing-box downloads: remote
           rule-sets, the API dashboard, certificate providers. Each is
           referenced by its tag. -->
      <div class="card panel">
        <div class="panel-head">{{ $t('httpClient.title') }}</div>
        <div class="panel-body">
          <div class="toolbar" style="justify-content: flex-start; margin-bottom: 10px;">
            <Btn variant="primary" sm @click="showHttpClient(-1)">
              <Ico name="plus" :size="15" /> {{ $t('actions.add') }}
            </Btn>
          </div>
          <MHint v-if="httpClients.length == 0">{{ $t('httpClient.none') }}</MHint>
          <div v-for="(client, index) in httpClients" :key="client.tag" class="hc-row">
            <span class="mono" style="flex: 1;">{{ client.tag }}</span>
            <span style="color: var(--text-3); font-size: 12px;">{{ versionName(client.version) }}</span>
            <span style="color: var(--text-3); font-size: 12px;">{{ client.detour ?? '-' }}</span>
            <CardBtn icon="edit" :title="$t('actions.edit')" @click="showHttpClient(index)" />
            <CardBtn icon="trash" border danger :title="$t('actions.del')" @click="delHttpClient(index)" />
          </div>
        </div>
      </div>
    </template>
  </div>

  <HttpClientDrawer
    :open="httpClientDrawer.open"
    :index="httpClientDrawer.index"
    :data="httpClientDrawer.data"
    :tags="httpClientTags"
    @close="httpClientDrawer.open = false"
    @save="saveHttpClient"
  />
</template>

<script lang="ts" setup>
import SchemaField from '@/layouts/drawers/outbound/SchemaField.vue'
import { type Schema, resolve } from '@/layouts/drawers/outbound/schema'
import HttpUtils from '@/plugins/httputil'

import { computed, onBeforeMount, ref, watch } from 'vue'
import Data from '@/store/modules/data'
import { Config } from '@/types/config'
import { FindDiff } from '@/plugins/utils'
import Btn from '@/components/ui/Btn.vue'
import Ico from '@/components/ui/Ico.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import MHint from '@/components/ui/MHint.vue'
import CardBtn from '@/components/ui/CardBtn.vue'
import HttpClientDrawer from '@/layouts/drawers/basics/HttpClientDrawer.vue'
import { HttpClient } from '@/types/httpClient'

const oldConfig = ref({})
const loading = ref(false)
const ready = ref(false)
const failed = ref(false)

const appConfig = computed((): Config => {
  return <Config>Data().config
})

// ---------------- HTTP clients ----------------
// They live at the top level of the config, beside log and dns, and are saved
// with the rest of this page rather than on their own.
// Reading must not write: this computed is evaluated during render, after
// init() has snapshotted oldConfig, so seeding the key here would leave the two
// differing by one key and light up the Save button on a page nobody edited.
// The list is created only when something is actually added to it.
const httpClients = computed((): HttpClient[] => {
  const list = (<any>appConfig.value).http_clients
  return Array.isArray(list) ? list : []
})

const httpClientList = (): HttpClient[] => {
  const config = <any>appConfig.value
  if (!Array.isArray(config.http_clients)) config.http_clients = []
  return config.http_clients
}

const httpClientTags = computed((): string[] => httpClients.value.map((c) => c.tag))

const versionNames: Record<string, string> = { 0: 'Auto', 1: 'HTTP/1.1', 2: 'HTTP/2', 3: 'HTTP/3' }
const versionName = (version?: number): string => versionNames[version ?? 0] ?? 'Auto'

const httpClientDrawer = ref({ open: false, index: -1, data: '' })

const showHttpClient = (index: number) => {
  httpClientDrawer.value.index = index
  httpClientDrawer.value.data = index == -1 ? '' : JSON.stringify(httpClients.value[index])
  httpClientDrawer.value.open = true
}

const saveHttpClient = (data: HttpClient) => {
  const list = httpClientList()
  if (httpClientDrawer.value.index == -1) list.push(data)
  else list[httpClientDrawer.value.index] = data
  httpClientDrawer.value.open = false
}

const delHttpClient = (index: number) => { httpClientList().splice(index, 1) }

const init = () => {
  oldConfig.value = JSON.parse(JSON.stringify(Data().config))
  ready.value = true
  failed.value = false
  loading.value = false
}

onBeforeMount(async () => {
  loading.value = true
  // Never render the form without real data: it edits the live config object,
  // so an empty one would let a save wipe the panel's whole configuration.
  // Show the offline notice instead — a bare spinner reads as "still loading"
  // forever, and the usual cause (a proxy not forwarding Upgrade) is something
  // only the operator can fix.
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

const unchanged = computed(() => {
  return FindDiff.deepCompare(appConfig.value, oldConfig.value)
})

const saveConfig = async () => {
  loading.value = true
  const success = await Data().save('config', 'set', appConfig.value)
  if (success) {
    oldConfig.value = JSON.parse(JSON.stringify(Data().config))
  }
  loading.value = false
}


const nativeConfigSchema = ref<Schema>()
const schemaLoading = ref(false)

type SectionKey = 'log' | 'ntp' | 'experimental'

const definitions: {
  key: SectionKey
  title: string
  primary: string[]
}[] = [
  {
    key: 'log',
    title: 'basic.log.title',
    primary: ['level', 'output', 'disabled', 'timestamp']
  },
  {
    key: 'ntp',
    title: 'ui.ntp',
    primary: ['enabled', 'server', 'server_port', 'interval', 'detour']
  },
  {
    key: 'experimental',
    title: 'ui.experimental',
    primary: ['cache_file', 'clash_api', 'v2ray_api', 'debug']
  }
]

const nativeSections = computed(() => {
  const schema = nativeConfigSchema.value
  if (!schema) return []

  const properties = resolve(schema, schema).properties ?? {}

  return definitions.flatMap(section => {
    const node = properties[section.key]

    return node ? [{ ...section, node }] : []
  })
})

function setNativeSection(key: SectionKey, value: any) {
  const config = appConfig.value as any
  if (value === undefined) delete config[key]
  else config[key] = value
}

function tagsOf(items: any): string[] {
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
  auth_user: Data().clients.map((client: any) => client.name),
  endpoint: tagsOf(Data().endpoints),
  dns_server: tagsOf(Data().config?.dns?.servers),
  service: tagsOf(Data().services),
  http_client: httpClientTags.value,
  rule_set: tagsOf(Data().config?.route?.rule_set),
  network_namespace: tagsOf(Data().config?.network_namespaces)
}))

watch(ready, async value => {
  if (!value || nativeConfigSchema.value || schemaLoading.value) return

  schemaLoading.value = true

  try {
    const result = await HttpUtils.get('api/configSchema?section=config')

    if (result.success && result.obj)
      nativeConfigSchema.value = result.obj
  } finally {
    schemaLoading.value = false
  }
}, { immediate: true })

const loopbackNames = ['localhost', 'localhost.localdomain', 'ip6-localhost', 'ip6-loopback']

// The debug endpoints carry no authentication, and a heap profile holds every
// client's credentials. Anything but a loopback host -- an empty one, as in
// ":6060", is every interface -- serves them to whoever can reach the port.
const debugListenPublic = computed(() => {
  const listen = appConfig.value.experimental?.debug?.listen
  if (!listen) return false
  let host = listen
  if (listen.startsWith('[')) host = listen.slice(0, listen.indexOf(']') + 1)
  else if (listen.includes(':')) host = listen.slice(0, listen.lastIndexOf(':'))
  if (host == '') return true
  // URL spells an address one way: an expanded IPv6 such as 0:0:0:0:0:0:0:1
  // comes back as [::1], a v4-mapped one in hex (::ffff:127.0.0.1 is
  // [::ffff:7f00:1]), and the host lower-cased. One it cannot read is warned
  // about rather than vouched for.
  try {
    host = new URL('http://' + host).hostname.replace(/\.$/, '')
  } catch {
    return true
  }
  return !(loopbackNames.includes(host) || host == '[::1]' || /^127\./.test(host) || /^\[::ffff:7f[0-9a-f]{2}:/.test(host))
})

</script>

<style scoped>
.panel { padding: 0; overflow: hidden; }
.hc-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 7px 0;
  border-bottom: 1px solid var(--line);
}
.hc-row:last-child { border-bottom: none; }

.panel-head {
  display: flex; align-items: center; gap: 10px;
  padding: 15px 18px;
  color: var(--text); font-size: 14px; font-weight: 700;
}
.panel-body { padding: 16px 18px 18px; border-top: 1px solid var(--line); }
.sub-label {
  font-size: 12px; font-weight: 700; color: var(--text-3);
  letter-spacing: .04em; text-transform: uppercase;
  margin: 16px 0 10px;
}
.switch-row { display: flex; align-items: center; gap: 24px; margin-top: 16px; flex-wrap: wrap; }
</style>
