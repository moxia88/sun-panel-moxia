<script setup lang="ts">
import { NAvatar } from 'naive-ui'
import { computed, defineAsyncComponent, ref, watch, withDefaults } from 'vue'
import { commonIconUrl } from '@/utils/commonIcons'
import { usePanelState } from '@/store'

// Online icons are rare on a typical homepage; load @iconify/vue lazily
// instead of shipping it in the first-screen bundle.
const SvgIconOnline = defineAsyncComponent(() => import('@/components/common/SvgIconOnline/index.vue'))

interface Prop {
  itemIcon?: Panel.ItemIcon | null
  size?: number
  forceBackground?: string
  fallbackText?: string
}

const props = withDefaults(defineProps<Prop>(), { size: 70, fallbackText: '' })
const defaultBackground = '#2a2a2a6b'
const panelState = usePanelState()
const iconRadius = computed(() => {
  const shape = panelState.panelConfig.iconShape || 'original'
  if (shape === 'square') return '0%'
  if (shape === 'circle') return '50%'
  if (shape === 'squircle') return '32%'
  if (shape === 'custom') return `${panelState.panelConfig.iconRadius ?? 22}%`
  return '22%'
})
const defaultStyle = computed(() => ({
  width: `${props.size}px`,
  height: `${props.size}px`,
  borderRadius: iconRadius.value,
  overflow: 'hidden',
}))

const currentSrc = ref(props.itemIcon?.src || '')
const imageFailed = ref(false)
const naturalSize = ref(0)

watch(() => props.itemIcon?.src, (src) => {
  currentSrc.value = src || ''
  imageFailed.value = false
  naturalSize.value = 0
})

// Many sites only publish a 16x16 or 32x32 favicon; stretching those to the
// full 70px tile is what makes them look blurry. Cap the upscale instead and
// centre the icon on its background, while large icons still fill the tile.
const imageStyle = computed(() => {
  const scale = props.itemIcon?.iconScale || 0
  const shape = panelState.panelConfig.iconShape || 'original'
  if (shape !== 'original' && !scale)
    return { width: '80%', height: '80%', objectFit: 'contain' as const }
  if (isSvg.value) {
    const d = Math.max(10, 35 + scale)
    return { width: `${d}px`, height: `${d}px` }
  }
  const natural = naturalSize.value
  if (!natural) {
    if (!scale)
      return { width: '100%', height: '100%' }
    const d = Math.max(10, props.size + scale)
    return { width: `${d}px`, height: `${d}px` }
  }
  const display = Math.max(10, Math.min(props.size, Math.max(28, Math.round(natural * (natural <= 16 ? 2.5 : 1.5)))) + scale)
  return { width: `${display}px`, height: `${display}px` }
})

function handleImageLoad(e: Event) {
  const img = e.target as HTMLImageElement
  naturalSize.value = Math.max(img.naturalWidth, img.naturalHeight)
}

const isSvg = computed(() => {
  const src = currentSrc.value.toLowerCase()
  return src.startsWith('data:image/svg') || src.split('?')[0].endsWith('.svg')
})

const fallbackLetter = computed(() => {
  const text = (props.fallbackText || props.itemIcon?.text || '?').trim()
  return Array.from(text)[0] || '?'
})

function handleImageError() {
  const src = currentSrc.value
  // Imported bookmarks use DuckDuckGo first; if that service or icon fails,
  // try Google's favicon service before giving up to a letter avatar.
  const duckDuckGo = src.match(/^https:\/\/icons\.duckduckgo\.com\/ip3\/([^/]+)\.ico(?:\?.*)?$/i)
  if (duckDuckGo) {
    currentSrc.value = `https://www.google.com/s2/favicons?domain=${encodeURIComponent(decodeURIComponent(duckDuckGo[1]))}&sz=64`
    return
  }
  imageFailed.value = true
}
</script>

<template>
  <div class="item-icon" :style="defaultStyle">
    <slot>
      <template v-if="itemIcon">
        <NAvatar
          v-if="itemIcon.itemType === 1 || (itemIcon.itemType === 2 && imageFailed)"
          :size="props.size"
          :style="{ backgroundColor: (forceBackground ?? itemIcon.backgroundColor) || defaultBackground, borderRadius: iconRadius }"
        >
          {{ itemIcon.itemType === 1 ? itemIcon.text : fallbackLetter }}
        </NAvatar>

        <div
          v-else-if="itemIcon.itemType === 2"
          :style="{ backgroundColor: (forceBackground ?? itemIcon.backgroundColor) || defaultBackground, ...defaultStyle }"
          class="flex items-center justify-center overflow-hidden"
        >
          <img
            :src="currentSrc"
            class="object-contain"
            :style="imageStyle"
            loading="lazy"
            decoding="async"
            referrerpolicy="no-referrer"
            @load="handleImageLoad"
            @error="handleImageError"
          >
        </div>

        <NAvatar
          v-else-if="itemIcon.itemType === 3"
          :size="props.size"
          :style="{ backgroundColor: (forceBackground ?? itemIcon.backgroundColor) || defaultBackground, borderRadius: iconRadius }"
        >
          <img v-if="commonIconUrl(itemIcon.text)" loading="lazy" decoding="async" :src="commonIconUrl(itemIcon.text)" :style="{ width: `${Math.max(10, 35 + (itemIcon.iconScale || 0))}px`, height: `${Math.max(10, 35 + (itemIcon.iconScale || 0))}px` }" style="filter: invert(1)" :alt="itemIcon.text">
          <SvgIconOnline v-else style="font-size: 35px;" :icon="itemIcon.text" />
        </NAvatar>
      </template>
      <NAvatar v-else :size="props.size" />
    </slot>
  </div>
</template>
