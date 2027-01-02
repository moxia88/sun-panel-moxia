import { defineStore } from 'pinia'
import type { ModuleConfigState } from './helper'
import { getLocalState, setLocalState } from './helper'
import { useAuthStore } from '../auth'
import { getValueByName, save } from '@/api/system/moduleConfig'

// Short-lived cache + in-flight de-duplication: several widgets ask for
// the same module config on homepage load.
//
// The cache key includes the current auth token: token expiry routes to
// /login without a page reload, and a different account can then log in
// in the same SPA session. Keying by module name alone served the
// previous account's config to the next one. Entries for other tokens
// are pruned on access so a logged-out account's data does not linger.
const valueCache = new Map<string, { at: number, promise: Promise<any> }>()
const VALUE_TTL = 30 * 1000

function cacheKey(moduleName: string) {
  const token = useAuthStore().token || 'anonymous'
  return `${token}::${moduleName}`
}

function pruneOtherTokens(currentKey: string) {
  const prefix = currentKey.slice(0, currentKey.indexOf('::') + 2)
  for (const key of [...valueCache.keys()]) {
    if (!key.startsWith(prefix))
      valueCache.delete(key)
  }
}

// Callers mutate what they get back (push/splice on search-engine and
// monitor lists); hand out a deep copy so the cached response is never
// polluted by a caller.
function deepClone<T>(value: T): T {
  if (value === null || typeof value !== 'object')
    return value
  if (typeof structuredClone === 'function')
    return structuredClone(value)
  return JSON.parse(JSON.stringify(value))
}

export const useModuleConfig = defineStore('module-config-store', {
  state: (): ModuleConfigState => getLocalState(),
  actions: {
    // 获取值
    async getValueByNameFromCloud<T>(name: string) {
      const moduleName = `module-${name}`
      const key = cacheKey(moduleName)
      pruneOtherTokens(key)
      const hit = valueCache.get(key)
      if (hit && Date.now() - hit.at < VALUE_TTL)
        return hit.promise.then(res => deepClone(res))
      const promise = getValueByName<T>(moduleName)
      valueCache.set(key, { at: Date.now(), promise })
      // Only successful (code === 0) responses stay cached; a failure
      // (expired token, server error, network reject) must not be
      // replayed to later callers for the rest of the TTL.
      promise.then((res) => {
        if (!res || res.code !== 0) {
          if (valueCache.get(key)?.promise === promise)
            valueCache.delete(key)
        }
      }, () => {
        if (valueCache.get(key)?.promise === promise)
          valueCache.delete(key)
      })
      return promise.then(res => deepClone(res))
    },

    // 保存到网络
    async saveToCloud(name: string, value: any) {
      const moduleName = `module-${name}`
      const key = cacheKey(moduleName)
      try {
        return await save(moduleName, value)
      }
      finally {
        // Invalidate only after the save completes: dropping the entry
        // up front let a concurrent read refetch (and re-cache) the
        // pre-save value, which then shadowed the just-saved one.
        valueCache.delete(key)
        valueCache.delete(cacheKey(moduleName))
      }
    },

    recordState() {
      setLocalState(this.$state)
    },
  },
})
