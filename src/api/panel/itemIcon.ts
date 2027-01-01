import { post } from '@/utils/request'

export function addMultiple<T>(req: Panel.ItemInfo[]) {
  return post<T>({
    url: '/panel/itemIcon/addMultiple',
    data: req,
  })
}

export function edit<T>(req: Panel.ItemInfo) {
  return post<T>({
    url: '/panel/itemIcon/edit',
    data: req,
  })
}

// export function getInfo<T>(id: number) {
//   return post<T>({
//     url: '/aiApplet/getInfo',
//     data: { id },
//   })
// }

export function getListByGroupId<T>(itemIconGroupId: number | undefined) {
  return post<T>({
    url: '/panel/itemIcon/getListByGroupId',
    data: { itemIconGroupId },
  })
}

export function deletes<T>(ids: number[]) {
  return post<T>({
    url: '/panel/itemIcon/deletes',
    data: { ids },
  })
}

export function saveSort<T>(data: Panel.ItemIconSortRequest) {
  return post<T>({
    url: '/panel/itemIcon/saveSort',
    data,
  })
}

export function getSiteFavicon<T>(url: string) {
  return post<T>({
    url: '/panel/itemIcon/getSiteFavicon',
    data: { url },
  })
}

export interface SiteFaviconCandidate {
  url: string
  source: string
}

export function getSiteFaviconCandidates<T>(url: string) {
  return post<T>({
    url: '/panel/itemIcon/getSiteFaviconCandidates',
    data: { url },
  })
}

export function downloadSiteFavicon<T>(url: string) {
  return post<T>({
    url: '/panel/itemIcon/downloadSiteFavicon',
    data: { url },
  })
}

export interface SucaiIcon {
  id: string
  title: string
  preview: string
  detailUrl: string
}

export function searchSucaiIcons<T>(keyword: string) {
  return post<T>({
    url: '/panel/itemIcon/searchSucaiIcons',
    data: { keyword },
  })
}

export function saveSucaiIcon<T>(id: string) {
  return post<T>({
    url: '/panel/itemIcon/saveSucaiIcon',
    data: { id },
  })
}

export function searchIcons8Icons<T>(keyword: string) {
  return post<T>({
    url: '/panel/itemIcon/searchIcons8Icons',
    data: { keyword },
  })
}

export function searchIconifyIcons<T>(keyword: string) {
  return post<T>({
    url: '/panel/itemIcon/searchIconifyIcons',
    data: { keyword },
  })
}

export function searchFlaticonIcons<T>(keyword: string) {
  return post<T>({
    url: '/panel/itemIcon/searchFlaticonIcons',
    data: { keyword },
  })
}

export interface FlaticonKeyStatus { configured: boolean, masked: string }

export function flaticonKeyStatus<T>() {
  return post<T>({ url: '/panel/itemIcon/flaticonKeyStatus', data: {} })
}

export function setFlaticonKey<T>(apiKey: string) {
  return post<T>({
    url: '/panel/itemIcon/setFlaticonKey',
    data: { apiKey },
  })
}

export function getIconColors<T>(url: string) {
  return post<T>({
    url: '/panel/itemIcon/getIconColors',
    data: { url },
  })
}

export function getSiteTitle<T>(url: string) {
  return post<T>({
    url: '/panel/itemIcon/getSiteTitle',
    data: { url },
  })
}

export interface DuplicateItem { id: number, title: string, url: string, itemIconGroupId: number, exact: boolean }
export function checkDuplicate<T>(url: string, excludeId?: number) {
  return post<T>({
    url: '/panel/itemIcon/checkDuplicate',
    data: { url, excludeId: excludeId || 0 },
  })
}

export interface FillMissingIconsResult {
  total: number
  missing: number
  filled: number
  failed: number
  failedTitles: string[]
}

export function fillMissingIcons<T>(dryRun: boolean, force = false) {
  return post<T>({
    url: '/panel/itemIcon/fillMissingIcons',
    data: { dryRun, force },
  })
}

export interface LinkCheckItem {
  itemId: number
  title: string
  name: string
  url: string
  status: number
  ms: number
  ok: boolean
  slow: boolean
  error?: string
  finalUrl?: string
}

export interface LinkCheckResult {
  total: number
  dead: number
  slow: number
  list: LinkCheckItem[]
}

export function checkLinks<T>() {
  return post<T>({ url: '/panel/itemIcon/checkLinks', data: {} })
}

export function recordClick(id: number) {
  return post({ url: '/panel/itemIcon/recordClick', data: { id } }).catch(() => {})
}

export interface DuplicateGroup {
  host: string
  items: { id: number, title: string, url: string, itemIconGroupId: number }[]
}

export interface DuplicateGroupsResult {
  groups: DuplicateGroup[]
  groupCount: number
  extraCount: number
}

export function duplicateGroups<T>() {
  return post<T>({ url: '/panel/itemIcon/duplicateGroups', data: {} })
}

export function mergeDuplicates<T>(host = '') {
  return post<T>({ url: '/panel/itemIcon/mergeDuplicates', data: { host } })
}
