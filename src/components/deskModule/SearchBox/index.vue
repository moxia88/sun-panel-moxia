<script setup lang="ts">
import { computed, defineEmits, onMounted, onUnmounted, ref } from 'vue'
import { NAvatar, NButton, NCheckbox, NInput, useMessage } from 'naive-ui'
import ItemIcon from '@/components/common/ItemIcon/index.vue'
import SvgIcon from '@/components/common/SvgIcon/index.vue'
import { useModuleConfig } from '@/store/modules'
import { useAuthStore } from '@/store'
import { VisitMode } from '@/enums/auth'
import { t } from '@/locales'
import { ensurePinyinLoaded, isPinyinLoaded, matchesKeyword } from '@/utils/pinyinSearch'

import SvgSrcBaidu from '@/assets/search_engine_svg/baidu.svg'
import SvgSrcBing from '@/assets/search_engine_svg/bing.svg'
import SvgSrcGoogle from '@/assets/search_engine_svg/google.svg'

interface SiteItem {
  item: Panel.ItemInfo
  groupTitle: string
}

const props = withDefaults(defineProps<{
  background?: string
  textColor?: string
  siteItems?: SiteItem[]
}>(), {
  background: '#2a2a2a6b',
  textColor: 'white',
  siteItems: () => [],
})

const emits = defineEmits(['itemSearch', 'openItem'])

interface State {
  currentSearchEngine: DeskModule.SearchBox.SearchEngine
  searchEngineList: DeskModule.SearchBox.SearchEngine[]
  newWindowOpen: boolean
}

const moduleConfigName = 'deskModuleSearchBox'
const moduleConfig = useModuleConfig()
const authStore = useAuthStore()
const ms = useMessage()
const searchTerm = ref('')
const isFocused = ref(false)
const searchSelectListShow = ref(false)
const defaultSearchEngineList = ref<DeskModule.SearchBox.SearchEngine[]>([
  {
    iconSrc: SvgSrcGoogle,
    title: 'Google',
    url: 'https://www.google.com/search?q=%s',
  },
  {
    iconSrc: SvgSrcBaidu,
    title: 'Baidu',
    url: 'https://www.baidu.com/s?wd=%s',
  },
  {
    iconSrc: SvgSrcBing,
    title: 'Bing',
    url: 'https://www.bing.com/search?q=%s',
  },
])

const defaultState: State = {
  currentSearchEngine: defaultSearchEngineList.value[0],
  searchEngineList: defaultSearchEngineList.value,
  newWindowOpen: false,
}

const state = ref<State>({ ...defaultState })

const manageShow = ref(false)
const editingIndex = ref(-1)
const engineForm = ref<DeskModule.SearchBox.SearchEngine>({ title: '', url: '', iconSrc: '' })
const presetEngines: DeskModule.SearchBox.SearchEngine[] = [
  { title: 'DuckDuckGo', url: 'https://duckduckgo.com/?q=%s', iconSrc: 'https://icons.duckduckgo.com/ip3/duckduckgo.com.ico' },
  { title: 'Brave', url: 'https://search.brave.com/search?q=%s', iconSrc: 'https://icons.duckduckgo.com/ip3/search.brave.com.ico' },
  { title: 'Yandex', url: 'https://yandex.com/search/?text=%s', iconSrc: 'https://icons.duckduckgo.com/ip3/yandex.com.ico' },
  { title: 'Startpage', url: 'https://www.startpage.com/sp/search?query=%s', iconSrc: 'https://icons.duckduckgo.com/ip3/www.startpage.com.ico' },
  { title: 'Yahoo', url: 'https://search.yahoo.com/search?p=%s', iconSrc: 'https://icons.duckduckgo.com/ip3/search.yahoo.com.ico' },
  { title: 'GitHub', url: 'https://github.com/search?q=%s', iconSrc: 'https://icons.duckduckgo.com/ip3/github.com.ico' },
  { title: 'Bilibili', url: 'https://search.bilibili.com/all?keyword=%s', iconSrc: 'https://icons.duckduckgo.com/ip3/search.bilibili.com.ico' },
  { title: 'YouTube', url: 'https://www.youtube.com/results?search_query=%s', iconSrc: 'https://icons.duckduckgo.com/ip3/www.youtube.com.ico' },
  { title: '知乎', url: 'https://www.zhihu.com/search?q=%s&type=content', iconSrc: 'https://icons.duckduckgo.com/ip3/www.zhihu.com.ico' },
]

