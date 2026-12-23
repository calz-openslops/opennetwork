<template>
  <div
    class="@container bg-on-surface border border-on-border rounded-2xl p-4 shadow-md relative overflow-hidden group h-full w-full flex flex-col transition-shadow duration-200"
  >
    <div class="absolute inset-x-0 top-0 h-[2px] bg-gradient-to-r from-on-primary/85 via-on-accent/75 to-on-secondary/75 opacity-70 pointer-events-none"></div>

    <!-- Header bar (acts as drag handle when editable) -->
    <div
      :class="[
        'widget-drag-handle flex items-start justify-between gap-2 pb-3 mb-3 border-b border-on-border-subtle relative z-10 shrink-0',
        !readOnly ? 'cursor-grab active:cursor-grabbing select-none' : ''
      ]"
    >
      <div class="flex items-start gap-2 min-w-0 flex-1">
        <!-- Drag Grip Indicator -->
        <div
          v-if="!readOnly"
          class="p-1 -ml-1 mt-0.5 rounded text-on-subtle hover:text-on-text transition shrink-0"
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

        <div class="p-1.5 bg-on-secondary/15 rounded-lg border border-on-secondary/35 text-on-secondary-text shrink-0 mt-0.5">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2zM9 9h6v6H9V9z" />
          </svg>
        </div>

        <div class="min-w-0 flex-1">
          <div class="flex items-center gap-2 min-w-0">
            <div v-if="readOnly" class="text-sm sm:text-base font-bold text-on-text truncate" :title="selectedHost?.host_name">
              {{ selectedHost ? selectedHost.host_name : 'No host selected' }}
            </div>
            <div v-else class="relative flex items-center min-w-0 max-w-[240px]">
              <select
                v-model="selectedHostId"
                class="bg-transparent text-on-text font-bold text-sm sm:text-base focus:outline-none cursor-pointer appearance-none w-full pr-5 truncate"
                aria-label="Select hardware host"
              >
                <option v-if="!healthList || healthList.length === 0" :value="null" disabled>No SNMP hosts</option>
                <option v-for="h in healthList" :key="h.host_id" :value="h.host_id" class="bg-on-surface text-on-text">
                  {{ h.host_name }}
                </option>
              </select>
              <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-on-muted absolute right-0 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
              </svg>
            </div>

            <span
              v-if="selectedHost"
              class="text-[10px] font-bold uppercase px-1.5 py-0.5 rounded bg-on-primary/12 text-on-primary-text border border-on-primary/30 shrink-0"
            >
              {{ vendorLabel(selectedHost.detected_template || selectedHost.device_template) }}
            </span>
          </div>

          <div v-if="selectedHost" class="flex items-center gap-1.5 text-[11px] text-on-subtle mt-0.5 min-w-0">
            <span class="font-mono shrink-0">{{ selectedHost.ip }}</span>
            <span v-if="selectedHost.model" class="hidden @sm:inline truncate text-on-muted" :title="selectedHost.model">
              &middot; {{ selectedHost.model }}
            </span>
          </div>
        </div>
      </div>

      <!-- Action buttons -->
      <div class="flex items-center gap-1.5 shrink-0">
        <button
          v-if="selectedHost"
          type="button"
          @click="pollNow"
          :disabled="isPolling"
          class="p-1.5 rounded-lg bg-on-elevated border border-on-border-subtle text-on-muted hover:text-on-text hover:border-on-primary/50 transition cursor-pointer disabled:opacity-50"
          title="Poll SNMP health now"
        >
          <svg
            xmlns="http://www.w3.org/2000/svg"
            class="h-3.5 w-3.5"
            :class="{ 'animate-spin text-on-primary-text': isPolling }"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
          </svg>
        </button>

        <!-- Quick Full-Width / Restore Width Toggle -->
        <button
          v-if="!readOnly"
          type="button"
          @click="$emit('toggle-expand')"
          class="p-1.5 bg-on-elevated hover:bg-on-hover border border-on-border rounded-lg text-on-muted hover:text-on-text transition cursor-pointer flex items-center justify-center shrink-0"
          :title="isFullWidth ? 'Restore Widget Width' : 'Expand Full Width'"
        >
          <svg v-if="!isFullWidth" xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 8V4m0 0h4M4 4l5 5m11-1V4m0 0h-4m4 0l-5 5M4 16v4m0 0h4m-4 0l5-5m11 5l-5-5m5 5v-4m0 4h-4" />
          </svg>
          <svg v-else xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 14h6m0 0v6m0-6l-7 7m17-11h-6m0 0V4m0 6l7-7M4 10h6m0 0V4m0 6l-7-7m17 11h-6m0 0v6m0-6l7 7" />
          </svg>
        </button>

        <!-- Remove Hardware Card -->
        <div v-if="canDelete && !readOnly" class="relative">
          <button
            type="button"
            @click="showDeleteDropdown = !showDeleteDropdown"
            class="p-1.5 bg-red-500/10 hover:bg-red-500/20 border border-red-500/25 rounded-lg text-red-500 transition cursor-pointer flex items-center justify-center shrink-0"
            title="Remove Hardware Widget"
          >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>

          <div v-if="showDeleteDropdown" class="absolute right-0 mt-2 w-44 bg-on-surface border border-red-500/30 rounded-lg shadow-2xl z-50 overflow-hidden">
            <button
              type="button"
              @click="confirmDelete"
              class="w-full text-left px-3.5 py-2.5 text-sm font-bold text-red-500 hover:bg-red-500/15 transition-colors flex items-center gap-2 cursor-pointer"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
              Remove Widget
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 4-Metric Responsive Grid (2x2 when compact, 4-across when stretched wide) -->
    <div v-if="selectedHost" class="flex-1 min-h-0 grid grid-cols-2 @xl:grid-cols-4 gap-2.5 @lg:gap-3 relative z-10">
      <!-- CPU -->
      <div class="bg-on-elevated border border-on-border-subtle rounded-xl p-2.5 @md:p-3 flex flex-col justify-between min-w-0">
        <div class="flex items-center justify-between gap-1 text-[11px] font-bold uppercase text-on-subtle tracking-wider">
          <span>CPU</span>
          <span class="tabular-nums text-xs @md:text-sm @2xl:text-base font-bold" :class="percentTextClass(selectedHost.cpu_percent)">
            {{ formatPercent(selectedHost.cpu_percent) }}
          </span>
        </div>
        <div class="mt-2">
          <div class="h-1.5 @md:h-2 w-full bg-on-border-subtle rounded-full overflow-hidden">
            <div
              class="h-full rounded-full transition-all duration-300"
              :class="percentBarClass(selectedHost.cpu_percent)"
              :style="{ width: clampPct(selectedHost.cpu_percent) + '%' }"
            ></div>
          </div>
        </div>
      </div>

      <!-- RAM -->
      <div class="bg-on-elevated border border-on-border-subtle rounded-xl p-2.5 @md:p-3 flex flex-col justify-between min-w-0">
        <div class="flex items-center justify-between gap-1 text-[11px] font-bold uppercase text-on-subtle tracking-wider">
          <span>RAM</span>
          <span class="tabular-nums text-xs @md:text-sm @2xl:text-base font-bold" :class="percentTextClass(selectedHost.ram_percent)">
            {{ formatPercent(selectedHost.ram_percent) }}
          </span>
        </div>
        <div class="mt-2">
          <div class="h-1.5 @md:h-2 w-full bg-on-border-subtle rounded-full overflow-hidden">
            <div
              class="h-full rounded-full transition-all duration-300"
              :class="percentBarClass(selectedHost.ram_percent)"
              :style="{ width: clampPct(selectedHost.ram_percent) + '%' }"
            ></div>
          </div>
          <p v-if="selectedHost.ram_total_mb" class="text-[10px] @md:text-[11px] text-on-subtle tabular-nums mt-1 truncate">
            {{ formatMem(selectedHost.ram_used_mb) }} / {{ formatMem(selectedHost.ram_total_mb) }}
          </p>
        </div>
      </div>

      <!-- Temperature -->
      <div class="bg-on-elevated border border-on-border-subtle rounded-xl p-2.5 @md:p-3 flex flex-col justify-between min-w-0">
        <div class="text-[11px] font-bold uppercase text-on-subtle tracking-wider">Temp</div>
        <div class="text-sm @md:text-base @2xl:text-xl font-bold tabular-nums mt-1" :class="tempTextClass(selectedHost.temp_celsius)">
          {{ selectedHost.temp_celsius !== null && selectedHost.temp_celsius !== undefined ? `${selectedHost.temp_celsius.toFixed(1)} °C` : '—' }}
        </div>
      </div>

      <!-- Used Ports -->
      <div class="bg-on-elevated border border-on-border-subtle rounded-xl p-2.5 @md:p-3 flex flex-col justify-between min-w-0">
        <div class="flex items-center justify-between gap-1 text-[11px] font-bold uppercase text-on-subtle tracking-wider">
          <span>Ports</span>
          <span class="tabular-nums text-xs @md:text-sm @2xl:text-base font-bold text-on-text">
            {{ selectedHost.ports_total ? `${selectedHost.ports_up ?? 0}/${selectedHost.ports_total}` : '—' }}
          </span>
        </div>
        <div class="mt-2">
          <div class="h-1.5 @md:h-2 w-full bg-on-border-subtle rounded-full overflow-hidden">
            <div
              class="h-full rounded-full bg-on-primary transition-all duration-300"
              :style="{ width: portPercent(selectedHost) + '%' }"
            ></div>
          </div>
        </div>
      </div>
    </div>

    <!-- Empty host state -->
    <div v-else class="flex-1 flex items-center justify-center text-xs text-on-muted text-center p-3">
      No SNMP hosts available. Add a host in Bandwidth → Settings.
    </div>

    <!-- Footer -->
    <div v-if="selectedHost" class="mt-3 pt-2 border-t border-on-border-subtle flex items-center justify-between gap-2 text-[11px] text-on-subtle shrink-0 relative z-10 pr-4">
      <span class="truncate">
        {{ selectedHost.uptime_seconds ? `Up ${formatUptime(selectedHost.uptime_seconds)}` : (selectedHost.timestamp ? `Polled ${timeAgo(selectedHost.timestamp)}` : 'Waiting for first poll...') }}
      </span>
      <button
        type="button"
        @click="$emit('open-history', selectedHost)"
        class="text-on-primary-text font-semibold hover:underline cursor-pointer shrink-0"
      >
        Trends &rarr;
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useDialog } from '../composables/useDialog'

