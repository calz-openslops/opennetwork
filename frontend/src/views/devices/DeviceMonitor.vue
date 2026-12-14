<template>
  <main class="flex-1 p-4 md:p-6">
    <div class="w-full max-w-[1600px] mx-auto">
      <!-- ===== SUMMARY ===== -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 md:gap-4 mb-6">
        <div v-for="card in summaryCards" :key="card.key" class="bg-on-surface border border-on-border rounded-xl px-4 py-3 flex items-center justify-between">
          <div>
            <p class="text-[11px] font-bold uppercase tracking-widest text-on-subtle">{{ card.label }}</p>
            <p class="text-2xl font-bold tabular-nums mt-0.5" :class="card.count > 0 ? card.text : 'text-on-text'">{{ card.count }}</p>
          </div>
          <span class="w-2.5 h-2.5 rounded-full" :class="[card.dot, card.key === 'down' && card.count > 0 ? 'animate-pulse' : '']"></span>
        </div>
      </div>

      <!-- ===== EMPTY STATE ===== -->
      <div v-if="loaded && monitors.length === 0" class="text-center flex flex-col items-center justify-center min-h-[320px] border border-dashed border-on-border rounded-2xl bg-on-surface p-8">
        <div class="w-14 h-14 rounded-2xl bg-on-primary/15 border border-on-primary/35 text-on-primary-text flex items-center justify-center mb-4">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-7 w-7" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2m-2-4h.01M17 16h.01" />
          </svg>
        </div>
        <p class="text-xl font-bold text-on-text">No devices monitored yet</p>
        <p class="text-base text-on-muted mt-1 max-w-md">Add a device by IP or hostname and opennetwork will ping it and alert you when it goes offline or comes back online.</p>
        <router-link to="/devices/settings" class="mt-5 px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold text-sm hover:opacity-90 transition">
          + Add your first device
        </router-link>
      </div>

      <div v-else class="grid grid-cols-1 lg:grid-cols-12 gap-6">
        <!-- ===== MONITOR LIST ===== -->
        <section class="lg:col-span-5 xl:col-span-4 bg-on-surface border border-on-border rounded-2xl flex flex-col lg:max-h-[calc(100vh-190px)] lg:sticky lg:top-[84px]">
          <div class="p-3 border-b border-on-border-subtle">
            <div class="relative">
              <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 absolute left-3 top-1/2 -translate-y-1/2 text-on-subtle" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-4.35-4.35M11 18a7 7 0 100-14 7 7 0 000 14z" />
              </svg>
              <input v-model="search" type="text" placeholder="Search devices..."
                class="w-full bg-on-input border border-on-border rounded-lg pl-9 pr-3 py-2 text-sm text-on-text focus:border-on-primary outline-none transition placeholder:text-on-subtle" />
            </div>
          </div>

          <div class="flex-1 overflow-y-auto p-2 space-y-1 custom-scrollbar">
            <p v-if="filteredMonitors.length === 0" class="text-sm text-on-subtle text-center py-6">No devices match "{{ search }}"</p>
            <button
              v-for="m in filteredMonitors"
              :key="m.id"
              @click="selectMonitor(m.id)"
              class="w-full text-left px-3 py-2.5 rounded-xl border transition cursor-pointer"
              :class="selectedId === m.id ? 'bg-on-primary/10 border-on-primary/40' : 'border-transparent hover:bg-on-hover'"
            >
              <div class="flex items-center gap-3">
                <span class="min-w-[58px] text-center text-xs font-bold px-2 py-0.5 rounded-full tabular-nums" :class="statusMeta(m.status).pill">
                  {{ m.status === 'paused' ? 'Paused' : formatUptime(m.uptime_24h) }}
                </span>
                <div class="min-w-0 flex-1">
                  <p class="text-sm font-semibold text-on-text truncate">{{ m.name }}</p>
                  <p class="text-xs text-on-subtle font-mono truncate">{{ m.host }}</p>
                </div>
              </div>
              <div class="mt-2" :class="{ 'opacity-40': m.status === 'paused' }">
                <HeartbeatBar :beats="m.beats" :max="32" />
              </div>
            </button>
          </div>
        </section>

        <!-- ===== DETAIL ===== -->
        <section v-if="detail" class="lg:col-span-7 xl:col-span-8 space-y-5 min-w-0">
          <!-- Header -->
          <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4">
            <div class="min-w-0">
              <h3 class="text-2xl font-bold text-on-text truncate">{{ detail.name }}</h3>
              <p class="text-sm text-on-muted mt-1 flex flex-wrap items-center gap-x-2 gap-y-1">
                <span class="font-mono text-on-primary-text">{{ detail.host }}</span>
                <span class="text-on-subtle">&middot;</span>
                <span>Ping every {{ formatInterval(detail.interval_sec) }}</span>
                <span class="text-on-subtle">&middot;</span>
                <span>Last check {{ timeAgo(detail.last_check) }}</span>
              </p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <button
                v-if="canEdit"
                @click="togglePause"
                :disabled="isToggling"
                class="px-3 py-1.5 rounded-lg text-sm font-semibold border transition cursor-pointer disabled:opacity-50 flex items-center gap-1.5"
                :class="detail.enabled ? 'bg-on-elevated border-on-border text-on-text hover:bg-on-hover' : 'bg-on-accent border-transparent text-on-accent-fg hover:opacity-90'"
              >
                <svg v-if="detail.enabled" xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="currentColor" viewBox="0 0 24 24"><path d="M7 5h3v14H7zM14 5h3v14h-3z" /></svg>
                <svg v-else xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="currentColor" viewBox="0 0 24 24"><path d="M8 5v14l11-7z" /></svg>
                {{ detail.enabled ? 'Pause' : 'Resume' }}
              </button>
              <router-link
                v-if="canEdit"
                :to="{ path: '/devices/settings', query: { edit: detail.id } }"
                class="px-3 py-1.5 rounded-lg text-sm font-semibold bg-on-elevated border border-on-border text-on-text hover:bg-on-hover transition flex items-center gap-1.5"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536M9 13l6.232-6.232a2.5 2.5 0 113.536 3.536L12.536 16.536 9 17l.464-3.536z" /></svg>
                Edit
              </router-link>
            </div>
          </div>

          <!-- Heartbeat strip -->
          <div class="bg-on-surface border border-on-border rounded-2xl p-5">
            <div class="flex items-center gap-4">
              <div class="flex-1 min-w-0 overflow-hidden" :class="{ 'opacity-40': detail.status === 'paused' }">
                <HeartbeatBar :beats="detail.beats" :max="heartbeatSlots" size="lg" />
              </div>
              <span class="shrink-0 text-sm font-bold px-3 py-1 rounded-full" :class="statusMeta(detail.status).pill">
                {{ statusMeta(detail.status).label }}
              </span>
            </div>
            <p class="text-xs text-on-subtle mt-3 truncate">
              {{ detail.status === 'paused' ? 'Monitoring is paused.' : (detail.last_message || 'Waiting for the first heartbeat...') }}
            </p>
          </div>

          <!-- Stats -->
          <div class="grid grid-cols-2 xl:grid-cols-4 gap-3 md:gap-4">
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-widest text-on-subtle">Response</p>
              <p class="text-[11px] text-on-subtle">(current)</p>
              <p class="text-xl font-bold text-on-text tabular-nums mt-1">{{ formatLatency(detail.last_latency_ms) }}</p>
            </div>
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-widest text-on-subtle">Avg. Response</p>
              <p class="text-[11px] text-on-subtle">(24-hour)</p>
              <p class="text-xl font-bold text-on-text tabular-nums mt-1">{{ formatLatency(detail.avg_latency_24h) }}</p>
            </div>
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-widest text-on-subtle">Uptime</p>
              <p class="text-[11px] text-on-subtle">(24-hour)</p>
              <p class="text-xl font-bold tabular-nums mt-1" :class="uptimeClass(detail.uptime_24h)">{{ formatUptime(detail.uptime_24h) }}</p>
            </div>
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-widest text-on-subtle">Uptime</p>
              <p class="text-[11px] text-on-subtle">(30-day)</p>
              <p class="text-xl font-bold tabular-nums mt-1" :class="uptimeClass(detail.uptime_30d)">{{ formatUptime(detail.uptime_30d) }}</p>
            </div>
          </div>

          <!-- Latency chart -->
          <div class="bg-on-surface border border-on-border rounded-2xl p-5">
            <div class="flex flex-wrap items-center justify-between gap-3 mb-3">
              <h4 class="text-sm font-bold uppercase tracking-wider text-on-muted">Response Time</h4>
              <div class="flex gap-1 bg-on-elevated p-1 rounded-lg border border-on-border-subtle">
                <button
                  v-for="d in ['1h', '3h', '24h', '7d']"
                  :key="d"
                  @click="chartDuration = d"
                  class="px-2.5 py-0.5 rounded-md text-sm font-bold uppercase transition cursor-pointer"
                  :class="chartDuration === d ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
                >
                  {{ d }}
                </button>
              </div>
            </div>
            <div class="min-h-[260px]">
              <apexchart type="area" height="260" :options="chartOptions" :series="chartSeries" />
            </div>
          </div>

          <!-- Events -->
          <div class="bg-on-surface border border-on-border rounded-2xl overflow-hidden">
            <div class="px-5 py-4 border-b border-on-border-subtle">
              <h4 class="text-sm font-bold uppercase tracking-wider text-on-muted">Important Events</h4>
            </div>
            <div v-if="events.length === 0" class="px-5 py-8 text-center text-sm text-on-subtle">No status changes recorded yet.</div>
            <table v-else class="w-full text-sm">
              <thead class="text-[11px] uppercase tracking-wider text-on-subtle bg-on-elevated">
                <tr>
                  <th class="text-left px-5 py-2 font-bold">Status</th>
                  <th class="text-left px-5 py-2 font-bold">Date / Time</th>
                  <th class="text-left px-5 py-2 font-bold hidden sm:table-cell">Message</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(e, i) in events" :key="i" class="border-t border-on-border-subtle">
                  <td class="px-5 py-2.5">
                    <span class="text-xs font-bold px-2 py-0.5 rounded-full" :class="statusMeta(e.status).pill">{{ statusMeta(e.status).label }}</span>
                  </td>
                  <td class="px-5 py-2.5 text-on-text tabular-nums whitespace-nowrap">{{ formatDateTime(e.timestamp) }}</td>
                  <td class="px-5 py-2.5 text-on-muted hidden sm:table-cell">{{ e.message }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import HeartbeatBar from './HeartbeatBar.vue'
import { useTheme } from '../../composables/useTheme'
import { useDialog } from '../../composables/useDialog'
import {
  statusMeta, formatUptime, formatLatency, formatDateTime, timeAgo, formatInterval, STATUS_META
} from './status'

const route = useRoute()
const router = useRouter()
const { palette } = useTheme()
const dialog = useDialog()

const monitors = ref([])
const loaded = ref(false)
const search = ref('')
const selectedId = ref(route.query.id ? Number(route.query.id) : null)
const detail = ref(null)
const events = ref([])
const chartDuration = ref('3h')
const chartBeats = ref([])
const isToggling = ref(false)
const currentUserRole = ref('')
const heartbeatSlots = ref(60)

const canEdit = computed(() => currentUserRole.value && currentUserRole.value !== 'guest')

// --- Summary ---
const summaryCards = computed(() => {
  const count = (s) => monitors.value.filter(m => m.status === s).length
  return [
    { key: 'up', label: 'Up', count: count('up'), ...STATUS_META.up },
    { key: 'down', label: 'Down', count: count('down'), ...STATUS_META.down },
    { key: 'pending', label: 'Pending', count: count('pending') + count('unknown'), ...STATUS_META.pending },
    { key: 'paused', label: 'Paused', count: count('paused'), ...STATUS_META.paused }
  ]
})

// Down devices float to the top, like Kuma
const statusOrder = { down: 0, pending: 1, unknown: 2, up: 3, paused: 4 }
const filteredMonitors = computed(() => {
  const q = search.value.trim().toLowerCase()
  return monitors.value
    .filter(m => !q || m.name.toLowerCase().includes(q) || m.host.toLowerCase().includes(q))
    .sort((a, b) => (statusOrder[a.status] ?? 9) - (statusOrder[b.status] ?? 9) || a.name.localeCompare(b.name))
})

const uptimeClass = (v) => {
  if (v === null || v === undefined) return 'text-on-text'
  if (v >= 99) return 'text-on-accent-text'
  if (v >= 95) return 'text-amber-500'
  return 'text-red-500'
}

// --- Data loading ---
const fetchMonitors = async () => {
  try {
    const res = await fetch('/api/pingmon/monitors')
    const data = await res.json()
    if (Array.isArray(data)) {
      monitors.value = data
      if (!data.find(m => m.id === selectedId.value)) {
        selectedId.value = data.length ? filteredMonitors.value[0].id : null
      }
    }
  } catch (e) {
    console.error('Failed to load monitors', e)
  } finally {
    loaded.value = true
  }
}

const fetchDetail = async () => {
  if (!selectedId.value) { detail.value = null; return }
  try {
    const res = await fetch(`/api/pingmon/monitors/${selectedId.value}`)
    if (!res.ok) return
    const data = await res.json()
    detail.value = data.monitor
    events.value = data.events || []
  } catch (e) {
    console.error('Failed to load monitor detail', e)
  }
}

const fetchChart = async () => {
  if (!selectedId.value) { chartBeats.value = []; return }
  try {
    const res = await fetch(`/api/pingmon/monitors/${selectedId.value}/heartbeats?duration=${chartDuration.value}`)
    const data = await res.json()
    chartBeats.value = Array.isArray(data) ? data : []
  } catch (e) {
    console.error('Failed to load heartbeats', e)
  }
}

const selectMonitor = (id) => {
  selectedId.value = id
}

watch(selectedId, (id) => {
  router.replace({ query: id ? { id } : {} })
  fetchDetail()
  fetchChart()
})
watch(chartDuration, fetchChart)

const togglePause = async () => {
  if (!detail.value) return
  const nextEnabled = !detail.value.enabled
  const name = detail.value.name
  isToggling.value = true
  try {
    const res = await fetch(`/api/pingmon/monitors/${detail.value.id}/toggle`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ enabled: nextEnabled })
    })
    if (res.ok) {
      dialog.toast.info(nextEnabled ? 'Monitoring resumed' : 'Monitoring paused', name)
    } else {
      dialog.toast.error('Action failed', 'Could not update monitor state.')
    }
    await Promise.all([fetchMonitors(), fetchDetail()])
  } finally {
    isToggling.value = false
  }
}

