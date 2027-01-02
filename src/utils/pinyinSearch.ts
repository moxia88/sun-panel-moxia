// pinyin-pro carries a large dictionary (~300KB). Load it lazily on the
// first Chinese search instead of shipping it in the homepage chunk;
// until it arrives, matching falls back to plain substring search.
import { ref } from 'vue'

let pinyinFn: ((text: string, opts: any) => string[]) | null = null
let pinyinLoading: Promise<void> | null = null

// Reactive version bumped once the dictionary arrives. matchesKeyword()
// reads it, so any computed that filtered before the load (SearchBox
// site results) recomputes automatically; imperative filters (homepage
// groups) watch it and re-run. Without this, typing "bilibili" before
// the chunk landed showed no results until the next keystroke.
export const pinyinVersion = ref(0)

export function isPinyinLoaded(): boolean {
  return pinyinFn !== null
}

export function ensurePinyinLoaded(): Promise<void> {
  if (pinyinFn)
    return Promise.resolve()
  if (!pinyinLoading) {
    pinyinLoading = import('pinyin-pro').then((mod) => {
      pinyinFn = mod.pinyin as any
      cache.clear()
      pinyinVersion.value++
    }).catch(() => {
      pinyinLoading = null
    })
  }
  return pinyinLoading
}

// Build a searchable string for a piece of text: original + full pinyin
// (no tones, no spaces) + pinyin initials. e.g. 视频 -> "视频 shipin sp",
// 哔哩哔哩 -> "哔哩哔哩 bilibili blbl".
// Bounded LRU: evicting the oldest entries beats clearing the whole cache
// (which forced a full pinyin rebuild mid-typing on large libraries).
const CACHE_MAX = 4000
const cache = new Map<string, string>()

export function pinyinHaystack(text?: string | null): string {
  if (!text)
    return ''
  const cached = cache.get(text)
  if (cached !== undefined) {
    cache.delete(text)
    cache.set(text, cached)
    return cached
  }
  let result = text.toLowerCase()
  if (/[\u4E00-\u9FFF]/.test(text)) {
    if (!pinyinFn) {
      ensurePinyinLoaded()
      return result
    }
    try {
      const full = pinyinFn(text, { toneType: 'none', type: 'array' }).join('').toLowerCase()
      const initials = pinyinFn(text, { pattern: 'first', toneType: 'none', type: 'array' }).join('').toLowerCase()
      result = `${result} ${full} ${initials}`
    }
    catch {
      // keep original text only
    }
  }
  cache.set(text, result)
  while (cache.size > CACHE_MAX) {
    const oldest = cache.keys().next().value
    if (oldest === undefined)
      break
    cache.delete(oldest)
  }
  return result
}

export function splitKeyword(keyword: string): string[] {
  return keyword.trim().toLowerCase().split(/\s+/).filter(Boolean)
}

// Every whitespace-separated keyword must appear in the haystack parts
// (each part expanded with pinyin).
export function matchesKeyword(keyword: string, parts: (string | null | undefined)[]): boolean {
  // Track the dictionary version so computed() callers re-filter when
  // pinyin becomes available.
  void pinyinVersion.value
  const words = splitKeyword(keyword)
  if (!words.length)
    return true
  const haystack = parts.map(p => pinyinHaystack(p)).join(' ')
  return words.every(word => haystack.includes(word))
}
