<script setup lang="ts">
import { defineAsyncComponent, onMounted, shallowRef, watch } from 'vue'
import { NSpin } from 'naive-ui'

const props = defineProps<{
  componentName: string | null
}>()
const loading = shallowRef(false)
const dynamicComponent = shallowRef<any>('')

// Cache async component definitions per app so switching back does not
// recreate (and remount) them; KeepAlive below preserves their state and
// avoids repeating scan requests (icon fill / cleanup / link check).
const componentCache = new Map<string, any>()

function updateComponent() {
  const name = props.componentName
  if (!name) {
    dynamicComponent.value = ''
    return
  }
  const cached = componentCache.get(name)
  if (cached) {
    dynamicComponent.value = cached
    return
  }
  loading.value = true
  const comp = defineAsyncComponent(() =>
    import(`../../apps/${name}/index.vue`)
      .finally(() => {
        loading.value = false
      }).catch(() => {
        dynamicComponent.value = ''
        return null
      }),
  )
  componentCache.set(name, comp)
  dynamicComponent.value = comp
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
    <NSpin :show="loading" style="height: 100%;" content-style="height: 100%;" :delay="500" description="loading...">
      <KeepAlive v-if="dynamicComponent" :max="6">
        <component :is="dynamicComponent" :key="props.componentName || ''" />
      </KeepAlive>
      <div v-else>
        Component not found!
      </div>
    </NSpin>
  </div>
</template>
