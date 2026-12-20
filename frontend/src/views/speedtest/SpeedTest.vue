<template>
  <main class="flex-1 p-4 md:p-6">
    <div class="w-full max-w-[1600px] mx-auto space-y-6">
      <!-- ===== COUNTRY & SERVER SELECTOR ===== -->
      <section class="bg-on-surface border border-on-border rounded-2xl p-5 shadow-md space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h3 class="text-sm font-bold uppercase tracking-wider text-on-muted">Select Test Region &amp; Server</h3>
            <p class="text-xs text-on-subtle mt-0.5">
              Test local speed ({{ config.local_flag }} {{ config.local_country }}) or overseas bandwidth to any country worldwide.
            </p>
          </div>
          <router-link
            v-if="canEdit"
            to="/speedtest/settings"
            class="text-xs font-bold text-on-primary-text hover:underline"
          >
            Change Local Country &rarr;
          </router-link>
        </div>

        <!-- Quick Country Chips (Local Pinned + Popular Overseas) -->
        <div class="flex flex-wrap gap-2">
          <button
            type="button"
            :disabled="isRunning"
            @click="selectCountry(config.local_country_code)"
            class="px-3 py-1.5 rounded-xl text-xs font-bold border transition cursor-pointer flex items-center gap-1.5 disabled:opacity-50"
            :class="selectedCountryCode === config.local_country_code && !customSearchActive
              ? 'bg-on-accent text-on-accent-fg border-transparent shadow-sm'
              : 'bg-on-accent/10 text-on-accent-text border-on-accent/35 hover:bg-on-accent/20'"
          >
            <span>{{ config.local_flag }}</span>
            <span>Local: {{ config.local_country }}</span>
          </button>

          <button
            v-for="c in quickOverseasCountries"
            :key="c.code"
            type="button"
            :disabled="isRunning"
            @click="selectCountry(c.code)"
            class="px-3 py-1.5 rounded-xl text-xs font-bold border transition cursor-pointer flex items-center gap-1.5 disabled:opacity-50"
            :class="selectedCountryCode === c.code && !customSearchActive
              ? 'bg-on-primary text-on-primary-fg border-transparent shadow-sm'
              : 'bg-on-elevated text-on-muted border-on-border-subtle hover:text-on-text hover:border-on-primary/40'"
          >
            <span>{{ c.flag }}</span>
            <span>{{ c.shortName || c.name }}</span>
          </button>

          <button
            type="button"
            :disabled="isRunning"
            @click="selectCountry('GL')"
            class="px-3 py-1.5 rounded-xl text-xs font-bold border transition cursor-pointer flex items-center gap-1.5 disabled:opacity-50"
            :class="selectedCountryCode === 'GL' && !customSearchActive
              ? 'bg-on-primary text-on-primary-fg border-transparent shadow-sm'
              : 'bg-on-elevated text-on-muted border-on-border-subtle hover:text-on-text hover:border-on-primary/40'"
          >
            <span>☁️</span>
            <span>Cloudflare Edge</span>
          </button>
        </div>

        <!-- Full Country Dropdown + Custom Search + Server Picker -->
        <div class="grid grid-cols-1 md:grid-cols-12 gap-3 pt-2 border-t border-on-border-subtle">
          <!-- All Countries Grouped Select -->
          <div class="md:col-span-3">
            <label class="block text-[11px] font-bold uppercase text-on-subtle mb-1">All Countries (34+)</label>
            <select
              v-model="selectedCountryCode"
              @change="onCountryDropdownChange"
              :disabled="isRunning"
              class="w-full bg-on-input border border-on-border rounded-lg px-3 py-2 text-sm text-on-text focus:border-on-primary outline-none disabled:opacity-60"
            >
              <optgroup v-for="(list, region) in countriesByRegion" :key="region" :label="region">
                <option v-for="c in list" :key="c.code" :value="c.code">
                  {{ c.flag }} {{ c.name }}{{ c.code === config.local_country_code ? ' (Local)' : '' }}
                </option>
              </optgroup>
              <optgroup label="Global CDN">
                <option value="GL">☁️ Cloudflare Global Edge</option>
              </optgroup>
            </select>
          </div>

          <!-- Custom City / Country / ISP Search -->
          <div class="md:col-span-4">
            <label class="block text-[11px] font-bold uppercase text-on-subtle mb-1">Or Search Any City / Country / ISP</label>
            <form @submit.prevent="searchCustomServers" class="flex gap-1.5">
              <input
                v-model="serverSearch"
                type="text"
                :disabled="isRunning"
                placeholder="e.g. Phnom Penh, Tokyo, Dallas, Smart..."
                class="flex-1 bg-on-input border border-on-border rounded-lg px-3 py-2 text-sm text-on-text focus:border-on-primary outline-none placeholder:text-on-subtle disabled:opacity-60"
              />
              <button
                type="submit"
                :disabled="isRunning || isLoadingServers || !serverSearch.trim()"
                class="px-3 py-2 bg-on-elevated hover:bg-on-hover border border-on-border rounded-lg text-xs font-bold text-on-text transition cursor-pointer disabled:opacity-50"
              >
                Find
              </button>
            </form>
          </div>

          <!-- Server Picker -->
          <div class="md:col-span-5">
            <div class="flex items-center justify-between mb-1">
              <label class="block text-[11px] font-bold uppercase text-on-subtle">
                Target Server ({{ servers.length }} found)
              </label>
              <button
                type="button"
                @click="pingVisibleServers"
                :disabled="isPingingServers || isRunning || servers.length === 0"
                class="text-[11px] font-bold text-on-primary-text hover:underline cursor-pointer disabled:opacity-50"
              >
                {{ isPingingServers ? 'Pinging...' : 'Measure Server Pings' }}
              </button>
            </div>
            <select
              v-model="selectedServerId"
              :disabled="isRunning || isLoadingServers"
              class="w-full bg-on-input border border-on-border rounded-lg px-3 py-2 text-sm text-on-text focus:border-on-primary outline-none disabled:opacity-60"
            >
              <option value="auto">⚡ Auto-Select Fastest Server in Region</option>
              <option v-for="s in servers" :key="s.id" :value="s.id">
                {{ s.sponsor }} — {{ s.name }}, {{ s.country }}{{ serverLatencies[s.id] !== undefined ? ` (${serverLatencies[s.id]} ms)` : '' }}
              </option>
            </select>
          </div>
        </div>
      </section>

      <!-- ===== HERO GAUGE + LIVE RESULTS ===== -->
      <section class="grid grid-cols-1 xl:grid-cols-12 gap-6">
        <!-- Left: Speedometer Gauge + Action -->
        <div class="xl:col-span-5 bg-on-surface border border-on-border rounded-2xl p-6 shadow-md flex flex-col items-center justify-between relative overflow-hidden">
          <div class="absolute inset-x-0 top-0 h-[2px] bg-gradient-to-r from-on-primary via-on-accent to-on-secondary opacity-80"></div>

          <div class="w-full flex items-center justify-between mb-2">
            <span class="text-xs font-bold uppercase tracking-wider text-on-subtle">Bandwidth Gauge</span>
            <span
              class="text-[11px] font-bold uppercase px-2.5 py-0.5 rounded-full"
              :class="phaseBadgeClass"
            >
              {{ phaseLabel }}
            </span>
          </div>

          <!-- Semi-Circular SVG Gauge -->
          <div class="relative w-full max-w-[320px] flex flex-col items-center my-2">
            <svg viewBox="0 0 260 155" class="w-full h-auto overflow-visible">
              <defs>
                <linearGradient id="speedGaugeGrad" x1="0%" y1="0%" x2="100%" y2="0%">
                  <stop offset="0%" :stop-color="activePhase === 'upload' ? '#8b5cf6' : '#38bdf8'" />
                  <stop offset="100%" :stop-color="activePhase === 'upload' ? '#ec4899' : '#10b981'" />
                </linearGradient>
              </defs>

              <!-- Background Track Arc -->
              <path
                d="M 25 135 A 105 105 0 0 1 235 135"
                fill="none"
                stroke="var(--theme-border)"
                stroke-width="16"
                stroke-linecap="round"
                opacity="0.45"
              />

              <!-- Active Progress Arc -->
              <path
                d="M 25 135 A 105 105 0 0 1 235 135"
                fill="none"
                stroke="url(#speedGaugeGrad)"
                stroke-width="16"
                stroke-linecap="round"
                :stroke-dasharray="arcLength"
                :stroke-dashoffset="arcDashOffset"
                class="transition-all duration-300 ease-out"
              />

              <!-- Scale Labels -->
              <text x="20" y="152" font-size="10" fill="var(--theme-text-subtle)" text-anchor="middle" font-weight="600">0</text>
              <text x="58" y="64" font-size="10" fill="var(--theme-text-subtle)" text-anchor="middle" font-weight="600">25</text>
              <text x="130" y="20" font-size="10" fill="var(--theme-text-subtle)" text-anchor="middle" font-weight="600">100</text>
              <text x="202" y="64" font-size="10" fill="var(--theme-text-subtle)" text-anchor="middle" font-weight="600">500</text>
              <text x="240" y="152" font-size="10" fill="var(--theme-text-subtle)" text-anchor="middle" font-weight="600">1G+</text>
            </svg>

            <!-- Center Numeric Readout -->
            <div class="absolute bottom-3 text-center">
              <p class="text-4xl sm:text-5xl font-extrabold tabular-nums text-on-text tracking-tight leading-none">
                {{ displayGaugeMbps.toFixed(1) }}
              </p>
              <p class="text-xs font-bold uppercase tracking-widest text-on-muted mt-1.5">
                Mbps {{ activePhase === 'upload' ? 'Upload' : activePhase === 'download' ? 'Download' : '' }}
              </p>
            </div>
          </div>

          <!-- Progress Bar -->
          <div class="w-full mt-2 mb-5">
            <div class="w-full h-2 rounded-full bg-on-elevated overflow-hidden border border-on-border-subtle">
              <div
                class="h-full rounded-full transition-all duration-300"
                :class="activePhase === 'upload' ? 'bg-on-secondary' : 'bg-on-primary'"
                :style="{ width: `${progressPct}%` }"
              ></div>
            </div>
            <div class="flex justify-between text-[11px] text-on-subtle mt-1">
              <span>{{ activeServerCaption }}</span>
              <span class="tabular-nums font-bold">{{ progressPct }}%</span>
            </div>
          </div>

          <!-- Start / Stop CTA -->
          <div class="w-full flex justify-center">
            <button
              v-if="!isRunning"
              type="button"
              @click="startSpeedTest"
              :disabled="isLoadingServers"
              class="w-full sm:w-auto min-w-[210px] px-7 py-3 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-xl font-bold text-base transition shadow-lg cursor-pointer disabled:opacity-50 flex items-center justify-center gap-2"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="currentColor" viewBox="0 0 24 24">
                <path d="M8 5v14l11-7z" />
              </svg>
              Start Speed Test
            </button>

            <button
              v-else
              type="button"
              @click="cancelSpeedTest"
              class="w-full sm:w-auto min-w-[210px] px-7 py-3 bg-red-500/15 hover:bg-red-500/25 text-red-500 border border-red-500/35 rounded-xl font-bold text-base transition cursor-pointer flex items-center justify-center gap-2"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="currentColor" viewBox="0 0 24 24">
                <path d="M6 6h12v12H6z" />
              </svg>
              Stop Test
            </button>
          </div>
        </div>

        <!-- Right: 4 KPI Result Cards + Live Throughput Curve -->
        <div class="xl:col-span-7 flex flex-col gap-5">
          <div class="grid grid-cols-2 md:grid-cols-4 gap-3">
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-wider text-on-subtle">Download</p>
              <p class="text-2xl font-extrabold tabular-nums text-on-primary-text mt-1">
                {{ formatSpeed(liveDownload) }}
              </p>
              <p class="text-[11px] text-on-subtle mt-0.5">{{ formatBytesMB(bytesDownloaded) }}</p>
            </div>

            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-wider text-on-subtle">Upload</p>
              <p class="text-2xl font-extrabold tabular-nums text-on-secondary-text mt-1">
                {{ formatSpeed(liveUpload) }}
              </p>
              <p class="text-[11px] text-on-subtle mt-0.5">{{ formatBytesMB(bytesUploaded) }}</p>
            </div>

            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-wider text-on-subtle">Ping</p>
              <p class="text-2xl font-extrabold tabular-nums text-on-accent-text mt-1">
                {{ livePing > 0 ? `${livePing.toFixed(1)}` : '—' }}
              </p>
              <p class="text-[11px] text-on-subtle mt-0.5">ms</p>
            </div>

            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-wider text-on-subtle">Jitter</p>
              <p class="text-2xl font-extrabold tabular-nums text-on-text mt-1">
                {{ livePing > 0 ? `${liveJitter.toFixed(1)}` : '—' }}
              </p>
              <p class="text-[11px] text-on-subtle mt-0.5">ms</p>
            </div>
          </div>

          <!-- Live Throughput Curve -->
          <div class="bg-on-surface border border-on-border rounded-2xl p-5 shadow-md flex-1 flex flex-col">
            <div class="flex items-center justify-between gap-2 mb-2">
              <h4 class="text-sm font-bold uppercase tracking-wider text-on-muted">Real-Time Throughput Curve</h4>
              <span class="text-xs text-on-subtle">{{ config.streams }} streams · {{ config.duration_sec }}s per phase</span>
            </div>
            <div class="flex-1 min-h-[210px]">
              <apexchart type="area" height="215" :options="liveCurveOptions" :series="liveCurveSeries" />
            </div>
          </div>
        </div>
      </section>

      <!-- ===== SPEED TEST HISTORY ===== -->
      <section class="bg-on-surface border border-on-border rounded-2xl overflow-hidden shadow-md">
        <div class="px-5 py-4 border-b border-on-border-subtle flex flex-wrap items-center justify-between gap-3">
          <div>
            <h4 class="text-sm font-bold uppercase tracking-wider text-on-muted">Speed Test History</h4>
            <p class="text-xs text-on-subtle mt-0.5">Compare your local vs overseas throughput over time.</p>
          </div>

          <div class="inline-flex bg-on-elevated p-1 rounded-lg border border-on-border-subtle gap-1">
            <button
              v-for="f in historyScopeOptions"
              :key="f.id"
              type="button"
              @click="historyScope = f.id"
              class="px-3 py-1 rounded-md text-xs font-bold transition cursor-pointer"
              :class="historyScope === f.id ? 'bg-on-primary text-on-primary-fg shadow-xs' : 'text-on-muted hover:text-on-text'"
            >
              {{ f.label }}
            </button>
          </div>
        </div>

        <!-- History Chart -->
        <div v-if="history.length >= 2" class="px-5 pt-4 pb-2 border-b border-on-border-subtle">
          <apexchart type="line" height="200" :options="historyChartOptions" :series="historyChartSeries" />
        </div>

        <div v-if="history.length === 0" class="px-5 py-10 text-center text-sm text-on-subtle">
          No speed tests recorded yet. Pick a local or overseas country above and click "Start Speed Test".
        </div>

        <div v-else class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead class="text-[11px] uppercase tracking-wider text-on-subtle bg-on-elevated">
              <tr>
                <th class="text-left px-5 py-2.5 font-bold">Date / Time</th>
                <th class="text-left px-4 py-2.5 font-bold">Server &amp; Location</th>
                <th class="text-center px-3 py-2.5 font-bold">Scope</th>
                <th class="text-right px-4 py-2.5 font-bold">Download</th>
                <th class="text-right px-4 py-2.5 font-bold">Upload</th>
                <th class="text-right px-4 py-2.5 font-bold hidden sm:table-cell">Ping / Jitter</th>
                <th v-if="canEdit" class="text-right px-5 py-2.5 font-bold"></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="h in history" :key="h.id" class="border-t border-on-border-subtle hover:bg-on-hover/50 transition">
                <td class="px-5 py-3 text-xs text-on-text tabular-nums whitespace-nowrap">{{ formatDateTime(h.timestamp) }}</td>
                <td class="px-4 py-3">
                  <p class="font-bold text-on-text">{{ h.sponsor }} <span class="font-normal text-on-muted">· {{ h.city }}</span></p>
                  <p class="text-xs text-on-subtle">{{ countryFlag(h.country_code) }} {{ h.country }}</p>
                </td>
                <td class="px-3 py-3 text-center">
                  <span
                    class="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full"
                    :class="h.is_local
                      ? 'bg-on-accent/15 text-on-accent-text border border-on-accent/35'
                      : 'bg-on-primary/12 text-on-primary-text border border-on-primary/30'"
                  >
                    {{ h.is_local ? 'Local' : 'Overseas' }}
                  </span>
                </td>
                <td class="px-4 py-3 text-right font-bold tabular-nums text-on-primary-text whitespace-nowrap">
                  {{ h.download_mbps.toFixed(1) }} Mbps
                </td>
                <td class="px-4 py-3 text-right font-bold tabular-nums text-on-secondary-text whitespace-nowrap">
                  {{ h.upload_mbps.toFixed(1) }} Mbps
                </td>
                <td class="px-4 py-3 text-right text-xs tabular-nums text-on-muted hidden sm:table-cell whitespace-nowrap">
                  {{ h.ping_ms.toFixed(1) }} ms / {{ h.jitter_ms.toFixed(1) }} ms
                </td>
                <td v-if="canEdit" class="px-5 py-3 text-right">
                  <button
                    type="button"
                    @click="deleteHistoryRow(h)"
                    class="p-1.5 rounded-lg text-on-subtle hover:text-red-500 hover:bg-red-500/10 transition cursor-pointer"
                    title="Delete entry"
                  >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                    </svg>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useTheme } from '../../composables/useTheme'
