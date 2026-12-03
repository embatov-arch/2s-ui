export function createSchemaCache<T>(
  valid: (value: T) => boolean,
  ttl = 300_000,
  now = Date.now
) {
  const cached = new Map<string, {
    value: T
    expires: number
  }>()

  const pending = new Map<string, Promise<T>>()

  function get(
    key: string,
    load: () => Promise<T>
  ): Promise<T> {
    const entry = cached.get(key)

    if (entry && entry.expires > now())
      return Promise.resolve(entry.value)

    cached.delete(key)

    const existing = pending.get(key)
    if (existing) return existing

    const request = Promise.resolve()
      .then(load)
      .then(value => {
        if (pending.get(key) === request && valid(value)) {
          cached.set(key, {
            value,
            expires: now() + ttl
          })
        }

        return value
      })
      .finally(() => {
        if (pending.get(key) === request)
          pending.delete(key)
      })

    pending.set(key, request)

    return request
  }

  function clear() {
    cached.clear()
    pending.clear()
  }

  return { get, clear }
}

export function schemaCacheKey(url: string): string | undefined {
  if (url === 'api/outboundSchema')
    return 'outbound'

  return /^api\/configSchema\?section=([a-z_]+)$/
    .exec(url)?.[1]
}
