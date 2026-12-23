<template>
  <main class="flex-1 min-w-0 p-4 md:p-6">
    <div class="max-w-7xl mx-auto space-y-5 min-w-0">
      <!-- Page Header (matches Tool 2 & Tool 3 clean layout) -->
      <div class="flex flex-wrap justify-between items-center gap-4 border-b border-on-border pb-5">
        <div>
          <div class="flex items-center gap-2.5">
            <h2 class="text-2xl font-bold text-on-text">Router Log Settings</h2>
            <span class="text-xs font-mono font-bold px-2 py-0.5 rounded-full bg-on-primary/15 text-on-primary-text border border-on-primary/30">
              v{{ appVersion }}
            </span>
          </div>
          <p class="text-on-muted mt-1 text-base">
            Enable or disable log recording and manage MikroTik, FortiGate, and UniFi log sources.
          </p>
        </div>

        <button
          v-if="canEdit"
          type="button"
          @click="openSourceModal()"
          class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold hover:opacity-90 transition text-sm shadow-sm cursor-pointer"
        >
          + Add Log Source
        </button>
      </div>

      <!-- Master Log Recording & Storage Bar -->
      <div class="bg-on-surface border border-on-border rounded-2xl p-5 shadow-xs space-y-4">
        <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <!-- Master Enable/Disable Switch -->
          <div class="flex items-center gap-4">
            <button
              type="button"
              role="switch"
              :aria-checked="config.recording_enabled"
              :disabled="!canEdit || isSavingConfig"
              @click="toggleMasterRecording"
              class="relative inline-flex h-7 w-12 shrink-0 items-center rounded-full border transition-colors cursor-pointer disabled:opacity-50"
              :class="config.recording_enabled
                ? 'bg-emerald-500 border-emerald-500'
                : 'bg-on-elevated border-on-border'"
            >
              <span
                class="inline-block h-5 w-5 rounded-full bg-white shadow transition-transform"
                :class="config.recording_enabled ? 'translate-x-6' : 'translate-x-1'"
              ></span>
            </button>

            <div>
              <div class="flex items-center gap-2">
                <h3 class="text-base font-bold text-on-text">Router Log Recording</h3>
                <span
                  class="text-[11px] font-bold uppercase px-2 py-0.5 rounded-full border"
                  :class="config.recording_enabled
                    ? 'bg-emerald-500/15 text-emerald-500 border-emerald-500/30'
                    : 'bg-on-elevated text-on-subtle border-on-border'"
                >
                  {{ config.recording_enabled ? 'Enabled' : 'Disabled' }}
                </span>
              </div>
              <p class="text-xs text-on-muted mt-0.5">
                {{ config.recording_enabled
                  ? `Actively recording Syslog (UDP/TCP :${config.syslog_port || 5514}) and polling enabled UniFi controllers.`
                  : 'Log ingestion is paused. Incoming Syslog packets and UniFi API polls are ignored until re-enabled.' }}
              </p>
            </div>
          </div>

          <!-- Compact Controls: Syslog Port, Retention, Purge -->
          <div class="flex flex-wrap items-center gap-2.5">
            <span class="px-2.5 py-1.5 rounded-lg bg-on-elevated border border-on-border text-xs font-mono text-on-muted">
              Syslog: <strong class="text-on-text">{{ serverHost }}:{{ config.syslog_port || 5514 }}</strong>
            </span>

            <select
              v-model.number="config.retention_days"
              :disabled="!canEdit || isSavingConfig"
              @change="saveConfig()"
              class="bg-on-input border border-on-border rounded-lg px-2.5 py-1.5 text-xs font-semibold text-on-text focus:border-on-primary outline-none disabled:opacity-60"
              title="Log retention period"
            >
              <option :value="7">Keep 7 Days</option>
              <option :value="14">Keep 14 Days</option>
              <option :value="30">Keep 30 Days</option>
              <option :value="60">Keep 60 Days</option>
              <option :value="90">Keep 90 Days</option>
              <option :value="180">Keep 180 Days</option>
              <option :value="365">Keep 1 Year</option>
            </select>

            <button
              v-if="canEdit"
              type="button"
              @click="purgeLogs(config.retention_days)"
              class="px-3 py-1.5 rounded-lg text-xs font-semibold bg-red-500/10 hover:bg-red-500/20 text-red-500 border border-red-500/30 transition cursor-pointer"
            >
              Purge Old
            </button>
          </div>
        </div>

        <div class="pt-3 border-t border-on-border-subtle flex flex-wrap items-center justify-between gap-3 text-xs text-on-muted">
          <label class="inline-flex items-center gap-2 cursor-pointer">
            <input
              type="checkbox"
              v-model="config.accept_unregistered"
              :disabled="!canEdit || isSavingConfig"
              @change="saveConfig()"
              class="accent-emerald-500 cursor-pointer"
            />
            <span>Automatically accept Syslog from unregistered routers (auto-detects MikroTik, FortiGate &amp; UniFi)</span>
          </label>

          <button
            v-if="canEdit"
            type="button"
            @click="purgeLogs(0)"
            class="text-xs text-red-500/80 hover:text-red-500 font-semibold transition cursor-pointer"
          >
            Clear All Stored Logs
          </button>
        </div>
      </div>

      <!-- Search & Source Count -->
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="relative flex-1 min-w-[220px] max-w-md">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 absolute left-3 top-1/2 -translate-y-1/2 text-on-subtle" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-4.35-4.35M11 18a7 7 0 100-14 7 7 0 000 14z" />
          </svg>
          <input
            v-model="sourceSearch"
            type="text"
            placeholder="Search sources by name, vendor, or IP..."
            class="w-full bg-on-input border border-on-border rounded-lg pl-9 pr-3 py-2 text-sm text-on-text focus:border-on-primary outline-none transition placeholder:text-on-subtle"
          />
        </div>
        <span class="text-xs font-bold uppercase tracking-wider text-on-subtle">
          {{ filteredSources.length }} {{ filteredSources.length === 1 ? 'source' : 'sources' }}
        </span>
      </div>

      <!-- Empty State -->
      <div
        v-if="filteredSources.length === 0"
        class="text-center py-14 px-6 border border-dashed border-on-border rounded-2xl bg-on-surface/50"
      >
        <p class="text-base font-bold text-on-text">
          {{ sources.length === 0 ? 'No log sources configured yet' : 'No sources match your search' }}
        </p>
        <p class="text-sm text-on-muted mt-1">
          {{ sources.length === 0 ? 'Click "+ Add Log Source" to add a MikroTik, FortiGate, or UniFi Controller.' : 'Try a different search term.' }}
        </p>
      </div>

      <!-- Full-Width Sources Table (matches PingPerformanceSettings.vue) -->
      <div v-else class="bg-on-surface border border-on-border rounded-2xl overflow-hidden shadow-xs">
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead class="text-[11px] uppercase tracking-wider text-on-subtle bg-on-elevated border-b border-on-border-subtle">
              <tr>
                <th class="text-left px-5 py-3 font-bold">Source</th>
                <th class="text-left px-4 py-3 font-bold">Method &amp; Endpoint</th>
                <th class="text-right px-4 py-3 font-bold">Recorded</th>
                <th class="text-right px-5 py-3 font-bold">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="src in filteredSources"
                :key="src.id"
                class="border-t border-on-border-subtle hover:bg-on-hover/60 transition"
              >
                <td class="px-5 py-3.5">
                  <div class="flex items-center gap-2.5">
                    <span class="w-2.5 h-2.5 rounded-full shrink-0" :class="src.enabled ? 'bg-emerald-500' : 'bg-on-subtle'"></span>
                    <div class="min-w-0">
                      <div class="flex items-center gap-2">
                        <p class="font-bold text-on-text truncate">{{ src.name }}</p>
                        <span class="text-[10px] font-bold uppercase px-1.5 py-0.5 rounded border shrink-0" :class="vendorBadgeClass(src.vendor)">
                          {{ vendorLabel(src.vendor) }}
                        </span>
                        <span v-if="!src.enabled" class="text-[10px] font-bold uppercase px-1.5 py-0.5 rounded-full bg-on-elevated border border-on-border text-on-subtle">
                          Paused
                        </span>
                      </div>
                      <p v-if="src.last_poll_error" class="text-xs text-red-500 mt-0.5 truncate max-w-md" :title="src.last_poll_error">
                        API Error: {{ src.last_poll_error }}
                      </p>
                    </div>
                  </div>
                </td>

                <td class="px-4 py-3.5 text-xs font-mono text-on-muted">
                  <div class="text-on-text font-sans font-semibold">{{ ingestModeLabel(src.ingest_mode) }}</div>
                  <div class="truncate max-w-xs text-on-subtle">
                    {{ src.api_url || src.source_ip || '—' }}
                  </div>
                </td>

                <td class="px-4 py-3.5 text-right whitespace-nowrap">
                  <p class="font-bold tabular-nums text-on-text">{{ (src.logs_ingested || 0).toLocaleString() }}</p>
                  <p class="text-[11px] text-on-subtle">{{ src.last_log_at ? formatLocalTime(src.last_log_at) : 'No logs yet' }}</p>
                </td>

                <td class="px-5 py-3.5 text-right whitespace-nowrap">
                  <div class="inline-flex items-center gap-1.5">
                    <button
                      v-if="canEdit && isUniFi(src.vendor) && (src.ingest_mode === 'api' || src.ingest_mode === 'both')"
                      type="button"
                      @click="pollNow(src)"
                      :disabled="pollingId === src.id"
                      class="px-2.5 py-1.5 rounded-lg bg-sky-500/12 hover:bg-sky-500/20 border border-sky-500/30 text-xs font-semibold text-sky-500 transition cursor-pointer disabled:opacity-50"
                    >
                      {{ pollingId === src.id ? '...' : 'Poll' }}
                    </button>
                    <button
                      v-if="canEdit"
                      type="button"
                      @click="toggleSource(src)"
                      class="px-2.5 py-1.5 rounded-lg bg-on-elevated hover:bg-on-hover border border-on-border text-xs font-semibold text-on-muted hover:text-on-text transition cursor-pointer"
                    >
                      {{ src.enabled ? 'Pause' : 'Resume' }}
                    </button>
                    <button
                      type="button"
                      @click="openSourceModal(src)"
                      class="px-3 py-1.5 rounded-lg bg-on-primary/12 hover:bg-on-primary/20 border border-on-primary/35 text-xs font-bold text-on-primary-text transition cursor-pointer"
                    >
                      {{ canEdit ? 'Edit' : 'View' }}
                    </button>
                    <button
                      v-if="canEdit"
                      type="button"
                      @click="deleteSource(src)"
                      title="Delete source"
                      class="p-1.5 rounded-lg bg-red-500/10 hover:bg-red-500/20 border border-red-500/25 text-red-500 transition cursor-pointer"
                    >
                      <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                      </svg>
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- ADD / EDIT LOG SOURCE MODAL -->
    <AppModal
      :open="isModalOpen"
      :title="form.id ? 'Edit Log Source' : 'Add Log Source'"
      subtitle="Choose MikroTik, FortiGate, UniFi OS / Cloud Key, or Local Docker UniFi Controller."
      size="lg"
      @close="isModalOpen = false"
    >
      <form id="logSourceForm" @submit.prevent="saveSource" class="space-y-5">
        <!-- 4-Card Vendor Picker -->
        <div>
          <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-2">Device / Controller Type</label>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <button
              v-for="v in vendorOptions"
              :key="v.id"
              type="button"
              :disabled="!canEdit"
              @click="selectVendor(v.id)"
              class="text-left p-3 rounded-xl border transition cursor-pointer disabled:opacity-60"
              :class="form.vendor === v.id
                ? 'bg-on-primary/12 border-on-primary text-on-text'
                : 'bg-on-elevated/50 border-on-border text-on-muted hover:border-on-primary/40 hover:text-on-text'"
            >
              <div class="font-bold text-sm text-on-text">{{ v.label }}</div>
              <div class="text-[11px] text-on-subtle mt-0.5">{{ v.caption }}</div>
            </button>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1">Friendly Name *</label>
            <input
              v-model="form.name"
              type="text"
              required
              :disabled="!canEdit"
              placeholder="e.g. School Core MikroTik / Main UniFi"
              class="w-full bg-on-input border border-on-border rounded-lg px-3.5 py-2 text-sm text-on-text focus:border-on-primary outline-none disabled:opacity-60"
            />
          </div>

          <div>
            <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1">
              Router / Controller IP {{ !isUniFi(form.vendor) || form.ingest_mode === 'syslog' ? '*' : '(Optional for Syslog)' }}
            </label>
            <input
              v-model="form.source_ip"
              type="text"
              :disabled="!canEdit"
              :required="!isUniFi(form.vendor) || form.ingest_mode === 'syslog'"
              placeholder="e.g. 192.168.88.1"
              class="w-full bg-on-input border border-on-border rounded-lg px-3.5 py-2 text-sm font-mono text-on-text focus:border-on-primary outline-none disabled:opacity-60"
            />
          </div>
        </div>

        <!-- UNIFI SPECIFIC CONFIGURATION -->
        <div v-if="isUniFi(form.vendor)" class="space-y-4 p-4 rounded-xl bg-on-elevated/60 border border-on-border">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h4 class="text-sm font-bold text-on-text">
              {{ form.vendor === 'unifi_os' ? 'UniFi OS / Cloud Key / UniFi App' : 'Local Docker UniFi Controller' }}
            </h4>
            <select
              v-model="form.ingest_mode"
              :disabled="!canEdit"
              class="bg-on-input border border-on-border rounded-lg px-2.5 py-1 text-xs text-on-text focus:border-on-primary outline-none"
            >
              <option value="api">Controller API Polling</option>
              <option value="both">Controller API + Syslog</option>
              <option value="syslog">Syslog Only</option>
            </select>
          </div>

          <div v-if="form.ingest_mode === 'api' || form.ingest_mode === 'both'" class="space-y-4">
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <div class="sm:col-span-2">
                <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1">Controller URL *</label>
                <input
                  v-model="form.api_url"
                  type="text"
                  required
                  :disabled="!canEdit"
                  :placeholder="form.vendor === 'unifi_os' ? 'https://192.168.1.1' : 'https://192.168.1.10:8443'"
                  class="w-full bg-on-input border border-on-border rounded-lg px-3 py-2 text-sm font-mono text-on-text focus:border-on-primary outline-none"
                />
              </div>
              <div>
                <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1">Site</label>
                <input
                  v-model="form.api_site"
                  type="text"
                  :disabled="!canEdit"
                  placeholder="default"
                  class="w-full bg-on-input border border-on-border rounded-lg px-3 py-2 text-sm font-mono text-on-text focus:border-on-primary outline-none"
                />
              </div>
            </div>

            <div v-if="form.vendor === 'unifi_os'" class="flex items-center gap-2">
              <button
                type="button"
                @click="unifiAuthMode = 'credentials'"
                class="px-3 py-1 rounded-lg text-xs font-semibold border cursor-pointer"
                :class="unifiAuthMode === 'credentials' ? 'bg-on-primary text-on-primary-fg border-transparent' : 'bg-on-surface border-on-border text-on-muted'"
              >
                Username &amp; Password
              </button>
              <button
                type="button"
                @click="unifiAuthMode = 'apikey'"
                class="px-3 py-1 rounded-lg text-xs font-semibold border cursor-pointer"
                :class="unifiAuthMode === 'apikey' ? 'bg-on-primary text-on-primary-fg border-transparent' : 'bg-on-surface border-on-border text-on-muted'"
              >
                UniFi API Key
              </button>
            </div>

            <div v-if="form.vendor === 'unifi_os' && unifiAuthMode === 'apikey'">
              <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1">
                API Key <span v-if="form.has_api_key" class="text-emerald-500 font-normal lowercase">(saved — leave blank to keep)</span>
              </label>
              <input
                v-model="form.api_key"
                type="password"
                :disabled="!canEdit"
                placeholder="Paste UniFi Network API Key"
                class="w-full bg-on-input border border-on-border rounded-lg px-3 py-2 text-sm font-mono text-on-text focus:border-on-primary outline-none"
              />
            </div>

            <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1">Local Admin Username</label>
                <input
                  v-model="form.api_username"
                  type="text"
                  :disabled="!canEdit"
                  placeholder="local-admin"
                  class="w-full bg-on-input border border-on-border rounded-lg px-3 py-2 text-sm text-on-text focus:border-on-primary outline-none"
                />
              </div>
              <div>
                <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1">
                  Password <span v-if="form.has_api_password" class="text-emerald-500 font-normal lowercase">(saved — leave blank to keep)</span>
                </label>
                <input
                  v-model="form.api_password"
                  type="password"
                  :disabled="!canEdit"
                  placeholder="••••••••"
                  class="w-full bg-on-input border border-on-border rounded-lg px-3 py-2 text-sm text-on-text focus:border-on-primary outline-none"
                />
              </div>
            </div>

            <div class="flex flex-wrap items-center justify-between gap-3 pt-1">
              <div class="flex items-center gap-4">
                <label class="inline-flex items-center gap-2 text-xs text-on-muted cursor-pointer">
                  <input type="checkbox" v-model="form.tls_skip_verify" :disabled="!canEdit" class="accent-emerald-500" />
                  <span>Allow self-signed HTTPS</span>
                </label>
                <div class="flex items-center gap-1.5">
                  <span class="text-xs text-on-muted">Poll</span>
                  <select v-model.number="form.poll_interval_sec" :disabled="!canEdit" class="bg-on-input border border-on-border rounded-md px-2 py-1 text-xs text-on-text">
                    <option :value="30">30s</option>
                    <option :value="60">60s</option>
                    <option :value="120">2m</option>
                    <option :value="300">5m</option>
                  </select>
                </div>
              </div>

              <button
                type="button"
                @click="testUniFi"
                :disabled="isTestingUniFi"
                class="px-3.5 py-1.5 rounded-lg text-xs font-bold bg-sky-500/15 hover:bg-sky-500/25 text-sky-500 border border-sky-500/35 transition cursor-pointer disabled:opacity-50"
              >
                {{ isTestingUniFi ? 'Testing...' : 'Test Connection' }}
              </button>
            </div>

            <div
              v-if="unifiTestResult"
              class="text-xs rounded-lg p-3 border"
              :class="unifiTestResult.ok
                ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-500'
                : 'bg-red-500/10 border-red-500/30 text-red-500'"
            >
              {{ unifiTestResult.message }}
            </div>
          </div>
        </div>

        <!-- Copyable Setup Snippet -->
        <div class="rounded-xl bg-on-elevated/60 border border-on-border p-3.5 space-y-2">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold uppercase tracking-wider text-on-muted">
              Router Setup Command ({{ vendorLabel(form.vendor) }})
            </span>
            <button
              type="button"
              @click="copySnippet"
              class="text-xs px-2.5 py-1 rounded-md bg-on-surface hover:bg-on-hover border border-on-border text-on-text font-semibold cursor-pointer"
            >
              Copy
            </button>
          </div>
          <pre class="bg-on-input border border-on-border rounded-lg p-2.5 font-mono text-[11px] text-on-text overflow-x-auto whitespace-pre-wrap">{{ setupSnippet }}</pre>
        </div>

        <label class="inline-flex items-center gap-2 text-sm text-on-text cursor-pointer">
          <input type="checkbox" v-model="form.enabled" :disabled="!canEdit" class="w-4 h-4 accent-emerald-500" />
          <span class="font-semibold">Enabled</span>
        </label>
      </form>

      <template #footer>
        <div class="flex justify-end gap-3">
          <button
            type="button"
            @click="isModalOpen = false"
            class="px-4 py-2 bg-on-elevated hover:bg-on-hover border border-on-border text-on-text rounded-lg text-sm font-semibold transition cursor-pointer"
          >
            {{ canEdit ? 'Cancel' : 'Close' }}
          </button>
          <button
            v-if="canEdit"
            type="submit"
            form="logSourceForm"
            :disabled="isSaving"
            class="px-5 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg text-sm font-bold transition shadow-sm cursor-pointer disabled:opacity-50"
          >
            {{ isSaving ? 'Saving...' : (form.id ? 'Save Changes' : 'Add Source') }}
          </button>
        </div>
      </template>
    </AppModal>
  </main>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import AppModal from '../../components/AppModal.vue'