import { useDialog } from '../../composables/useDialog'
import { formatDateTime } from '../devices/status'

const { palette } = useTheme()
const dialog = useDialog()

const currentUserRole = ref('')
const canEdit = computed(() => currentUserRole.value && currentUserRole.value !== 'guest')

const config = ref({
  local_country_code: 'KH',
  local_country: 'Cambodia',
  local_flag: '🇰🇭',
  streams: 6,
  duration_sec: 8,
  countries: []
})

const selectedCountryCode = ref('KH')
const serverSearch = ref('')
const customSearchActive = ref(false)
const servers = ref([])
const selectedServerId = ref('auto')
const serverLatencies = ref({})
const isLoadingServers = ref(false)
const isPingingServers = ref(false)

// Active job state
const activeJobId = ref(null)
const isRunning = ref(false)
const activePhase = ref('idle') // idle | ping | download | upload | done | error | cancelled
const progressPct = ref(0)
const livePing = ref(0)
const liveJitter = ref(0)
const liveDownload = ref(0)
const liveUpload = ref(0)
const bytesDownloaded = ref(0)
const bytesUploaded = ref(0)
const activeServerInfo = ref(null)
const curvePoints = ref([])

// History
const historyScope = ref('all')
const history = ref([])

const POPULAR_CODES = ['HK', 'SG', 'TH', 'VN', 'JP', 'US', 'US-E', 'GB', 'DE', 'AU']
const SHORT_NAMES = {
  'US': 'US West',
  'US-E': 'US East',
  'GB': 'UK',
  'AE': 'UAE'
}

