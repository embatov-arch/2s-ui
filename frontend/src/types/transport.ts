import type { NativeOptions } from './nativeOptions'
export const TrspTypes = {
  HTTP: 'http',
  WebSocket: 'ws',
  QUIC: 'quic',
  gRPC: 'grpc',
  HTTPUpgrade: "httpupgrade"
}

export type TrspType = typeof TrspTypes[keyof typeof TrspTypes]

export type Transport = NativeOptions & { type: string }

export type HTTP = Transport

export type WebSocket = Transport

export type gRPC = Transport
