<template>
  <div class="bg-on-surface border border-on-border rounded-xl p-6 sm:p-8 shadow-xl space-y-6">
    <div class="flex flex-wrap items-start justify-between gap-4 border-b border-on-border-subtle pb-5">
      <div>
        <div class="flex flex-wrap items-center gap-2.5">
          <h3 class="text-xl font-bold text-on-text">Two-Factor Authentication (2FA)</h3>
          <span
            class="inline-flex items-center gap-1.5 text-xs font-bold uppercase px-2.5 py-0.5 rounded-full border"
            :class="status.enabled
              ? 'bg-emerald-500/15 text-emerald-500 border-emerald-500/35'
              : 'bg-on-elevated text-on-muted border-on-border'"
          >
            <span class="w-1.5 h-1.5 rounded-full" :class="status.enabled ? 'bg-emerald-500' : 'bg-on-subtle'"></span>
            {{ status.enabled ? 'Enabled' : 'Optional · Off' }}
          </span>
        </div>
        <p class="text-sm text-on-muted mt-1">
          Protect your account (<span class="font-semibold text-on-text">{{ username }}</span>) with free time-based 6-digit codes from Google Authenticator, Apple Passwords, Bitwarden, Microsoft Authenticator, or Authy.
        </p>
      </div>
    </div>

    <!-- Status Overview Card -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <div class="bg-on-elevated border border-on-border-subtle rounded-xl p-5 flex flex-col justify-between gap-3">
        <div>
          <span class="text-xs font-bold uppercase tracking-wider text-on-subtle">Authenticator App (TOTP)</span>
          <p class="text-sm text-on-muted mt-1.5">
            {{ status.enabled
              ? 'Your account requires a 6-digit rotating code from your authenticator app every time you sign in.'
              : 'Optional security upgrade. No external service or paid subscription required — works 100% offline.' }}
          </p>
        </div>

        <div class="flex flex-wrap gap-2.5 pt-1">
          <button
            v-if="!status.enabled"
            type="button"
            @click="openSetupModal"
            class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg text-sm font-bold hover:opacity-90 transition cursor-pointer shadow-sm"
          >
            Enable 2FA
          </button>

          <button
            v-else
            type="button"
            @click="openDisableModal"
            class="px-4 py-2 bg-red-500/15 hover:bg-red-500/25 text-red-500 border border-red-500/35 rounded-lg text-sm font-bold transition cursor-pointer"
          >
            Disable 2FA
          </button>
        </div>
      </div>

      <div class="bg-on-elevated border border-on-border-subtle rounded-xl p-5 flex flex-col justify-between gap-3">
        <div>
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-bold uppercase tracking-wider text-on-subtle">Recovery Backup Codes</span>
            <span v-if="status.enabled" class="text-xs font-mono font-bold px-2 py-0.5 rounded bg-on-surface border border-on-border text-on-text">
              {{ status.backup_codes_remaining }} / 8 left
            </span>
          </div>
          <p class="text-sm text-on-muted mt-1.5">
            {{ status.enabled
              ? 'One-time codes let you sign in if you ever lose access to your phone. Each code can only be used once.'
              : '8 single-use recovery codes are generated automatically when you activate 2FA.' }}
          </p>
        </div>

        <div v-if="status.enabled" class="pt-1">
          <button
            type="button"
            @click="openRegenModal"
            class="px-4 py-2 bg-on-surface hover:bg-on-hover border border-on-border text-on-text rounded-lg text-sm font-semibold transition cursor-pointer"
          >
            Regenerate Backup Codes
          </button>
        </div>
      </div>
    </div>

    <!-- Setup 2FA Modal -->
    <AppModal
      :open="setupModalOpen"
      title="Enable Two-Factor Authentication"
      subtitle="Link your account to Google Authenticator or any RFC 6238 TOTP app."
      size="md"
      :close-on-backdrop="setupStep !== 3"
      @close="closeSetupModal"
    >
      <!-- Step 1: Confirm Password -->
      <form v-if="setupStep === 1" id="totp-setup-pw-form" @submit.prevent="startSetup" class="space-y-4">
        <p class="text-sm text-on-muted">
          Confirm your current password to generate a private authenticator QR code.
        </p>
        <div v-if="modalError" class="bg-red-500/10 border border-red-500/30 text-red-500 px-3.5 py-2.5 rounded-lg text-sm font-semibold">
          {{ modalError }}
        </div>
        <div>
          <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1.5">Current Password</label>
          <input
            v-model="setupPassword"
            type="password"
            required
            autocomplete="current-password"
            placeholder="Enter your password"
            class="w-full bg-on-input border border-on-border rounded-lg px-3.5 py-2.5 text-sm text-on-text focus:outline-none focus:border-on-primary"
          />
        </div>
      </form>

      <!-- Step 2: Scan QR Code & Enter 6-Digit Code -->
      <form v-else-if="setupStep === 2" id="totp-verify-form" @submit.prevent="confirmEnable" class="space-y-5">
        <div v-if="modalError" class="bg-red-500/10 border border-red-500/30 text-red-500 px-3.5 py-2.5 rounded-lg text-sm font-semibold">
          {{ modalError }}
        </div>

        <div class="flex flex-col items-center gap-3">
          <div class="p-3 bg-white rounded-xl border border-on-border shadow-sm">
            <img v-if="qrDataUrl" :src="qrDataUrl" alt="2FA QR Code" class="w-48 h-48 block" />
          </div>
          <p class="text-xs text-on-muted text-center max-w-sm">
            Open <strong>Google Authenticator</strong> (or any TOTP app), tap <strong>+</strong> → <strong>Scan a QR code</strong>.
          </p>
        </div>

        <div class="bg-on-elevated border border-on-border-subtle rounded-xl p-3.5">
          <div class="flex items-center justify-between gap-2 mb-1">
            <span class="text-[11px] font-bold uppercase tracking-wider text-on-subtle">Manual Setup Key</span>
            <button
              type="button"
              @click="copyText(setupSecret, 'Secret key copied')"
              class="text-xs font-semibold text-on-primary-text hover:underline cursor-pointer"
            >
              Copy Key
            </button>
          </div>
          <code class="block text-xs sm:text-sm font-mono font-bold text-on-text break-all tracking-wider select-all">
            {{ formattedSecret }}
          </code>
        </div>

        <div>
          <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1.5">
            Enter 6-Digit Code to Activate
          </label>
          <input
            v-model="verifyCode"
            type="text"
            inputmode="numeric"
            autocomplete="one-time-code"
            maxlength="8"
            required
            placeholder="000 000"
            class="w-full bg-on-input border border-on-border rounded-lg px-4 py-3 text-center text-xl font-mono font-bold tracking-[0.35em] text-on-text focus:outline-none focus:border-on-primary"
          />
        </div>
      </form>

      <!-- Step 3: Save One-Time Backup Codes -->
      <div v-else-if="setupStep === 3" class="space-y-4">
        <div class="bg-emerald-500/10 border border-emerald-500/30 rounded-xl p-3.5 text-sm text-emerald-500 font-semibold">
          Two-factor authentication is now active! Save these one-time recovery codes in a safe place — they will not be shown again.
        </div>

        <div class="grid grid-cols-2 gap-2.5 bg-on-elevated border border-on-border rounded-xl p-4">
          <code
            v-for="c in freshBackupCodes"
            :key="c"
            class="text-center font-mono text-sm font-bold text-on-text bg-on-surface border border-on-border-subtle rounded-lg py-2 tracking-wider select-all"
          >
            {{ c }}
          </code>
        </div>

        <div class="flex flex-wrap gap-2">
          <button
            type="button"
            @click="copyText(freshBackupCodes.join('\n'), 'Backup codes copied')"
            class="flex-1 px-3.5 py-2 rounded-lg text-xs font-bold bg-on-elevated hover:bg-on-hover border border-on-border text-on-text transition cursor-pointer"
          >
            Copy All Codes
          </button>
          <button
            type="button"
            @click="downloadBackupCodes"
            class="flex-1 px-3.5 py-2 rounded-lg text-xs font-bold bg-on-primary/15 hover:bg-on-primary/25 border border-on-primary/35 text-on-primary-text transition cursor-pointer"
          >
            Download .txt
          </button>
        </div>
      </div>

      <template #footer>
        <div class="flex justify-end gap-2.5">
          <button
            v-if="setupStep !== 3"
            type="button"
            @click="closeSetupModal"
            class="px-4 py-2 rounded-lg text-sm font-semibold bg-on-elevated hover:bg-on-hover border border-on-border text-on-muted hover:text-on-text transition cursor-pointer"
          >
            Cancel
          </button>

          <button
            v-if="setupStep === 1"
            type="submit"
            form="totp-setup-pw-form"
            :disabled="isSubmitting"
            class="px-4 py-2 rounded-lg text-sm font-bold bg-on-primary text-on-primary-fg hover:opacity-90 transition cursor-pointer disabled:opacity-50"
          >
            {{ isSubmitting ? 'Generating...' : 'Continue' }}
          </button>

          <button
            v-else-if="setupStep === 2"
            type="submit"
            form="totp-verify-form"
            :disabled="isSubmitting"
            class="px-4 py-2 rounded-lg text-sm font-bold bg-on-accent text-on-accent-fg hover:opacity-90 transition cursor-pointer disabled:opacity-50"
          >
            {{ isSubmitting ? 'Verifying...' : 'Verify & Activate 2FA' }}
          </button>

          <button
            v-else
            type="button"
            @click="closeSetupModal"
            class="px-5 py-2 rounded-lg text-sm font-bold bg-on-primary text-on-primary-fg hover:opacity-90 transition cursor-pointer"
          >
            I Saved My Codes
          </button>
        </div>
      </template>
    </AppModal>

    <!-- Disable 2FA Modal -->
    <AppModal
      :open="disableModalOpen"
      title="Disable Two-Factor Authentication"
      subtitle="Verify your password and authenticator code to turn off 2FA."
      size="md"
      @close="disableModalOpen = false"
    >
      <form id="totp-disable-form" @submit.prevent="confirmDisable" class="space-y-4">
        <div v-if="modalError" class="bg-red-500/10 border border-red-500/30 text-red-500 px-3.5 py-2.5 rounded-lg text-sm font-semibold">
          {{ modalError }}
        </div>

        <div>
          <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1.5">Current Password</label>
          <input
            v-model="actionPassword"
            type="password"
            required
            class="w-full bg-on-input border border-on-border rounded-lg px-3.5 py-2.5 text-sm text-on-text focus:outline-none focus:border-on-primary"
          />
        </div>

        <div>
          <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1.5">6-Digit Code or Backup Code</label>
          <input
            v-model="actionCode"
            type="text"
            required
            placeholder="123456 or XXXX-XXXX"
            class="w-full bg-on-input border border-on-border rounded-lg px-3.5 py-2.5 text-sm font-mono text-on-text focus:outline-none focus:border-on-primary"
          />
        </div>
      </form>

      <template #footer>
        <div class="flex justify-end gap-2.5">
          <button
            type="button"
            @click="disableModalOpen = false"
            class="px-4 py-2 rounded-lg text-sm font-semibold bg-on-elevated hover:bg-on-hover border border-on-border text-on-muted hover:text-on-text transition cursor-pointer"
          >
            Cancel
          </button>
          <button
            type="submit"
            form="totp-disable-form"
            :disabled="isSubmitting"
            class="px-4 py-2 rounded-lg text-sm font-bold bg-red-500 hover:bg-red-600 text-white transition cursor-pointer disabled:opacity-50"
          >
            {{ isSubmitting ? 'Disabling...' : 'Disable 2FA' }}
          </button>
        </div>
      </template>
    </AppModal>

    <!-- Regenerate Backup Codes Modal -->
    <AppModal
      :open="regenModalOpen"
      title="Regenerate Backup Codes"
      subtitle="Invalidates all previous backup codes and creates 8 new single-use codes."
      size="md"
      @close="regenModalOpen = false"
    >
      <form v-if="freshBackupCodes.length === 0" id="totp-regen-form" @submit.prevent="confirmRegen" class="space-y-4">
        <div v-if="modalError" class="bg-red-500/10 border border-red-500/30 text-red-500 px-3.5 py-2.5 rounded-lg text-sm font-semibold">
          {{ modalError }}
        </div>

        <div>
          <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1.5">Current Password</label>
          <input
            v-model="actionPassword"
            type="password"
            required
            class="w-full bg-on-input border border-on-border rounded-lg px-3.5 py-2.5 text-sm text-on-text focus:outline-none focus:border-on-primary"
          />
        </div>

        <div>
          <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1.5">6-Digit Authenticator Code</label>
          <input
            v-model="actionCode"
            type="text"
            inputmode="numeric"
            required
            placeholder="000 000"
            class="w-full bg-on-input border border-on-border rounded-lg px-3.5 py-2.5 text-sm font-mono text-on-text focus:outline-none focus:border-on-primary"
          />
        </div>
      </form>

      <div v-else class="space-y-4">
        <div class="bg-emerald-500/10 border border-emerald-500/30 rounded-xl p-3.5 text-sm text-emerald-500 font-semibold">
          New backup codes generated. Previous unused codes are no longer valid.
        </div>
        <div class="grid grid-cols-2 gap-2.5 bg-on-elevated border border-on-border rounded-xl p-4">
          <code
            v-for="c in freshBackupCodes"
            :key="c"
            class="text-center font-mono text-sm font-bold text-on-text bg-on-surface border border-on-border-subtle rounded-lg py-2 tracking-wider select-all"
          >
            {{ c }}
          </code>
        </div>
        <div class="flex gap-2">
          <button
            type="button"
            @click="copyText(freshBackupCodes.join('\n'), 'Backup codes copied')"
            class="flex-1 px-3.5 py-2 rounded-lg text-xs font-bold bg-on-elevated hover:bg-on-hover border border-on-border text-on-text transition cursor-pointer"
          >
            Copy All Codes
          </button>
          <button
            type="button"
            @click="downloadBackupCodes"
            class="flex-1 px-3.5 py-2 rounded-lg text-xs font-bold bg-on-primary/15 hover:bg-on-primary/25 border border-on-primary/35 text-on-primary-text transition cursor-pointer"
          >
            Download .txt
          </button>
        </div>
      </div>

      <template #footer>
        <div class="flex justify-end gap-2.5">
          <button
            v-if="freshBackupCodes.length === 0"
            type="button"
            @click="regenModalOpen = false"
            class="px-4 py-2 rounded-lg text-sm font-semibold bg-on-elevated hover:bg-on-hover border border-on-border text-on-muted hover:text-on-text transition cursor-pointer"
          >
            Cancel
          </button>
          <button
            v-if="freshBackupCodes.length === 0"
            type="submit"
            form="totp-regen-form"
            :disabled="isSubmitting"
            class="px-4 py-2 rounded-lg text-sm font-bold bg-on-primary text-on-primary-fg hover:opacity-90 transition cursor-pointer disabled:opacity-50"
          >
            {{ isSubmitting ? 'Generating...' : 'Generate New Codes' }}
          </button>
          <button
            v-else
            type="button"
            @click="regenModalOpen = false"
            class="px-5 py-2 rounded-lg text-sm font-bold bg-on-primary text-on-primary-fg hover:opacity-90 transition cursor-pointer"
          >
            Done
          </button>
        </div>
      </template>
    </AppModal>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import QRCode from 'qrcode'