const quickOverseasCountries = computed(() => {
  return POPULAR_CODES
    .filter(code => code !== config.value.local_country_code)
    .map(code => {
      const c = config.value.countries.find(x => x.code === code)
      return c ? { ...c, shortName: SHORT_NAMES[c.code] || c.name } : null
    })
    .filter(Boolean)
})

const countriesByRegion = computed(() => {
  const map = {}
  for (const c of config.value.countries) {
    if (!map[c.region]) map[c.region] = []
    map[c.region].push(c)
  }
  return map
})

const historyScopeOptions = computed(() => [
  { id: 'all', label: 'All' },
  { id: 'local', label: `Local (${config.value.local_country})` },
  { id: 'overseas', label: 'Overseas' }
])

const countryFlag = (code) => {
  if (code === 'GL') return '☁️'
  const match = config.value.countries.find(c => c.code === code || c.code.startsWith(code))
  return match ? match.flag : '🌐'
}

// Semi-circle SVG arc length (radius 105 => pi * 105 ≈ 329.87)
const arcLength = 329.87
const displayGaugeMbps = computed(() => {
  if (activePhase.value === 'upload') return liveUpload.value
  if (activePhase.value === 'download') return liveDownload.value
  return liveDownload.value
})

// Logarithmic scale mapping 0..1000+ Mbps onto 0..1 so both 20 Mbps and 500 Mbps look crisp
const arcDashOffset = computed(() => {
  const v = Math.max(0, displayGaugeMbps.value)
  const frac = v <= 0 ? 0 : Math.min(1, Math.log10(v + 1) / Math.log10(1001))
  return arcLength * (1 - frac)
})

