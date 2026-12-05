import type { NativeOptions } from './nativeOptions'

export interface tls {
  id: number
  name: string
  server: iTls
  client: oTls
}

export type iTls = NativeOptions

// Certificate providers issue and renew the certificates a TLS config serves.
// Since sing-box 1.14 they are declared once at the top level of the config and
// referenced by tag from tls.certificate_provider, so several TLS configs can
// share one, and the panel edits them in a section of their own.
export const CertProviderTypes = {
  Acme: 'acme',
  Tailscale: 'tailscale',
  CloudflareOriginCA: 'cloudflare-origin-ca',
} as const

export type CertProviderType = string

export type acme = certProvider

export type tailscaleProvider = certProvider

export type originCaProvider = certProvider

export type certProvider = NativeOptions & { type: string; tag: string }

const defaultProviders: Record<CertProviderType, () => certProvider> = {
  'acme': () => <acme>{ type: 'acme', tag: '', domain: [] },
  'tailscale': () => <tailscaleProvider>{ type: 'tailscale', tag: '' },
  'cloudflare-origin-ca': () => <originCaProvider>{ type: 'cloudflare-origin-ca', tag: '', domain: [] },
}

// Switching type keeps the tag, since it names the provider rather than
// describing it, and drops every field belonging to the type being left.
export function createCertProvider(type: CertProviderType, tag?: string): certProvider {
  const provider = defaultProviders[type]?.() ?? ({ type, tag: '' } as certProvider)
  if (tag) provider.tag = tag
  return provider
}

export type ech = NativeOptions

export const defaultInTls: iTls = {
  alpn: ['h3', 'h2', 'http/1.1'],
  min_version: "1.2",
  max_version: "1.3",
  cipher_suites: [],
}

export type oTls = NativeOptions

export const defaultOutTls: oTls = {
  alpn: ['h3', 'h2', 'http/1.1'],
  min_version: "1.2",
  max_version: "1.3",
  cipher_suites: [],
  utls: {
    enabled: true,
    fingerprint: "chrome",
  },
  reality: {
    enabled: true,
    public_key: "",
    short_id: "",
  },
  ech: {
    enabled: true,
    config_path: "",
  }
}
// Option tables for the TLS forms. Kept here rather than in each form because
// three of them carried byte-identical copies under four different names
// (cipher_suites / cipherSuiteItems / cipherSuites / fingerprints); a new uTLS
// fingerprint or cipher from sing-box now lands in one place.
export const ALPN_OPTIONS = ['h3', 'h2', 'http/1.1']

export const TLS_VERSIONS = ['1.0', '1.1', '1.2', '1.3']

export const CIPHER_SUITES = [
  { title: 'RSA-AES128-CBC-SHA', value: 'TLS_RSA_WITH_AES_128_CBC_SHA' },
  { title: 'RSA-AES256-CBC-SHA', value: 'TLS_RSA_WITH_AES_256_CBC_SHA' },
  { title: 'RSA-AES128-GCM-SHA256', value: 'TLS_RSA_WITH_AES_128_GCM_SHA256' },
  { title: 'RSA-AES256-GCM-SHA384', value: 'TLS_RSA_WITH_AES_256_GCM_SHA384' },
  { title: 'AES128-GCM-SHA256', value: 'TLS_AES_128_GCM_SHA256' },
  { title: 'AES256-GCM-SHA384', value: 'TLS_AES_256_GCM_SHA384' },
  { title: 'CHACHA20-POLY1305-SHA256', value: 'TLS_CHACHA20_POLY1305_SHA256' },
  { title: 'ECDHE-ECDSA-AES128-CBC-SHA', value: 'TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA' },
  { title: 'ECDHE-ECDSA-AES256-CBC-SHA', value: 'TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA' },
  { title: 'ECDHE-RSA-AES128-CBC-SHA', value: 'TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA' },
  { title: 'ECDHE-RSA-AES256-CBC-SHA', value: 'TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA' },
  { title: 'ECDHE-ECDSA-AES128-GCM-SHA256', value: 'TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256' },
  { title: 'ECDHE-ECDSA-AES256-GCM-SHA384', value: 'TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384' },
  { title: 'ECDHE-RSA-AES128-GCM-SHA256', value: 'TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256' },
  { title: 'ECDHE-RSA-AES256-GCM-SHA384', value: 'TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384' },
  { title: 'ECDHE-ECDSA-CHACHA20-POLY1305-SHA256', value: 'TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256' },
  { title: 'ECDHE-RSA-CHACHA20-POLY1305-SHA256', value: 'TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256' },
]

export const TLS_SPOOF_METHODS = [
  'wrong-sequence',
  'wrong-checksum',
  'wrong-ack',
  'wrong-md5',
  'wrong-timestamp',
]

export const UTLS_FINGERPRINTS = [
  { title: 'Chrome', value: 'chrome' },
  { title: 'Firefox', value: 'firefox' },
  { title: 'Microsoft Edge', value: 'edge' },
  { title: 'Apple Safari', value: 'safari' },
  { title: '360', value: '360' },
  { title: 'QQ', value: 'qq' },
  { title: 'Apple IOS', value: 'ios' },
  { title: 'Android', value: 'android' },
  { title: 'Random', value: 'random' },
  { title: 'Randomized', value: 'randomized' },
]
