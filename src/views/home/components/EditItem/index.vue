<script setup lang="ts">
import { computed, defineEmits, defineProps, ref, watch } from 'vue'
import type { FormInst, FormRules } from 'naive-ui'
import { NButton, NForm, NFormItem, NGrid, NGridItem, NInput, NInputGroup, NModal, NSelect, useMessage } from 'naive-ui'
import IconEditor from './IconEditor.vue'
import { checkDuplicate, downloadSiteFavicon, edit, getListByGroupId, getSiteFaviconCandidates, getSiteTitle } from '@/api/panel/itemIcon'
import type { DuplicateItem, SiteFaviconCandidate } from '@/api/panel/itemIcon'
import { getList as getGroupList } from '@/api/panel/itemIconGroup'
import { t } from '@/locales'

interface Props {
  visible: boolean
  itemInfo: Panel.Info | null
  itemGroupId?: number
}

const props = defineProps<Props>()
const emit = defineEmits<Emit>()
const ms = useMessage()
const submitLoading = ref(false)
const getIconLoading = ref([false, false])
const getTitleLoading = ref(false)
const itemIconGroupOptions = ref<{
  label: string
  value: number
}[]>([])

const restoreDefault: Panel.Info = {
  icon: null,
  title: '',
  url: '',
  lanUrl: '',
  urls: [],
  description: '',
  tags: [],
  openMethod: 2,
}

interface Emit {
  (e: 'update:visible', visible: boolean): void
  (e: 'done', item: Panel.Info): void// 创建完成
}

function cloneItem(item: Panel.Info | null): Panel.Info {
  if (!item)
    return { ...restoreDefault, urls: [], tags: [] }
  const { frequentDomain, ...rest } = item as Panel.Info & { frequentDomain?: string }
  void frequentDomain
  return { ...rest, urls: (item.urls || []).map(link => ({ ...link })), tags: [...(item.tags || [])] }
}

const model = ref<Panel.Info>(cloneItem(props.itemInfo))
const tagsText = computed({
  get: () => (model.value.tags || []).join(', '),
  set: (v: string) => {
    model.value.tags = v.split(/[,，]/).map(tag => tag.trim()).filter(Boolean)
  },
})
const formRef = ref<FormInst | null>(null)

const rules: FormRules = {
  title: {
    required: true,
    trigger: 'blur',
    message: t('form.required'),
  },
  url: {
    required: true,
    trigger: 'blur',
    type: 'string',
    message: t('form.required'),
  },
  // itemIconGroupId: {
  //   required: true,
  //   trigger: ['blur', 'change'],
  //   message: t('form.required'),
  // },
}

const options = [
  {
    default: true,
    label: t('iconItem.currentPageOpen'),
    value: 1,
  },
  {
    label: t('iconItem.newWindowOpen'),
    value: 2,
  },
  {
    label: t('iconItem.currentPageLayerOpen'),
    value: 3,
  },
]

// 更新值父组件传来的值
const show = computed({
  get: () => props.visible,
  set: (visible: boolean) => {
    emit('update:visible', visible)
  },
})

const dupList = ref<DuplicateItem[]>([])
const dupShow = ref(false)

async function submitWithDupCheck() {
  // Only check when creating, or when the URL changed from the original.
  const urlChanged = !props.itemInfo || props.itemInfo.url !== model.value.url
  if (urlChanged && model.value.url) {
    try {
      const { code, data } = await checkDuplicate<{ list: DuplicateItem[] }>(model.value.url, model.value.id)
      if (code === 0 && data?.list?.length) {
        dupList.value = data.list
        dupShow.value = true
        return
      }
    }
    catch { /* check is advisory; never block saving */ }
  }
  editApi()
}