const phaseLabel = computed(() => ({
  idle: 'Ready',
  ping: 'Testing Ping...',
  download: 'Downloading...',
  upload: 'Uploading...',
  done: 'Completed',
  error: 'Failed',
  cancelled: 'Stopped'
}[activePhase.value] || 'Ready'))

const phaseBadgeClass = computed(() => {
  if (activePhase.value === 'download') return 'bg-on-primary text-on-primary-fg animate-pulse'
  if (activePhase.value === 'upload') return 'bg-on-secondary text-on-secondary-fg animate-pulse'
  if (activePhase.value === 'ping') return 'bg-amber-500 text-slate-950 animate-pulse'
  if (activePhase.value === 'done') return 'bg-on-accent text-on-accent-fg'
  if (activePhase.value === 'error') return 'bg-red-500 text-white'
  return 'bg-on-elevated text-on-muted border border-on-border'
})

const activeServerCaption = computed(() => {
  if (activeServerInfo.value) {
    return `${activeServerInfo.value.sponsor} · ${activeServerInfo.value.name}, ${activeServerInfo.value.country}`
  }
  const chosen = servers.value.find(s => s.id === selectedServerId.value)
  if (chosen) return `${chosen.sponsor} · ${chosen.name}, ${chosen.country}`
  const c = config.value.countries.find(x => x.code === selectedCountryCode.value)
  if (selectedCountryCode.value === 'GL') return 'Cloudflare Global Edge'
  return c ? `Auto-select fastest server in ${c.name}` : 'Select a server'
})