import { useDialog } from '../../composables/useDialog'

const dialog = useDialog()
const appVersion = typeof __APP_VERSION__ !== 'undefined' ? __APP_VERSION__ : '1.0.2'

const currentUserRole = ref('')
const canEdit = computed(() => currentUserRole.value !== 'guest')

const sources = ref([])
const sourceSearch = ref('')
const config = ref({
  recording_enabled: true,
  retention_days: 30,
  accept_unregistered: true,
  syslog_port: 5514,
  udp_listening: false,
  tcp_listening: false
})

const isModalOpen = ref(false)
const isSaving = ref(false)
const isSavingConfig = ref(false)
const pollingId = ref(null)
const isTestingUniFi = ref(false)
const unifiTestResult = ref(null)
const unifiAuthMode = ref('credentials')

const serverHost = computed(() => window.location.hostname || '<SERVER_IP>')

const filteredSources = computed(() => {
  const q = sourceSearch.value.trim().toLowerCase()
  if (!q) return sources.value
  return sources.value.filter(s =>
    (s.name || '').toLowerCase().includes(q) ||
    (s.vendor || '').toLowerCase().includes(q) ||
    (s.source_ip || '').toLowerCase().includes(q) ||
    (s.api_url || '').toLowerCase().includes(q)
  )
})

