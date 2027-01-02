<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { UploadFileInfo } from 'naive-ui'
import { NAlert, NButton, NCheckbox, NCheckboxGroup, NDivider, NInput, NSelect, NSpace, NUpload, useMessage } from 'naive-ui'
import RoundCardModal from '@/components/common/RoundCardModal/index.vue'
import SvgIcon from '@/components/common/SvgIcon/index.vue'
import type { IconGroup, ImportJsonResult } from '@/utils/jsonImportExport'
import { ConfigVersionLowError, FormatError, exportJson, importJsonString } from '@/utils/jsonImportExport'
import type { BookmarkImportResult, BookmarkMergeMode } from '@/utils/bookmarkImport'
import { isBookmarkHtml, normalizeHostname, parseBookmarkHtml } from '@/utils/bookmarkImport'
import { get as getAbout } from '@/api/system/about'
import { edit as addGroup, getList as getGroupList } from '@/api/panel/itemIconGroup'
import { addMultiple as addMultipleIcons, edit as editIcon, fillMissingIcons, getListByGroupId } from '@/api/panel/itemIcon'
import type { FillMissingIconsResult } from '@/api/panel/itemIcon'

import { t } from '@/locales'

interface ItemGroup extends Panel.ItemIconGroup {
  items?: Panel.ItemInfo[]
}

interface ImportGroup {
  title: string
  sort?: number
  children: Panel.ItemInfo[]
}

const ms = useMessage()

const fileData = ref<string | null>(null)
const importKind = ref<'json' | 'html' | null>(null)
const importWarning = ref<string[]>([])
const importRoundModalShow = ref(false)
const exportRoundModalShow = ref(false)
const loading = ref(false)
const uploadLoading = ref(false)
const version = ref('')
const debug = ref(false)
const mergeMode = ref<BookmarkMergeMode>('both')

const importObj = ref<ImportJsonResult | null>(null)
const bookmarkObj = ref<BookmarkImportResult | null>(null)

const importItems = ref<string[]>(['icons'])
const checkedItems = ref<string[]>(['icons'])

const mergeOptions = [
  { label: t('apps.exportImport.mergeBoth'), value: 'both' },
  { label: t('apps.exportImport.mergeSameDomain'), value: 'domain' },
  { label: t('apps.exportImport.mergeSameTitle'), value: 'title' },
  { label: t('apps.exportImport.mergeNone'), value: 'none' },
]

function normalizeTitle(title: string) {
  return title.trim().replace(/\s+/g, ' ').toLocaleLowerCase()
}

function allLinks(item: Panel.ItemInfo): Panel.ItemUrl[] {
  const links: Panel.ItemUrl[] = []
  if (item.url)
    links.push({ name: '主链接', url: item.url, lanUrl: item.lanUrl || '' })
  for (const link of item.urls || [])
    links.push(link)
  return links
}

function importGroups(): ImportGroup[] {
  if (importKind.value === 'html')
    return bookmarkObj.value?.groups || []

  return (importObj.value?.geticons() || []).map(group => ({
    title: group.title,
    sort: group.sort,
    children: group.children.map(icon => ({
      title: icon.title,
      sort: icon.sort,
      icon: icon.icon,
      url: icon.url,
      lanUrl: icon.lanUrl,
      urls: icon.urls || [],
      description: icon.description,
      openMethod: icon.openMethod,
    })),
  }))
}