import AppModal from './AppModal.vue'
import { useDialog } from '../composables/useDialog'

const props = defineProps({
  username: { type: String, default: '' }
})

const emit = defineEmits(['changed'])
const dialog = useDialog()

const status = ref({ enabled: false, backup_codes_remaining: 0 })
const isSubmitting = ref(false)
const modalError = ref('')

// Setup modal state
const setupModalOpen = ref(false)
const setupStep = ref(1)
const setupPassword = ref('')
const setupSecret = ref('')
const qrDataUrl = ref('')
const verifyCode = ref('')
const freshBackupCodes = ref([])

// Disable / Regen modal state
const disableModalOpen = ref(false)
const regenModalOpen = ref(false)
const actionPassword = ref('')
const actionCode = ref('')

const formattedSecret = computed(() =>
  setupSecret.value.replace(/(.{4})/g, '$1 ').trim()
)

const authHeaders = () => ({
  'Content-Type': 'application/json',
  'Authorization': `Bearer ${localStorage.getItem('opennetwork_token') || ''}`
})

const fetchStatus = async () => {
  try {
    const res = await fetch('/api/auth/2fa/status', {
      headers: { 'Authorization': `Bearer ${localStorage.getItem('opennetwork_token') || ''}` }
    })
    if (res.ok) {
      status.value = await res.json()
    }
  } catch (e) {
    console.error('Failed loading 2FA status:', e)
  }
}

