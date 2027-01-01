<script setup lang="ts">
import { NAlert, NButton, NSpin, NTag, useDialog, useMessage } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import { checkLinks, duplicateGroups, mergeDuplicates } from '@/api/panel/itemIcon'
import type { DuplicateGroupsResult, LinkCheckResult } from '@/api/panel/itemIcon'

const ms = useMessage()
const dialog = useDialog()
const checking = ref(false)
const result = ref<LinkCheckResult | null>(null)
const dup = ref<DuplicateGroupsResult | null>(null)
const merging = ref(false)
const showAll = ref(false)

const visibleList = computed(() => {
  if (!result.value)
    return []
  return showAll.value ? result.value.list : result.value.list.filter(r => !r.ok || r.slow)
})

async function runCheck() {
  checking.value = true
  try {
    const { code, data } = await checkLinks<LinkCheckResult>()
    if (code === 0 && data)
      result.value = data
    else
      ms.error('检测失败')
  }
  catch {
    ms.error('检测失败')
  }
  checking.value = false
}

async function loadDuplicates() {
  try {
    const { code, data } = await duplicateGroups<DuplicateGroupsResult>()
    if (code === 0 && data)
      dup.value = data
  }
  catch { /* ignore */ }
}

function confirmMerge(host = '') {
  const groups = host ? 1 : (dup.value?.groupCount || 0)
  const extra = host
    ? (dup.value?.groups.find(g => g.host === host)?.items.length || 1) - 1
    : (dup.value?.extraCount || 0)
  dialog.warning({
    title: '合并重复卡片？',
    content: `将合并 ${groups} 组同域名重复卡片：每组保留第一张，其余 ${extra} 张的主/备用链接并入保留卡片的备用链接（标签和点击数也合并），然后删除其余卡片。此操作不可撤销。`,
    positiveText: '确认合并',
    negativeText: '取消',
    onPositiveClick: async () => {
      merging.value = true
      try {
        const { code, data } = await mergeDuplicates<{ mergedGroups: number, removed: number }>(host)
        if (code === 0 && data) {
          ms.success(`已合并 ${data.mergedGroups} 组，删除 ${data.removed} 张重复卡片，刷新首页查看`)
          await loadDuplicates()
        }
        else {
          ms.error('合并失败')
        }
      }
      catch {
        ms.error('合并失败')
      }
      merging.value = false
    },
  })
}

onMounted(loadDuplicates)
</script>

<template>
  <div class="bg-slate-200 dark:bg-zinc-900 p-2 h-full overflow-auto">
    <NAlert type="info" :bordered="false">
      检测你账号下所有卡片的主链接和备用链接是否可达（服务器端探测，内网地址可能测不通属正常）。死链排最前，超过 3 秒算慢链。
    </NAlert>

    <div class="flex flex-wrap items-center gap-2 mt-3">
      <NButton type="primary" :loading="checking" @click="runCheck">
        {{ checking ? '检测中，请稍候…' : '开始链接体检' }}
      </NButton>
      <template v-if="result">
        <NTag type="info">共 {{ result.total }} 条</NTag>
        <NTag type="error">死链 {{ result.dead }}</NTag>
        <NTag type="warning">慢链 {{ result.slow }}</NTag>
        <NButton size="small" @click="showAll = !showAll">
          {{ showAll ? '只看问题链接' : '显示全部' }}
        </NButton>
      </template>
    </div>

    <NSpin :show="checking">
      <div v-if="result" class="mt-3 space-y-1">
        <div v-if="visibleList.length === 0" class="text-sm text-slate-500">
          没有死链和慢链，很健康。
        </div>
        <div
          v-for="(r, i) in visibleList" :key="i"
          class="flex items-center gap-2 rounded-lg bg-white dark:bg-zinc-800 px-3 py-2 text-sm"
        >
          <NTag size="small" :type="!r.ok ? 'error' : r.slow ? 'warning' : 'success'">
            {{ !r.ok ? (r.status || '不通') : r.slow ? '慢' : '正常' }}
          </NTag>
          <span class="min-w-0 flex-1">
            <span class="block truncate font-medium">{{ r.title }}<template v-if="r.name && r.name !== r.title"> · {{ r.name }}</template></span>
            <span class="block truncate text-xs text-slate-500">{{ r.url }}</span>
          </span>
          <span class="shrink-0 text-xs text-slate-500">{{ r.ms }}ms</span>
        </div>
      </div>
    </NSpin>

    <div class="mt-5 border-t border-slate-300 dark:border-zinc-700 pt-3">
      <div class="flex flex-wrap items-center gap-2">
        <span class="font-bold">重复卡片清理</span>
        <NTag v-if="dup" :type="dup.groupCount ? 'warning' : 'success'">
          {{ dup.groupCount ? `${dup.groupCount} 组重复，多出 ${dup.extraCount} 张` : '没有重复卡片' }}
        </NTag>
        <NButton size="small" @click="loadDuplicates">重新扫描</NButton>
        <NButton v-if="dup && dup.groupCount" size="small" type="warning" :loading="merging" @click="confirmMerge('')">
          一键合并全部重复
        </NButton>
      </div>
      <div v-if="dup" class="mt-2 space-y-1">
        <div
          v-for="g in dup.groups" :key="g.host"
          class="rounded-lg bg-white dark:bg-zinc-800 px-3 py-2 text-sm"
        >
          <div class="flex items-center gap-2">
            <span class="font-medium">{{ g.host }}</span>
            <span class="text-xs text-slate-500">{{ g.items.length }} 张</span>
            <NButton size="tiny" type="warning" :disabled="merging" @click="confirmMerge(g.host)">
              合并这一组
            </NButton>
          </div>
          <div v-for="it in g.items" :key="it.id" class="truncate text-xs text-slate-500">
            {{ it.title }} · {{ it.url }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