const vendorOptions = [
  { id: 'mikrotik', label: 'MikroTik (RouterOS)', caption: 'Syslog UDP/TCP · Firewall, DHCP & Wi-Fi' },
  { id: 'fortigate', label: 'FortiGate (FortiOS)', caption: 'Syslog UDP/TCP · Traffic, WebFilter & UTM' },
  { id: 'unifi_os', label: 'UniFi OS / Cloud Key / UniFi App', caption: 'Controller API (443) + Syslog' },
  { id: 'unifi_docker', label: 'UniFi Local Docker Controller', caption: 'Self-hosted Network App (:8443) + Syslog' }
]

const defaultForm = () => ({
  id: 0,
  name: '',
  vendor: 'mikrotik',
  ingest_mode: 'syslog',
  source_ip: '',
  api_url: '',
  api_site: 'default',
  api_username: '',
  api_password: '',
  has_api_password: false,
  api_key: '',
  has_api_key: false,
  tls_skip_verify: true,
  poll_interval_sec: 60,
  enabled: true
})

const form = ref(defaultForm())

const authHeaders = () => ({
  Authorization: `Bearer ${localStorage.getItem('opennetwork_token') || ''}`,
  'Content-Type': 'application/json'
})

const isUniFi = (v) => v === 'unifi_os' || v === 'unifi_docker'

