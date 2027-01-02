<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import GenericProgress from '../components/GenericProgress/index.vue'
import { correctionNumberByCardStyle } from './common'
import { getMemonyState } from '@/api/system/systemMonitor'
import type { PanelPanelConfigStyleEnum } from '@/enums'
import { bytesToSize } from '@/utils/cmn'

interface Prop {
  cardTypeStyle: PanelPanelConfigStyleEnum
  refreshInterval: number
  textColor: string
  progressColor: string
  progressRailColor: string
}

const props = defineProps<Prop>()
let timer: NodeJS.Timer
const memoryState = ref<SystemMonitor.MemoryInfo | null>(null)

function formatMemorySize(v: number): string {
  return bytesToSize(v)
}

// Latch with a stale timeout: a hung request (no global axios timeout,
// long requests elsewhere must not be cut) would otherwise stop polling
// forever. After the timeout a new poll may start; the generation check
// stops the hung request's finally from clearing the new latch.
let inFlight = false
let inFlightSince = 0
let inFlightSeq = 0
const IN_FLIGHT_TIMEOUT = 15000
async function getData() {
  if (document.hidden)
    return
  if (inFlight && Date.now() - inFlightSince < IN_FLIGHT_TIMEOUT)
    return
  inFlight = true
  inFlightSince = Date.now()
  const seq = ++inFlightSeq
  try {
    await fetchData()
  }
  finally {
    if (seq === inFlightSeq)
      inFlight = false
  }
}

async function fetchData() {
  try {
    const { data, code } = await getMemonyState<SystemMonitor.MemoryInfo>()
    if (code === 0)
      memoryState.value = data
  }
  catch (error) {

  }
}

onMounted(() => {
  getData()
  timer = setInterval(() => {
    getData()
  }, (!props.refreshInterval || props.refreshInterval <= 2000) ? 2000 : props.refreshInterval)
})

onUnmounted(() => {
  clearInterval(timer)
})
</script>

<template>
  <GenericProgress
    :progress-color="progressColor"
    :progress-rail-color="progressRailColor"
    :progress-height="5"
    :percentage="correctionNumberByCardStyle(memoryState?.usedPercent || 0, cardTypeStyle)"
    :card-type-style="cardTypeStyle"
    :info-card-right-text="`${formatMemorySize(memoryState?.used || 0)}/${formatMemorySize((memoryState?.total || 0) - (memoryState?.used || 0) || 0)}`"
    info-card-left-text="RAM"
    :text-color="textColor"
  />
</template>
