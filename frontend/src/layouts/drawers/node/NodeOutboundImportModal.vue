<template>
  <Modal :open="visible" :title="preview.length ? $t('node.outboundPreview') : $t('node.importOutbounds')" :width="480" @close="close">
    <div style="padding: 16px 18px; display: flex; flex-direction: column; gap: 4px;">
      <div v-if="loading" style="padding: 24px; text-align: center; color: var(--text-3); font-size: 13px;">
        {{ $t('loading') }}
      </div>
      <template v-else-if="preview.length">
        <div v-for="(out, i) in preview" :key="out.tag" class="imp-row">
          <div style="flex: 1; min-width: 0;">
            <div class="imp-tag">{{ out.tag }}</div>
            <div class="imp-type mono" dir="ltr">{{ out.type }} · {{ out.server }}{{ out.server_port ? ':' + out.server_port : '' }}</div>
          </div>
          <Chip v-if="saved.has(i)" color="emerald">{{ $t('node.outboundImported') }}</Chip>
          <Chip v-else-if="failed.has(i)" color="rose">{{ $t('node.outboundFailed') }}</Chip>
        </div>
      </template>
      <template v-else>
        <EmptyState v-if="inbounds.length === 0" icon="inbound" :title="$t('node.noRemoteInbounds')" />
        <label v-for="ib in inbounds" :key="ib.id" class="imp-row" :class="{ disabled: unavailable(ib) }"
          @click.prevent="!importing && !unavailable(ib) && toggle(ib.tag)">
          <Check :checked="selected.has(ib.tag)" />
          <div style="flex: 1; min-width: 0;">
            <div class="imp-tag">{{ ib.tag }}</div>
            <div class="imp-type">{{ ib.type }}</div>
          </div>
          <Chip v-if="unavailable(ib)">{{ $t('node.outboundUnsupported') }}</Chip>
        </label>
        <div v-if="selected.size" class="assign-box">
          <Field :label="$t('node.outboundClient')">
            <Select v-model="clientId" :disabled="importing">
              <option :value="0">{{ $t('node.selectOutboundClient') }}</option>
              <option v-for="c in matchingClients" :key="c.id" :value="c.id">{{ c.remark ? c.remark + ' (' + c.name + ')' : c.name }}</option>
            </Select>
          </Field>
          <div v-if="!matchingClients.length" class="imp-type">{{ $t('node.noOutboundClient') }}</div>
        </div>
      </template>
    </div>
    <template #footer>
      <Btn :disabled="importing" @click="close">{{ $t('actions.cancel') }}</Btn>
      <Btn v-if="preview.length && !saved.size" :disabled="importing" @click="back">{{ $t('actions.prev') }}</Btn>
      <div class="import-split">
        <Btn class="import-main" :class="{ joined: !preview.length }" variant="primary" :loading="importing" :disabled="disabled" @click="doImport">
          <Ico name="download" :size="15" />
          {{ preview.length ? $t('actions.save') : $t('node.importOutbounds') }}
        </Btn>
        <Pop v-if="!preview.length" direction="up" :min-width="190">
          <template #trigger="{ toggle, open }">
            <Btn class="import-caret" variant="primary" :disabled="importing || loading" :aria-expanded="open" :aria-label="$t('node.importOutbounds')" @click="toggle"><Ico name="chevronDown" :size="15" /></Btn>
          </template>
          <template #default="{ close: closeMenu }">
            <button type="button" class="import-option" @click="closeMenu(); emit('inbound')">
              <span>{{ $t('node.import') }}</span>
            </button>
            <button type="button" class="import-option" @click="closeMenu()"><span>{{ $t('node.importOutbounds') }}</span><Ico name="check" :size="15" /></button>
          </template>
        </Pop>
      </div>
    </template>
  </Modal>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue'
import Data from '@/store/modules/data'
import HttpUtils from '@/plugins/httputil'
import Modal from '@/components/ui/Modal.vue'
import Btn from '@/components/ui/Btn.vue'
import Ico from '@/components/ui/Ico.vue'
import Chip from '@/components/ui/Chip.vue'
import Check from '@/components/ui/Check.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import Pop from '@/components/ui/Pop.vue'
import Field from '@/components/ui/Field.vue'
import Select from '@/components/ui/Select.vue'
import type { Outbound } from '@/types/outbounds'