const formatSpeed = (v) => (v > 0 ? `${v.toFixed(1)}` : '—')
const formatBytesMB = (b) => (b > 0 ? `${(b / (1024 * 1024)).toFixed(1)} MB` : 'Mbps')

// --- Live Throughput Chart ---
const liveCurveSeries = computed(() => {
  const dl = curvePoints.value.filter(p => p.phase === 'download').map((p, i) => [p.t || i * 0.25, p.mbps])
  const ul = curvePoints.value.filter(p => p.phase === 'upload').map((p, i) => [p.t || i * 0.25, p.mbps])
  return [
    { name: 'Download (Mbps)', data: dl },
    { name: 'Upload (Mbps)', data: ul }
  ]
})

const liveCurveOptions = computed(() => ({
  chart: {
    id: 'speedtest-live',
    fontFamily: 'Inter, sans-serif',
    background: 'transparent',
    toolbar: { show: false },
    zoom: { enabled: false },
    animations: { enabled: false }
  },
  colors: [palette.value.chartDownload, palette.value.chartUpload],
  theme: { mode: palette.value.mode },
  stroke: { curve: 'smooth', width: 2.2 },
  fill: { type: 'gradient', gradient: { shadeIntensity: 1, opacityFrom: 0.35, opacityTo: 0.04, stops: [0, 100] } },
  dataLabels: { enabled: false },
  legend: { position: 'top', horizontalAlign: 'left', labels: { colors: palette.value.axisLabel } },
  grid: { borderColor: palette.value.gridBorder, strokeDashArray: 4 },
  noData: { text: 'Click "Start Speed Test" to stream live throughput', style: { color: palette.value.axisLabel } },
  xaxis: {
    type: 'numeric',
    labels: { style: { colors: palette.value.axisLabel }, formatter: (v) => `${Number(v).toFixed(0)}s` }
  },
  yaxis: {
    min: 0,
    labels: { style: { colors: palette.value.axisLabel }, formatter: (v) => `${Math.round(v)} Mbps` }
  },
  tooltip: { y: { formatter: (v) => `${Number(v).toFixed(1)} Mbps` } }
}))

