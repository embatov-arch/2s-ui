<template>
  <div style="margin-bottom: 15px;">
    <MSwitchRow v-model="tpEnable" :label="$t('objects.transport')" :desc="$t('transport.enable')" />
    <div v-if="tpEnable" class="fade-up">
      <Field :label="$t('type')">
        <Select v-model="transportType">
          <option v-for="(value, key) in shownTypes" :key="key" :value="value">{{ key }}</option>
        </Select>
      </Field>
      <TransportHttp v-if="transport.type == trspTypes.HTTP" :transport="transport" />
      <TransportWs v-if="transport.type == trspTypes.WebSocket" :transport="transport" />
      <TransportGrpc v-if="transport.type == trspTypes.gRPC" :transport="transport" />
      <TransportHttpUpgrade v-if="transport.type == trspTypes.HTTPUpgrade" :transport="transport" />
    </div>
  </div>
</template>

<script lang="ts" setup>
import Select from '@/components/ui/Select.vue'
import { computed, ref, watch } from 'vue'
import { TrspTypes, Transport } from '@/types/transport'
import Field from '@/components/ui/Field.vue'
import MSwitchRow from '@/components/ui/MSwitchRow.vue'
import TransportHttp from './transports/Http.vue'
import TransportWs from './transports/WebSocket.vue'
import TransportGrpc from './transports/Grpc.vue'
import TransportHttpUpgrade from './transports/HttpUpgrade.vue'

const props = defineProps<{ data: any; availableTypes?: string[] }>()

const trspTypes = TrspTypes
const shownTypes = computed(() => {
  if (!props.availableTypes) return trspTypes
  const entries = Object.entries(trspTypes).filter(([, value]) => props.availableTypes!.includes(value))
  for (const value of props.availableTypes) if (!entries.some(([, v]) => v === value)) entries.push([value, value])
  return Object.fromEntries(entries)
})

const transport = computed((): Transport => props.data.transport ?? {})
const choosingType = ref(false)
watch(() => props.data, () => { choosingType.value = false })

const tpEnable = computed({
  get: () => choosingType.value || Object.hasOwn(props.data.transport ?? {}, 'type'),
  set: (v: boolean) => {
    if (!v) { choosingType.value = false; props.data.transport = {}; return }
    const types = props.availableTypes ?? Object.values(trspTypes)
    const type = types.includes('http') ? 'http' : types.length === 1 ? types[0] : undefined
    if (type) { choosingType.value = false; props.data.transport = { type } }
    else choosingType.value = true
  },
})
const transportType = computed({
  get: () => transport.value.type,
  set: (v: string) => { choosingType.value = false; props.data.transport = { type: v } },
})
</script>
