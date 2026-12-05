<template>
  <!-- Service name on its own row so the two timeouts stay paired; one grid2
       for all three leaves Ping Timeout orphaned on a half row. -->
  <Field v-if="coreHas('service_name')" :label="$t('transport.grpcServiceName')">
    <input class="input mono" v-model="transport.service_name" />
  </Field>
  <div class="grid2">
    <Field v-if="coreHas('idle_timeout')" :label="$t('transport.idleTimeout') + ' (' + $t('date.s') + ')'">
      <input class="input mono" type="number" min="1" v-model.number="idleTimeout" />
    </Field>
    <Field v-if="coreHas('ping_timeout')" :label="$t('transport.pingTimeout') + ' (' + $t('date.s') + ')'">
      <input class="input mono" type="number" min="1" v-model.number="pingTimeout" />
    </Field>
  </div>
  <div style="margin-bottom: 14px;">
    <SwitchLabel v-if="coreHas('permit_without_stream')" v-model="permitWithoutStream" :label="$t('transport.grpcPws')" />
  </div>
</template>

<script lang="ts" setup>
import { useInboundFields } from '@/core-schema/inbound-fields'
import { computed } from 'vue'
import { gRPC } from '@/types/transport'
import Field from '@/components/ui/Field.vue'
import SwitchLabel from '@/components/ui/SwitchLabel.vue'

const props = defineProps<{ transport: any }>()
const { coreHas } = useInboundFields(() => props.transport, 'transport')

const grpc = computed((): gRPC => props.transport ?? {})

const permitWithoutStream = computed({
  get: () => props.transport.permit_without_stream ?? false,
  set: (v: boolean) => { props.transport.permit_without_stream = v },
})
const idleTimeout = computed({
  get: () => grpc.value.idle_timeout ? parseInt(grpc.value.idle_timeout.replace('s', '')) : '',
  set: (v: number) => { props.transport.idle_timeout = v ? v + 's' : '' },
})
const pingTimeout = computed({
  get: () => grpc.value.ping_timeout ? parseInt(grpc.value.ping_timeout.replace('s', '')) : '',
  set: (v: number) => { props.transport.ping_timeout = v ? v + 's' : '' },
})
</script>
