<template>
  <main class="flex-1 min-w-0 p-4 md:p-6">
    <div class="w-full max-w-[1600px] mx-auto space-y-4 min-w-0">
      <!-- Recording Paused Banner -->
      <div
        v-if="loaded && status.recording_enabled === false"
        class="bg-amber-500/10 border border-amber-500/30 rounded-xl px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-sm"
      >
        <div class="flex items-center gap-2.5 text-amber-500 font-semibold">
          <span class="w-2 h-2 rounded-full bg-amber-500"></span>
          <span>Log recording is currently disabled. Existing logs remain searchable below.</span>
        </div>
        <router-link
          to="/logs/settings"
          class="px-3 py-1 rounded-lg bg-amber-500/20 hover:bg-amber-500/30 text-amber-500 text-xs font-bold transition"
        >
          Enable in Settings &rarr;
        </router-link>
      </div>

      <!-- SEARCH & FILTER BAR -->
      <div class="bg-on-surface border border-on-border rounded-2xl p-4 shadow-xs space-y-3 overflow-hidden">
        <!-- Row 1: Search, IP Audit, Primary Actions (strictly responsive grid, never overflows) -->
        <div class="grid grid-cols-1 md:grid-cols-12 gap-2.5 items-center">
          <div class="relative md:col-span-12 xl:col-span-5 min-w-0">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-on-subtle absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
            <input
              v-model="filters.q"
              @keydown.enter="runSearch(1)"
              type="text"
              placeholder="Search logs, domains, users, MAC, policy..."
              class="w-full min-w-0 pl-9 pr-3 py-2 bg-on-input border border-on-border rounded-lg text-sm text-on-text placeholder:text-on-subtle focus:outline-none focus:border-on-primary transition"
            />
          </div>

          <div class="relative md:col-span-5 xl:col-span-3 min-w-0">
            <span class="text-[10px] font-bold uppercase tracking-wider text-on-primary-text absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none">IP</span>
            <input
              v-model="filters.ip"
              @keydown.enter="runSearch(1)"
              type="text"
              placeholder="Filter Src / Dst IP..."
              class="w-full min-w-0 pl-9 pr-3 py-2 bg-on-input border border-on-border rounded-lg text-sm font-mono text-on-text placeholder:text-on-subtle placeholder:font-sans focus:outline-none focus:border-on-primary transition"
            />
          </div>

          <div class="md:col-span-7 xl:col-span-4 grid grid-cols-2 sm:flex sm:flex-wrap items-center md:justify-end gap-2 min-w-0">
            <button
              type="button"
              @click="runSearch(1)"
              :disabled="isLoading"
              class="px-3.5 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg text-xs sm:text-sm font-bold transition cursor-pointer disabled:opacity-50 whitespace-nowrap"
            >
              {{ isLoading ? 'Searching...' : 'Search' }}
            </button>
            <button
              type="button"
              @click="resetFilters"
              class="px-3 py-2 bg-on-elevated hover:bg-on-hover border border-on-border text-on-muted hover:text-on-text rounded-lg text-xs sm:text-sm font-semibold transition cursor-pointer whitespace-nowrap"
            >
              Reset
            </button>
            <button
              type="button"
              @click="toggleLiveTail"
              class="px-3 py-2 rounded-lg text-xs sm:text-sm font-bold border transition flex items-center justify-center gap-1.5 cursor-pointer whitespace-nowrap"
              :class="liveTailEnabled
                ? 'bg-emerald-500/15 text-emerald-500 border-emerald-500/40 hover:bg-emerald-500/25'
                : 'bg-on-elevated hover:bg-on-hover text-on-text border-on-border'"
              title="Stream new logs live via Redis"
            >
              <span class="w-2 h-2 rounded-full shrink-0" :class="liveTailEnabled ? 'bg-emerald-500 animate-ping' : 'bg-on-subtle'"></span>
              <span>{{ liveTailEnabled ? 'Live On' : 'Live' }}</span>
            </button>
            <button
              type="button"
              @click="exportCSV"
              :disabled="isExporting"
              class="px-3 py-2 bg-on-elevated hover:bg-on-hover border border-on-border text-on-muted hover:text-on-text rounded-lg text-xs sm:text-sm font-semibold transition cursor-pointer disabled:opacity-50 whitespace-nowrap"
              title="Export filtered logs to CSV"
            >
              {{ isExporting ? '...' : 'CSV' }}
            </button>
          </div>
        </div>

        <!-- Row 2: Compact Filter Dropdowns -->
        <div class="grid grid-cols-2 md:grid-cols-3 xl:grid-cols-6 gap-2.5">
          <select v-model="filters.source_id" @change="runSearch(1)" class="w-full min-w-0 bg-on-input border border-on-border rounded-lg px-2.5 py-1.5 text-xs text-on-text focus:border-on-primary outline-none">
            <option value="">All Sources</option>
            <option v-for="s in sources" :key="s.id" :value="String(s.id)">{{ s.name }}</option>
          </select>

          <select v-model="filters.vendor" @change="runSearch(1)" class="w-full min-w-0 bg-on-input border border-on-border rounded-lg px-2.5 py-1.5 text-xs text-on-text focus:border-on-primary outline-none">
            <option value="all">All Vendors</option>
            <option value="mikrotik">MikroTik</option>
            <option value="fortigate">FortiGate</option>
            <option value="unifi_os">UniFi OS / Cloud Key</option>
            <option value="unifi_docker">UniFi Docker Controller</option>
            <option value="generic">Other Syslog</option>
          </select>

          <select v-model="filters.severity" @change="runSearch(1)" class="w-full min-w-0 bg-on-input border border-on-border rounded-lg px-2.5 py-1.5 text-xs text-on-text focus:border-on-primary outline-none">
            <option value="all">All Severities</option>
            <option value="high">Errors &amp; Critical</option>
            <option value="warn_plus">Warning &amp; Higher</option>
            <option value="alert">Alert</option>
            <option value="error">Error</option>
            <option value="warning">Warning</option>
            <option value="notice">Notice</option>
            <option value="info">Info</option>
          </select>

          <select v-model="filters.category" @change="runSearch(1)" class="w-full min-w-0 bg-on-input border border-on-border rounded-lg px-2.5 py-1.5 text-xs text-on-text focus:border-on-primary outline-none">
            <option value="all">All Categories</option>
            <option value="firewall">Firewall</option>
            <option value="traffic">Traffic</option>
            <option value="utm">UTM / WebFilter</option>
            <option value="dhcp">DHCP</option>
            <option value="wireless">Wireless / Wi-Fi</option>
            <option value="auth">Auth / Login</option>
            <option value="dns">DNS</option>
            <option value="vpn">VPN</option>
            <option value="system">System</option>
          </select>

          <select v-model="filters.action" @change="runSearch(1)" class="w-full min-w-0 bg-on-input border border-on-border rounded-lg px-2.5 py-1.5 text-xs text-on-text focus:border-on-primary outline-none">
            <option value="all">All Actions</option>
            <option value="blocked_any">Blocked / Dropped / Denied</option>
            <option value="allow">Allow</option>
            <option value="deny">Deny</option>
            <option value="drop">Drop</option>
            <option value="blocked">Blocked</option>
            <option value="login">Login</option>
            <option value="login_failed">Login Failed</option>
            <option value="connected">Connected</option>
            <option value="disconnected">Disconnected</option>
            <option value="assigned">DHCP Assigned</option>
          </select>

          <select v-model="filters.duration" @change="onDurationChange" class="w-full min-w-0 bg-on-input border border-on-border rounded-lg px-2.5 py-1.5 text-xs text-on-text focus:border-on-primary outline-none">
            <option value="15m">Last 15 Min</option>
            <option value="1h">Last 1 Hour</option>
            <option value="6h">Last 6 Hours</option>
            <option value="24h">Last 24 Hours</option>
            <option value="7d">Last 7 Days</option>
            <option value="30d">Last 30 Days</option>
            <option value="all">All Time</option>
            <option value="custom">Custom Range...</option>
          </select>
        </div>

        <!-- Custom Range Picker -->
        <div v-if="filters.duration === 'custom'" class="flex flex-wrap items-center gap-3 pt-2 border-t border-on-border-subtle">
          <div class="flex items-center gap-2">
            <label class="text-xs font-semibold text-on-muted">From</label>
            <input v-model="filters.start" type="datetime-local" class="bg-on-input border border-on-border rounded-lg px-2.5 py-1 text-xs text-on-text" />
          </div>
          <div class="flex items-center gap-2">
            <label class="text-xs font-semibold text-on-muted">To</label>
            <input v-model="filters.end" type="datetime-local" class="bg-on-input border border-on-border rounded-lg px-2.5 py-1 text-xs text-on-text" />
          </div>
          <button type="button" @click="runSearch(1)" class="px-3 py-1 bg-on-primary text-on-primary-fg rounded-lg text-xs font-bold cursor-pointer">
            Apply Range
          </button>
        </div>
      </div>

      <!-- LOGS TABLE -->
      <div class="bg-on-surface border border-on-border rounded-2xl shadow-xs overflow-hidden min-w-0">
        <!-- Table Header Strip -->
        <div class="px-4 py-3 border-b border-on-border-subtle flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2.5 text-xs">
            <span class="font-bold text-sm text-on-text">Router Logs</span>
            <span class="text-on-muted font-mono">
              {{ total.toLocaleString() }} {{ total === 1 ? 'record' : 'records' }}
            </span>
            <span
              class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full font-mono text-[11px] border"
              :class="status.recording_enabled !== false && status.udp_listening
                ? 'bg-emerald-500/10 text-emerald-500 border-emerald-500/30'
                : 'bg-on-elevated text-on-subtle border-on-border'"
            >
              <span class="w-1.5 h-1.5 rounded-full" :class="status.recording_enabled !== false && status.udp_listening ? 'bg-emerald-500' : 'bg-on-subtle'"></span>
              {{ status.recording_enabled === false ? 'Recording Off' : `Syslog :${status.syslog_port || 5514}` }}
            </span>
            <span v-if="filters.ip" class="inline-flex items-center gap-1.5 font-mono px-2.5 py-0.5 rounded-full bg-on-primary/15 text-on-primary-text border border-on-primary/30">
              IP: {{ filters.ip }}
              <button type="button" @click="filters.ip = ''; runSearch(1)" class="hover:text-on-text cursor-pointer">&times;</button>
            </span>
          </div>

          <div class="flex items-center gap-2">
            <button
              v-if="currentUserRole !== 'guest'"
              type="button"
              @click="sendSample('mikrotik')"
              class="text-xs px-2.5 py-1 rounded-lg bg-on-elevated hover:bg-on-hover border border-on-border text-on-muted hover:text-on-text transition cursor-pointer"
              title="Send a test log entry through the collector"
            >
              + Test Log
            </button>
            <button
              type="button"
              @click="runSearch(page)"
              class="text-xs px-2.5 py-1 rounded-lg bg-on-elevated hover:bg-on-hover border border-on-border text-on-muted hover:text-on-text transition cursor-pointer"
            >
              Refresh
            </button>
          </div>
        </div>

        <!-- Empty State -->
        <div v-if="!isLoading && logs.length === 0" class="py-14 px-6 text-center space-y-3">
          <p class="text-base font-bold text-on-text">No router logs found</p>
          <p class="text-sm text-on-muted max-w-md mx-auto">
            {{ hasActiveFilters
              ? 'No logs match your current search or filters.'
              : `Send Syslog from MikroTik, FortiGate, or UniFi to port ${status.syslog_port || 5514}, or add a UniFi Controller in Settings.` }}
          </p>
          <div class="flex flex-wrap items-center justify-center gap-2 pt-2">
            <button
              v-if="hasActiveFilters"
              type="button"
              @click="resetFilters"
              class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg text-sm font-bold hover:opacity-90 transition cursor-pointer"
            >
              Clear Filters
            </button>
            <router-link
              v-else
              to="/logs/settings"
              class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg text-sm font-bold hover:opacity-90 transition"
            >
              Configure Log Sources &rarr;
            </router-link>
          </div>
        </div>

        <!-- Log Rows -->
        <div v-else class="overflow-x-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead class="bg-on-elevated text-[11px] uppercase tracking-wider text-on-subtle border-b border-on-border">
              <tr>
                <th class="px-4 py-2.5 whitespace-nowrap">Time</th>
                <th class="px-3 py-2.5 whitespace-nowrap">Level</th>
                <th class="px-3 py-2.5 whitespace-nowrap">Source</th>
                <th class="px-3 py-2.5 whitespace-nowrap">Action</th>
                <th class="px-3 py-2.5 whitespace-nowrap">Source &rarr; Destination</th>
                <th class="px-3 py-2.5 whitespace-nowrap">User / Domain</th>
                <th class="px-4 py-2.5">Message</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-on-border-subtle">
              <tr
                v-for="(row, idx) in logs"
                :key="row.id || `${row.timestamp}-${idx}`"
                @click="selectedLog = row"
                class="hover:bg-on-hover/65 transition-colors cursor-pointer align-top"
              >
                <td class="px-4 py-2.5 font-mono text-[11px] text-on-muted whitespace-nowrap" :title="row.timestamp">
                  {{ formatLocalTime(row.timestamp) }}
                </td>
                <td class="px-3 py-2.5 whitespace-nowrap">
                  <span class="px-2 py-0.5 rounded text-[10px] font-bold uppercase border" :class="severityBadgeClass(row.severity)">
                    {{ row.severity }}
                  </span>
                </td>
                <td class="px-3 py-2.5 whitespace-nowrap">
                  <div class="font-semibold text-on-text leading-tight">{{ row.source_name || row.source_ip || 'Unknown' }}</div>
                  <div class="text-[10px] text-on-subtle mt-0.5">{{ vendorLabel(row.vendor) }}</div>
                </td>
                <td class="px-3 py-2.5 whitespace-nowrap">
                  <div class="flex items-center gap-1.5">
                    <span class="px-1.5 py-0.5 rounded bg-on-elevated border border-on-border text-[10px] font-semibold uppercase text-on-muted">
                      {{ row.category || 'system' }}
                    </span>
                    <span v-if="row.action" class="px-1.5 py-0.5 rounded text-[10px] font-bold uppercase border" :class="actionBadgeClass(row.action)">
                      {{ row.action }}
                    </span>
                  </div>
                </td>
                <td class="px-3 py-2.5 font-mono text-[11px] whitespace-nowrap">
                  <div v-if="row.src_ip || row.dst_ip" class="flex items-center gap-1">
                    <button
                      v-if="row.src_ip"
                      type="button"
                      @click.stop="auditIP(row.src_ip)"
                      class="text-on-primary-text hover:underline cursor-pointer"
                      title="Filter by this source IP"
                    >
                      {{ row.src_ip }}<span v-if="row.src_port" class="text-on-subtle">:{{ row.src_port }}</span>
                    </button>
                    <span v-if="row.src_ip && row.dst_ip" class="text-on-subtle">&rarr;</span>
                    <button
                      v-if="row.dst_ip"
                      type="button"
                      @click.stop="auditIP(row.dst_ip)"
                      class="text-on-text hover:text-on-primary-text hover:underline cursor-pointer"
                      title="Filter by this destination IP"
                    >
                      {{ row.dst_ip }}<span v-if="row.dst_port" class="text-on-subtle">:{{ row.dst_port }}</span>
                    </button>
                  </div>
                  <span v-else class="text-on-subtle">&mdash;</span>
                </td>
                <td class="px-3 py-2.5 whitespace-nowrap max-w-[190px] truncate">
                  <div v-if="row.username" class="text-on-text font-semibold truncate">{{ row.username }}</div>
                  <div v-if="row.hostname" class="text-on-secondary-text font-mono text-[11px] truncate" :title="row.hostname">{{ row.hostname }}</div>
                  <div v-if="row.mac_address && !row.username && !row.hostname" class="text-on-subtle font-mono text-[11px]">{{ row.mac_address }}</div>
                  <span v-if="!row.username && !row.hostname && !row.mac_address" class="text-on-subtle">&mdash;</span>
                </td>
                <td class="px-4 py-2.5 text-on-text max-w-[440px]">
                  <p class="line-clamp-2 break-words font-mono text-[11px] leading-relaxed">{{ row.message }}</p>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div v-if="total > limit" class="px-4 py-3 border-t border-on-border-subtle flex items-center justify-between text-xs text-on-muted">
          <span>Page {{ page }} of {{ totalPages }} ({{ total.toLocaleString() }} total)</span>
          <div class="flex items-center gap-2">
            <button
              type="button"
              :disabled="page <= 1"
              @click="runSearch(page - 1)"
              class="px-3 py-1 rounded-lg bg-on-elevated border border-on-border text-on-text hover:bg-on-hover disabled:opacity-40 cursor-pointer"
            >
              Previous
            </button>
            <button
              type="button"
              :disabled="page >= totalPages"
              @click="runSearch(page + 1)"
              class="px-3 py-1 rounded-lg bg-on-elevated border border-on-border text-on-text hover:bg-on-hover disabled:opacity-40 cursor-pointer"
            >
              Next
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- LOG DETAIL INSPECTOR MODAL -->
    <AppModal
      :open="!!selectedLog"
      title="Log Details"
      :subtitle="selectedLog ? `${selectedLog.source_name || selectedLog.source_ip} · ${vendorLabel(selectedLog.vendor)} · ${formatLocalTime(selectedLog.timestamp)}` : ''"
      size="lg"
      @close="selectedLog = null"
    >
      <template v-if="selectedLog" #title-badge>
        <span class="px-2 py-0.5 rounded text-[10px] font-bold uppercase border" :class="severityBadgeClass(selectedLog.severity)">
          {{ selectedLog.severity }}
        </span>
        <span v-if="selectedLog.action" class="px-2 py-0.5 rounded text-[10px] font-bold uppercase border" :class="actionBadgeClass(selectedLog.action)">
          {{ selectedLog.action }}
        </span>
      </template>

      <div v-if="selectedLog" class="space-y-4 text-sm">
        <div class="grid grid-cols-2 sm:grid-cols-3 gap-3">
          <div class="bg-on-elevated border border-on-border rounded-lg p-3">
            <div class="text-[10px] font-bold uppercase text-on-subtle">Timestamp (UTC)</div>
            <div class="font-mono text-xs text-on-text mt-0.5">{{ selectedLog.timestamp }}</div>
          </div>
          <div class="bg-on-elevated border border-on-border rounded-lg p-3">
            <div class="text-[10px] font-bold uppercase text-on-subtle">Source / Ingest</div>
            <div class="font-mono text-xs text-on-text mt-0.5">{{ selectedLog.source_ip || '—' }} ({{ selectedLog.protocol_ingest }})</div>
          </div>
          <div class="bg-on-elevated border border-on-border rounded-lg p-3">
            <div class="text-[10px] font-bold uppercase text-on-subtle">Category / Protocol</div>
            <div class="text-xs text-on-text mt-0.5">{{ selectedLog.category }} <span v-if="selectedLog.net_proto" class="text-on-muted font-mono">· {{ selectedLog.net_proto }}</span></div>
          </div>
          <div class="bg-on-elevated border border-on-border rounded-lg p-3">
            <div class="text-[10px] font-bold uppercase text-on-subtle">Source IP</div>
            <div class="font-mono text-xs text-on-primary-text mt-0.5">{{ selectedLog.src_ip || '—' }}<span v-if="selectedLog.src_port">:{{ selectedLog.src_port }}</span></div>
          </div>
          <div class="bg-on-elevated border border-on-border rounded-lg p-3">
            <div class="text-[10px] font-bold uppercase text-on-subtle">Destination IP</div>
            <div class="font-mono text-xs text-on-text mt-0.5">{{ selectedLog.dst_ip || '—' }}<span v-if="selectedLog.dst_port">:{{ selectedLog.dst_port }}</span></div>
          </div>
          <div class="bg-on-elevated border border-on-border rounded-lg p-3">
            <div class="text-[10px] font-bold uppercase text-on-subtle">MAC / User</div>
            <div class="font-mono text-xs text-on-text mt-0.5 truncate">{{ selectedLog.username || selectedLog.mac_address || '—' }}</div>
          </div>
          <div v-if="selectedLog.hostname" class="bg-on-elevated border border-on-border rounded-lg p-3 sm:col-span-3">
            <div class="text-[10px] font-bold uppercase text-on-subtle">Domain / Hostname / URL</div>
            <div class="font-mono text-xs text-on-secondary-text mt-0.5 break-all">{{ selectedLog.hostname }}</div>
          </div>
        </div>

        <div>
          <div class="text-xs font-bold uppercase text-on-muted mb-1.5">Message</div>
          <div class="bg-on-elevated border border-on-border rounded-lg p-3 font-mono text-xs text-on-text break-words">
            {{ selectedLog.message }}
          </div>
        </div>

        <div>
          <div class="text-xs font-bold uppercase text-on-muted mb-1.5">Raw Log Payload</div>
          <pre class="bg-on-input border border-on-border rounded-lg p-3 font-mono text-[11px] text-on-muted whitespace-pre-wrap break-all max-h-44 overflow-y-auto">{{ selectedLog.raw_message }}</pre>
        </div>
      </div>

      <template v-if="selectedLog" #footer>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <button
              v-if="selectedLog.src_ip"
              type="button"
              @click="auditIP(selectedLog.src_ip); selectedLog = null"
              class="px-3.5 py-2 bg-on-primary text-on-primary-fg rounded-lg text-xs font-bold hover:opacity-90 transition cursor-pointer"
            >
              Filter IP {{ selectedLog.src_ip }}
            </button>
            <button
              type="button"
              @click="copyRaw(selectedLog.raw_message)"
              class="px-3.5 py-2 bg-on-elevated hover:bg-on-hover border border-on-border text-on-text rounded-lg text-xs font-semibold transition cursor-pointer"
            >
              Copy Raw
            </button>
          </div>
          <button
            type="button"
            @click="selectedLog = null"
            class="px-4 py-2 bg-on-elevated hover:bg-on-hover border border-on-border text-on-text rounded-lg text-xs font-semibold transition cursor-pointer"
          >
            Close
          </button>
        </div>
      </template>
    </AppModal>
  </main>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import AppModal from '../../components/AppModal.vue'
