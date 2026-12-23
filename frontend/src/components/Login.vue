<template>
  <div class="w-full min-h-screen bg-on-bg text-on-text flex flex-col items-center justify-between p-4 relative overflow-hidden">
    <!-- Subtle Ambient Theme Glows -->
    <div class="absolute -top-40 -left-40 w-[420px] h-[420px] bg-on-primary/15 rounded-full filter blur-[130px] opacity-50 pointer-events-none"></div>
    <div class="absolute -bottom-40 -right-40 w-[420px] h-[420px] bg-on-accent/12 rounded-full filter blur-[130px] opacity-45 pointer-events-none"></div>

    <!-- Theme Toggle -->
    <button
      type="button"
      @click="toggleTheme"
      class="absolute top-5 right-5 z-20 p-2.5 rounded-xl bg-on-surface border border-on-border text-on-muted hover:text-on-text hover:border-on-primary/50 transition cursor-pointer shadow-sm"
      :title="isDark ? 'Switch to Light Mode' : 'Switch to Night Mode'"
    >
      <svg v-if="isDark" xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-on-primary-text" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z" />
      </svg>
      <svg v-else xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-on-secondary-text" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20.354 15.354A9 9 0 018.646 3.646 9.003 9.003 0 0012 21a9.003 9.003 0 008.354-5.646z" />
      </svg>
    </button>

    <div class="flex-1 flex items-center justify-center w-full">
      <div class="bg-on-surface/95 border border-on-border rounded-2xl p-8 shadow-xl relative z-10 w-full max-w-md backdrop-blur-md">
        <div class="text-center mb-8">
          <div class="w-20 h-20 mx-auto mb-3 flex items-center justify-center">
            <img
              :src="opennetworkLogo"
              alt="opennetwork logo"
              class="w-full h-full object-contain drop-shadow-[0_6px_18px_rgba(99,102,241,0.3)]"
            />
          </div>
          <h2 class="text-2xl font-bold text-on-text tracking-tight">
            open<span class="text-on-primary-text">network</span>
          </h2>
          <p class="text-sm text-on-muted mt-1">
            {{ requires2FA ? 'Two-Factor Verification' : 'Network Monitoring Suite' }}
          </p>
        </div>

        <!-- STEP 1: USERNAME & PASSWORD -->
        <form v-if="!requires2FA" @submit.prevent="doLogin" class="space-y-5">
          <div v-if="errorMsg" class="bg-red-500/10 border border-red-500/30 text-red-500 px-4 py-3 rounded-lg text-sm text-center font-semibold">
            {{ errorMsg }}
          </div>

          <div>
            <label class="block text-sm font-bold uppercase text-on-muted mb-1.5 tracking-wider">Username</label>
            <input
              type="text"
              v-model="username"
              required
              autocomplete="username"
              class="w-full bg-on-input border border-on-border rounded-lg p-3 text-base text-on-text focus:border-on-primary outline-none transition placeholder:text-on-subtle"
              placeholder="admin"
            />
          </div>

          <div>
            <label class="block text-sm font-bold uppercase text-on-muted mb-1.5 tracking-wider">Password</label>
            <input
              type="password"
              v-model="password"
              required
              autocomplete="current-password"
              class="w-full bg-on-input border border-on-border rounded-lg p-3 text-base text-on-text focus:border-on-primary outline-none transition placeholder:text-on-subtle"
              placeholder="••••••••"
            />
          </div>

          <button
            type="submit"
            :disabled="isLoading"
            class="w-full py-3 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold transition shadow-md mt-4 disabled:opacity-50 uppercase tracking-wider text-sm cursor-pointer"
          >
            {{ isLoading ? 'Authenticating...' : 'Access Dashboard' }}
          </button>
        </form>

        <!-- STEP 2: 2FA AUTHENTICATOR / BACKUP CODE -->
        <form v-else @submit.prevent="doVerify2FA" class="space-y-5">
          <div class="flex items-center justify-center gap-2 px-3 py-2 rounded-xl bg-on-elevated border border-on-border-subtle text-xs text-on-muted">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-on-primary-text shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
            </svg>
            <span>Signing in as <strong class="text-on-text">{{ challengeUsername }}</strong></span>
          </div>

          <div v-if="errorMsg" class="bg-red-500/10 border border-red-500/30 text-red-500 px-4 py-3 rounded-lg text-sm text-center font-semibold">
            {{ errorMsg }}
          </div>

          <div>
            <label class="block text-xs font-bold uppercase text-on-muted mb-1.5 tracking-wider">
              {{ useBackupCode ? 'One-Time Recovery Code' : '6-Digit Authenticator Code' }}
            </label>
            <input
              ref="totpInputRef"
              type="text"
              v-model="totpCode"
              :inputmode="useBackupCode ? 'text' : 'numeric'"
              autocomplete="one-time-code"
              required
              :placeholder="useBackupCode ? 'XXXX-XXXX' : '000 000'"
              class="w-full bg-on-input border border-on-border rounded-lg p-3.5 text-center text-xl font-mono font-bold tracking-[0.3em] text-on-text focus:border-on-primary outline-none transition placeholder:text-on-subtle placeholder:tracking-widest"
            />
          </div>

          <button
            type="submit"
            :disabled="isLoading"
            class="w-full py-3 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold transition shadow-md disabled:opacity-50 uppercase tracking-wider text-sm cursor-pointer"
          >
            {{ isLoading ? 'Verifying...' : 'Verify & Sign In' }}
          </button>

          <div class="flex items-center justify-between text-xs pt-1">
            <button
              type="button"
              @click="toggleBackupMode"
              class="text-on-primary-text font-semibold hover:underline cursor-pointer"
            >
              {{ useBackupCode ? 'Use 6-digit authenticator code' : 'Use a backup recovery code' }}
            </button>
            <button
              type="button"
              @click="resetToPasswordStep"
              class="text-on-muted hover:text-on-text font-semibold cursor-pointer"
            >
              &larr; Back
            </button>
          </div>
        </form>
      </div>
    </div>

    <footer class="py-3 text-center relative z-10">
      <p class="text-xs text-on-subtle tracking-wide">
        a product family of
        <a
          href="https://openslops.com"
          target="_blank"
          rel="noopener noreferrer"
          class="text-on-muted hover:text-on-primary-text transition-colors underline decoration-on-border underline-offset-2"
        >
          openslops.com
        </a>
      </p>
    </footer>
  </div>
