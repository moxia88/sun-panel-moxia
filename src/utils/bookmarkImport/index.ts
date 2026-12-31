export interface BookmarkImportGroup {
  title: string
  sort: number
  children: Panel.ItemInfo[]
}

export interface BookmarkImportResult {
  groups: BookmarkImportGroup[]
  totalBookmarks: number
  totalCards: number
  mergedLinks: number
  skipped: number
}

export type BookmarkMergeMode = 'both' | 'title' | 'domain' | 'none'

export interface BookmarkImportOptions {
  /**
   * How bookmarks in the same folder become one multi-link card:
   * same title, same hostname, either one, or never.
   */
  mergeMode?: BookmarkMergeMode
  /** @deprecated Use mergeMode instead. */
  mergeSameTitle?: boolean
}

const MAX_EMBEDDED_ICON_LENGTH = 200_000

export function isBookmarkHtml(content: string): boolean {
  return /NETSCAPE-Bookmark-file/i.test(content)
    || (/<DL\b/i.test(content) && /<A\b[^>]*\bHREF\s*=/i.test(content))
}

function isPrivateHost(hostname: string): boolean {
  const host = hostname.toLowerCase()
  if (!host || host === 'localhost' || host.endsWith('.local') || host.endsWith('.lan') || host.endsWith('.internal'))
    return true
  if (!host.includes('.'))
    return true

  const ipv4 = host.match(/^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/)
  if (ipv4) {
    const [a, b] = [Number(ipv4[1]), Number(ipv4[2])]
    return a === 10
      || a === 127
      || (a === 172 && b >= 16 && b <= 31)
      || (a === 192 && b === 168)
      || (a === 169 && b === 254)
      || a === 0
  }
  return host === '::1' || host.startsWith('fe80:') || host.startsWith('fc') || host.startsWith('fd')
}

/**
 * Icon used when a bookmark export has no embedded icon. Public sites use a
 * third-party favicon service so importing thousands of bookmarks does not
 * make the Sun-Panel server fetch every site. LAN hosts are never sent to a
 * third party; the browser asks the LAN site itself instead.
 */
export function fallbackFaviconUrl(rawUrl: string): string {
  try {
    const parsed = new URL(rawUrl)
    if (isPrivateHost(parsed.hostname))
      return `${parsed.origin}/favicon.ico`
    return `https://icons.duckduckgo.com/ip3/${encodeURIComponent(parsed.hostname.toLowerCase())}.ico`
  }
  catch {
    return ''
  }
}