// Import JSON config or browser bookmark HTML. Existing groups with the same
// title are reused; same-title cards gain the new addresses as extra links
// instead of being duplicated.
async function importIcons(): Promise<string | null> {
  const groups = importGroups()
  const batchSize = 50
  if (groups.length === 0)
    return t('apps.exportImport.errorConfigFileFormat')

  try {
    const existingGroupsResponse = await getGroupList<Common.ListResponse<ItemGroup[]>>()
    if (existingGroupsResponse.code !== 0)
      return existingGroupsResponse.msg

    const groupIdByTitle = new Map<string, number>()
    let nextGroupSort = 1
    for (const group of existingGroupsResponse.data.list) {
      if (group.id && group.title)
        groupIdByTitle.set(normalizeTitle(group.title), group.id)
      nextGroupSort = Math.max(nextGroupSort, (group.sort || 0) + 1)
    }

    for (const element of groups) {
      let groupId = groupIdByTitle.get(normalizeTitle(element.title))
      const groupAlreadyExisted = Boolean(groupId)

      if (!groupId) {
        const createGroupResponse = await addGroup<Panel.ItemIconGroup>({
          title: element.title,
          sort: nextGroupSort++,
        })
        if (createGroupResponse.code !== 0)
          return createGroupResponse.msg
        groupId = createGroupResponse.data?.id
        if (groupId)
          groupIdByTitle.set(normalizeTitle(element.title), groupId)
      }
      if (!groupId)
        return t('common.unknownError')

      const existingByTitle = new Map<string, Panel.ItemInfo>()
      const existingByDomain = new Map<string, Panel.ItemInfo>()
      const existingUrls = new Set<string>()
      if (groupAlreadyExisted) {
        const existingResponse = await getListByGroupId<Common.ListResponse<Panel.ItemInfo[]>>(groupId)
        if (existingResponse.code === 0) {
          for (const item of existingResponse.data.list) {
            existingByTitle.set(normalizeTitle(item.title), item)
            for (const link of allLinks(item)) {
              const hostname = normalizeHostname(link.url)
              if (hostname && !existingByDomain.has(hostname))
                existingByDomain.set(hostname, item)
              if (link.url)
                existingUrls.add(link.url.toLowerCase())
              if (link.lanUrl)
                existingUrls.add(link.lanUrl.toLowerCase())
            }
          }
        }
      }

      let addIcons: Panel.ItemInfo[] = []
      const flush = async () => {
        if (addIcons.length === 0)
          return null
        const response = await addMultipleIcons(addIcons)
        addIcons = []
        return response.code === 0 ? null : response.msg
      }

      for (const iconElement of element.children) {
        const existing = (mergeMode.value === 'both' || mergeMode.value === 'title'
          ? existingByTitle.get(normalizeTitle(iconElement.title))
          : undefined)
          || (mergeMode.value === 'both' || mergeMode.value === 'domain'
            ? existingByDomain.get(normalizeHostname(iconElement.url))
            : undefined)

        if (existing) {
          const known = new Set(allLinks(existing).flatMap(link => [link.url, link.lanUrl || '']).filter(Boolean).map(url => url.toLowerCase()))
          const additions = allLinks(iconElement).filter(link => link.url && !known.has(link.url.toLowerCase()))
          if (additions.length > 0) {
            existing.urls = [...(existing.urls || []), ...additions.map((link, index) => ({
              name: link.name && link.name !== '主链接' ? link.name : (normalizeTitle(iconElement.title) !== normalizeTitle(existing.title) ? iconElement.title : `备用链接${(existing.urls?.length || 0) + index + 1}`),
              url: link.url,
              lanUrl: link.lanUrl || '',
            }))]
            const response = await editIcon(existing)
            if (response.code !== 0)
              return response.msg
          }
          continue
        }

        if (iconElement.url && existingUrls.has(iconElement.url.toLowerCase()))
          continue

        addIcons.push({
          ...iconElement,
          urls: iconElement.urls || [],
          itemIconGroupId: groupId,
        })
        if (iconElement.url)
          existingUrls.add(iconElement.url.toLowerCase())

        if (addIcons.length === batchSize) {
          const errMsg = await flush()
          if (errMsg)
            return errMsg
        }
      }

      const errMsg = await flush()
      if (errMsg)
        return errMsg
    }
    return null
  }
  catch (error) {
    if (error instanceof Error)
      return `${t('common.failed')}: ${error.message}`
    return t('common.unknownError')
  }
}

async function exportIcons(): Promise<IconGroup[]> {
  const iconGroups: IconGroup[] = []
  const { code, data } = await getGroupList<Common.ListResponse<ItemGroup[]>>()

  if (code === 0) {
    await Promise.all(data.list.map(async (element) => {
      const group: IconGroup = {
        title: element.title as string,
        sort: element.sort as 0,
        children: [],
      }
      const res = await getListByGroupId<Common.ListResponse<Panel.ItemInfo[]>>(element.id)
      if (res.code === 0) {
        for (const iconElement of res.data.list) {
          group.children.push({
            icon: iconElement.icon,
            sort: iconElement.sort || 99999,
            title: iconElement.title,
            url: iconElement.url,
            lanUrl: iconElement.lanUrl || '',
            urls: iconElement.urls || [],
            description: iconElement.description || '',
            tags: iconElement.tags || [],
            openMethod: iconElement.openMethod || 1,
          })
        }
      }
      iconGroups.push(group)
    }))
  }
  return iconGroups
}