// --- History Chart ---
const historyChartSeries = computed(() => {
  const ordered = [...history.value].reverse()
  return [
    { name: 'Download (Mbps)', data: ordered.map(h => [new Date(h.timestamp).getTime(), Number(h.download_mbps.toFixed(1))]) },
    { name: 'Upload (Mbps)', data: ordered.map(h => [new Date(h.timestamp).getTime(), Number(h.upload_mbps.toFixed(1))]) }
  ]
})

const historyChartOptions = computed(() => ({
  chart: {
    id: 'speedtest-history',
    fontFamily: 'Inter, sans-serif',
    background: 'transparent',
    toolbar: { show: false },
    zoom: { enabled: false },
    animations: { enabled: false }
  },
  colors: [palette.value.chartDownload, palette.value.chartUpload],
  theme: { mode: palette.value.mode },
  stroke: { curve: 'smooth', width: 2.2 },
  markers: { size: 3.5 },
  dataLabels: { enabled: false },
  legend: { position: 'top', horizontalAlign: 'left', labels: { colors: palette.value.axisLabel } },
  grid: { borderColor: palette.value.gridBorder, strokeDashArray: 4 },
  xaxis: {
    type: 'datetime',
    labels: { datetimeUTC: false, style: { colors: palette.value.axisLabel } }
  },
  yaxis: {
    min: 0,
    labels: { style: { colors: palette.value.axisLabel }, formatter: (v) => `${Math.round(v)} Mbps` }
  },
  tooltip: { x: { format: 'dd MMM HH:mm' }, y: { formatter: (v) => `${Number(v).toFixed(1)} Mbps` } }
}))