function bookmarkIcon(anchor: Element, url: string, title: string): Panel.ItemIcon {
  const embedded = anchor.getAttribute('ICON') || anchor.getAttribute('icon') || ''
  if (embedded.startsWith('data:image/') && embedded.length <= MAX_EMBEDDED_ICON_LENGTH)
    return { itemType: 2, src: embedded }

  const iconUri = anchor.getAttribute('ICON_URI') || anchor.getAttribute('icon_uri') || ''
  if (/^https?:\/\//i.test(iconUri))
    return { itemType: 2, src: iconUri }

  const fallback = fallbackFaviconUrl(url)
  if (fallback)
    return { itemType: 2, src: fallback }

  return { itemType: 1, text: Array.from(title.trim())[0] || '?' }
}

function folderPathFor(anchor: Element): string[] {
  const folders: string[] = []
  let current: Element | null = anchor.parentElement

  while (current) {
    if (current.tagName.toLowerCase() === 'dl') {
      // Netscape format: <DT><H3>Folder</H3><DL>...</DL></DT>
      // Some exporters put the H3 immediately before the DL instead.
      const parent = current.parentElement
      let heading: Element | null = null
      if (parent?.tagName.toLowerCase() === 'dt')
        heading = Array.from(parent.children).find(child => child.tagName.toLowerCase() === 'h3') || null
      if (!heading) {
        let sibling = current.previousElementSibling
        while (sibling && sibling.tagName.toLowerCase() !== 'h3' && sibling.tagName.toLowerCase() !== 'dt')
          sibling = sibling.previousElementSibling
        if (sibling?.tagName.toLowerCase() === 'h3')
          heading = sibling
        else if (sibling?.tagName.toLowerCase() === 'dt')
          heading = Array.from(sibling.children).find(child => child.tagName.toLowerCase() === 'h3') || null
      }
      const title = heading?.textContent?.trim()
      if (title)
        folders.unshift(title)
    }
    current = current.parentElement
  }
  return folders
}

function normalizeTitle(title: string): string {
  return title.trim().replace(/\s+/g, ' ').toLocaleLowerCase()
}

function linkName(url: string, index: number): string {
  try {
    return new URL(url).hostname.replace(/^www\./i, '') || `备用链接${index}`
  }
  catch {
    return `备用链接${index}`
  }
}

export function normalizeHostname(url: string): string {
  try {
    return new URL(url).hostname.toLowerCase().replace(/^www\./, '')
  }
  catch {
    return ''
  }
}

/**
 * Parse a Chrome / Edge / Brave / Firefox Netscape bookmark HTML export.
 * Folder hierarchy is preserved as "Parent / Child" Sun-Panel groups.
 * By default, same-title bookmarks (mirror sites) and same-hostname
 * bookmarks (different pages on one site) merge into one multi-link card.
 */
export function parseBookmarkHtml(content: string, options: BookmarkImportOptions = {}): BookmarkImportResult {
  const mergeMode = options.mergeMode || (options.mergeSameTitle === false ? 'none' : 'both')
  const mergeByTitle = mergeMode === 'both' || mergeMode === 'title'
  const mergeByDomain = mergeMode === 'both' || mergeMode === 'domain'
  const document = new DOMParser().parseFromString(content, 'text/html')
  const anchors = Array.from(document.querySelectorAll('a[href]'))
  const groups = new Map<string, BookmarkImportGroup>()
  const cardsByTitle = new Map<string, Panel.ItemInfo>()
  const cardsByDomain = new Map<string, Panel.ItemInfo>()
  const seenUrls = new Set<string>()

  let totalBookmarks = 0
  let mergedLinks = 0
  let skipped = 0

  for (const anchor of anchors) {
    const href = (anchor.getAttribute('href') || '').trim()
    let parsed: URL
    try {
      parsed = new URL(href)
    }
    catch {
      skipped++
      continue
    }
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
      skipped++
      continue
    }

    totalBookmarks++
    const folderPath = folderPathFor(anchor)
    const groupTitle = (folderPath.length > 0 ? folderPath.join(' / ') : '导入书签').slice(0, 255)
    let group = groups.get(groupTitle)
    if (!group) {
      group = { title: groupTitle, sort: groups.size + 1, children: [] }
      groups.set(groupTitle, group)
    }

    const title = (anchor.textContent || '').trim().replace(/\s+/g, ' ').slice(0, 255) || parsed.hostname
    const urlKey = `${groupTitle}\u0000${href.toLowerCase()}`
    if (seenUrls.has(urlKey)) {
      skipped++
      continue
    }
    seenUrls.add(urlKey)

    const titleKey = `${groupTitle}\u0000${normalizeTitle(title)}`
    const domainKey = `${groupTitle}\u0000${normalizeHostname(href)}`
    const existing = (mergeByTitle ? cardsByTitle.get(titleKey) : undefined)
      || (mergeByDomain ? cardsByDomain.get(domainKey) : undefined)
    if (existing) {
      existing.urls = existing.urls || []
      if (existing.url.toLowerCase() !== href.toLowerCase()
        && !existing.urls.some(link => link.url.toLowerCase() === href.toLowerCase())) {
        const name = normalizeTitle(title) !== normalizeTitle(existing.title)
          ? title
          : linkName(href, existing.urls.length + 1)
        existing.urls.push({ name, url: href })
        mergedLinks++
      }
      if (mergeByTitle)
        cardsByTitle.set(titleKey, existing)
      if (mergeByDomain)
        cardsByDomain.set(domainKey, existing)
      continue
    }

    const card: Panel.ItemInfo = {
      title,
      url: href,
      lanUrl: '',
      urls: [],
      description: '',
      openMethod: 2,
      sort: group.children.length + 1,
      icon: bookmarkIcon(anchor, href, title),
    }
    group.children.push(card)
    if (mergeByTitle)
      cardsByTitle.set(titleKey, card)
    if (mergeByDomain)
      cardsByDomain.set(domainKey, card)
  }

  const resultGroups = Array.from(groups.values()).filter(group => group.children.length > 0)
  return {
    groups: resultGroups,
    totalBookmarks,
    totalCards: resultGroups.reduce((sum, group) => sum + group.children.length, 0),
    mergedLinks,
    skipped,
  }
}