function saveState() {
  moduleConfig.saveToCloud(moduleConfigName, state.value)
}

function normalizeState(saved?: Partial<State> | null): State {
  // Bundled default icons get hashed file names that change between
  // builds; remap saved ones to this build's files.
  const bundledIcons: Record<string, string> = {
    'https://www.google.com/search?q=%s': SvgSrcGoogle,
    'https://www.baidu.com/s?wd=%s': SvgSrcBaidu,
    'https://www.bing.com/search?q=%s': SvgSrcBing,
  }
  const list = (saved?.searchEngineList || [])
    .filter(e => e && e.title && e.url)
    .map(e => bundledIcons[e.url] ? { ...e, iconSrc: bundledIcons[e.url] } : e)
  const searchEngineList = list.length ? list : [...defaultSearchEngineList.value]
  const current = searchEngineList.find(e => e.url === saved?.currentSearchEngine?.url)
    || saved?.currentSearchEngine
    || searchEngineList[0]
  if (!searchEngineList.some(e => e.url === current.url))
    searchEngineList.unshift(current)
  return {
    currentSearchEngine: current,
    searchEngineList,
    newWindowOpen: !!saved?.newWindowOpen,
  }
}

function autoIcon(url: string) {
  try {
    return `https://icons.duckduckgo.com/ip3/${new URL(url).hostname}.ico`
  }
  catch {
    return ''
  }
}

function resetEngineForm() {
  editingIndex.value = -1
  engineForm.value = { title: '', url: '', iconSrc: '' }
}

function handleEditEngine(index: number) {
  editingIndex.value = index
  engineForm.value = { ...state.value.searchEngineList[index] }
}

function handleSaveEngine() {
  const title = engineForm.value.title.trim()
  const url = engineForm.value.url.trim()
  if (!title || !url) {
    ms.error(t('deskModule.searchBox.engineRequired'))
    return
  }
  if (!/^https?:\/\//i.test(url) || !url.includes('%s')) {
    ms.error(t('deskModule.searchBox.engineUrlTip'))
    return
  }
  const engine: DeskModule.SearchBox.SearchEngine = {
    title,
    url,
    iconSrc: engineForm.value.iconSrc.trim() || autoIcon(url),
  }
  if (editingIndex.value >= 0) {
    const old = state.value.searchEngineList[editingIndex.value]
    state.value.searchEngineList[editingIndex.value] = engine
    if (state.value.currentSearchEngine.url === old.url)
      state.value.currentSearchEngine = engine
  }
  else {
    if (state.value.searchEngineList.some(e => e.url === url)) {
      ms.error(t('deskModule.searchBox.engineExists'))
      return
    }
    state.value.searchEngineList.push(engine)
  }
  saveState()
  resetEngineForm()
  ms.success(t('common.success'))
}

function handleDeleteEngine(index: number) {
  if (state.value.searchEngineList.length <= 1)
    return
  const [removed] = state.value.searchEngineList.splice(index, 1)
  if (state.value.currentSearchEngine.url === removed.url)
    state.value.currentSearchEngine = state.value.searchEngineList[0]
  if (editingIndex.value === index)
    resetEngineForm()
  saveState()
}

function handleAddPreset(engine: DeskModule.SearchBox.SearchEngine) {
  if (state.value.searchEngineList.some(e => e.url === engine.url)) {
    ms.error(t('deskModule.searchBox.engineExists'))
    return
  }
  state.value.searchEngineList.push({ ...engine })
  saveState()
}

function handleRestoreEngines() {
  state.value.searchEngineList = [...defaultSearchEngineList.value]
  state.value.currentSearchEngine = state.value.searchEngineList[0]
  resetEngineForm()
  saveState()
}

// If the user typed before the pinyin dictionary arrived, re-emit the
// current term once it loads so homepage filtering refreshes without
// another keystroke. (Site results are a computed and refresh via
// pinyinVersion inside matchesKeyword.)
function reemitWhenPinyinReady() {
  if (isPinyinLoaded())
    return
  const term = searchTerm.value
  ensurePinyinLoaded().then(() => {
    if (searchTerm.value && searchTerm.value === term)
      emits('itemSearch', searchTerm.value)
  })
}

const onFocus = (): void => {
  reemitWhenPinyinReady()
  isFocused.value = true
}

const onBlur = (): void => {
  isFocused.value = false
}