const openSetupModal = () => {
  setupStep.value = 1
  setupPassword.value = ''
  setupSecret.value = ''
  qrDataUrl.value = ''
  verifyCode.value = ''
  freshBackupCodes.value = []
  modalError.value = ''
  setupModalOpen.value = true
}

const closeSetupModal = () => {
  setupModalOpen.value = false
  setupPassword.value = ''
  verifyCode.value = ''
  freshBackupCodes.value = []
}

const startSetup = async () => {
  isSubmitting.value = true
  modalError.value = ''
  try {
    const res = await fetch('/api/auth/2fa/setup', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify({ password: setupPassword.value })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      modalError.value = data.error || 'Could not start 2FA setup.'
      return
    }
    setupSecret.value = data.secret
    qrDataUrl.value = await QRCode.toDataURL(data.otpauth_url, {
      width: 220,
      margin: 2,
      color: { dark: '#0f172a', light: '#ffffff' }
    })
    setupStep.value = 2
  } catch {
    modalError.value = 'Network error starting 2FA setup.'
  } finally {
    isSubmitting.value = false
  }
}

const confirmEnable = async () => {
  isSubmitting.value = true
  modalError.value = ''
  try {
    const res = await fetch('/api/auth/2fa/enable', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify({ code: verifyCode.value })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      modalError.value = data.error || 'Invalid 6-digit code.'
      return
    }
    freshBackupCodes.value = Array.isArray(data.backup_codes) ? data.backup_codes : []
    setupStep.value = 3
    await fetchStatus()
    emit('changed')
    dialog.toast.success('2FA enabled', 'Two-factor authentication is now active on your account.')
  } catch {
    modalError.value = 'Network error activating 2FA.'
  } finally {
    isSubmitting.value = false
  }
}