import { useDialog } from '../../composables/useDialog'

const dialog = useDialog()

const loaded = ref(false)
const currentUserRole = ref('')
const status = ref({})
const sources = ref([])
const logs = ref([])
const total = ref(0)
const page = ref(1)
const limit = ref(100)
const isLoading = ref(false)
const isExporting = ref(false)
const selectedLog = ref(null)

const liveTailEnabled = ref(false)
let eventSource = null

const filters = ref({
  q: '',
  ip: '',
  source_id: '',
  vendor: 'all',
  severity: 'all',
  category: 'all',
  action: 'all',
  duration: '24h',
  start: '',
  end: ''
})

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / limit.value)))

const hasActiveFilters = computed(() =>
  Boolean(
    filters.value.q.trim() ||
    filters.value.ip.trim() ||
    filters.value.source_id ||
    filters.value.vendor !== 'all' ||
    filters.value.severity !== 'all' ||
    filters.value.category !== 'all' ||
    filters.value.action !== 'all'
  )
)

const authHeaders = () => ({
  Authorization: `Bearer ${localStorage.getItem('opennetwork_token') || ''}`,
  'Content-Type': 'application/json'
})

const buildQueryParams = (pageNum = 1) => {
  const params = new URLSearchParams()
  if (filters.value.q.trim()) params.set('q', filters.value.q.trim())
  if (filters.value.ip.trim()) params.set('ip', filters.value.ip.trim())
  if (filters.value.source_id) params.set('source_id', filters.value.source_id)
  if (filters.value.vendor !== 'all') params.set('vendor', filters.value.vendor)
  if (filters.value.severity !== 'all') params.set('severity', filters.value.severity)
  if (filters.value.category !== 'all') params.set('category', filters.value.category)
  if (filters.value.action !== 'all') params.set('action', filters.value.action)
  params.set('duration', filters.value.duration)
  if (filters.value.duration === 'custom') {
    if (filters.value.start) params.set('start', new Date(filters.value.start).toISOString())
    if (filters.value.end) params.set('end', new Date(filters.value.end).toISOString())
  }
  params.set('page', String(pageNum))
  params.set('limit', String(limit.value))
  return params
}

