import type { NativeOptions } from './nativeOptions'

export const httpVersions = [0, 1, 2, 3] as const
export type HttpVersion = typeof httpVersions[number]

// Which field group applies is decided by the HTTP version: 1 has neither, 3
// is QUIC, and everything else is HTTP/2.
export function httpFieldGroup(version?: HttpVersion): 'none' | 'http2' | 'quic' {
  if (version === 1) return 'none'
  if (version === 3) return 'quic'
  return 'http2'
}

export type HttpClientOptions = NativeOptions

export type HttpClient = NativeOptions & { tag: string }

// Every place that accepts an http_client takes either the tag of a shared
// client or the options inline.
export type HttpClientRef = string | HttpClientOptions

export function createHttpClient(tag: string): HttpClient {
  return { tag }
}