const vendorLabel = (v) => ({
  mikrotik: 'MikroTik',
  fortigate: 'FortiGate',
  unifi_os: 'UniFi OS',
  unifi_docker: 'UniFi Docker'
}[v] || v)

const vendorBadgeClass = (v) => {
  switch (v) {
    case 'mikrotik':
      return 'bg-indigo-500/15 text-indigo-400 border-indigo-500/30'
    case 'fortigate':
      return 'bg-orange-500/15 text-orange-400 border-orange-500/30'
    case 'unifi_os':
    case 'unifi_docker':
      return 'bg-sky-500/15 text-sky-400 border-sky-500/30'
    default:
      return 'bg-on-elevated text-on-muted border-on-border'
  }
}

const ingestModeLabel = (m) => ({
  syslog: 'Syslog',
  api: 'UniFi API',
  both: 'API + Syslog'
}[m] || m)

const setupSnippet = computed(() => {
  const host = serverHost.value
  const port = config.value.syslog_port || 5514
  switch (form.value.vendor) {
    case 'mikrotik':
      return `/system logging action add name=opennetwork target=remote remote=${host} remote-port=${port}\n/system logging add topics=info action=opennetwork\n/system logging add topics=warning action=opennetwork\n/system logging add topics=error action=opennetwork\n/system logging add topics=critical action=opennetwork\n# Tip: to record blocked/forwarded traffic, enable log=yes on your MikroTik firewall rules`
    case 'fortigate':
      return `config log syslogd setting\n  set status enable\n  set server "${host}"\n  set port ${port}\n  set mode udp\nend`
    case 'unifi_os':
      return `# API: Use Local-Only Admin or API Key on https://<cloudkey-or-udm-ip>\n# Syslog: UniFi Network -> Settings -> System -> Integrations -> Syslog (${host}:${port})`
    case 'unifi_docker':
      return `# API: Use local Docker UniFi Controller admin on https://<docker-host-ip>:8443\n# Syslog: UniFi Network -> Settings -> System -> Integrations -> Syslog (${host}:${port})`
    default:
      return `Send Syslog (UDP/TCP) to ${host}:${port}`
  }
})

