<template>
  <section v-if="healthList.length > 0" class="mb-7">
    <!-- Section Header -->
    <div class="flex flex-wrap items-center justify-between gap-3 mb-3">
      <div class="flex items-center gap-2.5">
        <span class="w-2 h-2 rounded-full bg-on-primary"></span>
        <h3 class="text-sm font-bold uppercase tracking-wider text-on-muted">Device Health</h3>
        <span class="text-xs font-semibold px-2 py-0.5 rounded-full bg-on-surface border border-on-border text-on-subtle">
          {{ healthList.length }} {{ healthList.length === 1 ? 'host' : 'hosts' }}
        </span>
      </div>

      <button
        type="button"
        @click="toggleCollapsed"
        class="text-xs font-semibold text-on-muted hover:text-on-text px-2.5 py-1 rounded-lg bg-on-surface border border-on-border hover:border-on-primary/40 transition cursor-pointer"
      >
        {{ isCollapsed ? 'Show Health Cards' : 'Hide' }}
      </button>
    </div>

    <!-- Health Cards Grid -->
    <div v-if="!isCollapsed" class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4 gap-4">
      <div
        v-for="item in healthList"
        :key="item.host_id"
        class="bg-on-surface border border-on-border rounded-2xl p-4 shadow-sm hover:border-on-primary/45 transition relative overflow-hidden flex flex-col justify-between"
      >
        <div class="absolute inset-x-0 top-0 h-[2px] bg-gradient-to-r from-on-primary/80 via-on-accent/70 to-on-secondary/70 opacity-65 pointer-events-none"></div>

        <!-- Card Top Row -->
        <div class="flex items-start justify-between gap-2 mb-3">
          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <h4 class="text-base font-bold text-on-text truncate">{{ item.host_name }}</h4>
              <span class="text-[10px] font-bold uppercase px-1.5 py-0.5 rounded bg-on-primary/12 text-on-primary-text border border-on-primary/30 shrink-0">
                {{ vendorLabel(item.detected_template || item.device_template) }}
              </span>
            </div>
            <p class="text-xs text-on-subtle font-mono truncate mt-0.5">{{ item.ip }}</p>
            <p v-if="item.model" class="text-[11px] text-on-muted truncate mt-0.5" :title="item.model">{{ item.model }}</p>
          </div>

          <button
            type="button"
            @click="pollNow(item)"
            :disabled="pollingHostId === item.host_id"
            class="p-1.5 rounded-lg bg-on-elevated border border-on-border-subtle text-on-muted hover:text-on-text hover:border-on-primary/50 transition cursor-pointer shrink-0 disabled:opacity-50"
            title="Poll SNMP health now"
          >
            <svg
              xmlns="http://www.w3.org/2000/svg"
              class="h-3.5 w-3.5"
              :class="{ 'animate-spin': pollingHostId === item.host_id }"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </button>
        </div>

        <!-- 4-Metric Grid -->
        <div class="grid grid-cols-2 gap-2.5">
          <!-- CPU -->
          <div class="bg-on-elevated border border-on-border-subtle rounded-xl p-2.5">
            <div class="flex items-center justify-between text-[11px] font-bold uppercase text-on-subtle">
              <span>CPU</span>
              <span class="tabular-nums text-xs" :class="percentTextClass(item.cpu_percent)">
                {{ formatPercent(item.cpu_percent) }}
              </span>
            </div>
            <div class="h-1.5 w-full bg-on-border-subtle rounded-full overflow-hidden mt-2">
              <div
                class="h-full rounded-full transition-all duration-300"
                :class="percentBarClass(item.cpu_percent)"
                :style="{ width: clampPct(item.cpu_percent) + '%' }"
              ></div>
            </div>
          </div>

          <!-- RAM -->
          <div class="bg-on-elevated border border-on-border-subtle rounded-xl p-2.5">
            <div class="flex items-center justify-between text-[11px] font-bold uppercase text-on-subtle">
              <span>RAM</span>
              <span class="tabular-nums text-xs" :class="percentTextClass(item.ram_percent)">
                {{ formatPercent(item.ram_percent) }}
              </span>
            </div>
            <div class="h-1.5 w-full bg-on-border-subtle rounded-full overflow-hidden mt-2">
              <div
                class="h-full rounded-full transition-all duration-300"
                :class="percentBarClass(item.ram_percent)"
                :style="{ width: clampPct(item.ram_percent) + '%' }"
              ></div>
            </div>
            <p v-if="item.ram_total_mb" class="text-[10px] text-on-subtle tabular-nums mt-1 truncate">
              {{ formatMem(item.ram_used_mb) }} / {{ formatMem(item.ram_total_mb) }}
            </p>
          </div>

          <!-- Temperature -->
          <div class="bg-on-elevated border border-on-border-subtle rounded-xl p-2.5">
            <div class="text-[11px] font-bold uppercase text-on-subtle">Temp</div>
            <div class="text-sm font-bold tabular-nums mt-1" :class="tempTextClass(item.temp_celsius)">
              {{ item.temp_celsius !== null && item.temp_celsius !== undefined ? `${item.temp_celsius.toFixed(1)} °C` : '—' }}
            </div>
          </div>

          <!-- Used Ports -->
          <div class="bg-on-elevated border border-on-border-subtle rounded-xl p-2.5">
            <div class="flex items-center justify-between text-[11px] font-bold uppercase text-on-subtle">
              <span>Ports</span>
              <span class="tabular-nums text-xs text-on-text">
                {{ item.ports_total ? `${item.ports_up ?? 0}/${item.ports_total}` : '—' }}
              </span>
            </div>
            <div class="h-1.5 w-full bg-on-border-subtle rounded-full overflow-hidden mt-2">
              <div
                class="h-full rounded-full bg-on-primary transition-all duration-300"
                :style="{ width: portPercent(item) + '%' }"
              ></div>
            </div>
          </div>
        </div>

        <!-- Card Footer -->
        <div class="mt-3 pt-2.5 border-t border-on-border-subtle flex items-center justify-between gap-2 text-[11px] text-on-subtle">
          <span class="truncate">
            {{ item.uptime_seconds ? `Up ${formatUptime(item.uptime_seconds)}` : (item.timestamp ? `Polled ${timeAgo(item.timestamp)}` : 'Waiting for first poll...') }}
          </span>
          <button
            type="button"
            @click="openHistory(item)"
            class="text-on-primary-text font-semibold hover:underline cursor-pointer shrink-0"
          >
            Trends &rarr;
          </button>
        </div>
      </div>
    </div>

    <!-- ============ HOST HEALTH HISTORY MODAL ============ -->
    <div
      v-if="historyHost"
      class="fixed inset-0 z-[120] flex items-center justify-center bg-black/65 backdrop-blur-sm p-4"
      @click.self="historyHost = null"
    >
      <div class="bg-on-surface border border-on-border rounded-2xl w-full max-w-3xl shadow-2xl overflow-hidden">
        <div class="h-[3px] w-full bg-gradient-to-r from-on-primary via-on-accent to-on-secondary"></div>
        <div class="p-6">
          <div class="flex flex-wrap items-start justify-between gap-4 mb-5">
            <div>
              <div class="flex items-center gap-2">
                <h3 class="text-xl font-bold text-on-text">{{ historyHost.host_name }}</h3>
                <span class="text-xs font-bold uppercase px-2 py-0.5 rounded-full bg-on-primary/15 text-on-primary-text border border-on-primary/30">
                  {{ vendorLabel(historyHost.detected_template || historyHost.device_template) }}
                </span>
              </div>
              <p class="text-xs text-on-muted font-mono mt-1">
                {{ historyHost.ip }}
                <span v-if="historyHost.model"> &middot; {{ historyHost.model }}</span>
              </p>
            </div>

            <div class="flex items-center gap-2">
              <div class="flex gap-1 bg-on-elevated p-1 rounded-lg border border-on-border-subtle">
                <button
                  v-for="d in ['1h', '6h', '24h', '7d']"
                  :key="d"
                  type="button"
                  @click="historyDuration = d"
                  class="px-2.5 py-1 rounded-md text-xs font-bold uppercase transition cursor-pointer"
                  :class="historyDuration === d ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text'"
                >
                  {{ d }}
                </button>
              </div>
              <button
                type="button"
                @click="historyHost = null"
                class="p-1.5 rounded-lg text-on-muted hover:text-on-text hover:bg-on-hover transition cursor-pointer"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>
          </div>

          <div class="min-h-[280px]">
            <apexchart type="line" height="280" :options="historyChartOptions" :series="historyChartSeries" />
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useTheme } from '../composables/useTheme'
import { useDialog } from '../composables/useDialog'

