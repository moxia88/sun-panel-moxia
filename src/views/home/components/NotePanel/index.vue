<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { NButton, NDrawer, NDrawerContent, NInput, NSpin, useDialog, useMessage } from 'naive-ui'
import type { NoteInfo } from '@/api/panel/note'
import { deleteNotes, editNote, getNoteList } from '@/api/panel/note'
import SvgIcon from '@/components/common/SvgIcon/index.vue'
import { t } from '@/locales'

interface Props {
  visible: boolean
}

const props = defineProps<Props>()
const emit = defineEmits<{
  (e: 'update:visible', visible: boolean): void
}>()

const ms = useMessage()
const dialog = useDialog()
const notes = ref<NoteInfo[]>([])
const selectedId = ref<number | undefined>()
const draft = ref<NoteInfo | null>(null)
const keyword = ref('')
const loading = ref(false)
const saving = ref(false)
const saveState = ref<'idle' | 'dirty' | 'saved' | 'error'>('idle')
const titleInputRef = ref<any>(null)
let saveTimer: ReturnType<typeof setTimeout> | undefined

const show = computed({
  get: () => props.visible,
  set: value => emit('update:visible', value),
})

const filteredNotes = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  if (!q)
    return notes.value
  return notes.value.filter(note =>
    note.title.toLowerCase().includes(q)
    || note.content.toLowerCase().includes(q),
  )
})

function noteTitle(note: NoteInfo) {
  return note.title.trim()
    || note.content.trim().split('\n')[0]?.slice(0, 60)
    || t('note.untitled')
}

function noteSnippet(note: NoteInfo) {
  const text = note.content.trim().replace(/\s+/g, ' ')
  return text || t('note.emptyContent')
}