const selectVendor = (v) => {
  form.value.vendor = v
  unifiTestResult.value = null
  if (isUniFi(v)) {
    if (form.value.ingest_mode === 'syslog' && !form.value.id) {
      form.value.ingest_mode = 'both'
    }
    if (v === 'unifi_docker') unifiAuthMode.value = 'credentials'
  } else {
    form.value.ingest_mode = 'syslog'
  }
}

const openSourceModal = (src = null) => {
  unifiTestResult.value = null
  if (src) {
    form.value = {
      id: src.id,
      name: src.name,
      vendor: src.vendor,
      ingest_mode: src.ingest_mode,
      source_ip: src.source_ip || '',
      api_url: src.api_url || '',
      api_site: src.api_site || 'default',
      api_username: src.api_username || '',
      api_password: '',
      has_api_password: !!src.has_api_password,
      api_key: '',
      has_api_key: !!src.has_api_key,
      tls_skip_verify: src.tls_skip_verify !== false,
      poll_interval_sec: src.poll_interval_sec || 60,
      enabled: !!src.enabled
    }
    unifiAuthMode.value = src.has_api_key && !src.api_username ? 'apikey' : 'credentials'
  } else {
    form.value = defaultForm()
    unifiAuthMode.value = 'credentials'
  }
  isModalOpen.value = true
}