const { palette } = useTheme()
const dialog = useDialog()

const COLLAPSE_KEY = 'opennetwork_health_collapsed'
const isCollapsed = ref(localStorage.getItem(COLLAPSE_KEY) === 'true')
const healthList = ref([])
const pollingHostId = ref(null)

// History modal state
const historyHost = ref(null)
const historyDuration = ref('1h')
const historyPoints = ref([])
const historyWindowStartMs = ref(Date.now() - 3600000)
const historyWindowEndMs = ref(Date.now())

const toggleCollapsed = () => {
  isCollapsed.value = !isCollapsed.value
  localStorage.setItem(COLLAPSE_KEY, String(isCollapsed.value))
}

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

const formatPercent = (v) => (v === null || v === undefined ? '—' : `${v.toFixed(1)}%`)
const clampPct = (v) => (v === null || v === undefined ? 0 : Math.min(100, Math.max(0, v)))

const percentTextClass = (v) => {
  if (v === null || v === undefined) return 'text-on-subtle'
  if (v >= 85) return 'text-red-500'
  if (v >= 70) return 'text-amber-500'
  return 'text-on-accent-text'
}

const percentBarClass = (v) => {
  if (v === null || v === undefined) return 'bg-on-border'
  if (v >= 85) return 'bg-red-500'
  if (v >= 70) return 'bg-amber-400'
  return 'bg-on-accent'
}

