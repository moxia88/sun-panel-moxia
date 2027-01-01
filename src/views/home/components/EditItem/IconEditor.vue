<script setup lang="ts">
import { NButton, NColorPicker, NInput, NRadio, NSlider, NUpload } from 'naive-ui'
import type { UploadFileInfo } from 'naive-ui'
import { computed, defineProps, onMounted, ref } from 'vue'
import { useMessage } from 'naive-ui'
import { downloadSiteFavicon, getIconColors, searchFlaticonIcons, searchIconifyIcons, searchIcons8Icons } from '@/api/panel/itemIcon'
import type { SucaiIcon } from '@/api/panel/itemIcon'
import { deletes as deleteFiles, getList as getFileList } from '@/api/system/file'
import { ItemIcon } from '@/components/common'
import { commonIconUrl } from '@/utils/commonIcons'
import { useAuthStore } from '@/store'
import { apiRespErrMsg } from '@/utils/request/apiMessage'
import { colorOpacityPercent, withOpacity } from '@/utils/iconBackground'

const props = defineProps<{
  itemIcon: Panel.ItemIcon | null
  itemTitle?: string
  itemUrl?: string
}>()
const emit = defineEmits<{
  (e: 'update:itemIcon', visible: Panel.ItemIcon): void // 定义修改父组件（prop内）的值的事件
}>()
const authStore = useAuthStore()
const ms = useMessage()

// 默认图标背景色
const defautSwatchesBackground = [
  '#00000000',
  '#000000',
  '#ffffff',
  '#18A058',
  '#2080F0',
  '#F0A020',
  'rgba(208, 48, 80, 1)',
  '#C418D1FF',
]

const initData: Panel.ItemIcon = {
  itemType: 2,
  backgroundColor: '#2a2a2a6b',
}

const itemIconInfo = computed({
  get() {
    const v = {
      ...initData,
      ...props.itemIcon,
      backgroundColor: props.itemIcon?.backgroundColor || initData.backgroundColor,
      fontColor: props.itemIcon?.fontColor || '',
      iconScale: props.itemIcon?.iconScale || 0,
    }
    return v
  },
  set() {
    handleChange()
  },
})

function handleIconTypeRadioChange(type: number) {
  // checkedValueRef.value = type
  itemIconInfo.value.itemType = type
  handleChange()
}

const commonIcons = [
  'mdi:home', 'mdi:web', 'mdi:bookmark', 'mdi:star', 'mdi:folder', 'mdi:cloud', 'mdi:server', 'mdi:database',
  'mdi:code-tags', 'mdi:console', 'mdi:music', 'mdi:play-circle', 'mdi:image', 'mdi:email', 'mdi:message', 'mdi:cart',
  'mdi:book-open-variant', 'mdi:newspaper', 'mdi:gamepad-variant', 'mdi:cog', 'mdi:shield-check', 'mdi:download', 'mdi:upload', 'mdi:link-variant',
]

function handleSelectCommonIcon(icon: string) {
  itemIconInfo.value.itemType = 3
  itemIconInfo.value.text = icon
  handleChange()
}

const iconSearchSource = ref<'iconify' | 'icons8' | 'flaticon'>('iconify')
const sucaiKeyword = ref('')
interface IconSearchResult { id: string, title: string, preview: string, detailUrl?: string, source: 'iconify' | 'icons8' | 'flaticon' }
const sucaiIcons = ref<IconSearchResult[]>([])
const sucaiLoading = ref(false)
const sucaiSavingId = ref('')