const props = defineProps({
  healthList: { type: Array, required: true },
  widgetId: { type: [Number, String], required: true },
  widgetConfig: { type: Object, default: () => ({}) },
  canDelete: { type: Boolean, default: true },
  readOnly: { type: Boolean, default: false },
  isFullWidth: { type: Boolean, default: false }
})

const emit = defineEmits(['remove', 'update-widget-config', 'toggle-expand', 'open-history', 'refresh-health'])
const dialog = useDialog()

const showDeleteDropdown = ref(false)
const isPolling = ref(false)
const selectedHostId = ref(props.widgetConfig.hostId || null)

const selectedHost = computed(() => {
  const list = props.healthList || []
  if (list.length === 0) return null
  return list.find(h => h.host_id === selectedHostId.value) || list[0]
})

watch(() => props.healthList, (list) => {
  const safe = list || []
  if (safe.length > 0 && (!selectedHostId.value || !safe.some(h => h.host_id === selectedHostId.value))) {
    selectedHostId.value = safe[0].host_id
  }
}, { immediate: true })

watch(selectedHostId, (newId) => {
  if (props.readOnly) return
  if (newId !== props.widgetConfig.hostId) {
    emit('update-widget-config', { hostId: newId })
  }
})

const confirmDelete = () => {
  showDeleteDropdown.value = false
  emit('remove')
}

const pollNow = async () => {
  const item = selectedHost.value
  if (!item || isPolling.value) return
  isPolling.value = true
  try {
    const token = localStorage.getItem('opennetwork_token') || ''
    const res = await fetch(`/api/hosts/${item.host_id}/poll-health`, {
      method: 'POST',
      headers: { 'Authorization': `Bearer ${token}` }
    })
    const data = await res.json().catch(() => ({}))
    if (res.ok) {
      emit('refresh-health')
      dialog.toast.success('Health updated', `${item.host_name} polled via SNMP.`)
    } else {
      dialog.toast.error('SNMP health poll failed', data.error || 'Host did not respond.')
    }
  } catch {
    dialog.toast.error('Network error', 'Could not poll host health.')
  } finally {
    isPolling.value = false
  }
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
</script>