function handleEngineClick() {
  // 访客模式不允许修改
  if (authStore.visitMode === VisitMode.VISIT_MODE_PUBLIC)
    return
  searchSelectListShow.value = !searchSelectListShow.value
}

function handleEngineUpdate(engine: DeskModule.SearchBox.SearchEngine) {
  state.value.currentSearchEngine = engine
  saveState()
  searchSelectListShow.value = false
}

function handleSearchClick() {
  const url = state.value.currentSearchEngine.url
  const keyword = searchTerm
  // 如果网址中存在 %s，则直接替换为关键字
  const fullUrl = replaceOrAppendKeywordToUrl(url, keyword.value)
  handleClearSearchTerm()
  if (state.value.newWindowOpen)
    window.open(fullUrl)
  else
    window.location.href = fullUrl
}

function replaceOrAppendKeywordToUrl(url: string, keyword: string) {
  // 如果网址中存在 %s，则直接替换为关键字
  if (url.includes('%s'))
    return url.replace('%s', encodeURIComponent(keyword))

  // 如果网址中不存在 %s，则将关键字追加到末尾
  return url + (keyword ? `${encodeURIComponent(keyword)}` : '')
}

const activeIndex = ref(0)
const siteResults = computed<SiteItem[]>(() => {
  const keyword = searchTerm.value.trim().toLowerCase()
  if (!keyword)
    return []
  return props.siteItems.filter(({ item, groupTitle }) =>
    matchesKeyword(keyword, [
      item.title,
      item.description,
      item.url,
      item.lanUrl,
      groupTitle,
      ...(item.tags || []),
      ...(item.urls || []).flatMap(link => [link.name, link.url, link.lanUrl]),
    ]),
  ).slice(0, 12)
})

function hostOf(url?: string) {
  try {
    return url ? new URL(url).host : ''
  }
  catch {
    return url || ''
  }
}

function handleOpenResult(result?: SiteItem) {
  const target = result || siteResults.value[activeIndex.value]
  if (!target)
    return false
  emits('openItem', target.item)
  handleClearSearchTerm()
  return true
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'ArrowDown' && siteResults.value.length) {
    e.preventDefault()
    activeIndex.value = Math.min(activeIndex.value + 1, siteResults.value.length - 1)
  }
  else if (e.key === 'ArrowUp' && siteResults.value.length) {
    e.preventDefault()
    activeIndex.value = Math.max(activeIndex.value - 1, 0)
  }
  else if (e.key === 'Enter') {
    if (!handleOpenResult())
      handleSearchClick()
  }
  else if (e.key === 'Escape') {
    handleClearSearchTerm()
  }
}

let searchEmitTimer: ReturnType<typeof setTimeout> | null = null
const handleItemSearch = () => {
  activeIndex.value = 0
  reemitWhenPinyinReady()
  // Coalesce keystrokes: the homepage filter scans every bookmark.
  if (searchEmitTimer)
    clearTimeout(searchEmitTimer)
  searchEmitTimer = setTimeout(() => emits('itemSearch', searchTerm.value), 100)
}

function handleClearSearchTerm() {
  searchTerm.value = ''
  emits('itemSearch', searchTerm.value)
}

const searchInputRef = ref<HTMLInputElement | null>(null)

function handleGlobalKeydown(e: KeyboardEvent) {
  if (e.key !== '/' || e.ctrlKey || e.metaKey || e.altKey)
    return
  const target = e.target as HTMLElement | null
  if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable))
    return
  e.preventDefault()
  searchInputRef.value?.focus()
  searchInputRef.value?.select()
}

function handleExternalSearch(e: Event) {
  const keyword = (e as CustomEvent<string>).detail || ''
  searchTerm.value = keyword
  handleItemSearch()
  searchInputRef.value?.focus()
}

onMounted(() => {
  moduleConfig.getValueByNameFromCloud<State>('deskModuleSearchBox').then(({ code, data }) => {
    state.value = normalizeState(code === 0 ? data : null)
  })
  window.addEventListener('keydown', handleGlobalKeydown)
  window.addEventListener('sun-panel:search', handleExternalSearch)
})

onUnmounted(() => {
  if (searchEmitTimer) {
    clearTimeout(searchEmitTimer)
    searchEmitTimer = null
  }
  window.removeEventListener('keydown', handleGlobalKeydown)
  window.removeEventListener('sun-panel:search', handleExternalSearch)
})
</script>

