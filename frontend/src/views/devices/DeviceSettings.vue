<template>
  <main class="flex-1 p-4 md:p-6">
    <div class="max-w-7xl mx-auto">
      <!-- Page Header -->
      <div class="mb-8 flex flex-wrap justify-between items-center gap-4 border-b border-on-border pb-6">
        <div>
          <div class="flex items-center gap-2.5">
            <h2 class="text-2xl font-bold text-on-text">Device Monitor Settings</h2>
            <span class="text-xs font-mono font-bold px-2 py-0.5 rounded-full bg-on-primary/15 text-on-primary-text border border-on-primary/30">
              v{{ appVersion }}
            </span>
          </div>
          <p class="text-on-muted mt-1 text-base">
            Add and manage ping targets for online/offline alerting.
          </p>
        </div>

        <button
          v-if="canEdit"
          @click="resetFormForNew"
          class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold hover:opacity-90 transition text-sm shadow-sm cursor-pointer"
        >
          + Add New Device
        </button>
      </div>

      <div class="grid grid-cols-1 xl:grid-cols-12 gap-6">
        <!-- Left Column: Device List -->
        <div class="xl:col-span-4 space-y-3">
          <div class="flex items-center justify-between px-1">
            <h3 class="text-sm font-bold uppercase text-on-muted tracking-wider">Monitored Devices</h3>
            <span class="text-xs font-semibold text-on-subtle">{{ monitors.length }} total</span>
          </div>

          <div
            v-if="monitors.length === 0"
            class="text-sm text-on-subtle p-6 border border-dashed border-on-border rounded-xl text-center bg-on-surface/50"
          >
            No ping devices added yet.
          </div>

          <div class="space-y-2 max-h-[600px] overflow-y-auto pr-1 custom-scrollbar">
            <button
              v-for="m in monitors"
              :key="m.id"
              type="button"
              @click="selectMonitor(m)"
              class="w-full p-4 border rounded-xl cursor-pointer transition text-left"
              :class="selectedId === m.id
                ? 'bg-on-primary/12 border-on-primary/60 text-on-text shadow-sm'
                : 'bg-on-surface border-on-border hover:border-on-primary/40 text-on-muted'"
            >
              <div class="flex justify-between items-center gap-2">
                <span class="font-bold text-on-text block truncate">{{ m.name }}</span>
                <span
                  class="text-xs font-bold uppercase px-2 py-0.5 rounded-full shrink-0"
                  :class="statusMeta(m.status).pill"
                >
                  {{ statusMeta(m.status).label }}
                </span>
              </div>
              <div class="flex items-center justify-between gap-2 mt-1.5 text-xs text-on-muted">
                <span class="font-mono truncate">{{ m.host }}</span>
                <span class="text-on-subtle shrink-0">every {{ formatInterval(m.interval_sec) }}</span>
              </div>
            </button>
          </div>
        </div>

        <!-- Right Column: Device Editor -->
        <div class="xl:col-span-8">
          <div class="bg-on-surface border border-on-border rounded-2xl p-6 shadow-md">
            <div class="flex flex-wrap justify-between items-center gap-3 mb-6 border-b border-on-border-subtle pb-4">
              <div class="flex items-center gap-3">
                <h3 class="text-xl font-bold text-on-text">
                  {{ selectedId ? 'Edit Device' : 'Add New Device' }}
                </h3>
                <router-link
                  v-if="selectedId"
                  :to="{ path: '/devices', query: { id: selectedId } }"
                  class="text-xs font-semibold text-on-primary-text hover:underline"
                >
                  View in Overview &rarr;
                </router-link>
              </div>

              <!-- Ping Test Result Pill -->
              <div
                class="flex items-center gap-2 px-3 py-1 rounded-full border bg-on-elevated text-xs font-bold uppercase tracking-wider"
                :class="testState === 'ok'
                  ? 'border-on-accent/60 text-on-accent-text'
                  : testState === 'fail'
                    ? 'border-red-500/40 text-red-500'
                    : 'border-on-border text-on-muted'"
              >
                <span
                  class="inline-flex rounded-full h-2 w-2"
                  :class="testState === 'ok' ? 'bg-on-accent' : testState === 'fail' ? 'bg-red-500' : 'bg-on-subtle'"
                ></span>
                <span>{{ testLabel }}</span>
              </div>
            </div>

            <div
              v-if="feedbackMsg"
              class="mb-5 px-4 py-3 rounded-lg text-sm font-semibold border"
              :class="feedbackType === 'error'
                ? 'bg-red-500/10 border-red-500/30 text-red-500'
                : 'bg-on-accent/10 border-on-accent/40 text-on-accent-text'"
            >
              {{ feedbackMsg }}
            </div>

            <form @submit.prevent="saveMonitor" class="space-y-5">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Friendly Name</label>
                  <input
                    type="text"
                    v-model="form.name"
                    required
                    :disabled="!canEdit"
                    placeholder="e.g. Core Router, Office NAS"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed placeholder:text-on-subtle"
                  />
                </div>

                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Hostname or IP Address</label>
                  <input
                    type="text"
                    v-model="form.host"
                    required
                    :disabled="!canEdit"
                    placeholder="e.g. 192.168.1.1 or 1.1.1.1"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text font-mono focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed placeholder:text-on-subtle"
                  />
                </div>
              </div>

              <div class="grid grid-cols-1 md:grid-cols-3 gap-5">
                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Heartbeat Interval (sec)</label>
                  <input
                    type="number"
                    v-model.number="form.interval_sec"
                    min="10"
                    max="86400"
                    required
                    :disabled="!canEdit"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
                  />
                  <div class="flex gap-1.5 mt-2">
                    <button
                      v-for="preset in [15, 30, 60, 300]"
                      :key="preset"
                      type="button"
                      :disabled="!canEdit"
                      @click="form.interval_sec = preset"
                      class="px-2 py-0.5 rounded text-xs font-semibold border transition cursor-pointer disabled:opacity-50"
                      :class="form.interval_sec === preset
                        ? 'bg-on-primary text-on-primary-fg border-transparent'
                        : 'bg-on-elevated text-on-muted border-on-border-subtle hover:text-on-text'"
                    >
                      {{ formatInterval(preset) }}
                    </button>
                  </div>
                </div>

                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Retries Before Down</label>
                  <input
                    type="number"
                    v-model.number="form.retries"
                    min="0"
                    max="10"
                    required
                    :disabled="!canEdit"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
                  />
                  <p class="text-xs text-on-subtle mt-1.5">Extra failed pings before alerting offline.</p>
                </div>

                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Ping Timeout (sec)</label>
                  <input
                    type="number"
                    v-model.number="form.timeout_sec"
                    min="1"
                    max="30"
                    required
                    :disabled="!canEdit"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
                  />
                  <p class="text-xs text-on-subtle mt-1.5">Wait time per ICMP echo packet.</p>
                </div>
              </div>

              <!-- Toggles -->
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4 pt-2">
                <label
                  class="flex items-start gap-3 p-4 rounded-xl border border-on-border-subtle bg-on-elevated cursor-pointer"
                  :class="{ 'opacity-60 pointer-events-none': !canEdit }"
                >
                  <input type="checkbox" v-model="form.notify" class="mt-0.5 w-4 h-4 accent-on-primary rounded" />
                  <div>
                    <span class="block text-sm font-semibold text-on-text">Send Online / Offline Alerts</span>
                    <span class="block text-xs text-on-subtle mt-0.5">
                      Dispatches to Telegram / Mattermost configured in
                      <router-link to="/settings" class="text-on-primary-text hover:underline" @click.stop>General Settings</router-link>.
                    </span>
                  </div>
                </label>

                <label
                  class="flex items-start gap-3 p-4 rounded-xl border border-on-border-subtle bg-on-elevated cursor-pointer"
                  :class="{ 'opacity-60 pointer-events-none': !canEdit }"
                >
                  <input type="checkbox" v-model="form.enabled" class="mt-0.5 w-4 h-4 accent-on-primary rounded" />
                  <div>
                    <span class="block text-sm font-semibold text-on-text">Enable Ping Monitoring</span>
                    <span class="block text-xs text-on-subtle mt-0.5">Uncheck to pause checks without deleting history.</span>
                  </div>
                </label>
              </div>

              <!-- Action Row -->
              <div class="pt-5 flex flex-wrap justify-between items-center gap-3 border-t border-on-border-subtle">
                <button
                  type="button"
                  @click="testPing"
                  :disabled="!form.host.trim() || isTesting"
                  class="px-4 py-2 bg-on-elevated hover:bg-on-hover border border-on-border text-on-text rounded-lg font-semibold text-sm transition cursor-pointer disabled:opacity-50"
                >
                  {{ isTesting ? 'Pinging...' : 'Test Ping' }}
                </button>

                <div class="flex flex-wrap items-center gap-3">
                  <button
                    v-if="selectedId && canEdit"
                    type="button"
                    @click="deleteMonitor"
                    :disabled="isSaving"
                    class="px-4 py-2 bg-red-500/15 hover:bg-red-500/25 text-red-500 border border-red-500/30 rounded-lg font-bold text-sm transition cursor-pointer disabled:opacity-50"
                  >
                    Delete Device
                  </button>

                  <button
                    v-if="canEdit"
                    type="submit"
                    :disabled="isSaving"
                    class="px-5 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold text-sm transition shadow-sm cursor-pointer disabled:opacity-50"
                  >
                    {{ isSaving ? 'Saving...' : (selectedId ? 'Update Device' : 'Save Device') }}
                  </button>
                </div>
              </div>
            </form>
          </div>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { statusMeta, formatInterval, formatLatency } from './status'