// --- API Actions ---
const fetchConfig = async () => {
  try {
    const res = await fetch('/api/speedtest/config')
    if (res.ok) {
      const data = await res.json()
      config.value = data
      selectedCountryCode.value = data.local_country_code || 'KH'
    }
  } catch (e) {
    console.error('Failed loading speedtest config', e)
  }
}

const fetchServers = async (params = {}) => {
  isLoadingServers.value = true
  serverLatencies.value = {}
  try {
    const qs = new URLSearchParams()
    if (params.search) qs.set('search', params.search)
    else qs.set('country_code', params.country_code || selectedCountryCode.value)
    const res = await fetch(`/api/speedtest/servers?${qs.toString()}`)
    const data = await res.json()
    servers.value = Array.isArray(data) ? data : []
    selectedServerId.value = servers.value.length === 1 ? servers.value[0].id : 'auto'
  } catch (e) {
    console.error('Failed loading servers', e)
    servers.value = []
  } finally {
    isLoadingServers.value = false
  }
}

const selectCountry = (code) => {
  selectedCountryCode.value = code
  customSearchActive.value = false
  serverSearch.value = ''
  fetchServers({ country_code: code })
}

const onCountryDropdownChange = () => {
  customSearchActive.value = false
  serverSearch.value = ''
  fetchServers({ country_code: selectedCountryCode.value })
}

const searchCustomServers = () => {
  const q = serverSearch.value.trim()
  if (!q) return
  customSearchActive.value = true
  fetchServers({ search: q })
}

const pingVisibleServers = async () => {
  if (!servers.value.length) return
  isPingingServers.value = true
  try {
    const res = await fetch('/api/speedtest/ping-servers', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ servers: servers.value.slice(0, 8) })
    })
    const data = await res.json().catch(() => ({}))
    if (res.ok && data.latencies) {
      serverLatencies.value = data.latencies
    }
  } catch (e) {
    dialog.toast.error('Ping failed', 'Could not measure server latencies.')
  } finally {
    isPingingServers.value = false
  }
}

const fetchHistory = async () => {
  try {
    const res = await fetch(`/api/speedtest/history?scope=${historyScope.value}&limit=50`)
    const data = await res.json()
    if (Array.isArray(data)) history.value = data
  } catch (e) {
    console.error('Failed loading history', e)
  }
}

let pollTimer = null
const stopPolling = () => {
  if (pollTimer) { clearInterval(pollTimer); pollTimer = null }
}

