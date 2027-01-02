<script setup lang="ts">
import { VueDraggable } from 'vue-draggable-plus'
import { NBackTop, NButton, NButtonGroup, NDropdown, NModal, NSkeleton, NSpin, useDialog, useMessage } from 'naive-ui'
import { computed, defineAsyncComponent, defineComponent, h, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { AppIcon } from './components'
import { Clock, SearchBox, SystemMonitor } from '@/components/deskModule'
import SvgIcon from '@/components/common/SvgIcon/index.vue'
import { deletes, edit, getListAll, recordClick, saveSort } from '@/api/panel/itemIcon'
import { getList as getGroupList, saveSort as saveGroupSort } from '@/api/panel/itemIconGroup'

import { setTitle, updateLocalUserInfo } from '@/utils/cmn'
import { useAuthStore, usePanelState } from '@/store'
import { PanelPanelConfigStyleEnum, PanelStateNetworkModeEnum } from '@/enums'
import { VisitMode } from '@/enums/auth'
import { router } from '@/router'
import { t } from '@/locales'
import { matchesKeyword, pinyinVersion } from '@/utils/pinyinSearch'
import { avatarColor, avatarInitial } from '@/utils/avatar'

// Low-frequency panels load on first open, not with the homepage chunk:
// they are only mounted (v-if below) after their open state first turns
// true, and stay mounted afterwards. A failed chunk auto-retries once,
// then shows a retry button instead of a dead blank panel.
function lazyPanel(loader: () => Promise<any>) {
  // Props/listeners are forwarded through attrs. The error button
  // reloads the page: browsers cache a failed dynamic import in the
  // module map, so re-importing the same chunk URL in-page keeps
  // failing (verified with Playwright route-abort); a reload also
  // picks up fresh chunk hashes after a deployment.
  return defineComponent({
    inheritAttrs: false,
    setup(_props, { attrs }) {
      const comp = shallowRef<any>(makeAsync())
      function makeAsync() {
        return defineAsyncComponent({
          loader,
          delay: 300,
          timeout: 20000,
          loadingComponent: defineComponent({
            setup: () => () => h('div', {
              style: 'position:fixed;inset:0;z-index:3000;display:flex;align-items:center;justify-content:center;color:#fff;text-shadow:0 1px 8px rgba(0,0,0,.8)',
            }, 'loading...'),
          }),
          errorComponent: defineComponent({
            props: { error: { type: Object, default: null } },
            setup: () => () => h('div', {
              style: 'position:fixed;inset:0;z-index:3000;display:flex;flex-direction:column;gap:12px;align-items:center;justify-content:center;color:#fff;text-shadow:0 1px 8px rgba(0,0,0,.8)',
            }, [
              h('span', t('common.loadFailed')),
              h(NButton, { size: 'small', onClick: () => window.location.reload() }, { default: () => t('common.retry') }),
            ]),
          }),
          onError(_error, retry, fail, attempts) {
            if (attempts <= 1)
              setTimeout(retry, 600)
            else
              fail()
          },
        })
      }
      return () => h(comp.value, { ...attrs })
    },
  })
}
const EditItem = lazyPanel(() => import('./components/EditItem/index.vue'))
const AppStarter = lazyPanel(() => import('./components/AppStarter/index.vue'))
const NotePanel = lazyPanel(() => import('./components/NotePanel/index.vue'))

interface ItemGroup extends Panel.ItemIconGroup {
  sortStatus?: boolean
  hoverStatus: boolean
  items?: Panel.ItemInfo[]
}

const ms = useMessage()
const dialog = useDialog()
const panelState = usePanelState()
const authStore = useAuthStore()

const scrollContainerRef = ref<HTMLElement | undefined>(undefined)

const editItemInfoShow = ref<boolean>(false)
const editItemInfoData = ref<Panel.ItemInfo | null>(null)
const windowShow = ref<boolean>(false)
const windowSrc = ref<string>('')
const windowTitle = ref<string>('')

const windowIframeRef = ref(null)
const windowIframeIsLoad = ref<boolean>(false)

const dropdownMenuX = ref(0)
const dropdownMenuY = ref(0)
const dropdownShow = ref(false)
const dropdownMode = ref<'context' | 'links'>('context')
const currentRightSelectItem = ref<Panel.ItemInfo | null>(null)
const currentAddItenIconGroupId = ref<number | undefined>()

const settingModalShow = ref(false)
const settingInitialApp = ref<string | undefined>(undefined)
const accountAvatarError = ref(false)
watch(() => authStore.userInfo?.headImage, () => {
  accountAvatarError.value = false
})
const accountDisplayName = computed(() => authStore.userInfo?.name || authStore.userInfo?.username || '')
function openAccountSettings() {
  settingInitialApp.value = 'UserInfo'
  settingModalShow.value = true
}
const selectModeGroupId = ref<number | null>(null)
const selectedItemIds = ref<number[]>([])
const selectedIdSet = computed(() => new Set(selectedItemIds.value))

function isSelectMode(itemGroup: ItemGroup) {
  return selectModeGroupId.value !== null && selectModeGroupId.value === itemGroup.id
}

function toggleSelectMode(itemGroup: ItemGroup) {
  if (isSelectMode(itemGroup)) {
    selectModeGroupId.value = null
    selectedItemIds.value = []
  }
  else {
    selectModeGroupId.value = itemGroup.id as number
    selectedItemIds.value = []
  }
}

function toggleSelectItem(item: Panel.ItemInfo) {
  const id = item.id as number
  if (selectedItemIds.value.includes(id))
    selectedItemIds.value = selectedItemIds.value.filter(v => v !== id)
  else
    selectedItemIds.value = [...selectedItemIds.value, id]
}

function selectAllInGroup(itemGroup: ItemGroup) {
  selectedItemIds.value = (itemGroup.items || []).map(item => item.id as number)
}

function invertSelectInGroup(itemGroup: ItemGroup) {
  const all = (itemGroup.items || []).map(item => item.id as number)
  selectedItemIds.value = all.filter(id => !selectedItemIds.value.includes(id))
}

function handleBatchDelete() {
  if (!selectedItemIds.value.length)
    return
  dialog.warning({
    title: t('common.warning'),
    content: t('panelHome.batchDeleteConfirm', { count: selectedItemIds.value.length }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: () => {
      deletes([...selectedItemIds.value]).then(({ code, msg }) => {
        if (code === 0) {
          ms.success(t('common.deleteSuccess'))
          selectModeGroupId.value = null
          selectedItemIds.value = []
          getList()
        }
        else {
          ms.error(`${t('common.deleteFail')}:${msg}`)
        }
      })
    },
  })
}
const notePanelShow = ref(false)
// Lazy panels mount on first open and stay mounted (state preserved,
// chunk requested only then -- never on homepage load).
const editItemMounted = ref(false)
const appStarterMounted = ref(false)
const notePanelMounted = ref(false)
watch(editItemInfoShow, (v) => { if (v) editItemMounted.value = true })
watch(settingModalShow, (v) => { if (v) appStarterMounted.value = true })
watch(notePanelShow, (v) => { if (v) notePanelMounted.value = true })

const items = ref<ItemGroup[]>([])
const filterItems = ref<ItemGroup[]>([])
// Current homepage search keyword, kept so a data refresh (or the
// pinyin dictionary arriving) re-applies the same filter instead of
// silently dropping the search state.
const currentKeyword = ref('')

function openPage(openMethod: number, url: string, title?: string) {
  switch (openMethod) {
    case 1:
      window.location.href = url
      break
    case 2:
      window.open(url)
      break
    case 3:
      windowShow.value = true
      windowSrc.value = url
      windowTitle.value = title || url
      windowIframeIsLoad.value = true
      break

    default:
      break
  }
}

function reportClick(item?: Panel.ItemInfo | null) {
  if (item?.id && authStore.visitMode === VisitMode.VISIT_MODE_LOGIN) {
    item.clickCount = (item.clickCount || 0) + 1
    // Frequent-group entries are copies; bump the original too so the
    // frequent ordering updates locally without a reload.
    let bumped = false
    for (const group of items.value) {
      if (bumped)
        break
      for (const candidate of group.items || []) {
        if (candidate.id === item.id && candidate !== item) {
          candidate.clickCount = (candidate.clickCount || 0) + 1
          bumped = true
          break
        }
      }
    }
    recordClick(item.id)
  }
}

function handleTagClick(tag: string) {
  window.dispatchEvent(new CustomEvent('sun-panel:search', { detail: tag }))
  scrollContainerRef.value?.scrollTo({ top: 0, behavior: 'smooth' })
}

const frequentItems = computed(() =>
  items.value.flatMap(group => group.items || [])
    .filter(item => (item.clickCount || 0) > 0)
    .sort((a, b) => (b.clickCount || 0) - (a.clickCount || 0))
    .slice(0, 10)
    // Show the full card (icon + title + domain) so it can be opened
    // directly from here. The domain goes in a display-only field, not
    // description: editing a frequent card must not save the domain
    // into the bookmark's real description.
    .map((item) => {
      let domain = ''
      try {
        domain = new URL(item.url).hostname
      }
      catch {}
      return { ...item, frequentDomain: domain }
    }),
)

// content-visibility placeholder height, estimated from icon count,
// current icon style and viewport width. A fixed 320px guess made the
// scrollbar jump badly on large/small groups. (Once a group has been
// rendered, `auto` in contain-intrinsic-size reuses its real height.)
const viewportWidth = ref(typeof window !== 'undefined' ? window.innerWidth : 1200)
let viewportResizeRaf = 0
function onViewportResize() {
  // Coalesce resize storms into one reactive update per frame.
  if (viewportResizeRaf)
    return
  viewportResizeRaf = requestAnimationFrame(() => {
    viewportResizeRaf = 0
    viewportWidth.value = window.innerWidth
  })
}
function groupIntrinsicSize(count: number): string {
  const cfg = panelState.panelConfig
  const maxW = cfg.maxWidthUnit === '%'
    ? viewportWidth.value * (Number(cfg.maxWidth) || 100) / 100
    : (Number(cfg.maxWidth) || 1200)
  const width = Math.max(200, Math.min(viewportWidth.value - 20, maxW) - 2 * (cfg.marginX || 0))
  const header = 48 // title line + margin
  const gap = 18
  let cols: number
  let rowHeight: number
  if (cfg.iconStyle === PanelPanelConfigStyleEnum.info) {
    const minCol = viewportWidth.value <= 500 ? 150 : 200
    cols = Math.max(1, Math.floor((width + gap) / (minCol + gap)))
    rowHeight = 88
  }
  else {
    cols = Math.max(1, Math.floor((width + gap) / (75 + gap)))
    rowHeight = cfg.iconTextIconHideTitle ? 70 : 108
  }
  const rows = Math.max(1, Math.ceil(Math.max(count, 1) / cols))
  return `auto ${header + rows * rowHeight + (rows - 1) * gap}px`
}
function groupSectionStyle(count: number): any {
  return { containIntrinsicSize: groupIntrinsicSize(count) }
}
// While dragging (groups or icons) every section renders for real:
// content-visibility placeholders would fight the drag geometry.
const dragActive = ref(false)
function onGroupDragEnd(event: { oldIndex?: number, newIndex?: number }) {
  dragActive.value = false
  handleGroupDragEnd(event)
}

function handleItemClick(itemGroupIndex: number, item: Panel.ItemInfo) {
  const group = filterItems.value[itemGroupIndex]
  if (group && isSelectMode(group)) {
    toggleSelectItem(item)
    return
  }
  if (items.value[itemGroupIndex] && items.value[itemGroupIndex].sortStatus) {
    handleEditItem(item)
    return
  }

  let jumpUrl = ''

  if (item)
    jumpUrl = (panelState.networkMode === PanelStateNetworkModeEnum.lan ? item.lanUrl : item.url) as string
  if (item.lanUrl === '')
    jumpUrl = item.url

  reportClick(item)
  openPage(item.openMethod, jumpUrl, item.title)
}

const siteSearchItems = computed(() =>
  items.value.flatMap(group => (group.items || []).map(item => ({ item, groupTitle: group.title || '' }))),
)

function handleOpenSearchItem(item: Panel.ItemInfo) {
  reportClick(item)
  let jumpUrl = (panelState.networkMode === PanelStateNetworkModeEnum.lan ? item.lanUrl : item.url) as string
  if (!jumpUrl)
    jumpUrl = item.url
  openPage(item.openMethod, jumpUrl, item.title)
}

function handWindowIframeIdLoad(payload: Event) {
  windowIframeIsLoad.value = false
}

let getListSeq = 0
async function getList() {
  // One groups request + one all-bookmarks request, regardless of how
  // many groups exist (previously 1 + N requests, one per group).
  const seq = ++getListSeq
  let groupRes: { code: number, msg?: string, data: { list: ItemGroup[] } }
  let itemRes: { code: number, msg?: string, data: { list: Panel.ItemInfo[] } }
  try {
    [groupRes, itemRes] = await Promise.all([
      getGroupList<Common.ListResponse<ItemGroup[]>>(),
      getListAll<Common.ListResponse<Panel.ItemInfo[]>>(),
    ]) as any
  }
  catch {
    if (seq === getListSeq)
      ms.error(t('common.networkError'))
    return
  }
  if (seq !== getListSeq)
    return
  // Either half failing keeps the previously shown data: applying new
  // groups with an empty item list (or vice versa) looks like data loss.
  if (groupRes.code !== 0 || itemRes.code !== 0) {
    ms.error((groupRes.code !== 0 ? groupRes.msg : itemRes.msg) || t('common.failed'))
    return
  }
  const groups = groupRes.data.list || []
  const byGroup = new Map<number, Panel.ItemInfo[]>()
  for (const item of itemRes.data.list || []) {
    const list = byGroup.get(item.itemIconGroupId || 0) || []
    list.push(item)
    byGroup.set(item.itemIconGroupId || 0, list)
  }
  for (const group of groups)
    group.items = byGroup.get(group.id as number) || []
  items.value = groups
  // Refreshing must not drop an active search filter.
  if (currentKeyword.value)
    itemFrontEndSearch(currentKeyword.value)
  else
    filterItems.value = items.value
}

function handleRightMenuSelect(key: string | number) {
  dropdownShow.value = false
  // console.log(currentRightSelectItem, key)
  let jumpUrl = panelState.networkMode === PanelStateNetworkModeEnum.lan ? currentRightSelectItem.value?.lanUrl : currentRightSelectItem.value?.url
  if (currentRightSelectItem.value?.lanUrl === '')
    jumpUrl = currentRightSelectItem.value.url
  if (typeof key === 'string' && key.startsWith('additionalUrl:') && currentRightSelectItem.value) {
    const index = Number(key.split(':')[1])
    const link = currentRightSelectItem.value.urls?.[index]
    if (link) {
      const linkUrl = panelState.networkMode === PanelStateNetworkModeEnum.lan && link.lanUrl ? link.lanUrl : link.url
      reportClick(currentRightSelectItem.value)
      openPage(currentRightSelectItem.value.openMethod, linkUrl, `${currentRightSelectItem.value.title} · ${link.name}`)
    }
    return
  }
  if (typeof key === 'string' && key.startsWith('moveTo:') && currentRightSelectItem.value) {
    const groupId = Number(key.split(':')[1])
    const target = items.value.find(group => group.id === groupId)
    const { frequentDomain, ...restItem } = currentRightSelectItem.value
    void frequentDomain
    const item = { ...restItem, itemIconGroupId: groupId }
    edit(item).then(({ code, msg }) => {
      if (code === 0) {
        ms.success(t('iconItem.moveSuccess', { group: target?.title || '' }))
        getList()
      }
      else {
        ms.error(msg || t('common.failed'))
      }
    })
    return
  }
  switch (key) {
    case 'openPrimary':
      if (currentRightSelectItem.value)
        openPage(currentRightSelectItem.value.openMethod, jumpUrl || currentRightSelectItem.value.url, currentRightSelectItem.value.title)
      break
    case 'newWindows':
      window.open(jumpUrl)
      break
    case 'openWanUrl':
      if (currentRightSelectItem.value)
        openPage(currentRightSelectItem.value?.openMethod, currentRightSelectItem.value?.url, currentRightSelectItem.value?.title)
      break
    case 'openLanUrl':
      if (currentRightSelectItem.value && currentRightSelectItem.value.lanUrl)
        openPage(currentRightSelectItem.value?.openMethod, currentRightSelectItem.value.lanUrl, currentRightSelectItem.value?.title)
      break
    case 'edit':
      // 这里有个奇怪的问题，如果不使用{...}的方式 父组件的值会同步修改 标记一下
      const { frequentDomain: _fd, ...editItem } = currentRightSelectItem.value as Panel.ItemInfo
      void _fd
      handleEditItem({ ...editItem, urls: (currentRightSelectItem.value?.urls || []).map(link => ({ ...link })) } as Panel.ItemInfo)
      break
    case 'delete':
      dialog.warning({
        title: t('common.warning'),
        content: t('common.deleteConfirmByName', { name: currentRightSelectItem.value?.title }),
        positiveText: t('common.confirm'),
        negativeText: t('common.cancel'),
        onPositiveClick: () => {
          deletes([currentRightSelectItem.value?.id as number]).then(({ code, msg }) => {
            if (code === 0) {
              ms.success(t('common.deleteSuccess'))
              getList()
            }
            else {
              ms.error(`${t('common.deleteFail')}:${msg}`)
            }
          })
        },
      })

      break
    default:
      break
  }
}

function handleContextMenu(e: MouseEvent, itemGroupIndex: number, item: Panel.ItemInfo) {
  if (items.value[itemGroupIndex] && items.value[itemGroupIndex].sortStatus)
    return
  const group = filterItems.value[itemGroupIndex]
  if (group && isSelectMode(group)) {
    e.preventDefault()
    return
  }

  e.preventDefault()
  dropdownMode.value = 'context'
  currentRightSelectItem.value = item
  dropdownShow.value = false
  nextTick().then(() => {
    dropdownShow.value = true
    dropdownMenuX.value = e.clientX
    dropdownMenuY.value = e.clientY
  })
}

function handleSwitchLinks(e: MouseEvent, item: Panel.ItemInfo) {
  e.preventDefault()
  e.stopPropagation()
  dropdownMode.value = 'links'
  currentRightSelectItem.value = item
  dropdownShow.value = false
  nextTick().then(() => {
    dropdownShow.value = true
    dropdownMenuX.value = e.clientX
    dropdownMenuY.value = e.clientY
  })
}

function onClickoutside() {
  // message.info('clickoutside')
  dropdownShow.value = false
}

function handleEditSuccess(item: Panel.ItemInfo) {
  getList()
}

function handleChangeNetwork(mode: PanelStateNetworkModeEnum) {
  panelState.setNetworkMode(mode)
  if (mode === PanelStateNetworkModeEnum.lan)
    ms.success(t('panelHome.changeToLanModelSuccess'))

  else
    ms.success(t('panelHome.changeToWanModelSuccess'))
}

// 结束拖拽
// function handleEndDrag(event: any, itemIconGroup: Panel.ItemIconGroup) {
//   // console.log(event)
//   // console.log(items.value)
// }

function handleSaveSort(itemGroup: ItemGroup) {
  const saveItems: Common.SortItemRequest[] = []
  if (itemGroup.items) {
    for (let i = 0; i < itemGroup.items.length; i++) {
      const element = itemGroup.items[i]
      saveItems.push({
        id: element.id as number,
        sort: i + 1,
      })
    }

    saveSort({ itemIconGroupId: itemGroup.id as number, sortItems: saveItems }).then(({ code, msg }) => {
      if (code === 0) {
        ms.success(t('common.saveSuccess'))
        itemGroup.sortStatus = false
      }
      else {
        ms.error(`${t('common.saveFail')}:${msg}`)
      }
    })
  }
}

// Homepage group drag-sort: long-press a group title and drag it up/down.
// The new order is saved immediately; on failure the list is reloaded.
function handleGroupDragEnd(event: { oldIndex?: number, newIndex?: number }) {
  if (event.oldIndex === undefined || event.newIndex === undefined || event.oldIndex === event.newIndex)
    return
  // VueDraggable replaces filterItems with a new array; sync items to it.
  items.value = filterItems.value
  const sortItems: Common.SortItemRequest[] = filterItems.value
    .filter(group => group.id)
    .map((group, i) => ({ id: group.id as number, sort: i + 1 }))
  saveGroupSort(sortItems).then(({ code, msg }) => {
    if (code === 0)
      ms.success(t('common.saveSuccess'))
    else {
      ms.error(`${t('common.saveFail')}:${msg}`)
      getList()
    }
  }).catch(() => {
    ms.error(t('common.saveFail'))
    getList()
  })
}

const dropdownMenuOptions = computed(() => {
  if (dropdownMode.value === 'links' && currentRightSelectItem.value) {
    const hostOf = (url: string) => {
      try {
        return new URL(url).host
      }
      catch {
        return url
      }
    }
    return [
      { label: `${currentRightSelectItem.value.title} · ${hostOf(currentRightSelectItem.value.url)}`, key: 'openPrimary' },
      ...(currentRightSelectItem.value.urls || []).map((link, index) => ({
        label: `${link.name || currentRightSelectItem.value?.title} · ${hostOf(link.url)}`,
        key: `additionalUrl:${index}`,
      })),
    ]
  }
  const options = [
    {
      label: t('iconItem.newWindowOpen'),
      key: 'newWindows',
    },

  ]

  if (currentRightSelectItem.value?.lanUrl) {
    options.push({
      label: t('panelHome.openWanUrl'),
      key: 'openWanUrl',
    }, {
      label: t('panelHome.openLanUrl'),
      key: 'openLanUrl',
    })
  }

  currentRightSelectItem.value?.urls?.forEach((link, index) => {
    options.push({
      label: `${t('iconItem.openAdditionalUrl')}: ${link.name || link.url}`,
      key: `additionalUrl:${index}`,
    })
  })

  if (authStore.visitMode === VisitMode.VISIT_MODE_LOGIN) {
    const moveChildren = items.value
      .filter(group => group.id && group.id !== currentRightSelectItem.value?.itemIconGroupId)
      .map(group => ({ label: group.title || '', key: `moveTo:${group.id}` }))
    if (moveChildren.length) {
      options.push({
        label: t('iconItem.moveToGroup'),
        key: 'moveToGroup',
        children: moveChildren,
      } as any)
    }
    options.push({
      label: t('common.edit'),
      key: 'edit',
    }, {
      label: t('common.delete'),
      key: 'delete',
    })
  }

  return options
})

onMounted(() => {
  window.addEventListener('resize', onViewportResize)
  // 更新用户信息
  updateLocalUserInfo()
  getList()

  // 更新同步云端配置
  panelState.updatePanelConfigByCloud()

  // 设置标题
  if (panelState.panelConfig.logoText)
    setTitle(panelState.panelConfig.logoText)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onViewportResize)
  if (viewportResizeRaf)
    cancelAnimationFrame(viewportResizeRaf)
})

// 前端搜索过滤
function itemFrontEndSearch(keyword?: string) {
  keyword = keyword?.trim()
  currentKeyword.value = keyword || ''
  if (keyword !== '' && panelState.panelConfig.searchBoxSearchIcon) {
    const filteredData: ItemGroup[] = []
    for (let i = 0; i < items.value.length; i++) {
      const group = items.value[i]
      const element = group.items?.filter((item: Panel.ItemInfo) =>
        matchesKeyword(keyword as string, [
          item.title,
          item.url,
          item.lanUrl,
          item.description,
          group.title,
          ...(item.tags || []),
          ...(item.urls || []).flatMap(link => [link.name, link.url, link.lanUrl]),
        ]),
      )
      if (element && element.length > 0)
        filteredData.push({ items: element, hoverStatus: false })
    }
    filterItems.value = filteredData
  }
  else {
    filterItems.value = items.value
  }
}

// Pinyin dictionary arriving after the user typed: re-run the active
// filter so results appear without another keystroke.
watch(pinyinVersion, () => {
  if (currentKeyword.value)
    itemFrontEndSearch(currentKeyword.value)
})

function handleSetHoverStatus(groupIndex: number, hoverStatus: boolean) {
  if (items.value[groupIndex])
    items.value[groupIndex].hoverStatus = hoverStatus
}

function handleSetSortStatus(groupIndex: number, sortStatus: boolean) {
  if (items.value[groupIndex])
    items.value[groupIndex].sortStatus = sortStatus

  // 并未保存排序重新更新数据
  if (!sortStatus) {
    // 未保存排序则重新拉取恢复
    getList()
  }
}

function handleEditItem(item: Panel.ItemInfo) {
  editItemInfoData.value = item
  editItemInfoShow.value = true
  currentAddItenIconGroupId.value = undefined
}

function handleAddItem(itemIconGroupId?: number) {
  editItemInfoData.value = null
  editItemInfoShow.value = true
  if (itemIconGroupId)
    currentAddItenIconGroupId.value = itemIconGroupId
}
</script>

<template>
  <div class="w-full h-full sun-main">
    <div
      class="cover wallpaper" :style="{
        filter: `blur(${panelState.panelConfig.backgroundBlur}px)`,
        background: `url(${panelState.panelConfig.backgroundImageSrc}) no-repeat`,
        backgroundSize: 'cover',
        backgroundPosition: 'center',
      }"
    />
    <div class="mask" :style="{ backgroundColor: `rgba(0,0,0,${panelState.panelConfig.backgroundMaskNumber})` }" />
    <div ref="scrollContainerRef" class="absolute w-full h-full overflow-auto">
      <div
        class="p-2.5 mx-auto"
        :style="{
          marginTop: `${panelState.panelConfig.marginTop}%`,
          marginBottom: `${panelState.panelConfig.marginBottom}%`,
          maxWidth: (panelState.panelConfig.maxWidth ?? '1200') + panelState.panelConfig.maxWidthUnit,
        }"
      >
        <!-- 头 -->
        <div class="mx-[auto] w-[80%]">
          <div class="flex mx-[auto] items-center justify-center text-white">
            <div class="logo">
              <span class="text-2xl md:text-6xl font-bold text-shadow">
                {{ panelState.panelConfig.logoText }}
              </span>
            </div>
            <div class="divider text-base lg:text-2xl mx-[10px]">
              |
            </div>
            <div class="text-shadow">
              <Clock :hide-second="!panelState.panelConfig.clockShowSecond" />
            </div>
          </div>
          <div v-if="panelState.panelConfig.searchBoxShow" class="flex mt-[20px] mx-auto sm:w-full lg:w-[80%]">
            <SearchBox :site-items="siteSearchItems" @itemSearch="itemFrontEndSearch" @openItem="handleOpenSearchItem" />
          </div>
        </div>

        <!-- 应用盒子 -->
        <div :class="dragActive ? 'drag-active' : ''" :style="{ marginLeft: `${panelState.panelConfig.marginX}px`, marginRight: `${panelState.panelConfig.marginX}px` }">
          <!-- 系统监控状态 -->
          <div
            v-if="panelState.panelConfig.systemMonitorShow
              && ((panelState.panelConfig.systemMonitorPublicVisitModeShow && authStore.visitMode === VisitMode.VISIT_MODE_PUBLIC)
                || authStore.visitMode === VisitMode.VISIT_MODE_LOGIN)"
            class="flex mx-auto"
          >
            <SystemMonitor
              :allow-edit="authStore.visitMode === VisitMode.VISIT_MODE_LOGIN"
              :show-title="panelState.panelConfig.systemMonitorShowTitle"
            />
          </div>

          <!-- 常用：点击最多的前 10 张快捷入口 -->
          <div v-if="panelState.panelConfig.frequentGroupShow !== false && frequentItems.length && filterItems === items" class="item-list group-section mt-[50px]" :style="groupSectionStyle(frequentItems.length)">
            <div class="text-white text-xl font-extrabold mb-[20px] ml-[10px] flex items-center">
              <span class="text-shadow select-none">常用</span>
            </div>
            <div :class="panelState.panelConfig.iconStyle === PanelPanelConfigStyleEnum.info ? 'icon-info-box' : 'icon-small-box'">
              <div v-for="item in frequentItems" :key="`freq-${item.id}`" class="relative" @contextmenu="(e) => handleContextMenu(e, items.findIndex(g => g.id === item.itemIconGroupId), item)">
                <AppIcon
                  class="cursor-pointer"
                  :item-info="item"
                  :icon-text-color="panelState.panelConfig.iconTextColor"
                  :icon-text-info-hide-description="panelState.panelConfig.iconTextInfoHideDescription || false"
                  :icon-text-icon-hide-title="panelState.panelConfig.iconTextIconHideTitle || false"
                  :icon-style="panelState.panelConfig.iconStyle === PanelPanelConfigStyleEnum.info ? 0 : 1"
                  @click="reportClick(item); openPage(item.openMethod, (panelState.networkMode === PanelStateNetworkModeEnum.lan && item.lanUrl) ? item.lanUrl : item.url, item.title)"
                  @switch-links="handleSwitchLinks"
                  @tag-click="handleTagClick"
                />
              </div>
            </div>
          </div>

          <!-- 组纵向排列：长按分组标题可拖动排序 -->
          <VueDraggable
            v-model="filterItems" item-key="id" :animation="300"
            handle=".group-drag-handle" :delay="350" :delay-on-touch-only="false" :touch-start-threshold="5"
            ghost-class="group-drag-ghost" chosen-class="group-drag-chosen"
            :disabled="authStore.visitMode !== VisitMode.VISIT_MODE_LOGIN || filterItems !== items"
            @start="dragActive = true" @end="onGroupDragEnd"
          >
          <div
            v-for="(itemGroup, itemGroupIndex) in filterItems" :key="itemGroup.id || itemGroupIndex"
            class="item-list group-section mt-[50px]"
            :style="groupSectionStyle(itemGroup.items?.length || 0)"
            :class="itemGroup.sortStatus ? 'shadow-2xl border shadow-[0_0_30px_10px_rgba(0,0,0,0.3)]  p-[10px] rounded-2xl' : ''"
            @mouseenter="handleSetHoverStatus(itemGroupIndex, true)"
            @mouseleave="handleSetHoverStatus(itemGroupIndex, false)"
          >
            <!-- 分组标题 -->
            <div class="text-white text-xl font-extrabold mb-[20px] ml-[10px] flex items-center">
              <span class="group-title group-drag-handle text-shadow cursor-grab active:cursor-grabbing select-none" :title="t('panelHome.dragGroupSort')">
                {{ itemGroup.title }}
              </span>
              <div
                v-if="authStore.visitMode === VisitMode.VISIT_MODE_LOGIN"
                class="group-buttons ml-2 delay-100 transition-opacity flex"
                :class="itemGroup.hoverStatus ? 'opacity-100' : 'opacity-0'"
              >
                <span class="mr-2 cursor-pointer" :title="t('common.add')" @click="handleAddItem(itemGroup.id)">
                  <SvgIcon class="text-white font-xl" icon="typcn:plus" />
                </span>
                <span class="mr-2 cursor-pointer " :title="t('common.sort')" @click="handleSetSortStatus(itemGroupIndex, !itemGroup.sortStatus)">
                  <SvgIcon class="text-white font-xl" icon="ri:drag-drop-line" />
                </span>
                <span class="mr-2 cursor-pointer" :class="isSelectMode(itemGroup) ? 'text-emerald-400' : 'text-white'" :title="t('panelHome.multiSelect')" @click="toggleSelectMode(itemGroup)">
                  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="18" height="18" rx="3" /><path d="m8.5 12.5 2.5 2.5 5-6" /></svg>
                </span>
              </div>
            </div>

            <div v-if="isSelectMode(itemGroup)" class="mb-[16px] ml-[10px] flex flex-wrap items-center gap-[8px] text-white">
              <span class="text-sm text-shadow">{{ t('panelHome.selectedCount', { count: selectedItemIds.length }) }}</span>
              <NButton size="small" color="#2a2a2a6b" @click="selectAllInGroup(itemGroup)">{{ t('panelHome.selectAll') }}</NButton>
              <NButton size="small" color="#2a2a2a6b" @click="invertSelectInGroup(itemGroup)">{{ t('panelHome.invertSelect') }}</NButton>
              <NButton size="small" type="error" :disabled="!selectedItemIds.length" @click="handleBatchDelete">{{ t('panelHome.batchDelete') }}</NButton>
              <NButton size="small" color="#2a2a2a6b" @click="toggleSelectMode(itemGroup)">{{ t('panelHome.doneSelect') }}</NButton>
            </div>

            <!-- 详情图标 -->
            <div v-if="panelState.panelConfig.iconStyle === PanelPanelConfigStyleEnum.info">
              <div v-if="itemGroup.items">
                <VueDraggable
                  v-model="itemGroup.items" item-key="sort" :animation="300"
                  class="icon-info-box"
                  filter=".not-drag"
                  :disabled="!itemGroup.sortStatus"
                  @start="dragActive = true" @end="dragActive = false"
                >
                  <div v-for="item in itemGroup.items" :key="item.id" class="relative" :class="isSelectMode(itemGroup) && selectedIdSet.has(item.id as number) ? 'rounded-2xl outline outline-2 outline-emerald-400' : ''" :title="item.description" @contextmenu="(e) => handleContextMenu(e, itemGroupIndex, item)">
                    <div v-if="isSelectMode(itemGroup)" class="pointer-events-none absolute left-[6px] top-[6px] z-10 flex h-[22px] w-[22px] items-center justify-center rounded-full border-2" :class="selectedIdSet.has(item.id as number) ? 'border-emerald-400 bg-emerald-500 text-white' : 'border-white/80 bg-black/30 text-transparent'">
                      <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12.5 9.5 18 20 6" /></svg>
                    </div>
                    <AppIcon
                      :class="itemGroup.sortStatus ? 'cursor-move' : 'cursor-pointer'"
                      :item-info="item"
                      :icon-text-color="panelState.panelConfig.iconTextColor"
                      :icon-text-info-hide-description="panelState.panelConfig.iconTextInfoHideDescription || false"
                      :icon-text-icon-hide-title="panelState.panelConfig.iconTextIconHideTitle || false"
                      :icon-style="0"
                      @click="handleItemClick(itemGroupIndex, item)"
                      @switch-links="handleSwitchLinks"
                      @tag-click="handleTagClick"
                    />
                  </div>

                  <div v-if="itemGroup.items.length === 0" class="not-drag">
                    <AppIcon
                      :class="itemGroup.sortStatus ? 'cursor-move' : 'cursor-pointer'"
                      :item-info="{ icon: { itemType: 3, text: 'subway:add' }, title: t('common.add'), url: '', openMethod: 0 }"
                      :icon-text-color="panelState.panelConfig.iconTextColor"
                      :icon-text-info-hide-description="panelState.panelConfig.iconTextInfoHideDescription || false"
                      :icon-text-icon-hide-title="panelState.panelConfig.iconTextIconHideTitle || false"
                      :icon-style="0"
                      @click="handleAddItem(itemGroup.id)"
                    />
                  </div>
                </VueDraggable>
              </div>
            </div>

            <!-- APP图标宫型盒子 -->
            <div v-if="panelState.panelConfig.iconStyle === PanelPanelConfigStyleEnum.icon">
              <div v-if="itemGroup.items">
                <VueDraggable
                  v-model="itemGroup.items" item-key="sort" :animation="300"
                  class="icon-small-box"

                  filter=".not-drag"
                  :disabled="!itemGroup.sortStatus"
                  @start="dragActive = true" @end="dragActive = false"
                >
                  <div v-for="item in itemGroup.items" :key="item.id" class="relative" :class="isSelectMode(itemGroup) && selectedIdSet.has(item.id as number) ? 'rounded-2xl outline outline-2 outline-emerald-400' : ''" :title="item.description" @contextmenu="(e) => handleContextMenu(e, itemGroupIndex, item)">
                    <div v-if="isSelectMode(itemGroup)" class="pointer-events-none absolute left-[6px] top-[6px] z-10 flex h-[22px] w-[22px] items-center justify-center rounded-full border-2" :class="selectedIdSet.has(item.id as number) ? 'border-emerald-400 bg-emerald-500 text-white' : 'border-white/80 bg-black/30 text-transparent'">
                      <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12.5 9.5 18 20 6" /></svg>
                    </div>
                    <AppIcon
                      :class="itemGroup.sortStatus ? 'cursor-move' : 'cursor-pointer'"
                      :item-info="item"
                      :icon-text-color="panelState.panelConfig.iconTextColor"
                      :icon-text-info-hide-description="!panelState.panelConfig.iconTextInfoHideDescription"
                      :icon-text-icon-hide-title="panelState.panelConfig.iconTextIconHideTitle || false"
                      :icon-style="1"
                      @click="handleItemClick(itemGroupIndex, item)"
                      @switch-links="handleSwitchLinks"
                      @tag-click="handleTagClick"
                    />
                  </div>

                  <div v-if="itemGroup.items.length === 0" class="not-drag">
                    <AppIcon
                      class="cursor-pointer"
                      :item-info="{ icon: { itemType: 3, text: 'subway:add' }, title: $t('common.add'), url: '', openMethod: 0 }"
                      :icon-text-color="panelState.panelConfig.iconTextColor"
                      :icon-text-info-hide-description="!panelState.panelConfig.iconTextInfoHideDescription"
                      :icon-text-icon-hide-title="panelState.panelConfig.iconTextIconHideTitle || false"
                      :icon-style="1"
                      @click="handleAddItem(itemGroup.id)"
                    />
                  </div>
                </vuedraggable>
              </div>
            </div>

            <!-- 编辑栏 -->
            <div v-if="itemGroup.sortStatus" class="flex mt-[10px]">
              <div>
                <NButton color="#2a2a2a6b" @click="handleSaveSort(itemGroup)">
                  <template #icon>
                    <SvgIcon class="text-white font-xl" icon="material-symbols:save" />
                  </template>
                  <div>
                    {{ $t('common.saveSort') }}
                  </div>
                </NButton>
              </div>
            </div>
          </div>
          </VueDraggable>
        </div>
        <div class="mt-5 footer" v-html="panelState.panelConfig.footerHtml" />
      </div>
    </div>

    <!-- 左上角账户卡片：区分不同账户，点击打开账户设置 -->
    <div
      v-if="authStore.visitMode === VisitMode.VISIT_MODE_LOGIN && authStore.userInfo"
      class="account-card-wrap"
      :title="t('apps.userInfo.accountSettings')"
      @click="openAccountSettings"
    >
      <img
        v-if="authStore.userInfo.headImage && !accountAvatarError"
        :src="authStore.userInfo.headImage"
        class="account-avatar w-[40px] h-[40px] rounded-full object-cover shrink-0"
        @error="accountAvatarError = true"
      >
      <div
        v-else
        class="account-avatar w-[40px] h-[40px] rounded-full shrink-0 flex items-center justify-center text-white text-lg font-bold select-none"
        :style="{ backgroundColor: avatarColor(authStore.userInfo.username) }"
      >
        {{ avatarInitial(authStore.userInfo.name, authStore.userInfo.username) }}
      </div>
      <div class="account-card-text min-w-0">
        <div class="flex items-center gap-[6px]">
          <span class="text-white font-bold text-sm truncate max-w-[140px]">{{ accountDisplayName }}</span>
          <span v-if="authStore.userInfo.role === 1" class="shrink-0 rounded-full bg-amber-500/90 px-1.5 text-[10px] leading-4 text-white">{{ t('apps.userInfo.admin') }}</span>
        </div>
        <div v-if="authStore.userInfo.name && authStore.userInfo.username" class="text-white/70 text-xs truncate max-w-[160px]">
          {{ authStore.userInfo.username }}
        </div>
      </div>
    </div>

    <!-- 右上角 Note -->
    <div v-if="authStore.visitMode === VisitMode.VISIT_MODE_LOGIN" class="note-button-wrap">
      <NButton color="#2a2a2a6b" :title="t('note.title')" @click="notePanelShow = true">
        <template #icon>
          <SvgIcon class="text-white font-xl" icon="material-symbols:edit-note-outline" />
        </template>
        <span class="text-white">Note</span>
      </NButton>
    </div>
    <NotePanel v-if="notePanelMounted" v-model:visible="notePanelShow" />

    <!-- 右键菜单 -->
    <NDropdown
      placement="bottom-start" trigger="manual" :x="dropdownMenuX" :y="dropdownMenuY"
      :options="dropdownMenuOptions" :show="dropdownShow" :on-clickoutside="onClickoutside" @select="handleRightMenuSelect"
    />

    <!-- 悬浮按钮 -->
    <div class="fixed-element shadow-[0_0_10px_2px_rgba(0,0,0,0.2)]">
      <NButtonGroup vertical>
        <!-- 网络模式切换按钮组 -->
        <NButton
          v-if="panelState.networkMode === PanelStateNetworkModeEnum.lan && panelState.panelConfig.netModeChangeButtonShow" color="#2a2a2a6b"
          :title="t('panelHome.changeToWanModel')" @click="handleChangeNetwork(PanelStateNetworkModeEnum.wan)"
        >
          <template #icon>
            <SvgIcon class="text-white font-xl" icon="material-symbols:lan-outline-rounded" />
          </template>
        </NButton>

        <NButton
          v-if="panelState.networkMode === PanelStateNetworkModeEnum.wan && panelState.panelConfig.netModeChangeButtonShow" color="#2a2a2a6b"
          :title="t('panelHome.changeToLanModel')" @click="handleChangeNetwork(PanelStateNetworkModeEnum.lan)"
        >
          <template #icon>
            <SvgIcon class="text-white font-xl" icon="mdi:wan" />
          </template>
        </NButton>

        <NButton v-if="authStore.visitMode === VisitMode.VISIT_MODE_LOGIN" color="#2a2a2a6b" @click="settingInitialApp = undefined; settingModalShow = !settingModalShow">
          <template #icon>
            <SvgIcon class="text-white font-xl" icon="majesticons-applications" />
          </template>
        </NButton>

        <NButton v-if="authStore.visitMode === VisitMode.VISIT_MODE_PUBLIC" color="#2a2a2a6b" :title="$t('panelHome.goToLogin')" @click="router.push('/login')">
          <template #icon>
            <SvgIcon class="text-white font-xl" icon="material-symbols:account-circle" />
          </template>
        </NButton>
      </NButtonGroup>

      <AppStarter v-if="appStarterMounted" v-model:visible="settingModalShow" :initial-component="settingInitialApp" />
      <!-- <Setting v-model:visible="settingModalShow" /> -->
    </div>

    <NBackTop
      :listen-to="() => scrollContainerRef"
      :right="10"
      :bottom="10"
      style="background-color:transparent;border: none;box-shadow: none;"
    >
      <div class="shadow-[0_0_10px_2px_rgba(0,0,0,0.2)]">
        <NButton color="#2a2a2a6b">
          <template #icon>
            <SvgIcon class="text-white font-xl" icon="icon-park-outline:to-top" />
          </template>
        </NButton>
      </div>
    </NBackTop>

    <EditItem v-if="editItemMounted" v-model:visible="editItemInfoShow" :item-info="editItemInfoData" :item-group-id="currentAddItenIconGroupId" @done="handleEditSuccess" />

    <!-- 弹窗 -->
    <NModal
      v-model:show="windowShow" :mask-closable="false" preset="card"
      style="max-width: 1000px;height: 600px;border-radius: 1rem;" :bordered="true" size="small" role="dialog"
      aria-modal="true"
    >
      <template #header>
        <div class="flex items-center">
          <span class="mr-[20px]">
            {{ windowTitle }}
          </span>

          <NSpin v-if="windowIframeIsLoad" size="small" />
        </div>
      </template>
      <div class="w-full h-full rounded-2xl overflow-hidden border dark:border-zinc-700">
        <div v-if="windowIframeIsLoad" class="flex flex-col p-5">
          <NSkeleton height="50px" width="100%" class="rounded-lg" />
          <NSkeleton height="180px" width="100%" class="mt-[20px] rounded-lg" />
          <NSkeleton height="180px" width="100%" class="mt-[20px] rounded-lg" />
        </div>
        <iframe
          v-show="!windowIframeIsLoad" id="windowIframeId" ref="windowIframeRef" :src="windowSrc"
          class="w-full h-full" frameborder="0" @load="handWindowIframeIdLoad"
        />
      </div>
    </NModal>
  </div>