async function mergeAsAlternate() {
  const target = dupList.value[0]
  dupShow.value = false
  submitLoading.value = true
  try {
    const { code, data } = await getListByGroupId<{ list: Panel.Info[] }>(target.itemIconGroupId)
    const existing = code === 0 ? data.list.find(i => i.id === target.id) : null
    if (!existing)
      throw new Error('not found')
    const norm = (s: string) => (s || '').trim().toLowerCase().replace(/\/$/, '')
    if (norm(existing.url) === norm(model.value.url)) {
      ms.warning('这个地址和已有卡片的主链接完全相同，无需合并（想保留两张就选「仍然添加」）')
      submitLoading.value = false
      dupShow.value = true
      return
    }
    existing.urls = existing.urls || []
    if (!existing.urls.some(u => norm(u.url) === norm(model.value.url)))
      existing.urls.push({ name: model.value.title || '备用链接', url: model.value.url, lanUrl: model.value.lanUrl || '' })
    const res = await edit<Panel.ItemInfo>(existing)
    if (res.code === 0) {
      ms.success(`已合并到「${target.title}」的备用链接`)
      show.value = false
      emit('done', res.data)
    }
    else {
      ms.error(`${t('common.saveFail')}:${res.msg}`)
    }
  }
  catch {
    ms.error(t('common.saveFail'))
  }
  submitLoading.value = false
}

async function editApi() {
  submitLoading.value = true
  try {
    const { code, data, msg } = await edit<Panel.ItemInfo>(model.value)
    if (code === 0) {
      show.value = false
      model.value = cloneItem(null)

      emit('done', data)
    }
    else {
      ms.error(`${t('common.saveFail')}:${msg}`)
    }
  }
  catch (error) {
    ms.error(t('common.saveFail'))
  }
  submitLoading.value = false
}

const handleValidateButtonClick = (e: MouseEvent) => {
  e.preventDefault()
  formRef.value?.validate((errors) => {
    if (!errors)
      submitWithDupCheck()
  })
}

const iconCandidates = ref<SiteFaviconCandidate[]>([])
const iconCandidateShow = ref(false)
const iconCandidateLoading = ref(false)
const failedIconCandidates = ref<string[]>([])

async function fetchSiteTitle(overwrite = false) {
  const url = model.value.url || model.value.lanUrl
  if (!url || getTitleLoading.value)
    return
  if (!overwrite && model.value.title)
    return
  getTitleLoading.value = true
  try {
    const { code, data } = await getSiteTitle<{ title: string, description: string }>(url)
    if (code === 0 && data?.title) {
      model.value.title = data.title.slice(0, 255)
      if (!model.value.description && data.description)
        model.value.description = data.description
    }
    else if (overwrite) {
      ms.error('获取标题失败')
    }
  }
  catch {
    if (overwrite)
      ms.error('获取标题失败')
  }
  finally {
    getTitleLoading.value = false
  }
}

async function getIconByUrl(url: string, loadingIndex: number) {
  getIconLoading.value[loadingIndex] = true
  try {
    const { code, data } = await getSiteFaviconCandidates<{ list: SiteFaviconCandidate[] }>(url)
    if (code === 0 && data?.list?.length) {
      iconCandidates.value = data.list
      failedIconCandidates.value = []
      if (data.list.length === 1)
        await handleSelectIconCandidate(data.list[0])
      else
        iconCandidateShow.value = true
    }
    else {
      ms.error(t('iconItem.geticonFail'))
    }
  }
  catch (error) {
    ms.error(t('iconItem.geticonFail'))
  }
  getIconLoading.value[loadingIndex] = false
}

async function handleSelectIconCandidate(candidate: SiteFaviconCandidate) {
  iconCandidateLoading.value = true
  let src = candidate.url
  try {
    const { code, data } = await downloadSiteFavicon<{ iconUrl: string }>(candidate.url)
    if (code === 0 && data?.iconUrl)
      src = data.iconUrl
  }
  catch {
    // Keep the remote URL; the browser can still display it.
  }
  model.value.icon = { itemType: 2, src }
  iconCandidateLoading.value = false
  iconCandidateShow.value = false
}