const startSpeedTest = async () => {
  isRunning.value = true
  activePhase.value = 'ping'
  progressPct.value = 3
  livePing.value = 0
  liveJitter.value = 0
  liveDownload.value = 0
  liveUpload.value = 0
  bytesDownloaded.value = 0
  bytesUploaded.value = 0
  curvePoints.value = []

  const chosenServer = selectedServerId.value === 'auto'
    ? null
    : servers.value.find(s => s.id === selectedServerId.value) || null

  const isLocal = chosenServer
    ? (chosenServer.country_code === config.value.local_country_code)
    : (!customSearchActive.value && selectedCountryCode.value === config.value.local_country_code)

  try {
    const res = await fetch('/api/speedtest/run', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        server: chosenServer,
        country_code: selectedCountryCode.value,
        is_local: isLocal
      })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok || !data.job_id) {
      isRunning.value = false
      activePhase.value = 'error'
      dialog.toast.error('Speed test failed', data.error || 'Could not start speed test.')
      return
    }
    activeJobId.value = data.job_id
    activeServerInfo.value = data.server || chosenServer

    stopPolling()
    pollTimer = setInterval(pollJobStatus, 300)
  } catch (e) {
    isRunning.value = false
    activePhase.value = 'error'
    dialog.toast.error('Network error', 'Could not start speed test.')
  }
}

const pollJobStatus = async () => {
  if (!activeJobId.value) return
  try {
    const res = await fetch(`/api/speedtest/status/${activeJobId.value}`)
    if (!res.ok) return
    const st = await res.json()
    activePhase.value = st.phase
    progressPct.value = st.progress_pct || 0
    if (st.server && st.server.sponsor) activeServerInfo.value = st.server
    if (st.ping_ms > 0) livePing.value = st.ping_ms
    if (st.jitter_ms >= 0) liveJitter.value = st.jitter_ms
    liveDownload.value = st.download_mbps > 0 ? st.download_mbps : (st.live_download_mbps || 0)
    liveUpload.value = st.upload_mbps > 0 ? st.upload_mbps : (st.live_upload_mbps || 0)
    bytesDownloaded.value = st.bytes_downloaded || 0
    bytesUploaded.value = st.bytes_uploaded || 0
    if (Array.isArray(st.curve)) curvePoints.value = st.curve

    if (st.done) {
      stopPolling()
      isRunning.value = false
      if (st.phase === 'done') {
        dialog.toast.success(
          'Speed test completed',
          `Down ${st.download_mbps.toFixed(1)} Mbps · Up ${st.upload_mbps.toFixed(1)} Mbps · Ping ${st.ping_ms.toFixed(1)} ms`
        )
        fetchHistory()
      } else if (st.phase === 'error') {
        dialog.toast.error('Speed test failed', st.error || 'Server unreachable.')
      }
    }
  } catch (e) { /* keep polling */ }
}

const cancelSpeedTest = async () => {
  if (!activeJobId.value) return
  stopPolling()
  try {
    await fetch(`/api/speedtest/cancel/${activeJobId.value}`, { method: 'POST' })
  } catch (e) { /* ignore */ }
  isRunning.value = false
  activePhase.value = 'cancelled'
  dialog.toast.info('Speed test stopped', 'The active test was cancelled.')
}

const deleteHistoryRow = async (row) => {
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: 'Delete speed test entry?',
    message: `Remove the ${row.download_mbps.toFixed(1)} Mbps / ${row.upload_mbps.toFixed(1)} Mbps test to ${row.sponsor} (${row.country})?`,
    confirmText: 'Delete',
    cancelText: 'Cancel'
  })
  if (!confirmed) return
  try {
    const res = await fetch(`/api/speedtest/history/${row.id}`, { method: 'DELETE' })
    if (res.ok) {
      fetchHistory()
      dialog.toast.success('Deleted', 'Speed test entry removed.')
    }
  } catch (e) {
    dialog.toast.error('Error', 'Could not delete entry.')
  }
}

watch(historyScope, fetchHistory)

onMounted(async () => {
  try {
    const res = await fetch('/api/auth/check')
    const data = await res.json()
    currentUserRole.value = data.role || ''
  } catch (e) { /* ignore */ }

  await fetchConfig()
  await Promise.all([
    fetchServers({ country_code: config.value.local_country_code }),
    fetchHistory()
  ])
})

onUnmounted(stopPolling)
</script>
