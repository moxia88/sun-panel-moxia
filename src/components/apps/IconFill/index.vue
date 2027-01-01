<script setup lang="ts">
import { NAlert, NButton, NSpin, NTag, useDialog, useMessage } from 'naive-ui'
import { onMounted, ref } from 'vue'
import { fillMissingIcons } from '@/api/panel/itemIcon'
import type { FillMissingIconsResult } from '@/api/panel/itemIcon'
import { t } from '@/locales'

const ms = useMessage()
const dialog = useDialog()
const loading = ref(false)
const filling = ref(false)
const result = ref<FillMissingIconsResult | null>(null)
const lastRun = ref<FillMissingIconsResult | null>(null)

async function scan() {
  loading.value = true
  try {
    const { code, data } = await fillMissingIcons<FillMissingIconsResult>(true)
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

async function fillAll(force = false) {
  if (!force && (!result.value || result.value.missing === 0))
    return
  filling.value = true
  try {
    const { code, data } = await fillMissingIcons<FillMissingIconsResult>(false, force)
    if (code === 0 && data) {
      lastRun.value = data
      ms.success(t('apps.iconFill.done', { filled: data.filled, failed: data.failed }))
      await scan()
    }
    else {
      ms.error(t('common.failed'))
    }
  }
  catch {
    ms.error(t('common.failed'))
  }
  filling.value = false
}

function confirmForce() {
  dialog.warning({
    title: t('apps.iconFill.forceTitle'),
    content: t('apps.iconFill.forceContent'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: () => fillAll(true),
  })
}

onMounted(scan)
</script>

<template>
  <div class="bg-slate-200 dark:bg-zinc-900 p-2 h-full overflow-auto">
    <NAlert type="info" :bordered="false">
      {{ $t('apps.iconFill.alert') }}
    </NAlert>
    <NSpin :show="loading">
      <div class="grid grid-cols-2 gap-2 mt-2 text-center">
        <div class="bg-white dark:bg-zinc-800 rounded-xl p-3">
          <div class="text-2xl font-bold">{{ result?.total ?? '-' }}</div>
          <div class="text-xs text-slate-500">{{ $t('apps.iconFill.total') }}</div>
        </div>
        <div class="bg-white dark:bg-zinc-800 rounded-xl p-3">
          <div class="text-2xl font-bold text-amber-600">{{ result?.missing ?? '-' }}</div>
          <div class="text-xs text-slate-500">{{ $t('apps.iconFill.missing') }}</div>
        </div>
      </div>
    </NSpin>
    <div class="flex gap-2 mt-3">
      <NButton type="primary" :loading="filling" :disabled="!result || result.missing === 0" @click="fillAll(false)">
        {{ filling ? $t('apps.iconFill.filling') : $t('apps.iconFill.fillAll') }}
      </NButton>
      <NButton type="warning" :disabled="filling" @click="confirmForce">
        {{ $t('apps.iconFill.forceAll') }}
      </NButton>
      <NButton :disabled="filling" @click="scan">
        {{ $t('apps.iconFill.rescan') }}
      </NButton>
    </div>
    <div v-if="result && result.missing === 0 && !filling" class="mt-3 text-sm text-slate-500">
      {{ $t('apps.iconFill.none') }}
    </div>
    <div v-if="lastRun && lastRun.failed > 0" class="mt-3">
      <div class="text-sm mb-1">{{ $t('apps.iconFill.failedList', { count: lastRun.failed }) }}</div>
      <div class="flex flex-wrap gap-1">
        <NTag v-for="title in lastRun.failedTitles" :key="title" size="small" type="warning">
          {{ title }}
        </NTag>
      </div>
    </div>
  </div>
</template>
