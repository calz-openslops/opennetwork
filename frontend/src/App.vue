<template>
  <div v-if="!isAuthenticated" class="min-h-screen bg-on-bg text-on-text flex items-center justify-center">
    <Login @login-success="verifyToken" />
  </div>

  <div v-else class="min-h-screen flex flex-col font-sans bg-on-bg text-on-text relative">
    <!-- ============ PERSISTENT TOP HEADER (`opennetwork` always stays visible) ============ -->
    <header
      class="border-b border-on-border px-4 md:px-5 sticky top-0 z-40 backdrop-blur-md"
      style="background-color: var(--theme-header-bg);"
    >
      <div class="flex justify-between items-center gap-4 min-h-[60px] py-2">
        <div class="flex items-center gap-3 min-w-0">
          <!-- Mobile open-sidebar button -->
          <button
            type="button"
            @click="isMobileSidebarOpen = true"
            class="md:hidden p-2 rounded-lg bg-on-surface border border-on-border text-on-muted hover:text-on-text hover:border-on-primary/50 transition cursor-pointer shrink-0"
            title="Open sidebar"
            aria-label="Open sidebar"
          >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6a2 2 0 012-2h12a2 2 0 012 2v12a2 2 0 01-2 2H6a2 2 0 01-2-2V6zm5-2v16m3-10l2 2-2 2" />
            </svg>
          </button>

          <!-- Brand mark + wordmark (always stays visible even when sidebar is closed) -->
          <router-link to="/" class="flex items-center gap-2.5 group shrink-0">
            <img
              :src="opennetworkLogo"
              alt="opennetwork logo"
              class="w-9 h-9 object-contain shrink-0 transition-transform duration-200 group-hover:scale-105"
            />
            <h1 class="text-xl font-bold text-on-text tracking-tight">
              open<span class="text-on-primary-text">network</span>
            </h1>
          </router-link>

          <span class="hidden sm:block h-5 w-px bg-on-border mx-1 shrink-0"></span>

          <h2 class="hidden sm:block text-base md:text-lg font-bold text-on-text truncate">{{ currentTitle }}</h2>

          <!-- Per-tool section tabs -->
          <nav v-if="currentTool" class="hidden sm:flex items-center gap-1 bg-on-surface/80 p-1 rounded-xl border border-on-border-subtle">
            <router-link
              :to="currentTool.home"
              class="px-3 py-1 rounded-lg transition font-semibold text-sm"
              :class="$route.meta.section === 'overview' ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
            >
              Overview
            </router-link>
            <router-link
              :to="currentTool.settings"
              class="px-3 py-1 rounded-lg transition font-semibold text-sm"
              :class="$route.meta.section === 'settings' ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
            >
              Settings
            </router-link>
          </nav>
        </div>

        <div class="flex items-center gap-2.5 shrink-0">
          <button
            @click="toggleTheme"
            class="p-2 rounded-lg bg-on-surface border border-on-border text-on-muted hover:text-on-text hover:border-on-primary/50 transition cursor-pointer"
            :title="isDark ? 'Switch to Light Mode' : 'Switch to Night Mode'"
          >
            <svg v-if="isDark" xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-on-primary-text" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z" />
            </svg>
            <svg v-else xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-on-secondary-text" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20.354 15.354A9 9 0 018.646 3.646 9.003 9.003 0 0012 21a9.003 9.003 0 008.354-5.646z" />
            </svg>
          </button>

          <div class="hidden sm:flex items-center gap-2 px-3 py-1.5 bg-on-surface border border-on-border rounded-full">
            <span class="w-2 h-2 rounded-full bg-on-accent animate-pulse"></span>
            <span class="text-sm font-semibold tracking-wide text-on-text uppercase">{{ currentUsername }}</span>
          </div>

          <button
            @click="logout"
            class="px-3 py-1.5 border border-red-500/30 text-red-500 bg-red-500/10 hover:bg-red-500/20 text-sm font-semibold rounded-lg transition flex items-center gap-1.5 cursor-pointer"
          >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
            </svg>
            <span class="hidden sm:inline">Logout</span>
          </button>
        </div>
      </div>

      <!-- Mobile per-tool section tabs -->
      <nav v-if="currentTool" class="flex sm:hidden gap-2 pb-2.5">
        <router-link :to="currentTool.home" class="flex-1 text-center px-3 py-1 rounded-lg text-sm font-semibold"
          :class="$route.meta.section === 'overview' ? 'bg-on-primary text-on-primary-fg' : 'bg-on-elevated text-on-muted'">Overview</router-link>
        <router-link :to="currentTool.settings" class="flex-1 text-center px-3 py-1 rounded-lg text-sm font-semibold"
          :class="$route.meta.section === 'settings' ? 'bg-on-primary text-on-primary-fg' : 'bg-on-elevated text-on-muted'">Settings</router-link>
      </nav>
    </header>

    <!-- ============ BODY: SIDEBAR + MAIN CONTENT ============ -->
    <div class="flex-1 flex min-w-0">
      <!-- DESKTOP LEFT SIDEBAR (starts below header; collapses to compact icon rail) -->
      <aside
        class="hidden md:flex shrink-0 flex-col sticky top-[61px] h-[calc(100vh-61px)] border-r border-on-border bg-on-surface/55 backdrop-blur-md z-30 transition-all duration-200 ease-in-out overflow-hidden"
        :class="isSidebarOpen ? 'w-60' : 'w-[60px]'"
      >
        <!-- Sidebar toggle row (moved down below opennetwork header) -->
        <div
          class="flex items-center px-3 pt-3 pb-2 border-b border-on-border-subtle shrink-0"
          :class="isSidebarOpen ? 'justify-between' : 'justify-center'"
        >
          <p v-if="isSidebarOpen" class="px-2 text-[11px] font-bold uppercase tracking-widest text-on-subtle">
            Tools
          </p>
          <button
            type="button"
            @click="toggleSidebar"
            class="p-1.5 rounded-lg text-on-muted hover:text-on-text hover:bg-on-hover border border-transparent hover:border-on-border-subtle transition cursor-pointer shrink-0"
            :title="isSidebarOpen ? 'Close sidebar' : 'Open sidebar'"
            :aria-label="isSidebarOpen ? 'Close sidebar' : 'Open sidebar'"
          >
            <svg v-if="isSidebarOpen" xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6a2 2 0 012-2h12a2 2 0 012 2v12a2 2 0 01-2 2H6a2 2 0 01-2-2V6zm5-2v16m4-10l-2 2 2 2" />
            </svg>
            <svg v-else xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6a2 2 0 012-2h12a2 2 0 012 2v12a2 2 0 01-2 2H6a2 2 0 01-2-2V6zm5-2v16m3-10l2 2-2 2" />
            </svg>
          </button>
        </div>

        <nav class="flex-1 overflow-y-auto px-2.5 py-3 space-y-1">
          <router-link
            v-for="tool in tools"
            :key="tool.id"
            :to="tool.home"
            :title="isSidebarOpen ? '' : tool.label"
            class="flex items-center rounded-xl border transition group"
            :class="[
              isSidebarOpen ? 'gap-3 px-2.5 py-2.5' : 'justify-center p-1.5',
              activeTool === tool.id
                ? 'bg-on-primary/12 border-on-primary/35 text-on-text'
                : 'border-transparent text-on-muted hover:text-on-text hover:bg-on-hover'
            ]"
          >
            <span
              class="w-8 h-8 rounded-lg flex items-center justify-center shrink-0 transition"
              :class="activeTool === tool.id ? 'bg-on-primary text-on-primary-fg' : 'bg-on-elevated text-on-muted group-hover:text-on-text'"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" :d="tool.icon" />
              </svg>
            </span>
            <span v-if="isSidebarOpen" class="flex flex-col leading-tight min-w-0">
              <span class="text-sm font-semibold truncate">{{ tool.label }}</span>
              <span class="text-[11px] text-on-subtle">{{ tool.caption }}</span>
            </span>
          </router-link>
        </nav>

        <div class="px-2.5 py-3 border-t border-on-border-subtle space-y-1">
          <router-link
            to="/settings"
            :title="isSidebarOpen ? '' : 'General Settings'"
            class="flex items-center rounded-lg text-sm font-semibold transition"
            :class="[
              isSidebarOpen ? 'gap-3 px-3 py-2' : 'justify-center p-2',
              activeTool === 'general' ? 'bg-on-primary/12 text-on-primary-text' : 'text-on-muted hover:text-on-text hover:bg-on-hover'
            ]"
          >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z" />
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
            </svg>
            <span v-if="isSidebarOpen" class="truncate">General Settings</span>
          </router-link>
          <button
            @click="isFeedbackOpen = true"
            :title="isSidebarOpen ? '' : 'Feedback'"
            class="w-full flex items-center rounded-lg text-sm font-semibold text-on-muted hover:text-on-text hover:bg-on-hover transition cursor-pointer"
            :class="isSidebarOpen ? 'gap-3 px-3 py-2' : 'justify-center p-2'"
          >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-on-secondary-text shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
            </svg>
            <span v-if="isSidebarOpen" class="truncate">Feedback</span>
          </button>
        </div>
      </aside>

      <!-- MOBILE LEFT SIDEBAR DRAWER -->
      <Transition name="drawer-fade">
        <div
          v-if="isMobileSidebarOpen"
          class="fixed inset-0 z-50 md:hidden flex"
        >
          <div
            class="fixed inset-0 bg-black/60 backdrop-blur-xs"
            @click="isMobileSidebarOpen = false"
          ></div>
          <aside class="relative z-10 w-64 max-w-[80vw] h-full flex flex-col bg-on-surface border-r border-on-border shadow-2xl drawer-panel">
            <div class="flex items-center justify-between px-4 h-[61px] border-b border-on-border-subtle shrink-0">
              <router-link to="/" @click="isMobileSidebarOpen = false" class="flex items-center gap-2.5">
                <img
                  :src="opennetworkLogo"
                  alt="opennetwork logo"
                  class="w-8 h-8 object-contain shrink-0"
                />
                <h1 class="text-xl font-bold text-on-text tracking-tight">
                  open<span class="text-on-primary-text">network</span>
                </h1>
              </router-link>

              <button
                type="button"
                @click="isMobileSidebarOpen = false"
                class="p-1.5 rounded-lg text-on-muted hover:text-on-text hover:bg-on-hover transition cursor-pointer"
                aria-label="Close sidebar"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>

            <nav class="flex-1 overflow-y-auto px-3 py-5 space-y-1">
              <p class="px-3 mb-2 text-[11px] font-bold uppercase tracking-widest text-on-subtle">Tools</p>
              <router-link
                v-for="tool in tools"
                :key="tool.id"
                :to="tool.home"
                @click="isMobileSidebarOpen = false"
                class="flex items-center gap-3 px-3 py-2.5 rounded-xl border transition"
                :class="activeTool === tool.id
                  ? 'bg-on-primary/12 border-on-primary/35 text-on-text'
                  : 'border-transparent text-on-muted hover:text-on-text hover:bg-on-hover'"
              >
                <span
                  class="w-8 h-8 rounded-lg flex items-center justify-center shrink-0"
                  :class="activeTool === tool.id ? 'bg-on-primary text-on-primary-fg' : 'bg-on-elevated text-on-muted'"
                >
                  <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" :d="tool.icon" />
                  </svg>
                </span>
                <span class="flex flex-col leading-tight min-w-0">
                  <span class="text-sm font-semibold truncate">{{ tool.label }}</span>
                  <span class="text-[11px] text-on-subtle">{{ tool.caption }}</span>
                </span>
              </router-link>
            </nav>

            <div class="px-3 py-4 border-t border-on-border-subtle space-y-1">
              <router-link
                to="/settings"
                @click="isMobileSidebarOpen = false"
                class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-semibold transition"
                :class="activeTool === 'general' ? 'bg-on-primary/12 text-on-primary-text' : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z" />
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                </svg>
                General Settings
              </router-link>
              <button
                @click="isMobileSidebarOpen = false; isFeedbackOpen = true"
                class="w-full flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-semibold text-on-muted hover:text-on-text hover:bg-on-hover transition cursor-pointer"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-on-secondary-text shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                </svg>
                Feedback
              </button>
            </div>
          </aside>
        </div>
      </Transition>

      <!-- MAIN CONTENT COLUMN -->
      <div class="flex-1 min-w-0 flex flex-col">
        <router-view :key="$route.path"></router-view>

        <footer class="w-full py-4 px-5 mt-auto border-t border-on-border-subtle relative z-10">
          <div class="relative flex flex-col sm:flex-row items-center justify-center gap-1.5">
            <p class="text-xs tracking-wide text-on-subtle text-center">
              opennetwork &middot; a product family of
              <a
                href="https://openslops.com"
                target="_blank"
                rel="noopener noreferrer"
                class="text-on-muted hover:text-on-primary-text transition-colors underline decoration-on-border underline-offset-2"
              >
                openslops.com
              </a>
            </p>
            <span class="sm:absolute sm:right-0 text-[11px] font-mono font-semibold text-on-subtle">
              v{{ appVersion }}
            </span>
          </div>
        </footer>
      </div>
    </div>

    <div v-if="isFeedbackOpen" class="fixed inset-0 z-[100] flex items-center justify-center bg-black/60 backdrop-blur-sm px-4" @click.self="isFeedbackOpen = false">
      <div class="bg-on-surface border border-on-border rounded-2xl p-6 w-full max-w-md shadow-2xl relative">
        <button @click="isFeedbackOpen = false" class="absolute top-4 right-4 text-on-muted hover:text-on-text transition-colors cursor-pointer">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" /></svg>
        </button>

        <h3 class="text-xl font-bold text-on-text mb-1 flex items-center gap-2">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-on-secondary-text" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 8h10M7 12h4m1 8l-4-4H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-3l-4 4z" /></svg>
          Send Feedback
        </h3>
        <p class="text-on-muted text-sm mb-6">Found a bug or have a suggestion? Let us know!</p>

        <form @submit.prevent="submitFeedback" class="flex flex-col gap-4">
          <div>
            <label class="block text-sm font-bold uppercase text-on-muted tracking-wider mb-1">Name</label>
            <input v-model="feedbackData.name" type="text" required class="w-full bg-on-input border border-on-border rounded-lg px-4 py-2 text-on-text focus:outline-none focus:border-on-primary transition-colors" placeholder="Your Name" />
          </div>

          <div>
            <label class="block text-sm font-bold uppercase text-on-muted tracking-wider mb-1">Email</label>
            <input v-model="feedbackData.email" type="email" required class="w-full bg-on-input border border-on-border rounded-lg px-4 py-2 text-on-text focus:outline-none focus:border-on-primary transition-colors" placeholder="you@example.com" />
          </div>

          <div>
            <label class="block text-sm font-bold uppercase text-on-muted tracking-wider mb-1">Message</label>
            <textarea v-model="feedbackData.message" required rows="4" class="w-full bg-on-input border border-on-border rounded-lg px-4 py-2 text-on-text focus:outline-none focus:border-on-primary transition-colors resize-none" placeholder="What's on your mind?"></textarea>
          </div>

          <button type="submit" :disabled="isSubmitting" class="mt-2 w-full py-2.5 bg-on-primary text-on-primary-fg hover:opacity-90 rounded-lg font-bold transition flex items-center justify-center gap-2 disabled:opacity-50 disabled:cursor-not-allowed cursor-pointer">
            <span v-if="isSubmitting" class="w-4 h-4 border-2 border-current border-t-transparent rounded-full animate-spin"></span>
            {{ isSubmitting ? 'Sending...' : 'Send Message' }}
          </button>
        </form>
      </div>
    </div>
  </div>

  <!-- Global Native Warning / Confirmation Modals & Toast Notifications -->
  <AppDialog />
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import Login from './components/Login.vue'
import AppDialog from './components/AppDialog.vue'
import opennetworkLogo from './assets/opennetwork-logo-mark.png'
import { useTheme } from './composables/useTheme'
import { useDialog } from './composables/useDialog'