const fetchMeta = async () => {
  try {
    const [stRes, srcRes, authRes] = await Promise.all([
      fetch('/api/logs/status', { headers: authHeaders() }),
      fetch('/api/logs/sources', { headers: authHeaders() }),
      fetch('/api/auth/check', { headers: authHeaders() })
    ])
    if (stRes.ok) status.value = await stRes.json()
    if (srcRes.ok) sources.value = await srcRes.json()
    if (authRes.ok) {
      const a = await authRes.json()
      currentUserRole.value = a.role || ''
    }
  } catch (err) {
    console.error('Failed loading logs metadata:', err)
  } finally {
    loaded.value = true
  }
}

const runSearch = async (targetPage = 1) => {
  isLoading.value = true
  page.value = targetPage
  try {
    const params = buildQueryParams(targetPage)
    const res = await fetch(`/api/logs/search?${params.toString()}`, { headers: authHeaders() })
    if (!res.ok) {
      const err = await res.json().catch(() => ({}))
      dialog.toast.error('Search failed', err.error || 'Could not query router logs.')
      return
    }
    const data = await res.json()
    logs.value = data.logs || []
    total.value = data.total || 0
  } catch (err) {
    console.error('Log search error:', err)
  } finally {
    isLoading.value = false
  }
}

const onDurationChange = () => {
  if (filters.value.duration !== 'custom') {
    runSearch(1)
  }
}

