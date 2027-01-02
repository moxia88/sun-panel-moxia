<script lang="ts">
export default { name: 'UploadFileManager' }
</script>

<script setup lang="ts">
import { NAlert, NButton, NButtonGroup, NCard, NCheckbox, NEllipsis, NGrid, NGridItem, NImage, NImageGroup, NSpin, useDialog, useMessage } from 'naive-ui'
import { computed, onDeactivated, onMounted, ref } from 'vue'
import { deletes, getList } from '@/api/system/file'
import { set as savePanelConfig } from '@/api/panel/userConfig'
import RoundCardModal from '@/components/common/RoundCardModal/index.vue'
import SvgIcon from '@/components/common/SvgIcon/index.vue'
import { copyToClipboard, timeFormat } from '@/utils/cmn'
import { t } from '@/locales'
import { usePanelState } from '@/store'

interface InfoModalState {
  title: string
  show: boolean
  fileInfo: File.Info | null
}
const imageList = ref<File.Info[]>([])
const ms = useMessage()
const dialog = useDialog()
const panelStore = usePanelState()
const loading = ref(false)
const selectMode = ref(false)
const selectedIds = ref<number[]>([])
// Default to wallpapers: this manager was originally for uploaded
// wallpapers, cached site icons now have their own tab.
const activeTab = ref<'all' | 'wallpaper' | 'icon'>('wallpaper')

function fileKind(item: File.Info): 'icon' | 'wallpaper' {
  if (item.kind)
    return item.kind
  const name = (item.fileName || '').toLowerCase()
  if (name === 'favicon' || name === 'sucai999' || item.ext === '.ico')
    return 'icon'
  return /\.(png|jpe?g|gif|webp|svg|bmp|avif)$/.test(name) ? 'wallpaper' : 'icon'
}

const counts = computed(() => ({
  all: imageList.value.length,
  wallpaper: imageList.value.filter(item => fileKind(item) === 'wallpaper').length,
  icon: imageList.value.filter(item => fileKind(item) === 'icon').length,
}))

const visibleList = computed(() =>
  activeTab.value === 'all' ? imageList.value : imageList.value.filter(item => fileKind(item) === activeTab.value),
)

function setTab(tab: 'all' | 'wallpaper' | 'icon') {
  activeTab.value = tab
  selectedIds.value = []
}

function toggleSelect(id: number) {
  const i = selectedIds.value.indexOf(id)
  if (i >= 0)
    selectedIds.value.splice(i, 1)
  else
    selectedIds.value.push(id)
}

function selectAll() {
  selectedIds.value = visibleList.value.map(item => item.id as number)
}

function invertSelect() {
  const all = visibleList.value.map(item => item.id as number)
  selectedIds.value = all.filter(id => !selectedIds.value.includes(id))
}

function exitSelectMode() {
  selectMode.value = false
  selectedIds.value = []
}

function handleBatchDelete() {
  if (!selectedIds.value.length)
    return
  dialog.warning({
    title: t('common.warning'),
    content: t('apps.uploadsFileManager.batchDeleteConfirm', { count: selectedIds.value.length }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      try {
        const { code, msg } = await deletes([...selectedIds.value])
        if (code === 0) {
          ms.success(t('common.success'))
          exitSelectMode()
          getFileList()
        }
        else {
          ms.error(`${t('common.failed')}:${msg}`)
        }
      }
      catch {
        ms.error(t('common.failed'))
      }
    },
  })
}
const infoModalState = ref<InfoModalState>({
  show: false,
  title: '',
  fileInfo: null,
})

async function getFileList() {
  loading.value = true
  try {
    const { code, data } = await getList<Common.ListResponse<File.Info[]>>()
    if (code === 0)
      imageList.value = data.list || []
  }
  catch {
    // keep the previous list; loading must not stick on
  }
  finally {
    loading.value = false
  }
}

// Excluded from KeepAlive, so a fresh mount refetches; if that ever
// changes, still drop selection and refresh the list on re-entry.
onDeactivated(() => {
  exitSelectMode()
  infoModalState.value.show = false
})

async function copyImageUrl(text: string) {
  const res = await copyToClipboard(text)
  if (res)
    ms.success(t('apps.uploadsFileManager.copySuccess'))

  else
    ms.error(t('apps.uploadsFileManager.copyFailed'))
}