onMounted(() => {
  interface Version {
    versionName: string
    versionCode: number
  }
  getAbout<Version>().then((res) => {
    if (res.code === 0)
      version.value = res.data.versionName
  })
})

function handleFileChange(options: { file: UploadFileInfo; fileList: Array<UploadFileInfo> }) {
  if (!options.file.file)
    return
  uploadLoading.value = true
  const reader = new FileReader()
  reader.onload = () => {
    if (reader.result) {
      fileData.value = reader.result as string
      importCheck()
    }
    else {
      ms.error(`${t('common.failed')}: ${t('common.repeatLater')}`)
    }
    uploadLoading.value = false
  }
  reader.onerror = () => {
    uploadLoading.value = false
    ms.error(`${t('common.failed')}: ${t('common.repeatLater')}`)
  }
  reader.readAsText(options.file.file)
}

function parseBookmarkFile() {
  if (!fileData.value)
    return
  bookmarkObj.value = parseBookmarkHtml(fileData.value, { mergeMode: mergeMode.value })
  if (bookmarkObj.value.totalCards === 0)
    throw new FormatError('no bookmarks found')
}

function handleMergeChange() {
  if (importKind.value === 'html' && fileData.value) {
    try {
      parseBookmarkFile()
    }
    catch {
      ms.error(t('apps.exportImport.errorConfigFileFormat'))
    }
  }
}

function importCheck() {
  importWarning.value = []
  importObj.value = null
  bookmarkObj.value = null
  importKind.value = null
  if (!fileData.value)
    return

  try {
    if (isBookmarkHtml(fileData.value)) {
      importKind.value = 'html'
      parseBookmarkFile()
    }
    else {
      importKind.value = 'json'
      importObj.value = importJsonString(fileData.value)
      if (!importObj.value)
        throw new FormatError('file format error')
      if (!importObj.value.isPassCheckMd5())
        importWarning.value.push(t('apps.exportImport.fileModified'))
      if (!importObj.value.isPassCheckConfigVersionOld())
        importWarning.value.push(t('apps.exportImport.warnConfigFileLow'))
      if (!importObj.value.isPassCheckConfigVersionNew())
        importWarning.value.push(t('apps.exportImport.softwareVersionLow'))
    }
    importRoundModalShow.value = true
  }
  catch (error) {
    importKind.value = null
    if (error instanceof ConfigVersionLowError)
      ms.error(t('apps.exportImport.errorConfigFileLow'))
    else
      ms.error(t('apps.exportImport.errorConfigFileFormat'))
  }
}

async function handleStartExport() {
  loading.value = true
  try {
    const exportResult = exportJson(version.value)
    if (checkedItems.value.includes('icons'))
      exportResult.addIconsData(await exportIcons())
    fileData.value = exportResult.string()
    exportResult.exportFile()
    exportRoundModalShow.value = false
  }
  finally {
    loading.value = false
  }
}

