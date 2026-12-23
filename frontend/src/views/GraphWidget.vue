<template>
  <div
    class="@container bg-on-surface border border-on-border rounded-2xl p-4 sm:p-5 shadow-md relative overflow-hidden group h-full w-full flex flex-col transition-shadow duration-200"
  >
    <div class="absolute inset-x-0 top-0 h-[2px] bg-gradient-to-r from-on-primary via-on-accent to-on-secondary opacity-70 pointer-events-none"></div>

    <!-- Header bar (acts as drag handle when editable) -->
    <div
      :class="[
        'widget-drag-handle flex flex-col @2xl:flex-row justify-between items-start @2xl:items-center mb-4 gap-3 border-b border-on-border-subtle pb-3.5 relative z-10 shrink-0',
        !readOnly ? 'cursor-grab active:cursor-grabbing select-none' : ''
      ]"
    >
      <div class="flex items-center gap-2.5 w-full @2xl:w-auto min-w-0">
        <!-- Drag Grip Indicator (editable mode only) -->
        <div
          v-if="!readOnly"
          class="p-1 -ml-1 rounded text-on-subtle hover:text-on-text transition shrink-0"
          title="Drag to move widget"
        >
          <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
            <circle cx="7" cy="4" r="1.5" />
            <circle cx="13" cy="4" r="1.5" />
            <circle cx="7" cy="10" r="1.5" />
            <circle cx="13" cy="10" r="1.5" />
            <circle cx="7" cy="16" r="1.5" />
            <circle cx="13" cy="16" r="1.5" />
          </svg>
        </div>

        <div class="p-2 bg-on-primary/15 rounded-lg border border-on-primary/35 text-on-primary-text shrink-0">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 9l3 3-3 3m5 0h3M5 20h14a2 2 0 002-2V6a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
          </svg>
        </div>

        <div class="flex flex-col min-w-0 flex-1">
          <label class="text-[11px] font-bold uppercase text-on-subtle tracking-wider mb-0.5">
            {{ readOnly ? 'Interface Graph' : 'Select Interface Graph' }}
          </label>
          <div v-if="readOnly" class="flex items-center gap-1.5 min-w-0">
            <span class="text-on-text font-bold text-sm sm:text-base truncate" :title="selectedInterfaceLabel">
              {{ selectedInterfaceLabel }}
            </span>
          </div>
          <div v-else class="relative flex items-center w-full max-w-[300px]">
            <select
              v-model="selectedGraphPort"
              @change="fetchGraphData(false)"
              class="bg-transparent text-on-text font-bold text-sm sm:text-base focus:outline-none cursor-pointer appearance-none w-full pr-6 truncate"
            >
              <option v-if="!monitoredInterfaces || monitoredInterfaces.length === 0" value="null" disabled>No active interfaces</option>
              <option v-for="iface in monitoredInterfaces" :key="iface.id" :value="iface.id" class="bg-on-surface text-on-text">
                ({{ iface.hostName }}) {{ iface.name }}
              </option>
            </select>
            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-on-muted absolute right-0 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
            </svg>
          </div>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2 w-full @2xl:w-auto justify-end">
        <div class="flex items-center gap-0.5 bg-on-elevated p-1 rounded-lg border border-on-border-subtle overflow-x-auto max-w-full">
          <button
            @click="selectLiveMode"
            :class="[
              'px-2 py-1 rounded-md text-xs font-bold uppercase transition-all flex items-center gap-1.5 cursor-pointer whitespace-nowrap',
              selectedDuration === 'live'
                ? 'bg-on-accent text-on-accent-fg shadow-sm'
                : 'text-on-accent-text hover:bg-on-hover'
            ]"
            title="Live 5-minute sliding graph"
          >
            <span class="relative flex h-2 w-2">
              <span
                v-if="selectedDuration === 'live'"
                class="animate-ping absolute inline-flex h-full w-full rounded-full opacity-75"
                :class="selectedDuration === 'live' ? 'bg-on-accent-fg' : 'bg-on-accent'"
              ></span>
              <span
                class="relative inline-flex rounded-full h-2 w-2"
                :class="selectedDuration === 'live' ? 'bg-on-accent-fg' : 'bg-on-accent'"
              ></span>
            </span>
            LIVE
          </button>

          <span class="h-4 w-px bg-on-border mx-0.5 shrink-0"></span>

          <button
            v-for="dur in ['5m', '15m', '30m', '1h', '6h', '24h', '7d', '30d']"
            :key="dur"
            @click="selectPresetDuration(dur)"
            :class="[
              'px-1.5 py-1 rounded-md text-xs font-bold uppercase transition-all cursor-pointer whitespace-nowrap',
              selectedDuration === dur ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text hover:bg-on-hover'
            ]"
          >
            {{ dur }}
          </button>
          <button
            @click="selectCustomDuration"
            :class="[
              'px-1.5 py-1 rounded-md text-xs font-bold transition-all flex items-center gap-1 cursor-pointer whitespace-nowrap',
              selectedDuration === 'custom' ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text hover:bg-on-hover'
            ]"
          >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" /></svg>
            CSTM
          </button>
        </div>

        <!-- Configurable Update Interval & Manual Refresh -->
        <div class="flex items-center bg-on-elevated rounded-lg border border-on-border-subtle overflow-hidden shrink-0" title="Graph auto-update interval">
          <button
            type="button"
            @click="manualRefresh"
            :disabled="isFetching"
            class="px-2 py-1.5 text-on-muted hover:text-on-text hover:bg-on-hover transition cursor-pointer disabled:opacity-50 border-r border-on-border-subtle"
            title="Refresh graph now"
          >
            <svg
              xmlns="http://www.w3.org/2000/svg"
              class="h-3.5 w-3.5"
              :class="{ 'animate-spin text-on-primary-text': isFetching }"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </button>
          <select
            v-model.number="refreshIntervalSec"
            class="bg-transparent text-on-text text-xs font-bold px-1.5 py-1.5 focus:outline-none cursor-pointer"
            aria-label="Graph update interval"
          >
            <option :value="5" class="bg-on-surface text-on-text">5s</option>
            <option :value="10" class="bg-on-surface text-on-text">10s</option>
            <option :value="20" class="bg-on-surface text-on-text">20s</option>
            <option :value="30" class="bg-on-surface text-on-text">30s</option>
            <option :value="60" class="bg-on-surface text-on-text">1m</option>
            <option :value="300" class="bg-on-surface text-on-text">5m</option>
            <option :value="0" class="bg-on-surface text-on-text">Off</option>
          </select>
        </div>

        <!-- Quick Full-Width / Restore Width Toggle (editable mode) -->
        <button
          v-if="!readOnly"
          type="button"
          @click="$emit('toggle-expand')"
          class="p-1.5 bg-on-elevated hover:bg-on-hover border border-on-border rounded-lg text-on-muted hover:text-on-text transition cursor-pointer flex items-center justify-center shrink-0"
          :title="isFullWidth ? 'Restore Widget Width' : 'Expand Full Width'"
        >
          <svg v-if="!isFullWidth" xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 8V4m0 0h4M4 4l5 5m11-1V4m0 0h-4m4 0l-5 5M4 16v4m0 0h4m-4 0l5-5m11 5l-5-5m5 5v-4m0 4h-4" />
          </svg>
          <svg v-else xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 14h6m0 0v6m0-6l-7 7m17-11h-6m0 0V4m0 6l7-7M4 10h6m0 0V4m0 6l-7-7m17 11h-6m0 0v6m0-6l7 7" />
          </svg>
        </button>

        <div v-if="canDelete && !readOnly" class="relative">
          <button
            @click="showDeleteDropdown = !showDeleteDropdown"
            class="p-1.5 bg-red-500/10 hover:bg-red-500/20 border border-red-500/25 rounded-lg text-red-500 transition cursor-pointer flex items-center justify-center shrink-0"
            title="Remove Graph"
          >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>

          <div v-if="showDeleteDropdown" class="absolute right-0 mt-2 w-40 bg-on-surface border border-red-500/30 rounded-lg shadow-2xl z-50 overflow-hidden">
            <button @click="confirmDelete" class="w-full text-left px-4 py-2.5 text-sm font-bold text-red-500 hover:bg-red-500/15 transition-colors flex items-center gap-2 cursor-pointer">
              <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
              Delete Graph
            </button>
          </div>
        </div>
      </div>
    </div>

    <div v-if="selectedDuration === 'custom'" class="flex flex-wrap items-end gap-3 mb-3.5 bg-on-elevated p-3 rounded-xl border border-on-border-subtle relative z-10 shrink-0">
      <div>
        <label class="block text-xs font-bold uppercase text-on-subtle tracking-wider mb-1">Start Date/Time</label>
        <input type="datetime-local" v-model="startDateTime" class="bg-on-input text-on-text text-xs sm:text-sm border border-on-border rounded-lg px-2.5 py-1.5 focus:outline-none focus:border-on-primary" />
      </div>
      <div>
        <label class="block text-xs font-bold uppercase text-on-subtle tracking-wider mb-1">End Date/Time</label>
        <input type="datetime-local" v-model="endDateTime" class="bg-on-input text-on-text text-xs sm:text-sm border border-on-border rounded-lg px-2.5 py-1.5 focus:outline-none focus:border-on-primary" />
      </div>
      <p v-if="customRangeError" class="text-xs font-semibold text-red-500 pb-1.5">{{ customRangeError }}</p>
    </div>

    <!-- Active Zabbix-style exact time window bar -->
    <div v-if="windowRangeLabel" class="flex flex-wrap items-center justify-between gap-2 mb-3.5 px-3 py-1.5 rounded-lg bg-on-elevated/60 border border-on-border-subtle text-xs text-on-muted relative z-10 shrink-0">
      <div class="flex items-center gap-2 min-w-0">
        <span
          v-if="selectedDuration === 'live'"
          class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full bg-on-accent/15 text-on-accent-text border border-on-accent/40 text-[10px] font-bold uppercase tracking-wider shrink-0"
        >
          <span class="w-1.5 h-1.5 rounded-full bg-on-accent animate-pulse"></span>
          LIVE · 5m
        </span>
        <svg v-else xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-on-primary-text shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        <span class="font-mono text-on-text truncate">{{ windowRangeLabel }}</span>
      </div>
      <div class="flex items-center gap-2 shrink-0 text-[11px]">
        <span v-if="lastUpdatedLabel" class="text-on-subtle tabular-nums hidden @md:inline">{{ lastUpdatedLabel }}</span>
        <span class="px-1.5 py-0.5 rounded bg-on-surface border border-on-border-subtle font-semibold text-on-subtle">{{ bucketLabel }}</span>
        <span class="text-on-subtle tabular-nums">{{ sampleCount }} {{ sampleCount === 1 ? 'sample' : 'samples' }}</span>
      </div>
    </div>

    <!-- Download / Upload Stats (container-responsive so narrow widgets stay crisp) -->
    <div class="flex flex-col @lg:flex-row justify-between items-stretch mb-4 relative z-10 gap-3 shrink-0">
      <div class="flex-1 flex justify-between items-center bg-on-elevated px-3.5 py-3 rounded-xl border border-on-border-subtle gap-2 min-w-0">
        <div class="min-w-0">
          <div class="flex items-center gap-1.5 text-xs font-bold uppercase mb-0.5 tracking-wider text-on-text">
            <span class="w-2 h-2 rounded-full bg-on-accent shrink-0"></span>
            <span class="truncate">Download</span>
          </div>
          <div class="text-lg @md:text-xl font-bold text-on-text tracking-tight tabular-nums whitespace-nowrap">
            {{ currentDownload.toFixed(2) }} <span class="text-xs font-normal text-on-subtle uppercase">Mbps</span>
          </div>
        </div>
        <div class="flex gap-3 text-right shrink-0">
          <div>
            <div class="text-on-subtle text-[11px] font-bold uppercase mb-0.5">Max</div>
            <div class="text-xs @md:text-sm tabular-nums text-on-text font-bold">{{ maxDownload.toFixed(2) }}</div>
          </div>
          <div>
            <div class="text-on-subtle text-[11px] font-bold uppercase mb-0.5">Avg</div>
            <div class="text-xs @md:text-sm tabular-nums text-on-text font-bold">{{ avgDownload.toFixed(2) }}</div>
          </div>
          <div class="hidden @sm:block">
            <div class="text-on-subtle text-[11px] font-bold uppercase mb-0.5">Min</div>
            <div class="text-xs @md:text-sm tabular-nums text-on-text font-bold">{{ minDownload.toFixed(2) }}</div>
          </div>
        </div>
      </div>

      <div class="flex-1 flex justify-between items-center bg-on-elevated px-3.5 py-3 rounded-xl border border-on-border-subtle gap-2 min-w-0">
        <div class="min-w-0">
          <div class="flex items-center gap-1.5 text-xs font-bold uppercase mb-0.5 tracking-wider text-on-text">
            <span class="w-2 h-2 rounded-full bg-on-secondary shrink-0"></span>
            <span class="truncate">Upload</span>
          </div>
          <div class="text-lg @md:text-xl font-bold text-on-text tracking-tight tabular-nums whitespace-nowrap">
            {{ currentUpload.toFixed(2) }} <span class="text-xs font-normal text-on-subtle uppercase">Mbps</span>
          </div>
        </div>
        <div class="flex gap-3 text-right shrink-0">
          <div>
            <div class="text-on-subtle text-[11px] font-bold uppercase mb-0.5">Max</div>
            <div class="text-xs @md:text-sm tabular-nums text-on-text font-bold">{{ maxUpload.toFixed(2) }}</div>
          </div>
          <div>
            <div class="text-on-subtle text-[11px] font-bold uppercase mb-0.5">Avg</div>
            <div class="text-xs @md:text-sm tabular-nums text-on-text font-bold">{{ avgUpload.toFixed(2) }}</div>
          </div>
          <div class="hidden @sm:block">
            <div class="text-on-subtle text-[11px] font-bold uppercase mb-0.5">Min</div>
            <div class="text-xs @md:text-sm tabular-nums text-on-text font-bold">{{ minUpload.toFixed(2) }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Dynamically sized ApexChart container -->
    <div ref="chartContainerRef" class="flex-1 min-h-[150px] w-full relative z-10 overflow-hidden">
      <apexchart
        type="area"
        :height="chartHeight"
        :options="chartOptions"
        :series="chartSeries"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useTheme } from '../composables/useTheme'