const router = useRouter()
const route = useRoute()
const { isDark, toggleTheme } = useTheme()
const dialog = useDialog()
const appVersion = typeof __APP_VERSION__ !== 'undefined' ? __APP_VERSION__ : '1.0.2'

// --- SIDEBAR OPEN / CLOSE STATE ---
const SIDEBAR_STORAGE_KEY = 'opennetwork_sidebar_open'
const isSidebarOpen = ref(localStorage.getItem(SIDEBAR_STORAGE_KEY) !== 'false')
const isMobileSidebarOpen = ref(false)

const toggleSidebar = () => {
  isSidebarOpen.value = !isSidebarOpen.value
  localStorage.setItem(SIDEBAR_STORAGE_KEY, String(isSidebarOpen.value))
  // Notify charts to recalculate width after sidebar transition completes
  setTimeout(() => window.dispatchEvent(new Event('resize')), 240)
}

// --- TOOL REGISTRY (add future tools here) ---
const tools = [
  {
    id: 'bandwidth',
    label: 'Bandwidth Monitor',
    short: 'Bandwidth',
    caption: 'Tool 1 · SNMP traffic',
    home: '/bandwidth',
    settings: '/bandwidth/settings',
    icon: 'M3 15h4l3-8 4 10 3-6 2 4h2'
  },
  {
    id: 'devices',
    label: 'Device Monitor',
    short: 'Devices',
    caption: 'Tool 2 · Ping & Docker',
    home: '/devices',
    settings: '/devices/settings',
    icon: 'M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2m-2-4h.01M17 16h.01'
  },
  {
    id: 'performance',
    label: 'Ping Performance',
    short: 'Latency',
    caption: 'Tool 3 · DNS & URL',
    home: '/performance',
    settings: '/performance/settings',
    icon: 'M13 10V3L4 14h7v7l9-11h-7z'
  },
  {
    id: 'speedtest',
    label: 'Speed Test',
    short: 'Speedtest',
    caption: 'Tool 4 · Local & Global',
    home: '/speedtest',
    settings: '/speedtest/settings',
    icon: 'M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z'
  },
  {
    id: 'logs',
    label: 'Router Logs',
    short: 'Logs',
    caption: 'Tool 5 · Syslog & UniFi',
    home: '/logs',
    settings: '/logs/settings',
    icon: 'M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z'
  }
]

