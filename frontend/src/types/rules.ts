import type { NativeOptions } from './nativeOptions'
import { HttpClientRef } from './httpClient'

export type rule = NativeOptions & { action: string }

// Transport used to download a remote rule-set. Replaces the download_detour
// option deprecated in sing-box 1.14. Leaving it out downloads over the
// default outbound, which is what a detour to a plain direct outbound meant.
export type { HttpClientRef } from './httpClient'

export type ruleset = NativeOptions & { type: string; tag: string; format: string }