const fetchAll = async () => {
  try {
    const [srcRes, cfgRes, authRes] = await Promise.all([
      fetch('/api/logs/sources', { headers: authHeaders() }),
      fetch('/api/logs/config', { headers: authHeaders() }),
      fetch('/api/auth/check', { headers: authHeaders() })
    ])
    if (srcRes.ok) sources.value = await srcRes.json()
    if (cfgRes.ok) config.value = await cfgRes.json()
    if (authRes.ok) {
      const a = await authRes.json()
      currentUserRole.value = a.role || ''
    }
  } catch (err) {
    console.error('Failed loading log settings:', err)
  }
}

const toggleMasterRecording = async () => {
  config.value.recording_enabled = !config.value.recording_enabled
  await saveConfig(config.value.recording_enabled ? 'Log recording enabled' : 'Log recording disabled')
}

const saveConfig = async (customToast = '') => {
  isSavingConfig.value = true
  try {
    const res = await fetch('/api/logs/config', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify({
        recording_enabled: config.value.recording_enabled,
        retention_days: config.value.retention_days,
        accept_unregistered: config.value.accept_unregistered
      })
    })
    if (res.ok) {
      const data = await res.json()
      config.value.recording_enabled = data.recording_enabled
      config.value.retention_days = data.retention_days
      config.value.accept_unregistered = data.accept_unregistered
      dialog.toast.success(customToast || 'Settings saved', customToast
        ? (config.value.recording_enabled ? 'Router logs are now being recorded.' : 'Incoming router logs will be paused.')
        : `Retention: ${config.value.retention_days} days.`)
    } else {
      dialog.toast.error('Save failed', 'Could not update collector settings.')
      await fetchAll()
    }
  } catch (_) {
    dialog.toast.error('Network error', 'Could not reach backend.')
    await fetchAll()
  } finally {
    isSavingConfig.value = false
  }
}