const activeTool = computed(() => route.meta.tool || 'bandwidth')
const currentTool = computed(() => tools.find(t => t.id === activeTool.value) || null)
const currentTitle = computed(() => currentTool.value ? currentTool.value.label : 'General Settings')

const isAuthenticated = ref(false)
const currentUsername = ref('')

// --- FEEDBACK FORM LOGIC ---
const isFeedbackOpen = ref(false)
const isSubmitting = ref(false)
const feedbackData = ref({
  name: '',
  email: '',
  message: ''
})

const submitFeedback = async () => {
  isSubmitting.value = true
  try {
    const response = await fetch('https://formspree.io/f/xpqgdeqz', {
      method: 'POST',
      headers: {
        'Accept': 'application/json',
        'Content-Type': 'application/json'
      },
      body: JSON.stringify(feedbackData.value)
    })

    if (response.ok) {
      dialog.toast.success('Feedback sent', 'Thank you for helping improve opennetwork.')
      feedbackData.value = { name: '', email: '', message: '' }
      isFeedbackOpen.value = false
    } else {
      dialog.toast.error('Feedback failed', 'There was a problem submitting your feedback.')
    }
  } catch (error) {
    console.error(error)
    dialog.toast.error('Network error', 'Could not send feedback. Please try again.')
  } finally {
    isSubmitting.value = false
  }
}

