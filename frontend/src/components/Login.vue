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
          <div class="w-14 h-14 bg-on-primary/15 text-on-primary-text rounded-2xl flex items-center justify-center mx-auto mb-4 border border-on-primary/35">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-7 w-7" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.2" d="M3 15h4l3-8 4 10 3-6 2 4h2" />
            </svg>
          </div>
          <h2 class="text-2xl font-bold text-on-text tracking-tight">
            open<span class="text-on-primary-text">network</span>
          </h2>
          <p class="text-sm text-on-muted mt-1">
            Network Monitoring Suite
          </p>
        </div>

        <form @submit.prevent="doLogin" class="space-y-5">
          <div v-if="errorMsg" class="bg-red-500/10 border border-red-500/30 text-red-500 px-4 py-3 rounded-lg text-sm text-center font-semibold">
            {{ errorMsg }}
          </div>

          <div>
            <label class="block text-sm font-bold uppercase text-on-muted mb-1.5 tracking-wider">Username</label>
            <input
              type="text"
              v-model="username"
              required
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
import { ref } from 'vue'
import { useTheme } from '../composables/useTheme'

const emit = defineEmits(['login-success'])
const { isDark, toggleTheme } = useTheme()

const username = ref('')
const password = ref('')
const errorMsg = ref('')
const isLoading = ref(false)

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

    if (res.ok) {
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
</script>