const openDisableModal = () => {
  actionPassword.value = ''
  actionCode.value = ''
  modalError.value = ''
  disableModalOpen.value = true
}

const confirmDisable = async () => {
  isSubmitting.value = true
  modalError.value = ''
  try {
    const res = await fetch('/api/auth/2fa/disable', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify({ password: actionPassword.value, code: actionCode.value })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      modalError.value = data.error || 'Could not disable 2FA.'
      return
    }
    disableModalOpen.value = false
    await fetchStatus()
    emit('changed')
    dialog.toast.success('2FA disabled', 'Two-factor authentication has been turned off.')
  } catch {
    modalError.value = 'Network error disabling 2FA.'
  } finally {
    isSubmitting.value = false
  }
}

const openRegenModal = () => {
  actionPassword.value = ''
  actionCode.value = ''
  freshBackupCodes.value = []
  modalError.value = ''
  regenModalOpen.value = true
}

const confirmRegen = async () => {
  isSubmitting.value = true
  modalError.value = ''
  try {
    const res = await fetch('/api/auth/2fa/backup-codes', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify({ password: actionPassword.value, code: actionCode.value })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      modalError.value = data.error || 'Could not regenerate backup codes.'
      return
    }
    freshBackupCodes.value = Array.isArray(data.backup_codes) ? data.backup_codes : []
    await fetchStatus()
    dialog.toast.success('Backup codes updated', 'Save your new recovery codes securely.')
  } catch {
    modalError.value = 'Network error regenerating codes.'
  } finally {
    isSubmitting.value = false
  }
}

const copyText = async (text, label) => {
  try {
    await navigator.clipboard.writeText(text)
    dialog.toast.success('Copied', label)
  } catch {
    dialog.toast.error('Copy failed', 'Please copy the text manually.')
  }
}

const downloadBackupCodes = () => {
  const content = [
    `opennetwork — Two-Factor Authentication Backup Codes`,
    `Account: ${props.username || 'user'}`,
    `Generated: ${new Date().toISOString()}`,
    ``,
    `Each code can be used ONCE if you lose access to your authenticator app:`,
    ...freshBackupCodes.value
  ].join('\n')
  const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `opennetwork-2fa-backup-codes-${props.username || 'user'}.txt`
  a.click()
  URL.revokeObjectURL(url)
}

onMounted(fetchStatus)
defineExpose({ fetchStatus })
</script>