<template>
  <div class="search-box relative w-full" @keydown="handleKeydown">
    <div class="search-container flex rounded-2xl items-center justify-center text-white w-full" :style="{ background, color: textColor }" :class="{ focused: isFocused }">
      <div class="search-box-btn-engine w-[40px] flex justify-center cursor-pointer" @click="handleEngineClick">
        <NAvatar :src="state.currentSearchEngine.iconSrc" style="background-color: transparent;" :size="20" />
      </div>

      <input ref="searchInputRef" v-model="searchTerm" :placeholder="$t('deskModule.searchBox.inputPlaceholder')" @focus="onFocus" @blur="onBlur" @input="handleItemSearch">

      <div v-if="searchTerm !== ''" class="search-box-btn-clear w-[25px] mr-[10px] flex justify-center cursor-pointer" @click="handleClearSearchTerm">
        <SvgIcon style="width: 20px;height: 20px;" icon="line-md:close-small" />
      </div>
      <div class="search-box-btn-search w-[25px] flex justify-center cursor-pointer" @click="handleSearchClick">
        <SvgIcon style="width: 20px;height: 20px;" icon="iconamoon:search-fill" />
      </div>
    </div>

    <!-- 站内搜索结果 -->
    <div v-if="searchTerm.trim()" class="absolute left-0 right-0 top-full z-30 mt-[8px] overflow-hidden rounded-2xl text-left shadow-2xl" :style="{ background: 'rgba(30,30,30,0.92)', color: textColor }">
      <div v-if="siteResults.length === 0" class="px-[14px] py-[10px] text-sm opacity-70">
        {{ $t('deskModule.searchBox.noSiteResults') }}
      </div>
      <button
        v-for="(result, index) in siteResults" :key="result.item.id || index" type="button"
        class="flex w-full items-center gap-[10px] px-[12px] py-[8px] text-left transition"
        :class="index === activeIndex ? 'bg-white/15' : 'hover:bg-white/10'"
        @mouseenter="activeIndex = index" @click="handleOpenResult(result)"
      >
        <span class="shrink-0 overflow-hidden rounded-lg"><ItemIcon :item-icon="result.item.icon" :fallback-text="result.item.title" :size="34" /></span>
        <span class="min-w-0 flex-1">
          <span class="block truncate text-[15px]">{{ result.item.title }}</span>
          <span class="block truncate text-xs opacity-60">{{ result.groupTitle }} · {{ hostOf(result.item.url) }}<template v-if="result.item.urls?.length"> · +{{ result.item.urls.length }}</template></span>
        </span>
      </button>
      <div class="border-t border-white/10 px-[14px] py-[6px] text-xs opacity-50">
        {{ $t('deskModule.searchBox.siteSearchHint') }}
      </div>
    </div>

    <!-- 搜索引擎选择 -->
    <div v-if="searchSelectListShow" class="w-full mt-[10px] rounded-xl p-[10px]" :style="{ background }">
      <div class="flex items-center flex-wrap">
        <div class="flex items-center flex-wrap">
          <div
            v-for="item, index in state.searchEngineList"
            :key="index"
            :title="item.title"
            class="w-[40px] h-[40px] mr-[10px] mb-[6px] cursor-pointer bg-[#ffffff] flex items-center justify-center rounded-xl"
            :class="item.url === state.currentSearchEngine.url ? 'ring-2 ring-emerald-400' : ''"
            @click="handleEngineUpdate(item)"
          >
            <NAvatar :src="item.iconSrc" style="background-color: transparent;" :size="20" />
          </div>
        <!-- <div class="w-[40px] h-[40px] ml-[10px] flex justify-center items-center cursor-pointer" @click="handleEngineClick">
          <NAvatar style="background-color: transparent;" :size="30">
            <SvgIcon icon="lets-icons:setting-alt-fill" style="font-size: 20px;" />
          </NAvatar>
        </div> -->
        </div>
      </div>

      <div class="mt-[6px] flex flex-wrap gap-[8px]">
        <NButton size="small" tertiary class="engine-dark-btn" @click="manageShow = !manageShow">
          {{ $t('deskModule.searchBox.customEngine') }}
        </NButton>
        <NButton v-if="manageShow" size="small" tertiary class="engine-dark-btn" @click="handleRestoreEngines">
          {{ $t('deskModule.searchBox.restoreEngines') }}
        </NButton>
      </div>

      <div v-if="manageShow" class="engine-manage mt-[10px] rounded-xl bg-black/45 p-[10px] text-left text-white backdrop-blur" @keydown.stop>
        <div class="text-sm font-bold mb-[8px]">{{ $t('deskModule.searchBox.customEngine') }}</div>
        <div
          v-for="(item, index) in state.searchEngineList" :key="item.url + index"
          class="flex items-center gap-[8px] py-[5px] border-b border-white/10"
        >
          <span class="w-[28px] h-[28px] shrink-0 bg-white rounded-lg flex items-center justify-center overflow-hidden">
            <NAvatar :src="item.iconSrc" style="background-color: transparent;" :size="18" />
          </span>
          <span class="min-w-0 flex-1 cursor-pointer" @click="handleEngineUpdate(item)">
            <span class="block truncate text-sm">{{ item.title }}</span>
            <span class="block truncate text-xs text-white/70">{{ item.url }}</span>
          </span>
          <NButton size="tiny" tertiary class="engine-dark-btn" @click="handleEditEngine(index)">{{ $t('common.edit') }}</NButton>
          <NButton size="tiny" tertiary type="error" :disabled="state.searchEngineList.length <= 1" @click="handleDeleteEngine(index)">{{ $t('common.delete') }}</NButton>
        </div>

        <div class="grid gap-[8px] mt-[10px]">
          <NInput v-model:value="engineForm.title" size="small" :placeholder="$t('deskModule.searchBox.engineNamePlaceholder')" />
          <NInput v-model:value="engineForm.url" size="small" :placeholder="$t('deskModule.searchBox.engineUrlPlaceholder')" />
          <NInput v-model:value="engineForm.iconSrc" size="small" :placeholder="$t('deskModule.searchBox.engineIconPlaceholder')" />
          <div class="flex gap-[8px]">
            <NButton size="small" type="primary" @click="handleSaveEngine">
              {{ editingIndex >= 0 ? $t('common.save') : $t('deskModule.searchBox.addEngine') }}
            </NButton>
            <NButton v-if="editingIndex >= 0" size="small" tertiary class="engine-dark-btn" @click="resetEngineForm">{{ $t('common.cancel') }}</NButton>
          </div>
          <div class="text-xs text-white/70">{{ $t('deskModule.searchBox.engineUrlTip') }}</div>
        </div>

        <div class="text-sm font-bold mt-[12px] mb-[6px]">{{ $t('deskModule.searchBox.presetEngines') }}</div>
        <div class="flex flex-wrap gap-[6px]">
          <NButton v-for="engine in presetEngines" :key="engine.url" size="tiny" tertiary class="engine-dark-btn" @click="handleAddPreset(engine)">
            + {{ engine.title }}
          </NButton>
        </div>
      </div>

      <div class="mt-[10px]">
        <NCheckbox v-model:checked="state.newWindowOpen" @update-checked="moduleConfig.saveToCloud(moduleConfigName, state)">
          <span :style="{ color: textColor }">
            {{ $t('deskModule.searchBox.openWithNewOpen') }}
          </span>
        </NCheckbox>
      </div>
    </div>
  </div>