const props = defineProps<{ visible: boolean; nodeId: number; nodeName: string }>()
const emit = defineEmits<{ close: []; inbound: [] }>()
interface RemoteInbound { id: number; type: string; tag: string; adopted: boolean; takesUsers?: boolean }
interface RemoteClient { id: number; name: string; remark: string; inbounds: number[] }
const inbounds = ref<RemoteInbound[]>([])
const remoteClients = ref<RemoteClient[]>([])
const selected = ref<Set<string>>(new Set())
const clientId = ref(0)
const preview = ref<Outbound[]>([])
const saved = ref(new Set<number>())
const failed = ref(new Set<number>())
const loading = ref(false)
const importing = ref(false)
const unavailable = (ib: RemoteInbound) => !ib.takesUsers || ib.type === 'mieru'
const selectedIds = computed(() => inbounds.value.filter(ib => selected.value.has(ib.tag)).map(ib => ib.id))
const matchingClients = computed(() => remoteClients.value.filter(c => selectedIds.value.every(id => c.inbounds.includes(id))))
const disabled = computed(() => loading.value || (preview.value.length ? saved.value.size === preview.value.length : selected.value.size === 0 || !matchingClients.value.some(c => c.id === clientId.value)))
watch(matchingClients, rows => { if (!rows.some(c => c.id === clientId.value)) clientId.value = 0 })
const toggle = (tag: string) => {
  const next = new Set(selected.value)
  next.has(tag) ? next.delete(tag) : next.add(tag)
  selected.value = next
}
let request = 0
const close = () => { if (!importing.value) emit('close') }
const back = () => { preview.value = []; saved.value = new Set(); failed.value = new Set() }
const load = async () => {
  const seq = ++request
  loading.value = true
  selected.value = new Set()
  clientId.value = 0
  remoteClients.value = []
  inbounds.value = []
  back()
  try {
    const [inventory, clients] = await Promise.all([
      HttpUtils.get('api/nodeInbounds', { id: props.nodeId }),
      HttpUtils.get('api/nodeOutboundClients', { id: props.nodeId }),
    ])
    if (seq === request && props.visible) {
      if (inventory.success) inbounds.value = inventory.obj ?? []
      if (clients.success) remoteClients.value = clients.obj ?? []
    }
  } finally { if (seq === request) loading.value = false }
}
const doImport = async () => {
  if (disabled.value || importing.value) return
  importing.value = true
  try {
    if (!preview.value.length) {
      const msg = await HttpUtils.post('api/previewNodeOutbounds', { id: props.nodeId, clientId: clientId.value, inboundIds: JSON.stringify(selectedIds.value) })
      if (msg.success && props.visible) preview.value = msg.obj ?? []
    } else {
      failed.value = new Set()
      for (let i = 0; i < preview.value.length; i++) {
        if (saved.value.has(i)) continue
        const out = preview.value[i]!
        if (Data().checkTag('outbound', 0, out.tag) || !await Data().save('outbounds', 'new', out, undefined, false)) { failed.value.add(i); continue }
        saved.value.add(i)
      }
      if (saved.value.size) await Data().loadData(true)
      if (saved.value.size === preview.value.length) emit('close')
    }
  } finally { importing.value = false }
}
watch(() => props.visible, v => { if (v) load(); else { ++request; loading.value = false; back(); remoteClients.value = [] } })
</script>

<style scoped>
.imp-row { display: flex; align-items: center; gap: 12px; padding: 10px 6px; border-bottom: 1px solid var(--line); cursor: pointer; }
.imp-row:last-child { border-bottom: none; }
.imp-row.disabled { cursor: default; opacity: 0.6; }
.imp-tag { font-weight: 600; font-size: 13px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.imp-type { font-size: 11.5px; color: var(--text-3); overflow-wrap: anywhere; }
.assign-box { border-top: 1px solid var(--line); margin-top: 12px; padding-top: 14px; }
.import-split { display: flex; align-items: stretch; }
.import-main.joined { border-start-end-radius: 0; border-end-end-radius: 0; }
.import-caret { border-start-start-radius: 0; border-end-start-radius: 0; border-inline-start: 1px solid rgba(255,255,255,.28); height: 100%; padding-inline: 9px; }
.import-option { display: flex; align-items: center; justify-content: space-between; gap: 12px; width: 100%; padding: 9px 10px; text-align: start; color: var(--text-1); background: transparent; border: 0; border-radius: 6px; cursor: pointer; }
.import-option:hover { background: var(--line); }
</style>