// --- Chart ---
const chartSeries = computed(() => [{
  name: 'Response',
  data: chartBeats.value.map(b => [new Date(b.timestamp).getTime(), b.latency_ms === null ? null : Number(b.latency_ms.toFixed(2))])
}])

// Shade periods where the device was down
const downAnnotations = computed(() => {
  const ranges = []
  let start = null
  const beats = chartBeats.value
  beats.forEach((b, i) => {
    const t = new Date(b.timestamp).getTime()
    if (b.status === 0 && start === null) start = t
    if (b.status !== 0 && start !== null) { ranges.push([start, t]); start = null }
    if (i === beats.length - 1 && start !== null) ranges.push([start, t])
  })
  return ranges.map(([x, x2]) => ({ x, x2: x2 === x ? x + 30000 : x2, fillColor: '#ef4444', opacity: 0.15, borderColor: 'transparent' }))
})

const chartOptions = computed(() => ({
  chart: {
    id: 'device-latency',
    fontFamily: 'Inter, sans-serif',
    background: 'transparent',
    toolbar: { show: false },
    zoom: { enabled: false },
    animations: { enabled: false }
  },
  colors: [palette.value.chartDownload],
  theme: { mode: palette.value.mode },
  stroke: { curve: 'smooth', width: 2 },
  fill: { type: 'gradient', gradient: { shadeIntensity: 1, opacityFrom: 0.35, opacityTo: 0.03, stops: [0, 100] } },
  dataLabels: { enabled: false },
  grid: { borderColor: palette.value.gridBorder, strokeDashArray: 4 },
  annotations: { xaxis: downAnnotations.value },
  noData: { text: 'No heartbeats in this range yet', style: { color: palette.value.axisLabel } },
  xaxis: {
    type: 'datetime',
    labels: { datetimeUTC: false, style: { colors: palette.value.axisLabel } },
    tooltip: { enabled: false }
  },
  yaxis: {
    min: 0,
    labels: { style: { colors: palette.value.axisLabel }, formatter: (v) => (v === null || v === undefined ? '' : `${Math.round(v)} ms`) }
  },
  tooltip: { x: { format: 'dd MMM HH:mm:ss' }, y: { formatter: (v) => (v === null || v === undefined ? 'no reply' : `${v} ms`) } }
}))

// --- Responsive heartbeat slots ---
const updateSlots = () => {
  const w = window.innerWidth
  heartbeatSlots.value = w < 640 ? 30 : w < 1280 ? 50 : 70
}

// --- Lifecycle ---
let listTimer = null
let chartTimer = null

onMounted(async () => {
  updateSlots()
  window.addEventListener('resize', updateSlots)
  try {
    const res = await fetch('/api/auth/check')
    const data = await res.json()
    currentUserRole.value = data.role || ''
  } catch (e) { /* ignore */ }

  await fetchMonitors()
  fetchDetail()
  fetchChart()
  listTimer = setInterval(() => { fetchMonitors(); fetchDetail() }, 10000)
  chartTimer = setInterval(fetchChart, 30000)
})

onUnmounted(() => {
  window.removeEventListener('resize', updateSlots)
  clearInterval(listTimer)
  clearInterval(chartTimer)
})
</script>

<style scoped>
.custom-scrollbar::-webkit-scrollbar { width: 6px; }
.custom-scrollbar::-webkit-scrollbar-track { background: transparent; }
.custom-scrollbar::-webkit-scrollbar-thumb { background: var(--theme-border); border-radius: 4px; }
</style>