const props = defineProps({
  monitoredInterfaces: { type: Array, required: true },
  widgetId: { type: [Number, String], required: true },
  widgetConfig: { type: Object, default: () => ({}) },
  canDelete: { type: Boolean, default: true },
  readOnly: { type: Boolean, default: false },
  isFullWidth: { type: Boolean, default: false }
})

const emit = defineEmits(['remove', 'update-widget-config', 'toggle-expand'])
const { palette } = useTheme()

const showDeleteDropdown = ref(false)
const chartContainerRef = ref(null)
const chartHeight = ref(260)

let resizeObserver = null
let resizeDebounce = null

const updateChartHeight = () => {
  if (!chartContainerRef.value) return
  const h = Math.floor(chartContainerRef.value.clientHeight)
  if (h >= 140 && Math.abs(h - chartHeight.value) >= 4) {
    chartHeight.value = h
  }
}

const confirmDelete = () => {
  showDeleteDropdown.value = false
  emit('remove')
}

const selectedGraphPort = ref(props.widgetConfig.portId || null)
const selectedDuration = ref(props.widgetConfig.duration || '1h')
const startDateTime = ref(props.widgetConfig.startDateTime || '')
const endDateTime = ref(props.widgetConfig.endDateTime || '')
const refreshIntervalSec = ref(
  props.widgetConfig.refreshIntervalSec !== undefined
    ? Number(props.widgetConfig.refreshIntervalSec)
    : (selectedDuration.value === 'live' ? 5 : 60)
)