function formatTime(value?: string) {
  if (!value)
    return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime()))
    return ''
  return date.toLocaleString([], {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function sortNotes() {
  notes.value.sort((a, b) => {
    if (a.pinned !== b.pinned)
      return a.pinned ? -1 : 1
    return new Date(b.updateTime || 0).getTime() - new Date(a.updateTime || 0).getTime()
  })
}

async function loadNotes() {
  loading.value = true
  try {
    const { code, data, msg } = await getNoteList<Common.ListResponse<NoteInfo[]>>()
    if (code !== 0) {
      ms.error(msg || t('note.loadFail'))
      return
    }
    notes.value = data.list || []
    sortNotes()
    const current = notes.value.find(note => note.id === selectedId.value) || notes.value[0]
    if (current) {
      selectedId.value = current.id
      draft.value = { ...current }
    }
    else {
      selectedId.value = undefined
      draft.value = null
    }
    saveState.value = 'idle'
  }
  catch {
    ms.error(t('note.loadFail'))
  }
  finally {
    loading.value = false
  }
}

async function saveDraft() {
  if (!draft.value?.id)
    return true
  if (saveTimer) {
    clearTimeout(saveTimer)
    saveTimer = undefined
  }
  saving.value = true
  try {
    const { code, data, msg } = await editNote<NoteInfo>({ ...draft.value })
    if (code !== 0) {
      saveState.value = 'error'
      ms.error(msg || t('note.saveFail'))
      return false
    }
    const index = notes.value.findIndex(note => note.id === data.id)
    if (index >= 0)
      notes.value[index] = { ...data }
    else
      notes.value.unshift({ ...data })
    if (selectedId.value === data.id)
      draft.value = { ...data }
    sortNotes()
    saveState.value = 'saved'
    return true
  }
  catch {
    saveState.value = 'error'
    ms.error(t('note.saveFail'))
    return false
  }
  finally {
    saving.value = false
  }
}

function scheduleSave() {
  saveState.value = 'dirty'
  if (saveTimer)
    clearTimeout(saveTimer)
  saveTimer = setTimeout(() => {
    saveDraft()
  }, 700)
}

async function selectNote(note: NoteInfo) {
  if (note.id === selectedId.value)
    return
  if (saveState.value === 'dirty' && !(await saveDraft()))
    return
  selectedId.value = note.id
  draft.value = { ...note }
  saveState.value = 'idle'
}

async function createNote() {
  if (saveState.value === 'dirty' && !(await saveDraft()))
    return
  try {
    const { code, data, msg } = await editNote<NoteInfo>({ title: '', content: '', pinned: false })
    if (code !== 0) {
      ms.error(msg || t('note.saveFail'))
      return
    }
    notes.value.unshift({ ...data })
    selectedId.value = data.id
    draft.value = { ...data }
    saveState.value = 'idle'
    keyword.value = ''
    await nextTick()
    titleInputRef.value?.focus()
  }
  catch {
    ms.error(t('note.saveFail'))
  }
}

async function togglePinned() {
  if (!draft.value)
    return
  draft.value.pinned = !draft.value.pinned
  await saveDraft()
}

function deleteCurrent() {
  if (!draft.value?.id)
    return
  const id = draft.value.id
  dialog.warning({
    title: t('common.warning'),
    content: t('note.deleteConfirm', { name: noteTitle(draft.value) }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      const { code, msg } = await deleteNotes([id])
      if (code !== 0) {
        ms.error(msg || t('common.deleteFail'))
        return
      }
      notes.value = notes.value.filter(note => note.id !== id)
      const next = notes.value[0]
      selectedId.value = next?.id
      draft.value = next ? { ...next } : null
      saveState.value = 'idle'
      ms.success(t('common.deleteSuccess'))
    },
  })
}

async function copyCurrent() {
  if (!draft.value)
    return
  const text = [draft.value.title.trim(), draft.value.content.trim()].filter(Boolean).join('\n\n')
  try {
    await navigator.clipboard.writeText(text)
    ms.success(t('note.copied'))
  }
  catch {
    ms.error(t('note.copyFail'))
  }
}

// immediate: lazily mounted on first open with visible=true already.
watch(() => props.visible, (visible) => {
  if (visible)
    loadNotes()
  else if (saveState.value === 'dirty')
    saveDraft()
}, { immediate: true })

onBeforeUnmount(() => {
  if (saveTimer) {
    clearTimeout(saveTimer)
    saveTimer = undefined
  }
  // Flush a pending draft instead of dropping it with the timer; the
  // request itself outlives the component.
  if (saveState.value === 'dirty')
    saveDraft()
})
</script>

<template>
  <NDrawer v-model:show="show" placement="right" :width="760" style="max-width: 100vw;">
    <NDrawerContent :title="t('note.title')" closable>
      <div class="note-toolbar">
        <NInput v-model:value="keyword" clearable :placeholder="t('note.searchPlaceholder')">
          <template #prefix>
            <SvgIcon icon="material-symbols:search" />
          </template>
        </NInput>
        <NButton type="primary" @click="createNote">
          <template #icon>
            <SvgIcon icon="material-symbols:add" />
          </template>
          {{ t('note.new') }}
        </NButton>
      </div>

      <NSpin :show="loading">
        <div class="note-layout">
          <div class="note-list">
            <button
              v-for="note in filteredNotes" :key="note.id" type="button"
              class="note-list-item" :class="{ active: note.id === selectedId }"
              @click="selectNote(note)"
            >
              <span class="note-list-title">
                <SvgIcon v-if="note.pinned" icon="material-symbols:push-pin" />
                {{ noteTitle(note) }}
              </span>
              <span class="note-list-snippet">{{ noteSnippet(note) }}</span>
              <span class="note-list-time">{{ formatTime(note.updateTime) }}</span>
            </button>
            <div v-if="!loading && filteredNotes.length === 0" class="note-empty">
              {{ keyword ? t('note.noSearchResult') : t('note.empty') }}
            </div>
          </div>

          <div v-if="draft" class="note-editor">
            <NInput
              ref="titleInputRef" v-model:value="draft.title" :maxlength="255"
              :placeholder="t('note.titlePlaceholder')" @update:value="scheduleSave"
            />
            <NInput
              v-model:value="draft.content" type="textarea" :maxlength="50000" show-count
              :placeholder="t('note.contentPlaceholder')" class="note-content"
              @update:value="scheduleSave"
            />
            <div class="note-editor-footer">
              <span class="note-save-state">
                <template v-if="saving || saveState === 'dirty'">{{ t('note.saving') }}</template>
                <template v-else-if="saveState === 'saved'">{{ t('note.saved') }}</template>
                <template v-else-if="saveState === 'error'">{{ t('note.saveFail') }}</template>
                <template v-else>{{ formatTime(draft.updateTime) }}</template>
              </span>
              <div class="note-actions">
                <NButton size="small" secondary @click="togglePinned">
                  <template #icon>
                    <SvgIcon icon="material-symbols:push-pin" />
                  </template>
                  {{ draft.pinned ? t('note.unpin') : t('note.pin') }}
                </NButton>
                <NButton size="small" secondary @click="copyCurrent">
                  <template #icon>
                    <SvgIcon icon="material-symbols:content-copy-outline" />
                  </template>
                  {{ t('note.copy') }}
                </NButton>
                <NButton size="small" type="error" tertiary @click="deleteCurrent">
                  <template #icon>
                    <SvgIcon icon="material-symbols:delete-outline" />
                  </template>
                  {{ t('common.delete') }}
                </NButton>
              </div>
            </div>
          </div>

          <div v-else class="note-editor note-editor-empty">
            <SvgIcon icon="material-symbols:edit-note-outline" class="note-empty-icon" />
            <p>{{ t('note.emptyHint') }}</p>
            <NButton type="primary" @click="createNote">
              {{ t('note.new') }}
            </NButton>
          </div>
        </div>
      </NSpin>
    </NDrawerContent>
  </NDrawer>
</template>

<style scoped>
.note-toolbar {
  display: flex;
  gap: 10px;
  margin-bottom: 14px;
}

.note-layout {
  display: grid;
  grid-template-columns: 230px minmax(0, 1fr);
  gap: 14px;
  min-height: calc(100vh - 150px);
}

.note-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: calc(100vh - 150px);
  overflow-y: auto;
  padding-right: 2px;
}

.note-list-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  width: 100%;
  padding: 11px 12px;
  border: 1px solid rgba(128, 128, 128, 0.22);
  border-radius: 12px;
  background: transparent;
  color: inherit;
  text-align: left;
  cursor: pointer;
}