const auditIP = (ip) => {
  filters.value.ip = ip
  runSearch(1)
}

const resetFilters = () => {
  filters.value = {
    q: '',
    ip: '',
    source_id: '',
    vendor: 'all',
    severity: 'all',
    category: 'all',
    action: 'all',
    duration: '24h',
    start: '',
    end: ''
  }
  runSearch(1)
}

const matchesCurrentFilters = (entry) => {
  if (filters.value.vendor !== 'all' && entry.vendor !== filters.value.vendor) return false
  if (filters.value.source_id && String(entry.source_id || '') !== filters.value.source_id) return false
  if (filters.value.category !== 'all' && entry.category !== filters.value.category) return false
  if (filters.value.ip.trim()) {
    const ip = filters.value.ip.trim().replace(/\*$/, '')
    const hit = (entry.src_ip || '').startsWith(ip) || (entry.dst_ip || '').startsWith(ip) || (entry.source_ip || '').startsWith(ip)
    if (!hit) return false
  }
  if (filters.value.q.trim()) {
    const q = filters.value.q.trim().toLowerCase()
    const hay = `${entry.message} ${entry.hostname} ${entry.username} ${entry.src_ip} ${entry.dst_ip} ${entry.source_name}`.toLowerCase()
    if (!hay.includes(q)) return false
  }
  return true
}