import { useDialog } from '../../composables/useDialog'

const route = useRoute()
const router = useRouter()
const dialog = useDialog()
const appVersion = typeof __APP_VERSION__ !== 'undefined' ? __APP_VERSION__ : '0.0.5'

const monitors = ref([])
const selectedId = ref(null)
const currentUserRole = ref('')
const isSaving = ref(false)
const isTesting = ref(false)
const testState = ref('idle') // idle | ok | fail
const testLabel = ref('Not Tested')
const feedbackMsg = ref('')
const feedbackType = ref('success')

const canEdit = computed(() => currentUserRole.value && currentUserRole.value !== 'guest')

const defaultForm = () => ({
  id: 0,
  name: '',
  host: '',
  interval_sec: 60,
  retries: 1,
  timeout_sec: 2,
  notify: true,
  enabled: true
})

const form = ref(defaultForm())

const setFeedback = (msg, type = 'success') => {
  feedbackMsg.value = msg
  feedbackType.value = type
}

const resetTestState = () => {
  testState.value = 'idle'
  testLabel.value = 'Not Tested'
}

const resetFormForNew = () => {
  selectedId.value = null
  form.value = defaultForm()
  feedbackMsg.value = ''
  resetTestState()
  if (route.query.edit) {
    router.replace({ query: {} })
  }
}

