import { setTimeout } from 'node:timers/promises'

import axios, { type AxiosRequestConfig } from 'axios'

import packageJson from '../../package.json' with { type: 'json' }
import type { MetadataConfig } from './core-config.js'
import { log } from './debug.js'

export const defaultUserAgent = `touhou-tagger/${packageJson.version} (https://github.com/the1812/Touhou-Tagger)`

type RequestPolicy = Pick<MetadataConfig, 'timeout' | 'retry' | 'userAgent'>

const retryDelay = (attempt: number, retryAfter?: string) => {
  if (retryAfter) {
    const delay = /^\d+$/.test(retryAfter)
      ? Number(retryAfter) * 1000
      : Date.parse(retryAfter) - Date.now()
    if (Number.isFinite(delay)) {
      return Math.min(30000, Math.max(0, delay))
    }
  }
  return Math.min(500 * 2 ** (attempt - 1), 5000)
}

const retryableStatuses = new Set([429, 500, 502, 503, 504])

export const createHttpGet = (baseURL?: string, interval = 0) => {
  let nextRequest = 0
  let ready = Promise.resolve()
  const waitForSlot = async () => {
    const delay = nextRequest - Date.now()
    if (delay > 0) {
      await setTimeout(delay)
    }
    nextRequest = Date.now() + interval
  }

  return async <T>(
    config: RequestPolicy | undefined,
    url: string,
    options: Pick<AxiosRequestConfig, 'params' | 'responseType' | 'validateStatus'> = {},
  ) => {
    const { timeout = 0, retry = 0, userAgent = defaultUserAgent } = config ?? {}
    const attempts = Math.max(1, retry)
    for (let attempt = 1; ; attempt++) {
      if (interval > 0) {
        ready = ready.then(waitForSlot)
        await ready
      }
      const signal = timeout > 0 ? AbortSignal.timeout(Math.ceil(timeout * 1000)) : undefined
      try {
        return await axios.get<T>(url, {
          baseURL,
          headers: { 'User-Agent': userAgent },
          signal,
          ...options,
        })
      } catch (error) {
        if (!axios.isAxiosError(error)) {
          throw error
        }
        const timedOut =
          signal?.aborted || error.code === 'ETIMEDOUT' || error.code === 'ECONNABORTED'
        const retryable =
          timedOut ||
          error.code === 'ECONNRESET' ||
          retryableStatuses.has(error.response?.status ?? 0)
        if (!retryable || attempt >= attempts) {
          if (timedOut) {
            throw new Error(`请求超时（${String(timeout)} 秒）`, { cause: error })
          }
          throw error
        }
        const delay = retryDelay(
          attempt,
          error.response?.headers['retry-after'] as string | undefined,
        )
        log('retry GET', url, attempt, delay)
        await setTimeout(delay)
      }
    }
  }
}

export const httpGet = createHttpGet()