</template>

<style scoped>
.search-container {
  border: 1px solid #ccc;
  transition: box-shadow 0.5s,backdrop-filter 0.5s;
  padding: 2px 10px;
  backdrop-filter:blur(2px)
}

.focused, .search-container:hover {
  box-shadow: 0px 0px 30px -5px rgba(41, 41, 41, 0.45);
  -webkit-box-shadow: 0px 0px 30px -5px rgba(0, 0, 0, 0.45);
  -moz-box-shadow: 0px 0px 30px -5px rgba(0, 0, 0, 0.45);
  backdrop-filter:blur(5px)
}

.before {
  left: 10px;
}

.after {
  right: 10px;
}

input {
  background-color: transparent;
  box-sizing: border-box;
  width: 100%;
  height: 40px;
  padding: 10px 5px;
  border: none;
  outline: none;
  font-size: 17px;
}

/* Custom-engine panel sits on the wallpaper; force light text/buttons. */
.engine-manage {
  color: #fff;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.45);
}
.engine-dark-btn {
  color: #fff !important;
  background-color: rgba(255, 255, 255, 0.16) !important;
}
.engine-dark-btn:hover {
  background-color: rgba(255, 255, 255, 0.28) !important;
}
.engine-manage :deep(.n-button--error-type) {
  color: #ffb3b3 !important;
  background-color: rgba(255, 80, 80, 0.18) !important;
}
</style>