// immediate: the panel is lazily mounted on first open, already with
// visible=true, so a plain watch would never fire for that first open.
watch(() => props.visible, (newValue) => {
  if (newValue === true) {
    model.value = cloneItem(props.itemInfo)
    if (props.itemGroupId)
      model.value.itemIconGroupId = props.itemGroupId
    getGroupListOptions()
  }
}, { immediate: true })

function addAdditionalUrl() {
  model.value.urls = model.value.urls || []
  model.value.urls.push({ name: `备用链接${model.value.urls.length + 1}`, url: '', lanUrl: '' })
}

function removeAdditionalUrl(index: number) {
  model.value.urls?.splice(index, 1)
}

function getGroupListOptions() {
  getGroupList<Common.ListResponse<Panel.ItemIconGroup[]>>().then(({ data, code, msg }) => {
    if (code === 0) {
      itemIconGroupOptions.value = []

      for (let i = 0; i < data.list.length; i++) {
        const element = data.list[i]
        if (i === 0 && !model.value.itemIconGroupId) {
          model.value.itemIconGroupId = element.id
          restoreDefault.itemIconGroupId = element.id
        }

        itemIconGroupOptions.value.push({
          value: element.id as number,
          label: element.title as string,
        })
      }
    }
    else {
      ms.error(`${t('iconItem.getGroupFail')}:${msg}`)
    }
  })
}
</script>