</template>

<style>
body,
html {
  overflow: hidden;
  background-color: rgb(54, 54, 54);
}
/* Off-screen groups skip layout/paint until scrolled near. The
   intrinsic size is set inline per group (icon count + style); this
   is only a pre-render fallback. */
.group-section {
  content-visibility: auto;
  contain-intrinsic-size: auto 320px;
}
.drag-active .group-section {
  content-visibility: visible;
}
.group-drag-ghost {
  opacity: 0.45;
}
.group-drag-chosen {
  border-radius: 1rem;
  box-shadow: 0 0 30px 10px rgba(0, 0, 0, 0.3);
}
</style>

<style scoped>
.mask {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
}

.sun-main {
  user-select: none;
}

.cover {
  position: absolute;
  width: 100%;
  height: 100%;
  overflow: hidden;

  transform: scale(1.05);
}

.text-shadow {
  text-shadow: 2px 2px 50px rgb(0, 0, 0);
}

.app-icon-text-shadow {
  text-shadow: 2px 2px 5px rgb(0, 0, 0);
}

.account-card-wrap {
  position: fixed;
  top: 12px;
  left: 12px;
  z-index: 20;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 14px 6px 6px;
  border-radius: 999px;
  background: rgba(42, 42, 42, 0.42);
  backdrop-filter: blur(6px);
  box-shadow: 0 0 10px 2px rgba(0, 0, 0, 0.2);
  cursor: pointer;
}
.account-card-wrap:hover {
  background: rgba(42, 42, 42, 0.62);
}
.note-button-wrap {
  position: fixed;
  top: 12px;
  right: 12px;
  z-index: 20;
  border-radius: 8px;
  box-shadow: 0 0 10px 2px rgba(0, 0, 0, 0.2);
}

.fixed-element {
  position: fixed;
  /* 将元素固定在屏幕上 */
  right: 10px;
  /* 距离屏幕顶部的距离 */
  bottom: 50px;
  /* 距离屏幕左侧的距离 */
}

.icon-info-box {
  width: 100%;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 18px;

}

.icon-small-box {
  width: 100%;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(75px, 1fr));
  gap: 18px;

}

@media (max-width: 500px) {
  .icon-info-box{
    grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  }
}

/* Small screens: avatar-only account card so it cannot cover the
   centred logo/clock (390px wide phones included). */
@media (max-width: 640px) {
  .account-card-wrap {
    top: 8px;
    left: 8px;
    padding: 4px;
    gap: 0;
  }
  .account-card-text {
    display: none;
  }
  .account-avatar {
    width: 34px;
    height: 34px;
  }
  .note-button-wrap {
    top: 8px;
    right: 8px;
  }
}
</style>