const stopLiveTail = () => {
  if (eventSource) {
    eventSource.close()
    eventSource = null
  }
  liveTailEnabled.value = false
}

const toggleLiveTail = () => {
  if (liveTailEnabled.value) {
    stopLiveTail()
    return
  }
  const token = localStorage.getItem('opennetwork_token') || ''
  eventSource = new EventSource(`/api/logs/stream?token=${encodeURIComponent(token)}`)
  liveTailEnabled.value = true

  eventSource.addEventListener('log', (ev) => {
    try {
      const entry = JSON.parse(ev.data)
      if (matchesCurrentFilters(entry)) {
        logs.value = [entry, ...logs.value].slice(0, limit.value)
        total.value += 1
      }
    } catch (_) {}
  })

  eventSource.onerror = () => {
    dialog.toast.error('Live stream disconnected', 'Click Live again to reconnect.')
    stopLiveTail()
  }
}

const sendSample = async (vendor) => {
  try {
    const res = await fetch('/api/logs/ingest/test', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify({ vendor })
    })
    if (res.ok) {
      dialog.toast.success('Test log added', 'Sample router log ingested.')
      await runSearch(1)
    }
  } catch (_) {}
}

const exportCSV = async () => {
  isExporting.value = true
  try {
    const params = buildQueryParams(1)
    const res = await fetch(`/api/logs/export?${params.toString()}`, { headers: authHeaders() })
    if (!res.ok) {
      dialog.toast.error('Export failed', 'Could not generate CSV report.')
      return
    }
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `opennetwork-router-logs-${new Date().toISOString().slice(0, 19).replace(/[:T]/g, '-')}.csv`
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(url)
    dialog.toast.success('CSV exported', 'Downloaded filtered router log report.')
  } catch (_) {
    dialog.toast.error('Export error', 'Network error while exporting CSV.')
  } finally {
    isExporting.value = false
  }
}