const selectMonitor = (m) => {
  selectedId.value = m.id
  form.value = {
    id: m.id,
    name: m.name,
    host: m.host,
    interval_sec: m.interval_sec,
    retries: m.retries,
    timeout_sec: m.timeout_sec,
    notify: m.notify,
    enabled: m.enabled
  }
  feedbackMsg.value = ''
  resetTestState()
}

const fetchMonitors = async () => {
  try {
    const res = await fetch('/api/pingmon/monitors')
    const data = await res.json()
    if (Array.isArray(data)) {
      monitors.value = data
    }
  } catch (e) {
    console.error('Failed to load monitors:', e)
  }
}

const testPing = async () => {
  const host = form.value.host.trim()
  if (!host) return
  isTesting.value = true
  testState.value = 'idle'
  testLabel.value = 'Pinging...'
  try {
    const res = await fetch('/api/pingmon/test', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ host, timeout_sec: form.value.timeout_sec || 2 })
    })
    const data = await res.json()
    if (res.ok && data.ok) {
      testState.value = 'ok'
      testLabel.value = `Online · ${formatLatency(data.latency_ms)}`
    } else {
      testState.value = 'fail'
      testLabel.value = data.message || data.error || 'Unreachable'
    }
  } catch (e) {
    testState.value = 'fail'
    testLabel.value = 'Request Failed'
  } finally {
    isTesting.value = false
  }
}