.note-list-item:hover,
.note-list-item.active {
  border-color: rgba(24, 160, 88, 0.65);
  background: rgba(24, 160, 88, 0.09);
}

.note-list-title {
  display: flex;
  align-items: center;
  gap: 5px;
  overflow: hidden;
  font-weight: 650;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.note-list-snippet {
  display: -webkit-box;
  overflow: hidden;
  color: #8a8f98;
  font-size: 12px;
  line-height: 1.45;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.note-list-time {
  color: #9aa0aa;
  font-size: 11px;
}

.note-empty {
  padding: 28px 8px;
  color: #8a8f98;
  text-align: center;
}

.note-editor {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}

.note-content {
  flex: 1;
}

.note-content :deep(textarea) {
  min-height: calc(100vh - 310px) !important;
  line-height: 1.7;
}

.note-editor-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.note-save-state {
  color: #8a8f98;
  font-size: 12px;
}

.note-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.note-editor-empty {
  align-items: center;
  justify-content: center;
  color: #8a8f98;
}

.note-empty-icon {
  font-size: 54px;
  opacity: 0.55;
}

@media (max-width: 640px) {
  .note-layout {
    grid-template-columns: 1fr;
    min-height: 0;
  }

  .note-list {
    max-height: 190px;
  }

  .note-content :deep(textarea) {
    min-height: 300px !important;
  }
}
</style>
