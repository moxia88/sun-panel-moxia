import { post } from '@/utils/request'

export interface NoteInfo {
  id?: number
  title: string
  content: string
  pinned: boolean
  userId?: number
  createTime?: string
  updateTime?: string
}

export function getNoteList<T>() {
  return post<T>({
    url: '/panel/note/getList',
  })
}

export function editNote<T>(note: NoteInfo) {
  return post<T>({
    url: '/panel/note/edit',
    data: note,
  })
}

export function deleteNotes<T>(ids: number[]) {
  return post<T>({
    url: '/panel/note/deletes',
    data: { ids },
  })
}