async function handleSearchSucai() {
  const keyword = sucaiKeyword.value.trim()
  if (!keyword || sucaiLoading.value)
    return
  sucaiLoading.value = true
  try {
    if (iconSearchSource.value === 'iconify') {
      // Server-side proxy: previews come back as embedded data URIs so the
      // grid renders even when the browser cannot reach api.iconify.design.
      const { code, data, msg } = await searchIconifyIcons<{ list: SucaiIcon[] }>(keyword)
      if (code === 0)
        sucaiIcons.value = (data.list || []).map(icon => ({ ...icon, source: 'iconify' as const }))
      else
        ms.error(msg || 'search failed')
    }
    else if (iconSearchSource.value === 'flaticon') {
      const { code, data, msg } = await searchFlaticonIcons<{ list: SucaiIcon[] }>(keyword)
      if (code === 0)
        sucaiIcons.value = (data.list || []).map(icon => ({ ...icon, source: 'flaticon' as const }))
      else
        ms.error(msg || 'search failed')
    }
    else {
      const { code, data, msg } = await searchIcons8Icons<{ list: SucaiIcon[] }>(keyword)
      if (code === 0)
        sucaiIcons.value = (data.list || []).map(icon => ({ ...icon, source: 'icons8' as const }))
      else
        ms.error(msg || 'search failed')
    }
  }
  catch {
    ms.error('search failed')
  }
  finally {
    sucaiLoading.value = false
  }
}

async function handleSelectSucaiIcon(icon: IconSearchResult) {
  if (sucaiSavingId.value)
    return
  sucaiSavingId.value = icon.id
  try {
    const { code, data, msg } = await downloadSiteFavicon<{ iconUrl: string }>(icon.detailUrl || icon.preview)
    if (code === 0 && data.iconUrl) {
      itemIconInfo.value.itemType = 2
      itemIconInfo.value.src = data.iconUrl
      handleChange()
    }
    else {
      ms.error(msg || 'save failed')
    }
  }
  catch {
    ms.error('save failed')
  }
  finally {
    sucaiSavingId.value = ''
  }
}

function adjustIconScale(delta: number) {
  const cur = itemIconInfo.value.iconScale || 0
  itemIconInfo.value.iconScale = Math.max(-20, Math.min(20, cur + delta))
  handleChange()
}

function bringKeyword(kind: 'prefix' | 'domain' | 'title') {
  if (kind === 'title') {
    sucaiKeyword.value = props.itemTitle || ''
    return
  }
  try {
    const host = new URL(props.itemUrl || '').hostname.replace(/^www\./, '')
    sucaiKeyword.value = kind === 'domain' ? host : host.split('.')[0]
  }
  catch {
    sucaiKeyword.value = ''
  }
}

interface LocalIcon { id: number, src: string, fileName: string }
const localIcons = ref<LocalIcon[]>([])
async function loadLocalIcons() {
  try {
    const res: any = await getFileList()
    const list = res?.data?.list || res?.data || []
    localIcons.value = (Array.isArray(list) ? list : []).filter((f: any) => /\.(png|jpe?g|gif|webp|svg|ico|bmp|avif)$/i.test(f.src || f.path || ''))
      .map((f: any) => ({ id: f.id, src: `/${(f.path || f.src).replace(/^\//, '')}`, fileName: f.fileName || '' }))
  }
  catch {
    localIcons.value = []
  }
}
onMounted(loadLocalIcons)

function selectLocalIcon(icon: LocalIcon) {
  itemIconInfo.value.itemType = 2
  itemIconInfo.value.src = icon.src
  handleChange()
}

async function deleteLocalIcon(icon: LocalIcon) {
  try {
    await deleteFiles([icon.id])
    localIcons.value = localIcons.value.filter(i => i.id !== icon.id)
  }
  catch {
    ms.error('delete failed')
  }
}

function localIconLabel(icon: LocalIcon) {
  if (icon.fileName && icon.fileName !== 'favicon')
    return icon.fileName
  const name = icon.src.split('/').pop() || ''
  return name.replace(/\.[a-z0-9]+$/i, '').slice(0, 12)
}

function handleChange() {
  emit('update:itemIcon', itemIconInfo.value || null)
}

const backgroundOpacity = computed({
  get: () => colorOpacityPercent(itemIconInfo.value.backgroundColor),
  set: (percent: number) => {
    itemIconInfo.value.backgroundColor = withOpacity(itemIconInfo.value.backgroundColor, percent)
    handleChange()
  },
})

function handleBackgroundColorChange(value: string) {
  // Keep the opacity chosen on the slider when only the colour changes.
  itemIconInfo.value.backgroundColor = withOpacity(value, backgroundOpacity.value)
  handleChange()
}