<template>
  <NModal v-model:show="show" preset="card" size="small" style="width: 600px;border-radius: 1rem;" :title="itemInfo ? t('iconItem.edit') : t('iconItem.add')">
    <div class="h-[600px] overflow-auto p-[5px]">
      <NForm ref="formRef" :model="model" :rules="rules">
        <NGrid cols="2" :x-gap="10" item-responsive>
          <NGridItem span="2 500:1">
            <NFormItem path="itemIconGroupId" :label="t('iconItem.iconGroup')">
              <NSelect v-model:value="model.itemIconGroupId" :options="itemIconGroupOptions" />
            </NFormItem>
          </NGridItem>
          <NGridItem span="2 500:1">
            <NFormItem path="title" :label="$t('common.title')">
              <NInputGroup>
                <NInput v-model:value="model.title" type="text" show-count :maxlength="255" />
                <NButton :disabled="!model.url && !model.lanUrl" :loading="getTitleLoading" @click="fetchSiteTitle(true)">
                  {{ $t('iconItem.getTitle') }}
                </NButton>
              </NInputGroup>
            </NFormItem>
          </NGridItem>
        </NGrid>

        <NFormItem path="icon" :label="$t('common.icon')">
          <IconEditor v-model:item-icon="model.icon" :item-title="model.title" :item-url="model.url" />
        </NFormItem>
        <NFormItem path="url" :label="$t('iconItem.url')">
          <!-- <NSelect :style="{ width: '100px' }" :options="urlProtocolOptions" /> -->
          <NInputGroup>
            <NInput v-model:value="model.url" type="text" :maxlength="1000" placeholder="http(s)://" @blur="fetchSiteTitle(false)" />
            <NButton :disabled="!model.url" :loading="getIconLoading[0]" @click="getIconByUrl(model.url, 0)">
              {{ $t('iconItem.getIcon') }}
            </NButton>
          </NInputGroup>
        </NFormItem>
        <NFormItem path="lanUrl" :label="$t('iconItem.lanUrl')">
          <NInputGroup>
            <NInput v-model:value="model.lanUrl" type="text" :maxlength="1000" :placeholder="$t('iconItem.lanUrlInputPlaceholder')" />
            <NButton :disabled="!model.lanUrl" :loading="getIconLoading[1]" @click="getIconByUrl(model.lanUrl || '', 1)">
              {{ $t('iconItem.getIcon') }}
            </NButton>
          </NInputGroup>
        </NFormItem>
        <NFormItem :label="$t('iconItem.additionalUrls')">
          <div class="w-full space-y-2">
            <div v-for="(link, index) in model.urls" :key="index" class="space-y-2 rounded-lg border border-gray-200/40 p-2">
              <NInputGroup>
                <NInput v-model:value="link.name" type="text" :maxlength="50" :placeholder="$t('iconItem.additionalUrlName')" style="width: 32%" />
                <NInput v-model:value="link.url" type="text" :maxlength="1000" placeholder="http(s)://" />
                <NButton :disabled="!link.url" @click="getIconByUrl(link.url, 0)">
                  {{ $t('iconItem.getIcon') }}
                </NButton>
                <NButton type="error" tertiary @click="removeAdditionalUrl(index)">
                  {{ $t('iconItem.removeUrl') }}
                </NButton>
              </NInputGroup>
              <NInput v-model:value="link.lanUrl" type="text" :maxlength="1000" :placeholder="$t('iconItem.lanUrlInputPlaceholder')" />
            </div>
            <NButton dashed block @click="addAdditionalUrl">
              + {{ $t('iconItem.addUrl') }}
            </NButton>
          </div>
        </NFormItem>
        <NFormItem label="标签">
          <NInput v-model:value="tagsText" type="text" placeholder="逗号分隔，如：视频, 常用, 镜像" />
        </NFormItem>
        <NFormItem path="description" :label="$t('common.description')">
          <NInput v-model:value="model.description" type="text" show-count :maxlength="100" />
        </NFormItem>
        <NFormItem path="openMethod" :label="$t('iconItem.openMethod')">
          <NSelect v-model:value="model.openMethod" :options="options" />
        </NFormItem>
      </NForm>
    </div>


    <NModal v-model:show="dupShow" preset="card" size="small" style="width: 460px;border-radius: 1rem;" title="⚠️ 相同域名已存在">
      <div style="font-size:13px;margin-bottom:8px">
        这个域名已经添加过 {{ dupList.length }} 张卡片：
      </div>
      <div v-for="d in dupList" :key="d.id" style="padding:6px 0;border-bottom:1px solid rgba(128,128,128,.25);font-size:13px">
        <b>{{ d.title }}</b>
        <span v-if="d.exact" style="color:#e53935">（地址完全相同）</span>
        <div style="opacity:.65;word-break:break-all">{{ d.url }}</div>
      </div>
      <template #footer>
        <div style="display:flex;gap:8px;justify-content:flex-end;flex-wrap:wrap">
          <NButton @click="dupShow = false">取消</NButton>
          <NButton type="primary" @click="mergeAsAlternate">合并为备用链接</NButton>
          <NButton type="warning" @click="dupShow = false; editApi()">仍然添加</NButton>
        </div>
      </template>
    </NModal>
    <NModal v-model:show="iconCandidateShow" preset="card" size="small" style="width: 480px;border-radius: 1rem;" :title="$t('iconItem.chooseIcon')">
      <div class="grid grid-cols-4 gap-[10px]">
        <button
          v-for="candidate in iconCandidates.filter(c => !failedIconCandidates.includes(c.url))" :key="candidate.url" type="button"
          class="flex flex-col items-center gap-[6px] rounded-xl border border-slate-200 p-[10px] transition hover:border-emerald-500 hover:bg-emerald-50 disabled:opacity-50"
          :disabled="iconCandidateLoading" :title="candidate.url"
          @click="handleSelectIconCandidate(candidate)"
        >
          <span class="flex h-[56px] w-[56px] items-center justify-center overflow-hidden rounded-xl bg-slate-100">
            <img :src="candidate.url" class="max-h-full max-w-full object-contain" referrerpolicy="no-referrer" @error="failedIconCandidates.push(candidate.url)">
          </span>
          <span class="w-full truncate text-center text-xs text-slate-500">{{ candidate.source }}</span>
        </button>
      </div>
    </NModal>

    <template #footer>
      <NButton type="success" :loading="submitLoading" style="float: right;" @click="handleValidateButtonClick">
        {{ $t('common.save') }}
      </NButton>
    </template>
  </NModal>
</template>
