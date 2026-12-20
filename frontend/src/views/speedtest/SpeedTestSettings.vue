<template>
  <main class="flex-1 p-4 md:p-6">
    <div class="max-w-3xl mx-auto space-y-6">
      <!-- Page Header -->
      <div class="border-b border-on-border pb-5">
        <div class="flex items-center gap-2.5">
          <h2 class="text-2xl font-bold text-on-text">Speed Test Settings</h2>
          <span class="text-xs font-mono font-bold px-2 py-0.5 rounded-full bg-on-primary/15 text-on-primary-text border border-on-primary/30">
            v{{ appVersion }}
          </span>
        </div>
        <p class="text-on-muted mt-1 text-base">
          Choose your Local country for domestic speed tests and tune test streams &amp; duration.
        </p>
      </div>

      <!-- Settings Form Card -->
      <form @submit.prevent="saveConfig" class="bg-on-surface border border-on-border rounded-2xl p-6 shadow-md space-y-6">
        <!-- Local Country Picker -->
        <div>
          <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Local Country (Home Region)</label>
          <p class="text-xs text-on-subtle mb-2.5">
            Pinned as the primary <strong>Local</strong> quick-select button on the Speed Test page and used to classify Local vs Overseas test history.
          </p>
          <select
            v-model="form.local_country_code"
            :disabled="!canEdit"
            class="w-full bg-on-input border border-on-border rounded-lg p-3 text-sm font-semibold text-on-text focus:border-on-primary outline-none disabled:opacity-60"
          >
            <optgroup v-for="(list, region) in countriesByRegion" :key="region" :label="region">
              <option v-for="c in list" :key="c.code" :value="c.code">
                {{ c.flag }} {{ c.name }} ({{ c.code }})
              </option>
            </optgroup>
          </select>
        </div>

        <!-- Engine Tuning -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-5 pt-4 border-t border-on-border-subtle">
          <div>
            <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Parallel Streams</label>
            <div class="flex gap-1.5">
              <button
                v-for="s in [2, 4, 6, 8]"
                :key="s"
                type="button"
                :disabled="!canEdit"
                @click="form.streams = s"
                class="flex-1 py-2 rounded-lg text-sm font-bold border transition cursor-pointer disabled:opacity-50"
                :class="form.streams === s
                  ? 'bg-on-primary text-on-primary-fg border-transparent shadow-sm'
                  : 'bg-on-elevated text-on-muted border-on-border-subtle hover:text-on-text'"
              >
                {{ s }}
              </button>
            </div>
            <p class="text-xs text-on-subtle mt-1.5">6 streams saturates high-speed fiber links accurately.</p>
          </div>

          <div>
            <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Duration per Phase</label>
            <div class="flex gap-1.5">
              <button
                v-for="d in [5, 8, 10, 15]"
                :key="d"
                type="button"
                :disabled="!canEdit"
                @click="form.duration_sec = d"
                class="flex-1 py-2 rounded-lg text-sm font-bold border transition cursor-pointer disabled:opacity-50"
                :class="form.duration_sec === d
                  ? 'bg-on-primary text-on-primary-fg border-transparent shadow-sm'
                  : 'bg-on-elevated text-on-muted border-on-border-subtle hover:text-on-text'"
              >
                {{ d }}s
              </button>
            </div>
            <p class="text-xs text-on-subtle mt-1.5">Applied separately to Download and Upload phases.</p>
          </div>
        </div>

        <div class="pt-4 border-t border-on-border-subtle flex justify-end gap-3">
          <router-link
            to="/speedtest"
            class="px-4 py-2 bg-on-elevated hover:bg-on-hover border border-on-border text-on-text rounded-lg font-semibold text-sm transition"
          >
            Back to Speed Test
          </router-link>
          <button
            v-if="canEdit"
            type="submit"
            :disabled="isSaving"
            class="px-5 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold text-sm transition shadow-sm cursor-pointer disabled:opacity-50"
          >
            {{ isSaving ? 'Saving...' : 'Save Settings' }}
          </button>
        </div>
      </form>

      <!-- Danger Zone: Clear History -->
      <div v-if="canEdit" class="bg-red-500/5 border border-red-500/25 rounded-2xl p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h4 class="text-base font-bold text-red-500">Clear Speed Test History</h4>
          <p class="text-xs text-on-muted mt-0.5">Permanently remove all recorded local and overseas speed test runs.</p>
        </div>
        <button
          type="button"
          @click="clearHistory"
          :disabled="isClearing"
          class="px-4 py-2 bg-red-500/15 hover:bg-red-500/25 text-red-500 border border-red-500/35 rounded-lg font-bold text-sm transition cursor-pointer shrink-0 disabled:opacity-50"
        >
          {{ isClearing ? 'Clearing...' : 'Clear History' }}
        </button>
      </div>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDialog } from '../../composables/useDialog'

const dialog = useDialog()
const appVersion = typeof __APP_VERSION__ !== 'undefined' ? __APP_VERSION__ : '0.1.1'

const currentUserRole = ref('')
const canEdit = computed(() => currentUserRole.value && currentUserRole.value !== 'guest')

const countries = ref([])
const form = ref({
  local_country_code: 'KH',
  streams: 6,
  duration_sec: 8
})
const isSaving = ref(false)
const isClearing = ref(false)

const countriesByRegion = computed(() => {
  const map = {}
  for (const c of countries.value) {
    if (!map[c.region]) map[c.region] = []
    map[c.region].push(c)
  }
  return map
})

const fetchConfig = async () => {
  try {
    const res = await fetch('/api/speedtest/config')
    if (res.ok) {
      const data = await res.json()
      countries.value = data.countries || []
      form.value = {
        local_country_code: data.local_country_code || 'KH',
        streams: data.streams || 6,
        duration_sec: data.duration_sec || 8
      }
    }
  } catch (e) {
    console.error('Failed loading speedtest settings', e)
  }
}

const saveConfig = async () => {
  isSaving.value = true
  try {
    const res = await fetch('/api/speedtest/config', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(form.value)
    })
    const data = await res.json().catch(() => ({}))
    if (res.ok) {
      dialog.toast.success('Settings saved', `Local country set to ${data.local_flag || ''} ${data.local_country || form.value.local_country_code}.`)
    } else {
      dialog.toast.error('Save failed', data.error || 'Could not save settings.')
    }
  } catch (e) {
    dialog.toast.error('Network error', 'Could not save settings.')
  } finally {
    isSaving.value = false
  }
}

const clearHistory = async () => {
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: 'Clear all speed test history?',
    message: 'This will permanently delete every recorded speed test result from SQLite.',
    confirmText: 'Clear All',
    cancelText: 'Cancel'
  })
  if (!confirmed) return

  isClearing.value = true
  try {
    const res = await fetch('/api/speedtest/history', { method: 'DELETE' })
    if (res.ok) {
      dialog.toast.success('History cleared', 'All speed test records were removed.')
    } else {
      dialog.toast.error('Action failed', 'Could not clear history.')
    }
  } catch (e) {
    dialog.toast.error('Network error', 'Could not reach backend.')
  } finally {
    isClearing.value = false
  }
}

onMounted(async () => {
  try {
    const res = await fetch('/api/auth/check')
    const data = await res.json()
    currentUserRole.value = data.role || ''
  } catch (e) { /* ignore */ }
  await fetchConfig()
})
</script>
