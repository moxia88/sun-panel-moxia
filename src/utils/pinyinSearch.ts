import { pinyin } from 'pinyin-pro'

// Build a searchable string for a piece of text: original + full pinyin
// (no tones, no spaces) + pinyin initials. e.g. 视频 -> "视频 shipin sp",
// 哔哩哔哩 -> "哔哩哔哩 bilibili blbl".
const cache = new Map<string, string>()

export function pinyinHaystack(text?: string | null): string {
  if (!text)
    return ''
  const cached = cache.get(text)
  if (cached !== undefined)
    return cached
  let result = text.toLowerCase()
  if (/[\u4E00-\u9FFF]/.test(text)) {
    try {
      const full = pinyin(text, { toneType: 'none', type: 'array' }).join('').toLowerCase()
      const initials = pinyin(text, { pattern: 'first', toneType: 'none', type: 'array' }).join('').toLowerCase()
      result = `${result} ${full} ${initials}`
    }
    catch {
      // keep original text only
    }
  }
  if (cache.size > 2000)
    cache.clear()
  cache.set(text, result)
  return result
}

// Every whitespace-separated keyword must appear in the haystack parts
// (each part expanded with pinyin).
export function matchesKeyword(keyword: string, parts: (string | null | undefined)[]): boolean {
  const haystack = parts.map(p => pinyinHaystack(p)).join(' ')
  return keyword.trim().toLowerCase().split(/\s+/).filter(Boolean)
    .every(word => haystack.includes(word))
}