</template>

<script setup>
import { ref, nextTick } from 'vue'
import { useTheme } from '../composables/useTheme'
import { useDialog } from '../composables/useDialog'
import opennetworkLogo from '../assets/opennetwork-logo-mark.png'

const emit = defineEmits(['login-success'])
const { isDark, toggleTheme } = useTheme()
const dialog = useDialog()

const username = ref('')
const password = ref('')
const errorMsg = ref('')
const isLoading = ref(false)

// Step 2 (2FA) state
const requires2FA = ref(false)
const challengeToken = ref('')
const challengeUsername = ref('')
const totpCode = ref('')
const useBackupCode = ref(false)
const totpInputRef = ref(null)

const toggleBackupMode = () => {
  useBackupCode.value = !useBackupCode.value
  totpCode.value = ''
  errorMsg.value = ''
  nextTick(() => totpInputRef.value?.focus())
}

const resetToPasswordStep = () => {
  requires2FA.value = false
  challengeToken.value = ''
  challengeUsername.value = ''
  totpCode.value = ''
  useBackupCode.value = false
  errorMsg.value = ''
}

const doLogin = async () => {
  isLoading.value = true
  errorMsg.value = ''

  try {
    const res = await fetch('/api/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username: username.value, password: password.value })
    })

    const data = await res.json()

    if (res.ok && data.requires_2fa) {
      requires2FA.value = true
      challengeToken.value = data.challenge_token
      challengeUsername.value = data.username || username.value
      totpCode.value = ''
      useBackupCode.value = false
      nextTick(() => totpInputRef.value?.focus())
      return
    }

    if (res.ok && data.token) {
      localStorage.setItem('opennetwork_token', data.token)
      localStorage.setItem('opennetwork_username', data.username)
      emit('login-success')
    } else {
      errorMsg.value = data.error || 'Authentication failed.'
    }
  } catch (err) {
    errorMsg.value = 'Network error. Is the backend running?'
  } finally {
    isLoading.value = false
  }
}

const doVerify2FA = async () => {
  isLoading.value = true
  errorMsg.value = ''

  try {
    const res = await fetch('/api/auth/verify-2fa', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        challenge_token: challengeToken.value,
        code: totpCode.value
      })
    })
    const data = await res.json().catch(() => ({}))

    if (res.ok && data.token) {
      localStorage.setItem('opennetwork_token', data.token)
      localStorage.setItem('opennetwork_username', data.username)
      if (data.used_backup_code) {
        dialog.toast.info('Backup code used', 'Consider regenerating backup codes in General Settings → Security (2FA).')
      }
      emit('login-success')
    } else {
      errorMsg.value = data.error || 'Invalid verification code.'
      if (res.status === 429 || (data.error && data.error.toLowerCase().includes('expired'))) {
        resetToPasswordStep()
        errorMsg.value = data.error
      }
    }
  } catch {
    errorMsg.value = 'Network error verifying 2FA code.'
  } finally {
    isLoading.value = false
  }
}
</script>