const verifyToken = async () => {
  const token = localStorage.getItem('opennetwork_token')
  if (!token) {
    isAuthenticated.value = false
    return
  }

  try {
    const res = await fetch('/api/auth/check', {
      headers: {
        'Authorization': `Bearer ${token}`
      }
    })
    const data = await res.json()

    if (data.authenticated) {
      isAuthenticated.value = true
      currentUsername.value = data.username
    } else {
      logout()
    }
  } catch (err) {
    console.error('Failed connecting to the authentication engine:', err)
    isAuthenticated.value = false
  }
}

const logout = () => {
  localStorage.removeItem('opennetwork_token')
  localStorage.removeItem('opennetwork_username')
  isAuthenticated.value = false
  currentUsername.value = ''

  if (router) {
    router.push('/')
  }
}

onMounted(() => {
  verifyToken()
})
</script>

<style>
.drawer-fade-enter-active,
.drawer-fade-leave-active {
  transition: opacity 0.2s ease;
}
.drawer-fade-enter-active .drawer-panel,
.drawer-fade-leave-active .drawer-panel {
  transition: transform 0.2s ease;
}
.drawer-fade-enter-from,
.drawer-fade-leave-to {
  opacity: 0;
}
.drawer-fade-enter-from .drawer-panel,
.drawer-fade-leave-to .drawer-panel {
  transform: translateX(-100%);
}
</style>
