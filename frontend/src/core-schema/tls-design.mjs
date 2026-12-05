// Presentation ownership only. The schema defines available technical fields.
// These keys already belong to a native widget or the panel's management /
// subscription pipeline. The editor must never duplicate those controls.
import { hiddenProtocolFields } from './presentation-policy.mjs'
const words = s => new Set(s.split(' '))
const rootOwned = {
  server: words('enabled server_name min_version max_version alpn cipher_suites certificate certificate_path key key_path client_authentication client_certificate store kernel_tx kernel_rx handshake_timeout certificate_provider ech reality'),
  client: words('enabled server_name min_version max_version alpn cipher_suites disable_sni insecure certificate certificate_path certificate_public_key_sha256 client_certificate client_certificate_path client_key client_key_path peer_fingerprint handshake_timeout spoof spoof_method utls reality ech fragment fragment_fallback_delay record_fragment kernel_tx kernel_rx'),
}
const nestedOwned = {
  server: { reality: 'enabled handshake private_key short_id max_time_difference', 'reality/handshake': 'server server_port', ech: 'enabled key key_path' },
  client: { reality: 'enabled public_key short_id', utls: 'enabled fingerprint', ech: 'enabled config query_server_name' },
}
export function tlsExtras(access, data, side, realityMode = false) {
  const result = []
  function collect(scope, obj, prefix, owned) {
    if (!scope || !obj || typeof obj !== 'object' || Array.isArray(obj)) return
    for (const [key,field] of scope.fields) {
      if (owned.has(key) || hiddenProtocolFields.has(key)) continue
      if (!prefix && key==='curve_preferences' && scope.listChoices(key)?.length) continue
      result.push({key,field,path:prefix+'/'+key,data:obj,choices:scope.choices(key)})
    }
  }
  // Preserve the existing separation of manual TLS and Reality controls. No
  // new ordinary TLS controls are injected into the Reality mode by guessing.
  if (!realityMode) collect(access,data,'',rootOwned[side])
  for (const [path,known] of Object.entries(nestedOwned[side])) {
    if (path.startsWith('reality') && !realityMode) continue
    let scope=access, obj=data
    for (const part of path.split('/')) { scope=scope?.scope(part); obj=obj?.[part] }
    collect(scope,obj,'/'+path,words(known))
  }
  return result
}