const autoColorLoading = ref(false)
async function handleAutoBackgroundColor() {
  const src = itemIconInfo.value.src
  if (!src)
    return
  autoColorLoading.value = true
  try {
    const img = new Image()
    img.crossOrigin = 'anonymous'
    await new Promise<void>((resolve, reject) => {
      img.onload = () => resolve()
      img.onerror = () => reject(new Error('load failed'))
      img.src = src
    })
    const size = 48
    const canvas = document.createElement('canvas')
    canvas.width = size
    canvas.height = size
    const ctx = canvas.getContext('2d')!
    ctx.drawImage(img, 0, 0, size, size)
    const data = ctx.getImageData(0, 0, size, size).data
    let r = 0, g = 0, b = 0, w = 0
    for (let i = 0; i < data.length; i += 4) {
      const a = data[i + 3] / 255
      if (a < 0.5)
        continue
      const max = Math.max(data[i], data[i + 1], data[i + 2])
      const min = Math.min(data[i], data[i + 1], data[i + 2])
      const sat = max === 0 ? 0 : (max - min) / max
      const weight = a * (0.25 + sat * sat * 2)
      r += data[i] * weight
      g += data[i + 1] * weight
      b += data[i + 2] * weight
      w += weight
    }
    if (w > 0) {
      const hex = '#' + [r / w, g / w, b / w].map(v => Math.round(v).toString(16).padStart(2, '0')).join('')
      itemIconInfo.value.backgroundColor = withOpacity(hex, 100)
      handleChange()
    }
  }
  catch {
    // Cross-origin icons (e.g. DuckDuckGo) block canvas reads; ask the
    // server to extract the colour instead.
    try {
      const res: any = await getIconColors(src)
      const dominant = res?.data?.dominant
      if (dominant) {
        itemIconInfo.value.backgroundColor = withOpacity(dominant, 100)
        handleChange()
      }
      else {
        ms.warning('自动取色失败')
      }
    }
    catch {
      ms.warning('自动取色失败')
    }
  }
  finally {
    autoColorLoading.value = false
  }
}

const iconPalette = ref<string[]>([])
async function loadIconPixels() {
  const src = itemIconInfo.value.src
  if (!src)
    return null
  const img = new Image()
  img.crossOrigin = 'anonymous'
  await new Promise<void>((resolve, reject) => {
    img.onload = () => resolve()
    img.onerror = () => reject(new Error('load failed'))
    img.src = src
  })
  const size = 64
  const canvas = document.createElement('canvas')
  canvas.width = size
  canvas.height = size
  const ctx = canvas.getContext('2d')!
  ctx.drawImage(img, 0, 0, size, size)
  return ctx.getImageData(0, 0, size, size).data
}

async function handleExtractPalette() {
  autoColorLoading.value = true
  try {
    const data = await loadIconPixels()
    if (!data)
      return
    const buckets = new Map<string, { r: number, g: number, b: number, w: number }>()
    for (let i = 0; i < data.length; i += 4) {
      const a = data[i + 3] / 255
      if (a < 0.5)
        continue
      const key = `${data[i] >> 4},${data[i + 1] >> 4},${data[i + 2] >> 4}`
      const cur = buckets.get(key) || { r: 0, g: 0, b: 0, w: 0 }
      cur.r += data[i] * a
      cur.g += data[i + 1] * a
      cur.b += data[i + 2] * a
      cur.w += a
      buckets.set(key, cur)
    }
    const sorted = [...buckets.values()].sort((x, y) => y.w - x.w)
    const picked: string[] = []
    for (const c of sorted) {
      const rgb = [c.r / c.w, c.g / c.w, c.b / c.w]
      if (picked.some(hex => {
        const p = [1, 3, 5].map(o => parseInt(hex.slice(o, o + 2), 16))
        return Math.hypot(p[0] - rgb[0], p[1] - rgb[1], p[2] - rgb[2]) < 48
      }))
        continue
      picked.push('#' + rgb.map(v => Math.round(v).toString(16).padStart(2, '0')).join(''))
      if (picked.length >= 10)
        break
    }
    iconPalette.value = picked
  }
  catch {
    try {
      const res: any = await getIconColors(itemIconInfo.value.src || '')
      iconPalette.value = res?.data?.palette || []
      if (!iconPalette.value.length)
        ms.warning('提取色板失败')
    }
    catch {
      iconPalette.value = []
      ms.warning('提取色板失败')
    }
  }
  finally {
    autoColorLoading.value = false
  }
}