const selectedInterfaceLabel = computed(() => {
  const list = props.monitoredInterfaces || []
  const found = list.find(i => i.id === selectedGraphPort.value)
  if (found) return `(${found.hostName}) ${found.name}`
  if (list.length === 0) return 'No active interfaces'
  return 'Unassigned interface'
})

watch([selectedGraphPort, selectedDuration, startDateTime, endDateTime, refreshIntervalSec], () => {
  if (props.readOnly) return
  emit('update-widget-config', {
    portId: selectedGraphPort.value,
    duration: selectedDuration.value,
    startDateTime: startDateTime.value,
    endDateTime: endDateTime.value,
    refreshIntervalSec: refreshIntervalSec.value
  })
})

const DURATION_MS = {
  'live': 5 * 60 * 1000,
  '5m': 5 * 60 * 1000,
  '15m': 15 * 60 * 1000,
  '30m': 30 * 60 * 1000,
  '1h': 60 * 60 * 1000,
  '6h': 6 * 60 * 60 * 1000,
  '24h': 24 * 60 * 60 * 1000,
  '7d': 7 * 24 * 60 * 60 * 1000,
  '30d': 30 * 24 * 60 * 60 * 1000
}

const selectLiveMode = () => {
  selectedDuration.value = 'live'
  if (refreshIntervalSec.value === 0 || refreshIntervalSec.value >= 60) {
    refreshIntervalSec.value = 5
  }
}

