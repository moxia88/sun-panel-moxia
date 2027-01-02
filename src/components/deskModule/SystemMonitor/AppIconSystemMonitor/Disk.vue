<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import GenericProgress from '../components/GenericProgress/index.vue'
import { correctionNumberByCardStyle } from './common'
import type { PanelPanelConfigStyleEnum } from '@/enums'
import { bytesToSize } from '@/utils/cmn'
import { getDiskStateByPath } from '@/api/system/systemMonitor'

interface Prop {
  cardTypeStyle: PanelPanelConfigStyleEnum
  refreshInterval: number
  textColor: string
  progressColor: string
  progressRailColor: string
  path: string
}

const props = defineProps<Prop>()
let timer: NodeJS.Timer
const diskState = ref<SystemMonitor.DiskInfo | null>(null)

function formatdiskSize(v: number): string {
  return bytesToSize(v)
}

function formatdiskToByte(v: number): number {
  return v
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
    const { data, code } = await getDiskStateByPath<SystemMonitor.DiskInfo>(props.path)
    if (code === 0)
      diskState.value = data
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
    :percentage="correctionNumberByCardStyle(diskState?.usedPercent || 0, cardTypeStyle)"
    :card-type-style="cardTypeStyle"
    :info-card-right-text="`${formatdiskSize(formatdiskToByte(diskState?.used || 0))}/${formatdiskSize(formatdiskToByte(diskState?.free || 0))}`"
    :info-card-left-text="diskState?.mountpoint"
    :text-color="textColor"
  />
</template>