function applyPaletteColor(hex: string) {
  itemIconInfo.value.backgroundColor = withOpacity(hex, 100)
  handleChange()
}

async function handleEyeDropper() {
  const EyeDropperCtor = (window as any).EyeDropper
  if (!EyeDropperCtor) {
    await handleExtractPalette()
    return
  }
  try {
    const result = await new EyeDropperCtor().open()
    if (result?.sRGBHex)
      applyPaletteColor(result.sRGBHex)
  }
  catch {
    // User cancelled the eyedropper.
  }
}

function handleResetBackgroundColor() {
  itemIconInfo.value.backgroundColor = initData.backgroundColor
  handleChange()
}

const handleUploadFinish = ({
  file,
  event,
}: {
  file: UploadFileInfo
  event?: ProgressEvent
}) => {
  const res = JSON.parse((event?.target as XMLHttpRequest).response)
  if (res.code === 0) {
    const imageUrl = res.data.imageUrl
    itemIconInfo.value.src = imageUrl
    emit('update:itemIcon', itemIconInfo.value || null)
  }
  else {
    apiRespErrMsg(res)
    // ms.error(`${t('common.uploadFail')}:${res.msg}`)
  }

  return file
}
</script>

<template>
  <div>
    <div class="mb-[10px]">
      <NRadio
        :checked="itemIconInfo.itemType === 1 "
        :value="1"
        name="iconType"
        @change="handleIconTypeRadioChange(1)"
      >
        {{ $t('common.text') }}
      </NRadio>

      <NRadio
        :checked="itemIconInfo.itemType === 2"
        :value="2"
        name="iconType"
        @change="handleIconTypeRadioChange(2)"
      >
        {{ $t('common.image') }}
      </NRadio>

      <NRadio
        :checked="itemIconInfo.itemType === 3"
        :value="3"
        name="iconType"
        @change="handleIconTypeRadioChange(3)"
      >
        {{ $t('iconItem.onlineIcon') }}
      </NRadio>
    </div>

    <div class="min-h-[100px]">
      <div class="flex">
        <div>
          <div class="border rounded-2xl bg-slate-200 overflow-hidden rounded-2xl transparent-grid">
            <ItemIcon :item-icon="itemIconInfo" />
          </div>
        </div>
        <!-- 文字 -->
        <div class="ml-[20px]">
          <!-- <NImage :src="model.icon" preview-disabled /> -->
          <div v-if="itemIconInfo.itemType === 1">
            <NInput v-model:value="itemIconInfo.text" class="mb-[5px]" size="small" type="text" @input="handleChange" />
          </div>

          <div v-if="itemIconInfo.itemType === 3">
            <div>
              <NInput v-model:value="itemIconInfo.text" class="mb-[5px]" size="small" type="text" :placeholder="$t('iconItem.inputIconName')" @input="handleChange" />
              <div class="mt-[4px] grid grid-cols-8 gap-[4px]">
                <button
                  v-for="icon in commonIcons"
                  :key="icon"
                  type="button"
                  class="flex h-[34px] w-[34px] items-center justify-center rounded-lg border text-[22px] transition hover:border-emerald-500 hover:text-emerald-600"
                  :class="itemIconInfo.text === icon ? 'border-emerald-500 bg-emerald-50 text-emerald-600' : 'border-slate-200 text-slate-600'"
                  :title="icon"
                  @click="handleSelectCommonIcon(icon)"
                >
                  <img :src="commonIconUrl(icon)" class="h-[22px] w-[22px]" :alt="icon">
                </button>
              </div>
              <div class="mt-[12px]">
                <div class="mb-[6px] flex items-center gap-[10px]">
                  <span class="text-sm font-bold text-slate-600">{{ $t('iconItem.onlineIconSearch') }}</span>
                  <NRadio :checked="iconSearchSource === 'iconify'" value="iconify" name="iconSearchSource" @change="iconSearchSource = 'iconify'">Iconify 图标集</NRadio>
                  <NRadio :checked="iconSearchSource === 'icons8'" value="icons8" name="iconSearchSource" @change="iconSearchSource = 'icons8'">igoutu.cn</NRadio>
                  <NRadio :checked="iconSearchSource === 'flaticon'" value="flaticon" name="iconSearchSource" @change="iconSearchSource = 'flaticon'">Flaticon</NRadio>
                </div>
                <div class="flex flex-wrap gap-[6px]">
                  <NInput v-model:value="sucaiKeyword" class="min-w-[140px] flex-1" size="small" :placeholder="$t('iconItem.sucaiKeyword')" @keydown.enter.prevent="handleSearchSucai" />
                  <NButton size="small" @click="bringKeyword('prefix')">{{ $t('iconItem.bringDomainPrefix') }}</NButton>
                  <NButton size="small" @click="bringKeyword('domain')">{{ $t('iconItem.bringDomain') }}</NButton>
                  <NButton size="small" @click="bringKeyword('title')">{{ $t('iconItem.bringTitle') }}</NButton>
                  <NButton size="small" type="primary" :loading="sucaiLoading" @click="handleSearchSucai">{{ $t('common.search') }}</NButton>
                </div>
                <div v-if="localIcons.length" class="mt-[10px]">
                  <div class="mb-[6px] flex items-center justify-between text-xs text-slate-500">
                    <span>{{ $t('iconItem.localIcons') }}</span>
                    <span>{{ Math.min(24, localIcons.length) }} / {{ localIcons.length }}</span>
                  </div>
                  <div class="flex max-h-[120px] flex-wrap gap-[6px] overflow-y-auto pr-[2px]">
                    <span v-for="icon in localIcons.slice(0, 24)" :key="icon.id" class="flex items-center gap-[4px] rounded-full border border-slate-200 py-[2px] pl-[4px] pr-[6px]">
                      <button type="button" class="flex items-center gap-[4px]" :title="icon.src" @click="selectLocalIcon(icon)">
                        <img :src="icon.src" class="h-[18px] w-[18px] rounded object-contain" alt="">
                        <span class="max-w-[90px] truncate text-xs text-slate-600">{{ localIconLabel(icon) }}</span>
                      </button>
                      <button type="button" class="text-xs text-slate-400 hover:text-red-500" title="delete" @click="deleteLocalIcon(icon)">🗑</button>
                    </span>
                  </div>
                </div>
                <div v-if="sucaiIcons.length" class="mt-[8px] grid max-h-[220px] grid-cols-8 gap-[4px] overflow-y-auto pr-[2px]">
                  <button
                    v-for="icon in sucaiIcons" :key="icon.id" type="button"
                    class="flex h-[38px] w-[38px] items-center justify-center rounded-lg border border-slate-200 bg-slate-700 transition hover:border-emerald-500 disabled:opacity-50"
                    :title="icon.title" :disabled="!!sucaiSavingId"
                    @click="handleSelectSucaiIcon(icon)"
                  >
                    <img :src="icon.preview" class="h-[26px] w-[26px] object-contain" :alt="icon.title">
                  </button>
                </div>
                <div class="mt-[6px] text-xs text-slate-400">{{ iconSearchSource === 'icons8' ? $t('iconItem.icons8Tip') : iconSearchSource === 'flaticon' ? $t('iconItem.flaticonTip') : $t('iconItem.sucaiTip') }}</div>
              </div>
            </div>
          </div>

          <!-- 图片 -->
          <div v-if="itemIconInfo.itemType === 2">
            <NInput v-model:value="itemIconInfo.src" class="mb-[5px] w-full" size="small" type="text" :placeholder="$t('iconItem.inputIconUrlOrUpload')" @input="handleChange" />
            <NUpload
              action="/api/file/uploadImg"
              :show-file-list="false"
              name="imgfile"
              :headers="{
                token: authStore.token as string,
              }"
              @finish="handleUploadFinish"
            >
              <NButton size="small">
                {{ $t('iconItem.selectUpload') }}
              </NButton>
            </NUpload>
          </div>
        </div>
      </div>

      <div class="flex items-center mt-[10px]">
        <div class="w-auto text-slate-500 mr-[10px]">
          {{ $t('iconItem.iconScale') }}
        </div>
        <NButton size="small" @click="adjustIconScale(-1)">−</NButton>
        <div class="w-[52px] text-center text-slate-600">{{ itemIconInfo.iconScale || 0 }}px</div>
        <NButton size="small" @click="adjustIconScale(1)">+</NButton>
        <NButton v-if="itemIconInfo.iconScale" quaternary type="info" @click="itemIconInfo.iconScale = 0; handleChange()">
          {{ $t('common.reset') }}
        </NButton>
        <span class="ml-[8px] text-xs text-slate-400">{{ $t('iconItem.iconScaleTip') }}</span>
      </div>
      <div class="flex items-center mt-[10px]">
        <div class="w-auto text-slate-500 mr-[10px]">
          {{ $t('common.backgroundColor') }}
        </div>
        <div class="w-[150px] flex items-center mr-[10px]">
          <NColorPicker
            v-model:value="itemIconInfo.backgroundColor"
            size="small"
            :modes="['hex', 'rgb']" show-alpha
            :swatches="defautSwatchesBackground"
            @complete="handleBackgroundColorChange"
            @update-value="handleBackgroundColorChange"
          />
        </div>
        <div class="w-auto text-slate-500 mr-[10px]">
          {{ $t('common.backgroundOpacity') }}
        </div>
        <div class="w-[140px] flex items-center mr-[6px]">
          <NSlider v-model:value="backgroundOpacity" :min="0" :max="100" :step="1" />
        </div>
        <div class="w-[42px] text-slate-500 mr-[10px]">
          {{ backgroundOpacity }}%
        </div>
        <div class="w-auto mr-[10px]">
          <NButton quaternary type="info" :loading="autoColorLoading" @click="handleAutoBackgroundColor">
            {{ $t('common.autoColor') }}
          </NButton>
        </div>
        <div v-if="itemIconInfo.backgroundColor !== initData.backgroundColor" class="w-auto text-slate-500 mr-[10px] cursor-pointer">
          <NButton quaternary type="info" @click="handleResetBackgroundColor">
            {{ $t('common.reset') }}
          </NButton>
        </div>
      </div>
      <div class="flex items-center mt-[8px]">
        <div class="w-auto text-slate-500 mr-[10px]">
          {{ $t('common.fontColor') }}
        </div>
        <div class="w-[150px] flex items-center mr-[10px]">
          <NColorPicker
            v-model:value="itemIconInfo.fontColor"
            size="small"
            :modes="['hex', 'rgb']" show-alpha
            :swatches="['#ffffff', '#000000', '#f5f5f5', '#333333', '#e53935', '#fb8c00', '#fdd835', '#43a047', '#1e88e5', '#8e24aa']"
          />
        </div>
        <div v-if="itemIconInfo.fontColor" class="w-auto text-slate-500 mr-[10px] cursor-pointer">
          <NButton quaternary type="info" @click="itemIconInfo.fontColor = ''">
            {{ $t('common.reset') }}
          </NButton>
        </div>
      </div>
      <div class="flex items-center mt-[8px]">
        <div class="w-auto text-slate-500 mr-[10px]">
          {{ $t('common.iconPalette') }}
        </div>
        <NButton size="small" quaternary type="info" :loading="autoColorLoading" @click="handleExtractPalette">
          {{ $t('common.extractPalette') }}
        </NButton>
        <NButton size="small" quaternary type="info" @click="handleEyeDropper">
          {{ $t('common.eyeDropper') }}
        </NButton>
        <div class="flex items-center ml-[6px]">
          <button
            v-for="hex in iconPalette"
            :key="hex"
            type="button"
            class="w-[22px] h-[22px] rounded-md border border-white/40 mr-[6px] cursor-pointer"
            :style="{ backgroundColor: hex }"
            :title="hex"
            @click="applyPaletteColor(hex)"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.transparent-grid {
    background-image: linear-gradient(45deg, #fff 25%, transparent 25%, transparent 75%, #fff 75%),
                      linear-gradient(45deg, #fff 25%, transparent 25%, transparent 75%, #fff 75%);
    background-size: 16px 16px;
    background-position: 0 0, 8px 8px;
}
</style>