const selectPresetDuration = (dur) => {
  const wasLive = selectedDuration.value === 'live'
  selectedDuration.value = dur
  if (wasLive && refreshIntervalSec.value === 5 && dur !== '5m') {
    refreshIntervalSec.value = 60
  }
}

const toLocalDatetimeInput = (date) => {
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

const selectCustomDuration = () => {
  if (!startDateTime.value || !endDateTime.value) {
    const now = new Date()
    const oneHourAgo = new Date(now.getTime() - 60 * 60 * 1000)
    startDateTime.value = toLocalDatetimeInput(oneHourAgo)
    endDateTime.value = toLocalDatetimeInput(now)
  }
  selectedDuration.value = 'custom'
}

const rawSamples = ref([])
const downloadPoints = ref([])
const uploadPoints = ref([])
const isolatedMarkers = ref([])
const windowStartMs = ref(Date.now() - (DURATION_MS[selectedDuration.value] || DURATION_MS['1h']))
const windowEndMs = ref(Date.now())
const bucketSeconds = ref(0)
const customRangeError = ref('')
const isFetching = ref(false)
const lastUpdatedAt = ref(0)
const nowTick = ref(Date.now())

let pollingInterval = null
let clockInterval = null

const lastUpdatedLabel = computed(() => {
  if (!lastUpdatedAt.value) return ''
  const sec = Math.max(0, Math.floor((nowTick.value - lastUpdatedAt.value) / 1000))
  if (refreshIntervalSec.value === 0) return `Updated ${sec}s ago · Auto Off`
  return sec < 2 ? 'Updated just now' : `Updated ${sec}s ago`
})

const sampleCount = computed(() => rawSamples.value.length)

const bucketLabel = computed(() => {
  if (bucketSeconds.value >= 3600) return '1h avg'
  if (bucketSeconds.value >= 900) return '15m avg'
  return 'Raw'
})

const formatBound = (ms) => {
  if (!ms) return ''
  const d = new Date(ms)
  return d.toLocaleString([], { month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

const windowRangeLabel = computed(() => {
  if (!windowStartMs.value || !windowEndMs.value) return ''
  return `${formatBound(windowStartMs.value)} → ${formatBound(windowEndMs.value)}`
})

const currentDownload = computed(() => {
  if (rawSamples.value.length === 0) return 0
  return rawSamples.value[rawSamples.value.length - 1].download || 0
})

const maxDownload = computed(() => {
  if (rawSamples.value.length === 0) return 0
  return Math.max(...rawSamples.value.map(s => s.download))
})
const avgDownload = computed(() => {
  if (rawSamples.value.length === 0) return 0
  return rawSamples.value.reduce((a, s) => a + s.download, 0) / rawSamples.value.length
})
const minDownload = computed(() => {
  const valid = rawSamples.value.map(s => s.download).filter(n => n > 0)
  return valid.length ? Math.min(...valid) : 0
})

const currentUpload = computed(() => {
  if (rawSamples.value.length === 0) return 0
  return rawSamples.value[rawSamples.value.length - 1].upload || 0
})

const maxUpload = computed(() => {
  if (rawSamples.value.length === 0) return 0
  return Math.max(...rawSamples.value.map(s => s.upload))
})
const avgUpload = computed(() => {
  if (rawSamples.value.length === 0) return 0
  return rawSamples.value.reduce((a, s) => a + s.upload, 0) / rawSamples.value.length
})
const minUpload = computed(() => {
  const valid = rawSamples.value.map(s => s.upload).filter(n => n > 0)
  return valid.length ? Math.min(...valid) : 0
})

const staticChartId = `widget-${Math.random().toString(36).substring(2, 9)}`

const chartOptions = computed(() => ({
  chart: {
    id: staticChartId,
    fontFamily: 'Inter, sans-serif',
    background: 'transparent',
    toolbar: {
      show: true,
      tools: {
        download: false,
        selection: false,
        zoom: true,
        zoomin: false,
        zoomout: false,
        pan: false,
        reset: true
      }
    },
    animations: selectedDuration.value === 'live'
      ? { enabled: true, easing: 'linear', speed: 350, dynamicAnimation: { enabled: true, speed: 350 } }
      : { enabled: false },
    zoom: { enabled: selectedDuration.value !== 'live', type: 'x', autoScaleYaxis: true }
  },
  colors: [palette.value.chartDownload, palette.value.chartUpload],
  theme: { mode: palette.value.mode },
  stroke: { curve: selectedDuration.value === 'live' ? 'smooth' : 'straight', width: 2 },
  markers: {
    size: 0,
    hover: { size: 4 },
    discrete: isolatedMarkers.value
  },
  fill: {
    type: 'gradient',
    gradient: { shadeIntensity: 1, opacityFrom: 0.35, opacityTo: 0.04, stops: [0, 100] }
  },
  grid: {
    borderColor: palette.value.gridBorder,
    strokeDashArray: 4,
    xaxis: { lines: { show: true } },
    yaxis: { lines: { show: true } }
  },
  dataLabels: { enabled: false },
  noData: {
    text: 'No traffic data recorded in this time window',
    style: { color: palette.value.axisLabel, fontFamily: 'Inter, sans-serif', fontSize: '13px' }
  },
  xaxis: {
    type: 'datetime',
    min: windowStartMs.value,
    max: windowEndMs.value,
    labels: {
      datetimeUTC: false,
      style: { colors: palette.value.axisLabel, fontFamily: 'Inter, sans-serif' }
    },
    tooltip: { enabled: false }
  },
  yaxis: {
    labels: {
      style: { colors: palette.value.axisLabel, fontFamily: 'Inter, sans-serif' },
      formatter: (v) => (v === null || v === undefined ? '' : Number(v).toFixed(1))
    },
    title: { text: 'Speed (Mbps)', style: { color: palette.value.axisLabel, fontFamily: 'Inter, sans-serif' } },
    min: 0
  },
  tooltip: {
    shared: true,
    x: { format: 'dd MMM yyyy, HH:mm:ss' },
    y: { formatter: (v) => (v === null || v === undefined ? 'no data' : `${Number(v).toFixed(2)} Mbps`) }
  },
  legend: { labels: { colors: palette.value.text } }
}))

const chartSeries = computed(() => [
  { name: 'Download', data: downloadPoints.value },
  { name: 'Upload', data: uploadPoints.value }
])

const clearGraph = () => {
  rawSamples.value = []
  downloadPoints.value = []
  uploadPoints.value = []
  isolatedMarkers.value = []
}

const fetchGraphData = async (forceLivePoll = false) => {
  if (!selectedGraphPort.value || isFetching.value) return
  customRangeError.value = ''

  const apiDuration = selectedDuration.value === 'live' ? '5m' : selectedDuration.value
  const shouldLiveSample = selectedDuration.value !== 'custom' && (
    forceLivePoll ||
    selectedDuration.value === 'live' ||
    (refreshIntervalSec.value > 0 && refreshIntervalSec.value <= 30)
  )

  let fallbackEnd = Date.now()
  let fallbackStart = fallbackEnd - (DURATION_MS[selectedDuration.value] || DURATION_MS['1h'])
  let targetUrl = `/api/metrics/${selectedGraphPort.value}?duration=${apiDuration}${shouldLiveSample ? '&live=1' : ''}`

  if (selectedDuration.value === 'custom') {
    if (!startDateTime.value || !endDateTime.value) return
    const startDate = new Date(startDateTime.value)
    const endDate = new Date(endDateTime.value)
    if (isNaN(startDate.getTime()) || isNaN(endDate.getTime()) || endDate <= startDate) {
      customRangeError.value = 'End date/time must be after Start date/time.'
      return
    }
    fallbackStart = startDate.getTime()
    fallbackEnd = endDate.getTime()
    targetUrl = `/api/metrics/${selectedGraphPort.value}?duration=custom&start=${encodeURIComponent(startDate.toISOString())}&end=${encodeURIComponent(endDate.toISOString())}`
  }

  isFetching.value = true
  try {
    const token = localStorage.getItem('opennetwork_token')
    const response = await fetch(targetUrl, {
      headers: { 'Authorization': `Bearer ${token}` }
    })
    if (!response.ok) return

    const hdrStart = response.headers.get('X-Window-Start')
    const hdrEnd = response.headers.get('X-Window-End')
    const hdrBucket = Number(response.headers.get('X-Bucket-Seconds') || '0')

    const wStart = hdrStart ? new Date(hdrStart).getTime() : fallbackStart
    const wEnd = hdrEnd ? new Date(hdrEnd).getTime() : fallbackEnd
    bucketSeconds.value = Number.isFinite(hdrBucket) ? hdrBucket : 0
    windowStartMs.value = Number.isFinite(wStart) ? wStart : fallbackStart
    windowEndMs.value = Number.isFinite(wEnd) ? wEnd : fallbackEnd

    const data = await response.json()
    if (!Array.isArray(data)) return

    const gapThresholdMs = bucketSeconds.value > 0
      ? bucketSeconds.value * 2.5 * 1000
      : 150000

    const parsed = []
    for (const item of data) {
      const ts = new Date(item.timestamp).getTime()
      if (!Number.isFinite(ts)) continue
      parsed.push({
        ts,
        download: Number((item.download_mbps || 0).toFixed(2)),
        upload: Number((item.upload_mbps || 0).toFixed(2))
      })
    }

    const dl = []
    const ul = []
    const markers = []

    for (let i = 0; i < parsed.length; i++) {
      const cur = parsed[i]
      const prev = i > 0 ? parsed[i - 1] : null
      const next = i < parsed.length - 1 ? parsed[i + 1] : null

      const gapBefore = prev && (cur.ts - prev.ts > gapThresholdMs)
      if (gapBefore) {
        const breakTs = prev.ts + Math.min(30000, Math.floor((cur.ts - prev.ts) / 2))
        dl.push([breakTs, null])
        ul.push([breakTs, null])
      }

      const pointIdx = dl.length
      dl.push([cur.ts, cur.download])
      ul.push([cur.ts, cur.upload])

      const isolatedLeft = !prev || gapBefore
      const isolatedRight = !next || (next.ts - cur.ts > gapThresholdMs)
      if (isolatedLeft && isolatedRight) {
        markers.push(
          { seriesIndex: 0, dataPointIndex: pointIdx, fillColor: palette.value.chartDownload, strokeColor: palette.value.chartDownload, size: 3.5 },
          { seriesIndex: 1, dataPointIndex: pointIdx, fillColor: palette.value.chartUpload, strokeColor: palette.value.chartUpload, size: 3.5 }
        )
      }
    }

    rawSamples.value = parsed
    downloadPoints.value = dl
    uploadPoints.value = ul
    isolatedMarkers.value = markers
    lastUpdatedAt.value = Date.now()
    nowTick.value = lastUpdatedAt.value
  } catch (error) {
    console.error('Failed to fetch graph metrics:', error)
  } finally {
    isFetching.value = false
  }
}

const manualRefresh = () => {
  fetchGraphData(selectedDuration.value !== 'custom')
}

const schedulePolling = () => {
  if (pollingInterval) {
    clearInterval(pollingInterval)
    pollingInterval = null
  }
  if (selectedDuration.value === 'custom' || refreshIntervalSec.value <= 0) {
    return
  }
  const intervalMs = Math.max(3000, refreshIntervalSec.value * 1000)
  pollingInterval = setInterval(() => {
    fetchGraphData()
  }, intervalMs)
}

watch(selectedDuration, (newVal) => {
  schedulePolling()
  if (newVal !== 'custom') {
    if (newVal !== 'live') clearGraph()
    fetchGraphData()
  }
})

watch(refreshIntervalSec, () => {
  schedulePolling()
})

watch(() => props.monitoredInterfaces, (newInterfaces) => {
  const safeInterfaces = newInterfaces || []
  if (safeInterfaces.length > 0) {
    if (!selectedGraphPort.value || !safeInterfaces.find(i => i.id === selectedGraphPort.value)) {
      selectedGraphPort.value = safeInterfaces[0].id
    }
    fetchGraphData()
  } else {
    selectedGraphPort.value = null
    clearGraph()
  }
}, { immediate: true })

watch([startDateTime, endDateTime], () => {
  if (selectedDuration.value === 'custom') {
    clearGraph()
    fetchGraphData()
  }
})

onMounted(() => {
  schedulePolling()
  clockInterval = setInterval(() => {
    nowTick.value = Date.now()
  }, 1000)

  if (chartContainerRef.value && typeof ResizeObserver !== 'undefined') {
    updateChartHeight()
    resizeObserver = new ResizeObserver(() => {
      clearTimeout(resizeDebounce)
      resizeDebounce = setTimeout(updateChartHeight, 60)
    })
    resizeObserver.observe(chartContainerRef.value)
  }
})

onUnmounted(() => {
  if (pollingInterval) clearInterval(pollingInterval)
  if (clockInterval) clearInterval(clockInterval)
  if (resizeObserver) resizeObserver.disconnect()
  if (resizeDebounce) clearTimeout(resizeDebounce)
})
</script>