const saveSource = async () => {
  isSaving.value = true
  try {
    const payload = { ...form.value }
    if (isUniFi(payload.vendor) && unifiAuthMode.value === 'apikey') {
      payload.api_username = ''
      payload.api_password = ''
    }
    const res = await fetch('/api/logs/sources', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify(payload)
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      dialog.toast.error('Save failed', data.error || 'Could not save log source.')
      return
    }
    dialog.toast.success('Log source saved', form.value.name)
    isModalOpen.value = false
    await fetchAll()
  } catch (_) {
    dialog.toast.error('Network error', 'Could not reach backend.')
  } finally {
    isSaving.value = false
  }
}

const testUniFi = async () => {
  isTestingUniFi.value = true
  unifiTestResult.value = null
  try {
    const res = await fetch('/api/logs/sources/test-unifi', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify(form.value)
    })
    unifiTestResult.value = await res.json()
  } catch (_) {
    unifiTestResult.value = { ok: false, message: 'Network error contacting backend' }
  } finally {
    isTestingUniFi.value = false
  }
}

const pollNow = async (src) => {
  pollingId.value = src.id
  try {
    const res = await fetch(`/api/logs/sources/${src.id}/poll`, {
      method: 'POST',
      headers: authHeaders()
    })
    const data = await res.json().catch(() => ({}))
    if (res.ok) {
      dialog.toast.success('UniFi polled', data.message || 'Fetched latest events.')
    } else {
      dialog.toast.error('Poll failed', data.error || 'Could not poll UniFi controller.')
    }
    await fetchAll()
  } catch (_) {
    dialog.toast.error('Network error', 'Could not trigger poll.')
  } finally {
    pollingId.value = null
  }
}