const saveMonitor = async () => {
  const isUpdate = Boolean(selectedId.value)
  isSaving.value = true
  feedbackMsg.value = ''
  try {
    const res = await fetch('/api/pingmon/monitors', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        id: selectedId.value || 0,
        name: form.value.name.trim(),
        host: form.value.host.trim(),
        interval_sec: Number(form.value.interval_sec) || 60,
        retries: Number(form.value.retries) || 0,
        timeout_sec: Number(form.value.timeout_sec) || 2,
        notify: Boolean(form.value.notify),
        enabled: Boolean(form.value.enabled)
      })
    })
    const data = await res.json()
    if (!res.ok) {
      const errMsg = data.error || 'Failed to save device.'
      setFeedback(errMsg, 'error')
      dialog.toast.error('Save failed', errMsg)
      return
    }
    const savedName = form.value.name.trim()
    await fetchMonitors()
    const saved = monitors.value.find(m => m.id === data.id)
    if (saved) selectMonitor(saved)
    dialog.toast.success(
      isUpdate ? 'Device updated' : 'Device added',
      `"${savedName}" is saved and queued for its next ping check.`
    )
  } catch (e) {
    setFeedback('Network error while saving device.', 'error')
    dialog.toast.error('Network error', 'Could not save device configuration.')
  } finally {
    isSaving.value = false
  }
}

const deleteMonitor = async () => {
  if (!selectedId.value) return
  const targetName = form.value.name
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: `Delete "${targetName}"?`,
    message: 'This will permanently remove this ping monitor along with all recorded heartbeats and uptime events.',
    confirmText: 'Delete Device',
    cancelText: 'Cancel'
  })
  if (!confirmed) return

  isSaving.value = true
  try {
    const res = await fetch(`/api/pingmon/monitors/${selectedId.value}`, { method: 'DELETE' })
    if (!res.ok) {
      const data = await res.json().catch(() => ({}))
      const errMsg = data.error || 'Failed to delete device.'
      setFeedback(errMsg, 'error')
      dialog.toast.error('Delete failed', errMsg)
      return
    }
    await fetchMonitors()
    resetFormForNew()
    dialog.toast.success('Device deleted', `"${targetName}" and its history were removed.`)
  } catch (e) {
    setFeedback('Network error while deleting device.', 'error')
    dialog.toast.error('Network error', 'Could not delete device.')
  } finally {
    isSaving.value = false
  }
}

onMounted(async () => {
  try {
    const res = await fetch('/api/auth/check')
    const data = await res.json()
    currentUserRole.value = data.role || ''
  } catch (e) { /* ignore */ }

  await fetchMonitors()
  const editId = route.query.edit ? Number(route.query.edit) : null
  if (editId) {
    const target = monitors.value.find(m => m.id === editId)
    if (target) selectMonitor(target)
  } else if (monitors.value.length > 0) {
    selectMonitor(monitors.value[0])
  }
})
</script>

<style scoped>
.custom-scrollbar::-webkit-scrollbar { width: 6px; }
.custom-scrollbar::-webkit-scrollbar-track { background: transparent; }
.custom-scrollbar::-webkit-scrollbar-thumb { background: var(--theme-border); border-radius: 4px; }
</style>
