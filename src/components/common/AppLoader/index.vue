<script setup lang="ts">
import { onMounted, ref, shallowRef, watch } from 'vue'
import { NButton, NSpin } from 'naive-ui'
import { t } from '@/locales'

const props = defineProps<{
  componentName: string | null
}>()
// Loading is bound to the app it belongs to: a slow import for app A
// must not switch off the spinner of app B opened after it.
const loadingFor = ref<string | null>(null)
const loadErrorFor = ref<string | null>(null)
const dynamicComponent = shallowRef<any>('')

// Cache resolved component definitions per app so switching back does
// not remount them; KeepAlive below preserves their state and avoids
// repeating scan requests (icon fill / cleanup / link check). Only
// successful imports enter the cache: a failed chunk load stays
// retryable instead of being replayed forever.
const componentCache = new Map<string, any>()
const inFlight = new Map<string, Promise<any>>()
let loadSeq = 0

async function updateComponent() {
  const name = props.componentName
  const seq = ++loadSeq
  loadErrorFor.value = null
  if (!name) {
    dynamicComponent.value = ''
    loadingFor.value = null
    return
  }
  const cached = componentCache.get(name)
  if (cached) {
    dynamicComponent.value = cached
    loadingFor.value = null
    return
  }
  loadingFor.value = name
  let promise = inFlight.get(name)
  if (!promise) {
    promise = import(`../../apps/${name}/index.vue`).then(mod => mod.default)
    inFlight.set(name, promise)
  }
  try {
    const comp = await promise
    componentCache.set(name, comp)
    if (seq === loadSeq && props.componentName === name)
      dynamicComponent.value = comp
  }
  catch {
    // Do not cache failures; the retry button re-imports.
    componentCache.delete(name)
    if (seq === loadSeq && props.componentName === name) {
      dynamicComponent.value = ''
      loadErrorFor.value = name
    }
  }
  finally {
    if (inFlight.get(name) === promise)
      inFlight.delete(name)
    // Only the current load may clear its own spinner.
    if (seq === loadSeq && loadingFor.value === name)
      loadingFor.value = null
  }
}

function reloadPage() {
  window.location.reload()
}

watch(() => props.componentName, () => {
  updateComponent()
})

onMounted(() => {
  updateComponent()
})
</script>

<template>
  <div class="h-full">
    <NSpin :show="loadingFor !== null && loadingFor === props.componentName" style="height: 100%;" content-style="height: 100%;" :delay="500" description="loading...">
      <!-- UserInfo (password form) and UploadFileManager (selection +
           file list) must not keep stale state across visits. -->
      <KeepAlive v-if="dynamicComponent" :max="6" :exclude="['UserInfo', 'UploadFileManager']">
        <component :is="dynamicComponent" :key="props.componentName || ''" />
      </KeepAlive>
      <div v-else-if="loadErrorFor && loadErrorFor === props.componentName" class="flex h-full flex-col items-center justify-center gap-3">
        <span>{{ t('common.loadFailed') }}</span>
        <!-- Reload: browsers cache a failed dynamic import in the
             module map, so an in-page re-import of the same chunk URL
             keeps failing; reload also picks up new chunk hashes. -->
        <NButton size="small" @click="reloadPage">
          {{ t('common.retry') }}
        </NButton>
      </div>
      <div v-else-if="loadingFor !== props.componentName">
        Component not found!
      </div>
    </NSpin>
  </div>
</template>
