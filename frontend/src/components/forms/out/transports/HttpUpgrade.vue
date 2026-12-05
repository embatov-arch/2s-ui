<template>
  <div class="grid2">
    <Field v-if="coreHas('host')" :label="$t('transport.hosts')">
      <input class="input mono" v-model="transport.host" />
    </Field>
    <Field v-if="coreHas('path')" :label="$t('transport.path')">
      <input class="input mono" v-model="transport.path" />
    </Field>
  </div>
  <Headers v-if="coreHas('headers')" :data="transport" />
</template>

<script lang="ts" setup>
import { useInboundFields } from '@/core-schema/inbound-fields'
import Field from '@/components/ui/Field.vue'
import Headers from '../Headers.vue'

const props = defineProps<{ transport: any }>()
const { coreHas } = useInboundFields(() => props.transport, 'transport')
</script>