const toggleSource = async (src) => {
  try {
    const res = await fetch(`/api/logs/sources/${src.id}/toggle`, {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify({ enabled: !src.enabled })
    })
    if (res.ok) {
      dialog.toast.success(src.enabled ? 'Source paused' : 'Source resumed', src.name)
      await fetchAll()
    }
  } catch (_) {}
}

const deleteSource = async (src) => {
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: `Delete "${src.name}"?`,
    message: 'This removes the log source configuration. Previously recorded logs stay searchable until purged.',
    confirmText: 'Delete',
    cancelText: 'Cancel'
  })
  if (!confirmed) return
  try {
    const res = await fetch(`/api/logs/sources/${src.id}`, {
      method: 'DELETE',
      headers: authHeaders()
    })
    if (res.ok) {
      dialog.toast.success('Source deleted', src.name)
      await fetchAll()
    }
  } catch (_) {}
}

const purgeLogs = async (days) => {
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: days <= 0 ? 'Clear all router logs?' : `Purge logs older than ${days} day(s)?`,
    message: days <= 0
      ? 'This permanently deletes every recorded router log from PostgreSQL.'
      : `This permanently deletes all router logs older than ${days} day(s).`,
    confirmText: days <= 0 ? 'Clear All' : 'Purge Now',
    cancelText: 'Cancel'
  })
  if (!confirmed) return
  try {
    const res = await fetch('/api/logs/purge', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify({ retention_days: days })
    })
    const data = await res.json().catch(() => ({}))
    if (res.ok) {
      dialog.toast.success('Purge complete', data.message || 'Logs cleaned.')
    } else {
      dialog.toast.error('Purge failed', data.error || 'Could not purge logs.')
    }
  } catch (_) {
    dialog.toast.error('Network error', 'Could not reach backend.')
  }
}

const copySnippet = async () => {
  try {
    await navigator.clipboard.writeText(setupSnippet.value)
    dialog.toast.success('Copied', 'Setup command copied to clipboard.')
  } catch (_) {}
}

const formatLocalTime = (iso) => {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString(undefined, { month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false })
}

onMounted(fetchAll)
</script>
