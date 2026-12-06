<template>
  <div>
    <InTLS :inbound="endpoint" :tls-configs="tlsConfigs" />
    <!-- OpenConnect and OpenVPN define their own TLS options rather than using
         sing-box's, so only the overlapping fields are carried over. The ones
         that would silently not apply are called out instead of dropped in
         silence. -->
    <MHint v-if="unsupported.length > 0">
      {{ $t('tls.endpointUnsupported', { fields: unsupported.join(', ') }) }}
    </MHint>
  </div>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import InTLS from '@/components/forms/in/InTLS.vue'
import MHint from '@/components/ui/MHint.vue'

// Fields that carry real behaviour but have no equivalent on a given endpoint
// type. Must stay in step with unsupportedEndpointTLS in the panel core.
const unsupportedByType: Record<string, { side: 'server' | 'client'; fields: string[] }> = {
  'openvpn-server': { side: 'server', fields: ['certificate_provider', 'reality', 'ech', 'client_certificate_public_key_sha256'] },
  'openvpn-client': { side: 'client', fields: ['insecure', 'reality', 'ech', 'certificate_public_key_sha256'] },
  'openconnect': { side: 'client', fields: ['reality', 'ech', 'certificate_public_key_sha256'] },
}

const props = defineProps<{ endpoint: any; tlsConfigs?: any[] }>()

const unsupported = computed((): string[] => {
  const rule = unsupportedByType[props.endpoint.type]
  if (!rule || !props.endpoint.tls_id) return []
  const selected = (props.tlsConfigs ?? []).find((t: any) => t.id === props.endpoint.tls_id)
  if (!selected) return []
  const side = selected[rule.side]
  if (!side) return []
  return rule.fields.filter((f) => {
    const value = side[f]
    if (value == undefined || value === false) return false
    if (Array.isArray(value)) return value.length > 0
    if (typeof value === 'object') return value.enabled !== false
    return true
  })
})
</script>
