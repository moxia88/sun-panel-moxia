<script setup lang="ts">
import { NAlert, NButton, NCard, NEllipsis, NGrid, NGridItem, NImage, NSpin, NTag, useMessage } from 'naive-ui'
import { onMounted, ref } from 'vue'
import { cleanupUnusedIcons } from '@/api/system/file'
import type { CleanupUnusedIconsResult } from '@/api/system/file'
import { t } from '@/locales'

const ms = useMessage()
const loading = ref(false)
const cleaning = ref(false)
const result = ref<CleanupUnusedIconsResult | null>(null)

function formatSize(bytes: number) {
  if (bytes < 1024)
    return `${bytes} B`
  if (bytes < 1024 * 1024)
    return `${(bytes / 1024).toFixed(1)} KB`
  if (bytes < 1024 * 1024 * 1024)
    return `${(bytes / 1024 / 1024).toFixed(2)} MB`
  return `${(bytes / 1024 / 1024 / 1024).toFixed(2)} GB`
}

async function scan() {
  loading.value = true
  try {
    const { code, data } = await cleanupUnusedIcons<CleanupUnusedIconsResult>(true)
    if (code === 0 && data)
      result.value = data
    else
      ms.error(t('common.failed'))
  }
  catch {
    ms.error(t('common.failed'))
  }
  loading.value = false
}

async function cleanAll() {
  if (!result.value || result.value.count === 0)
    return
  cleaning.value = true
  try {
    const { code, data } = await cleanupUnusedIcons<CleanupUnusedIconsResult>(false)
    if (code === 0 && data) {
      ms.success(t('apps.imageCleanup.done', { count: data.deleted, size: formatSize(data.deletedSize) }))
      await scan()
    }
    else {
      ms.error(t('common.failed'))
    }
  }
  catch {
    ms.error(t('common.failed'))
  }
  cleaning.value = false
}

onMounted(scan)
</script>

<template>
  <div class="bg-slate-200 dark:bg-zinc-900 p-2 h-full overflow-auto">
    <NAlert type="info" :bordered="false">
      {{ result?.allUsers ? $t('apps.imageCleanup.alertAll') : $t('apps.imageCleanup.alertOwn') }}
    </NAlert>

    <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 mt-2 text-center">
      <div class="bg-white dark:bg-zinc-800 rounded-xl p-3">
        <div class="text-2xl font-bold">{{ result?.scanned ?? '-' }}</div>
        <div class="text-xs text-slate-500">{{ $t('apps.imageCleanup.scanned') }}</div>
      </div>
      <div class="bg-white dark:bg-zinc-800 rounded-xl p-3">
        <div class="text-2xl font-bold text-emerald-600">{{ result?.usedCount ?? '-' }}</div>
        <div class="text-xs text-slate-500">{{ $t('apps.imageCleanup.used') }}</div>
      </div>
      <div class="bg-white dark:bg-zinc-800 rounded-xl p-3">
        <div class="text-2xl font-bold text-amber-600">{{ result?.count ?? '-' }}</div>
        <div class="text-xs text-slate-500">{{ $t('apps.imageCleanup.unused') }}</div>
      </div>
      <div class="bg-white dark:bg-zinc-800 rounded-xl p-3">
        <div class="text-2xl font-bold">{{ result ? formatSize(result.totalSize) : '-' }}</div>
        <div class="text-xs text-slate-500">{{ $t('apps.imageCleanup.releasable') }}</div>
      </div>
    </div>

    <div class="flex flex-wrap gap-2 mt-3">
      <NButton
        type="warning" :loading="cleaning" :disabled="loading || !result || result.count === 0"
        @click="cleanAll"
      >
        {{ $t('apps.imageCleanup.cleanAll') }}
      </NButton>
      <NButton tertiary :loading="loading" :disabled="cleaning" @click="scan">
        {{ $t('apps.imageCleanup.rescan') }}
      </NButton>
    </div>

    <NSpin v-show="loading" size="small" class="mt-3" />
    <div v-if="result && result.count === 0 && !loading" class="text-center text-slate-500 mt-8">
      {{ $t('apps.imageCleanup.none') }}
    </div>
    <template v-else-if="result && result.list.length">
      <div class="text-xs text-slate-500 mt-3 mb-2">
        {{ $t('apps.imageCleanup.preview', { shown: result.list.length, count: result.count }) }}
      </div>
      <NGrid cols="2 300:3 600:4 900:6" :x-gap="5" :y-gap="5">
        <NGridItem v-for="(item, index) in result.list" :key="index">
          <NCard size="small" style="border-radius: 5px;" :bordered="true">
            <template #cover>
              <div class="card transparent-grid">
                <NImage :lazy="true" style="object-fit: contain;height: 100%;" :src="item.src" />
              </div>
            </template>
            <template #footer>
              <span class="text-xs">
                <NEllipsis>{{ item.fileName }}</NEllipsis>
              </span>
              <div class="flex items-center justify-between mt-1">
                <span class="text-xs text-slate-500">{{ formatSize(item.size) }}</span>
                <NTag v-if="item.orphan" size="tiny" type="warning" :bordered="false">
                  {{ $t('apps.imageCleanup.orphan') }}
                </NTag>
              </div>
            </template>
          </NCard>
        </NGridItem>
      </NGrid>
    </template>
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