const copyRaw = async (text) => {
  try {
    await navigator.clipboard.writeText(text || '')
    dialog.toast.success('Copied', 'Raw log copied to clipboard.')
  } catch (_) {}
}

const vendorLabel = (v) => ({
  mikrotik: 'MikroTik',
  fortigate: 'FortiGate',
  unifi_os: 'UniFi OS / App',
  unifi_docker: 'UniFi Docker',
  generic: 'Syslog'
}[v] || v || 'Syslog')

const severityBadgeClass = (sev) => {
  switch ((sev || '').toLowerCase()) {
    case 'emerg':
    case 'alert':
    case 'crit':
    case 'error':
      return 'bg-red-500/15 text-red-500 border-red-500/30'
    case 'warning':
      return 'bg-amber-500/15 text-amber-500 border-amber-500/30'
    case 'notice':
      return 'bg-sky-500/15 text-sky-500 border-sky-500/30'
    default:
      return 'bg-on-elevated text-on-muted border-on-border'
  }
}

const actionBadgeClass = (act) => {
  const a = (act || '').toLowerCase()
  if (['deny', 'drop', 'reject', 'blocked', 'login_failed', 'alarm'].includes(a)) {
    return 'bg-red-500/15 text-red-500 border-red-500/30'
  }
  if (['allow', 'accept', 'login', 'connected', 'assigned'].includes(a)) {
    return 'bg-emerald-500/15 text-emerald-500 border-emerald-500/30'
  }
  return 'bg-on-elevated text-on-muted border-on-border'
}

const formatLocalTime = (iso) => {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString(undefined, {
    month: 'short',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false
  })
}

onMounted(async () => {
  await Promise.all([fetchMeta(), runSearch(1)])
})

onUnmounted(() => {
  stopLiveTail()
})
</script>