async function handleStartImport() {
  loading.value = true
  try {
    if (checkedItems.value.includes('icons')) {
      const errMsg = await importIcons()
      if (errMsg !== null) {
        ms.error(`${t('common.failed')}:${errMsg}`)
        return
      }
    }
    importRoundModalShow.value = false
    ms.success(`${t('common.success')}, ${t('common.refreshPage')}`)
    // Auto-fill missing icons in the background; never block the import.
    if (checkedItems.value.includes('icons')) {
      ms.info('正在后台自动补全缺失图标…')
      fillMissingIcons<FillMissingIconsResult>(false)
        .then(({ code, data }) => {
          if (code === 0 && data)
            ms.success(`图标补全完成：补上 ${data.filled} 张，失败 ${data.failed} 张，刷新页面查看`)
        })
        .catch(() => {})
    }
  }
  finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="pt-2">
    <NAlert type="info" :bordered="false">
      <p>{{ $t('apps.exportImport.tip') }}</p>
      <p>{{ $t('apps.exportImport.bookmarkTip') }}</p>
    </NAlert>
    <div class="flex justify-center m-[50px]">
      <div class="m-[10px]">
        <NUpload
          accept=".html,.htm,.sun-panel.json,.sunpanel.json"
          directory-dnd
          :default-upload="false"
          :show-file-list="false"
          @change="handleFileChange"
        >
          <NButton type="info" size="large" :loading="uploadLoading">
            <template #icon>
              <SvgIcon icon="fa6:solid-file-import" />
            </template>
            {{ $t('apps.exportImport.import') }}
          </NButton>
        </NUpload>
      </div>
      <div class="m-[10px]">
        <NButton type="info" size="large" @click="exportRoundModalShow = !exportRoundModalShow">
          <template #icon>
            <SvgIcon icon="fa6:solid-file-export" />
          </template>
          {{ $t('apps.exportImport.export') }}
        </NButton>
      </div>
    </div>

    <div v-if="debug">
      <NButton @click="importCheck">
        检查导入
      </NButton>
      <NButton @click="fileData = ''">
        清空导入数据
      </NButton>
      <NInput v-model:value="fileData" type="textarea" placeholder="基本的 Textarea" />
    </div>

    <RoundCardModal v-model:show="importRoundModalShow" style="max-width: 460px;" :title="$t('apps.exportImport.import')">
      <div v-if="importWarning.length > 0">
        <NAlert :title="$t('common.warning')" type="warning">
          <div v-for="(text, index) in importWarning" :key="index">
            {{ text }}
          </div>
        </NAlert>
      </div>

      <NAlert v-if="importKind === 'html' && bookmarkObj" type="success" :bordered="false" class="mt-3">
        {{ $t('apps.exportImport.bookmarkSummary', {
          bookmarks: bookmarkObj.totalBookmarks,
          groups: bookmarkObj.groups.length,
          cards: bookmarkObj.totalCards,
          merged: bookmarkObj.mergedLinks,
          skipped: bookmarkObj.skipped,
        }) }}
      </NAlert>

      <NDivider title-placement="left">
        {{ $t('apps.exportImport.selectImportData') }}
      </NDivider>
      <NSpace justify="center" style="margin-top: 20px;">
        <NCheckboxGroup v-model:value="checkedItems">
          <NCheckbox v-if="importItems.includes('icons')" value="icons" :label="$t('apps.exportImport.moduleIcon')" />
          <NCheckbox v-if="importItems.includes('style')" value="style" :label="$t('apps.exportImport.moduleStyle')" />
        </NCheckboxGroup>
      </NSpace>
      <div class="mt-4">
        <div class="mb-2 text-center text-sm opacity-70">
          {{ $t('apps.exportImport.mergeMode') }}
        </div>
        <NSelect v-model:value="mergeMode" :options="mergeOptions" @update:value="handleMergeChange" />
      </div>
      <NSpace justify="center">
        <div class="mt-[30px]">
          <NButton type="success" :disabled="checkedItems.length === 0" :loading="loading" @click="handleStartImport">
            {{ $t('common.continue') }}
          </NButton>
        </div>
      </NSpace>
    </RoundCardModal>

    <RoundCardModal v-model:show="exportRoundModalShow" style="max-width: 400px;" :title="$t('apps.exportImport.export')">
      <NDivider title-placement="left">
        {{ $t('apps.exportImport.selectExportData') }}
      </NDivider>
      <NSpace justify="center" style="margin-top: 20px;">
        <NCheckboxGroup v-model:value="checkedItems">
          <NCheckbox v-if="importItems.includes('icons')" value="icons" :label="$t('apps.exportImport.moduleIcon')" />
          <NCheckbox v-if="importItems.includes('style')" value="style" :label="$t('apps.exportImport.moduleStyle')" />
        </NCheckboxGroup>
      </NSpace>
      <NSpace justify="center">
        <div class="mt-[50px]">
          <NButton type="success" :disabled="checkedItems.length === 0" :loading="loading" @click="handleStartExport">
            {{ $t('common.continue') }}
          </NButton>
        </div>
      </NSpace>
    </RoundCardModal>
  </div>
</template>