function handleDelete(id: number) {
  dialog.warning({
    title: t('common.warning'),
    content: t('apps.uploadsFileManager.deleteWarningText'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: () => {
      deletesImges(id)
    },
  })
}

async function deletesImges(id: number) {
  try {
    const { code, msg } = await deletes([id])
    if (code === 0) {
      getFileList()
      ms.success(t('common.success'))
    }
    else {
      ms.error(`${t('common.failed')}:${msg}`)
    }
  }
  catch (error) {
    ms.error(t('common.failed'))
  }
}

function handleInfoClick(fileInfo: File.Info) {
  infoModalState.value.fileInfo = fileInfo
  infoModalState.value.show = true
}

function handleSetWallpaper(imgSrc: string) {
  panelStore.panelConfig.backgroundImageSrc = imgSrc
  savePanelConfig({ panel: panelStore.panelConfig })
}

onMounted(() => {
  getFileList()
})
</script>

<template>
  <div class="bg-slate-200 dark:bg-zinc-900 p-2 h-full">
    <NSpin v-show="loading" size="small" />
    <NAlert type="info" :bordered="false">
      {{ $t('apps.uploadsFileManager.alertText') }}
    </NAlert>
    <NButtonGroup class="mt-2">
      <NButton size="small" :type="activeTab === 'wallpaper' ? 'primary' : 'default'" @click="setTab('wallpaper')">
        {{ $t('apps.uploadsFileManager.tabWallpaper') }} ({{ counts.wallpaper }})
      </NButton>
      <NButton size="small" :type="activeTab === 'icon' ? 'primary' : 'default'" @click="setTab('icon')">
        {{ $t('apps.uploadsFileManager.tabIcon') }} ({{ counts.icon }})
      </NButton>
      <NButton size="small" :type="activeTab === 'all' ? 'primary' : 'default'" @click="setTab('all')">
        {{ $t('apps.uploadsFileManager.tabAll') }} ({{ counts.all }})
      </NButton>
    </NButtonGroup>
    <div v-if="visibleList.length" class="flex flex-wrap items-center gap-2 mt-2">
      <NButton v-if="!selectMode" size="small" @click="selectMode = true">
        {{ $t('apps.uploadsFileManager.multiSelect') }}
      </NButton>
      <template v-else>
        <span class="text-sm">{{ $t('apps.uploadsFileManager.selectedCount', { count: selectedIds.length }) }}</span>
        <NButton size="small" @click="selectAll">{{ $t('apps.uploadsFileManager.selectAll') }}</NButton>
        <NButton size="small" @click="invertSelect">{{ $t('apps.uploadsFileManager.invertSelect') }}</NButton>
        <NButton size="small" type="error" :disabled="!selectedIds.length" @click="handleBatchDelete">
          {{ $t('apps.uploadsFileManager.batchDelete') }}
        </NButton>
        <NButton size="small" @click="exitSelectMode">{{ $t('apps.uploadsFileManager.doneSelect') }}</NButton>
      </template>
    </div>
    <div class="flex justify-center mt-2">
      <div v-if="visibleList.length === 0 && !loading" class="flex">
        {{ $t('apps.uploadsFileManager.nothingText') }}
      </div>
      <NImageGroup v-else>
        <NGrid cols="2 300:2 600:4 900:6 1100:9" :x-gap="5" :y-gap="5">
          <NGridItem v-for="item in visibleList" :key="item.id">
            <NCard size="small" style="border-radius: 5px;" :bordered="true" :class="selectMode && selectedIds.includes(item.id as number) ? 'outline outline-2 outline-emerald-500' : ''">
              <template #cover>
                <div class="card transparent-grid relative" @click="selectMode && toggleSelect(item.id as number)">
                  <NImage :lazy="true" style="object-fit: contain;height: 100%;" :src="item.src" :preview-disabled="selectMode" />
                  <NCheckbox v-if="selectMode" class="absolute left-1 top-1" :checked="selectedIds.includes(item.id as number)" @click.stop @update:checked="toggleSelect(item.id as number)" />
                </div>
              </template>
              <template #footer>
                <span class="text-xs">
                  <NEllipsis>
                    {{ item.fileName }}
                  </NEllipsis>
                </span>
                <div class="flex justify-center mt-[10px]">
                  <NButtonGroup>
                    <NButton size="tiny" tertiary style="cursor: pointer;" :title="$t('apps.uploadsFileManager.copyLink')" @click="copyImageUrl(item.src)">
                      <template #icon>
                        <SvgIcon icon="ion-copy" />
                      </template>
                    </NButton>
                    <NButton size="tiny" tertiary style="cursor: pointer;" :title="timeFormat(item.createTime)" @click="handleInfoClick(item)">
                      <template #icon>
                        <SvgIcon icon="mdi-information-box-outline" />
                      </template>
                    </NButton>
                    <NButton v-if="fileKind(item) === 'wallpaper'" size="tiny" tertiary style="cursor: pointer;" :title="$t('apps.uploadsFileManager.setWallpaper')" @click="handleSetWallpaper(item.src)">
                      <template #icon>
                        <SvgIcon icon="lucide:wallpaper" />
                      </template>
                    </NButton>
                    <NButton size="tiny" tertiary type="error" style="cursor: pointer;" :title="$t('common.delete')" @click="handleDelete(item.id as number)">
                      <template #icon>
                        <SvgIcon icon="material-symbols-delete" />
                      </template>
                    </NButton>
                  </NButtonGroup>
                </div>
              </template>
            </NCard>
          </NGridItem>
        </NGrid>
      </NImageGroup>
    </div>

    <RoundCardModal v-model:show="infoModalState.show" style="max-width: 300px;" size="small" :title="$t('apps.uploadsFileManager.infoTitle')">
      <div>
        <div>
          <div class="mb-2">
            <span class="text-slate-500">
              {{ $t('apps.uploadsFileManager.fileName') }}
            </span>
            <div class="text-xs">
              {{ infoModalState.fileInfo?.fileName }}
            </div>
          </div>
          <div class="mb-2">
            <span class="text-slate-500">
              {{ $t('apps.uploadsFileManager.path') }}
            </span>
            <div class="text-xs">
              {{ infoModalState.fileInfo?.src }}
            </div>
          </div>
          <div class="mb-2">
            <span class="text-slate-500">
              {{ $t('apps.uploadsFileManager.uploadTime') }}
            </span>
            <div class="text-xs">
              {{ timeFormat(infoModalState.fileInfo?.createTime) }}
            </div>
          </div>
        </div>
      </div>
    </RoundCardModal>
  </div>
</template>

<style scoped>
.card {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 80px;
}

.transparent-grid {
  background-image: linear-gradient(45deg, #f0f0f0 25%, transparent 25%, transparent 75%, #f0f0f0 75%),
    linear-gradient(45deg, #f0f0f0 25%, transparent 25%, transparent 75%, #f0f0f0 75%);
  background-size: 16px 16px;
  background-position: 0 0, 8px 8px;
}
</style>
