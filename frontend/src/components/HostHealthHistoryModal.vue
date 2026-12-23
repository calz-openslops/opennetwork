<template>
  <AppModal
    :open="Boolean(host)"
    :title="host ? host.host_name : 'Device Health Trends'"
    :subtitle="hostSubtitle"
    size="lg"
    @close="$emit('close')"
  >
    <template #title-badge>
      <span
        v-if="host"
        class="text-xs font-bold uppercase px-2 py-0.5 rounded-full bg-on-primary/15 text-on-primary-text border border-on-primary/30"
      >
        {{ vendorLabel(host.detected_template || host.device_template) }}
      </span>
    </template>

    <template #header-extra>
      <div class="flex gap-1 bg-on-elevated p-1 rounded-lg border border-on-border-subtle">
        <button
          v-for="d in ['1h', '6h', '24h', '7d']"
          :key="d"
          type="button"
          @click="duration = d"
          class="px-2.5 py-1 rounded-md text-xs font-bold uppercase transition cursor-pointer"
          :class="duration === d ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text'"
        >
          {{ d }}
        </button>
      </div>
    </template>

    <div class="min-h-[300px]">
      <apexchart type="line" height="300" :options="chartOptions" :series="chartSeries" />
    </div>
  </AppModal>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import AppModal from './AppModal.vue'
import { useTheme } from '../composables/useTheme'

const props = defineProps({
  host: { type: Object, default: null }
})

defineEmits(['close'])

const { palette } = useTheme()

const duration = ref('1h')
const points = ref([])
const windowStartMs = ref(Date.now() - 3600000)
const windowEndMs = ref(Date.now())

const VENDOR_LABELS = {
  auto: 'Auto',
  mikrotik: 'MikroTik',
  fortigate: 'FortiGate',
  cisco: 'Cisco',
  unifi: 'UniFi',
  ruijie: 'Ruijie',
  tplink: 'TP-Link',
  generic: 'Generic'
}

const vendorLabel = (id) => VENDOR_LABELS[id || 'auto'] || 'SNMP'

const hostSubtitle = computed(() => {
  if (!props.host) return ''
  return props.host.model ? `${props.host.ip} · ${props.host.model}` : props.host.ip
})

const DURATION_MS = {
  '1h': 60 * 60 * 1000,
  '6h': 6 * 60 * 60 * 1000,
  '24h': 24 * 60 * 60 * 1000,
  '7d': 7 * 24 * 60 * 60 * 1000
}

const fetchHistory = async () => {
  if (!props.host) return
  const fallbackEnd = Date.now()
  const fallbackStart = fallbackEnd - (DURATION_MS[duration.value] || DURATION_MS['1h'])
  try {
    const token = localStorage.getItem('opennetwork_token') || ''
    const res = await fetch(`/api/hosts/${props.host.host_id}/health?duration=${duration.value}`, {
      headers: { 'Authorization': `Bearer ${token}` }
    })
    const hdrStart = res.headers.get('X-Window-Start')
    const hdrEnd = res.headers.get('X-Window-End')
    windowStartMs.value = hdrStart ? new Date(hdrStart).getTime() : fallbackStart
    windowEndMs.value = hdrEnd ? new Date(hdrEnd).getTime() : fallbackEnd
    const data = await res.json()
    points.value = Array.isArray(data) ? data : []
  } catch {
    points.value = []
  }
}

watch(() => props.host, (newHost) => {
  if (newHost) {
    duration.value = '1h'
    fetchHistory()
  }
})

watch(duration, () => {
  if (props.host) fetchHistory()
})

const chartSeries = computed(() => {
  const cpu = []
  const ram = []
  const temp = []
  const gapThresholdMs = duration.value === '7d' ? 40 * 60 * 1000 : 150000

  let prevTs = null
  for (const p of points.value) {
    const ts = new Date(p.timestamp).getTime()
    if (!Number.isFinite(ts)) continue
    if (prevTs !== null && ts - prevTs > gapThresholdMs) {
      const breakTs = prevTs + Math.min(30000, Math.floor((ts - prevTs) / 2))
      cpu.push([breakTs, null])
      ram.push([breakTs, null])
      temp.push([breakTs, null])
    }
    cpu.push([ts, p.cpu_percent !== null && p.cpu_percent !== undefined ? Number(p.cpu_percent.toFixed(1)) : null])
    ram.push([ts, p.ram_percent !== null && p.ram_percent !== undefined ? Number(p.ram_percent.toFixed(1)) : null])
    temp.push([ts, p.temp_celsius !== null && p.temp_celsius !== undefined ? Number(p.temp_celsius.toFixed(1)) : null])
    prevTs = ts
  }
  const series = [
    { name: 'CPU (%)', data: cpu },
    { name: 'RAM (%)', data: ram }
  ]
  if (temp.some(([, v]) => v !== null)) {
    series.push({ name: 'Temp (°C)', data: temp })
  }
  return series
})

const chartOptions = computed(() => ({
  chart: {
    id: 'host-health-history-modal',
    fontFamily: 'Inter, sans-serif',
    background: 'transparent',
    toolbar: { show: false },
    zoom: { enabled: false },
    animations: { enabled: false }
  },
  colors: [palette.value.chartDownload, palette.value.chartUpload, '#f59e0b'],
  theme: { mode: palette.value.mode },
  stroke: { curve: 'straight', width: 2 },
  grid: { borderColor: palette.value.gridBorder, strokeDashArray: 4 },
  noData: { text: 'No health samples in this range yet', style: { color: palette.value.axisLabel } },
  xaxis: {
    type: 'datetime',
    min: windowStartMs.value,
    max: windowEndMs.value,
    labels: { datetimeUTC: false, style: { colors: palette.value.axisLabel } }
  },
  yaxis: {
    min: 0,
    max: 100,
    labels: { style: { colors: palette.value.axisLabel } }
  },
  legend: { labels: { colors: palette.value.text } },
  tooltip: { x: { format: 'dd MMM HH:mm:ss' } }
}))
</script>
