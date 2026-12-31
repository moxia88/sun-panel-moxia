import { post } from '@/utils/request'

export function getList<T>() {
  return post<T>({
    url: '/file/getList',
  })
}

export function deletes<T>(ids: number[]) {
  return post<T>({
    url: '/file/deletes',
    data: { ids },
  })
}

export interface CleanupUnusedImage {
  src: string
  fileName: string
  size: number
  orphan: boolean
}

export interface CleanupUnusedIconsResult {
  dryRun: boolean
  allUsers: boolean
  scanned: number
  usedCount: number
  count: number
  totalSize: number
  deleted: number
  deletedSize: number
  failed: number
  list: CleanupUnusedImage[]
}

export function cleanupUnusedIcons<T>(dryRun: boolean) {
  return post<T>({
    url: '/file/cleanupUnusedIcons',
    data: { dryRun },
  })
}
