<script setup lang="ts">
import { computed } from 'vue'
import { NEllipsis } from 'naive-ui'
import ItemIcon from '@/components/common/ItemIcon/index.vue'
import { PanelPanelConfigStyleEnum } from '@/enums'
import { commonIconUrl } from '@/utils/commonIcons'
import { resolveIconBackground } from '@/utils/iconBackground'
import { usePanelState } from '@/store'

interface Prop {
  itemInfo?: Panel.ItemInfo
  size?: number // 默认70
  forceBackground?: string // 强制背景色
  iconTextColor?: string
  iconTextInfoHideDescription: boolean
  iconTextIconHideTitle: boolean
  // Named iconStyle, not style: a prop called "style" collides with
  // Vue's native style binding, so dynamic :style="cond ? 0 : 1" never
  // reaches the prop and neither branch renders (frequent group bug).
  iconStyle: PanelPanelConfigStyleEnum
}

const props = withDefaults(defineProps<Prop>(), {
  size: 70,
})

const emit = defineEmits<{
  (e: 'switchLinks', event: MouseEvent, item: Panel.ItemInfo): void
  (e: 'tagClick', tag: string): void
}>()

const panelState = usePanelState()
const resolvedBackground = computed(() => resolveIconBackground(props.itemInfo?.icon?.backgroundColor, panelState.panelConfig.iconBackgroundOpacity, panelState.panelConfig.iconBackgroundColor))

const calculateLuminance = (color: string) => {
  const rgb = color.match(/rgba?\(\s*(\d+)[,\s]+(\d+)[,\s]+(\d+)/)
  if (rgb)
    return (0.299 * +rgb[1] + 0.587 * +rgb[2] + 0.114 * +rgb[3]) / 255
  const hex = color.replace(/^#/, '')
  const r = parseInt(hex.substring(0, 2), 16)
  const g = parseInt(hex.substring(2, 4), 16)
  const b = parseInt(hex.substring(4, 6), 16)
  return (0.299 * r + 0.587 * g + 0.114 * b) / 255
}

const additionalLinkCount = computed(() => props.itemInfo?.urls?.length || 0)
// Frequent-group copies carry the domain separately so editing one can
// never save the domain into the real description.
const descriptionText = computed(() => props.itemInfo?.description || props.itemInfo?.frequentDomain || '')
const linkTitle = computed(() => {
  const links = props.itemInfo?.urls || []
  if (links.length === 0)
    return props.itemInfo?.description || ''
  return [props.itemInfo?.description, ...links.map(link => `${link.name}: ${link.url}`)].filter(Boolean).join('\n')
})

const textColor = computed(() => {
  const luminance = calculateLuminance(resolvedBackground.value)
  return luminance > 0.5 ? 'black' : 'white'
})
</script>

<template>
  <div class="app-icon w-full">
    <!-- 详情图标 -->
    <div
      v-if="iconStyle === PanelPanelConfigStyleEnum.info"
      class="app-icon-info w-full rounded-2xl  transition-all duration-200 hover:shadow-[0_0_20px_10px_rgba(0,0,0,0.2)] flex"
      :style="{ background: resolvedBackground }"
    >
      <!-- 图标 -->
      <div class="app-icon-info-icon relative w-[70px] h-[70px]" :title="linkTitle">
        <div class="w-[70px] h-full flex items-center justify-center ">
          <ItemIcon :item-icon="itemInfo?.icon" :fallback-text="itemInfo?.title" :force-background="(panelState.panelConfig.iconShape && panelState.panelConfig.iconShape !== 'original') ? resolvedBackground : 'transparent'" :size="50" class="overflow-hidden" />
          <button v-if="additionalLinkCount" type="button" class="absolute left-1 top-1 z-10 flex h-5 w-5 items-center justify-center rounded-full bg-black/55 transition hover:bg-emerald-600" :title="$t('iconItem.switchLink')" @click.stop="itemInfo && emit('switchLinks', $event, itemInfo)"><img :src="commonIconUrl('mdi:link-variant')" class="h-3.5 w-3.5" style="filter: invert(1)" alt=""></button>
        <span v-if="additionalLinkCount" class="absolute right-1 top-1 rounded-full bg-black/55 px-1.5 text-[10px] leading-4 text-white">+{{ additionalLinkCount }}</span>
        </div>
      </div>

      <!-- 文字 -->
      <!-- 如果为纯白色，将自动根据背景的明暗计算字体的黑白色 -->
      <div class="text-white flex items-center" :style="{ color: itemInfo?.icon?.fontColor || ((iconTextColor === '#ffffff') ? textColor : iconTextColor), maxWidth: 'calc(100% - 80px)' }">
        <div class="app-icon-info-text-box w-full">
          <div class="app-icon-info-text-box-title font-semibold w-full">
            <NEllipsis>
              {{ itemInfo?.title }}
            </NEllipsis>
          </div>
          <div v-if="itemInfo?.tags?.length" class="flex flex-wrap gap-[4px] mt-[2px]">
            <span v-for="tag in itemInfo.tags" :key="tag" class="cursor-pointer rounded-full bg-black/25 px-[6px] text-[10px] leading-4 opacity-80 hover:opacity-100" @click.stop="emit('tagClick', tag)">#{{ tag }}</span>
          </div>
          <div v-if="!iconTextInfoHideDescription" class="app-icon-info-text-box-description">
            <NEllipsis :line-clamp="2" class="text-xs">
              {{ descriptionText }}
            </NEllipsis>
          </div>
        </div>
      </div>
    </div>

    <!-- 极简(小)图标（APP） -->
    <div v-if="iconStyle === PanelPanelConfigStyleEnum.icon" class="app-icon-small">
      <div
        class="app-icon-small-icon relative sunpanel w-[70px] h-[70px] mx-auto transition-all duration-200 hover:shadow-[0_0_20px_10px_rgba(0,0,0,0.2)]"
        :title="linkTitle"
      >
        <ItemIcon :item-icon="itemInfo?.icon" :fallback-text="itemInfo?.title" :force-background="resolvedBackground" />
          <button v-if="additionalLinkCount" type="button" class="absolute left-1 top-1 z-10 flex h-5 w-5 items-center justify-center rounded-full bg-black/55 transition hover:bg-emerald-600" :title="$t('iconItem.switchLink')" @click.stop="itemInfo && emit('switchLinks', $event, itemInfo)"><img :src="commonIconUrl('mdi:link-variant')" class="h-3.5 w-3.5" style="filter: invert(1)" alt=""></button>
        <span v-if="additionalLinkCount" class="absolute right-1 top-1 rounded-full bg-black/55 px-1.5 text-[10px] leading-4 text-white">+{{ additionalLinkCount }}</span>
      </div>
      <div
        v-if="!iconTextIconHideTitle"
        class="app-icon-small-title text-center app-icon-text-shadow cursor-pointer mt-[2px]"
        :style="{ color: itemInfo?.icon?.fontColor || iconTextColor }"
        :title="itemInfo?.title"
      >
        <span>{{ itemInfo?.title }}</span>
        <span v-if="itemInfo?.tags?.length" class="block">
          <span v-for="tag in itemInfo.tags" :key="tag" class="mx-[2px] cursor-pointer text-[10px] opacity-70 hover:opacity-100" @click.stop="emit('tagClick', tag)">#{{ tag }}</span>
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.app-icon-small-title {
  display: -webkit-box;
  height: 36px;
  overflow: hidden;
  font-size: 13px;
  line-height: 18px;
  word-break: break-all;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}
</style>