const tempTextClass = (v) => {
  if (v === null || v === undefined) return 'text-on-subtle'
  if (v >= 70) return 'text-red-500'
  if (v >= 55) return 'text-amber-500'
  return 'text-on-text'
}

const formatMem = (mb) => {
  if (mb === null || mb === undefined) return '—'
  if (mb >= 1024) return `${(mb / 1024).toFixed(1)} GB`
  return `${Math.round(mb)} MB`
}

const portPercent = (item) => {
  if (!item.ports_total || item.ports_total <= 0) return 0
  return Math.min(100, Math.round(((item.ports_up || 0) / item.ports_total) * 100))
}

const formatUptime = (sec) => {
  if (!sec || sec < 0) return '—'
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  if (d > 0) return `${d}d ${h}h`
  if (h > 0) return `${h}h ${m}m`
  return `${m}m`
}

const timeAgo = (iso) => {
  if (!iso) return ''
  const s = Math.max(0, Math.floor((Date.now() - new Date(iso).getTime()) / 1000))
  if (s < 60) return `${s}s ago`
  if (s < 3600) return `${Math.floor(s / 60)}m ago`
  return `${Math.floor(s / 3600)}h ago`
}

const fetchHealth = async () => {
  try {
    const res = await fetch('/api/hosts/health')
    if (!res.ok) return
    const data = await res.json()
    if (Array.isArray(data)) {
      healthList.value = data
    }
  } catch (e) {
    console.error('Failed fetching host health:', e)
  }
}

const pollNow = async (item) => {
  pollingHostId.value = item.host_id
  try {
    const res = await fetch(`/api/hosts/${item.host_id}/poll-health`, { method: 'POST' })
    const data = await res.json().catch(() => ({}))
    if (res.ok) {
      await fetchHealth()
      dialog.toast.success('Health updated', `${item.host_name} polled via SNMP.`)
    } else {
      dialog.toast.error('SNMP health poll failed', data.error || 'Host did not respond.')
    }
  } catch (e) {
    dialog.toast.error('Network error', 'Could not poll host health.')
  } finally {
    pollingHostId.value = null
  }
}

const HEALTH_DURATION_MS = {
  '1h': 60 * 60 * 1000,
  '6h': 6 * 60 * 60 * 1000,
  '24h': 24 * 60 * 60 * 1000,
  '7d': 7 * 24 * 60 * 60 * 1000
}

const fetchHistory = async () => {
  if (!historyHost.value) return
  const fallbackEnd = Date.now()
  const fallbackStart = fallbackEnd - (HEALTH_DURATION_MS[historyDuration.value] || HEALTH_DURATION_MS['1h'])
  try {
    const res = await fetch(`/api/hosts/${historyHost.value.host_id}/health?duration=${historyDuration.value}`)
    const hdrStart = res.headers.get('X-Window-Start')
    const hdrEnd = res.headers.get('X-Window-End')
    historyWindowStartMs.value = hdrStart ? new Date(hdrStart).getTime() : fallbackStart
    historyWindowEndMs.value = hdrEnd ? new Date(hdrEnd).getTime() : fallbackEnd
    const data = await res.json()
    historyPoints.value = Array.isArray(data) ? data : []
  } catch (e) {
    historyPoints.value = []
  }
}

const openHistory = (item) => {
  historyHost.value = item
  historyDuration.value = '1h'
  fetchHistory()
}

watch(historyDuration, fetchHistory)

const historyChartSeries = computed(() => {
  const cpu = []
  const ram = []
  const temp = []
  const gapThresholdMs = historyDuration.value === '7d' ? 40 * 60 * 1000 : 150000

  let prevTs = null
  for (const p of historyPoints.value) {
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

const historyChartOptions = computed(() => ({
  chart: {
    id: 'host-health-history',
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
    min: historyWindowStartMs.value,
    max: historyWindowEndMs.value,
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

let pollTimer = null
onMounted(() => {
  fetchHealth()
  pollTimer = setInterval(fetchHealth, 30000)
})
onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>
