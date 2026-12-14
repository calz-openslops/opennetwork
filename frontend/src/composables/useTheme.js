import { ref, computed } from 'vue'

const THEME_STORAGE_KEY = 'opennetwork_theme'

const PALETTES = {
  dark: {
    mode: 'dark',
    text: '#F3F4F4',
    background: '#0B132B',
    primary: '#8ae4ff',
    secondary: '#9a2aea',
    accent: '#00e0bb',
    chartDownload: '#00e0bb',
    chartUpload: '#9a2aea',
    gridBorder: 'rgba(138, 228, 255, 0.10)',
    axisLabel: 'rgba(243, 244, 244, 0.62)',
  },
  light: {
    mode: 'light',
    text: '#0a0a0a',
    background: '#ededed',
    primary: '#8ae4ff',
    secondary: '#9a2aea',
    accent: '#00e0bb',
    chartDownload: '#00c4a3',
    chartUpload: '#9a2aea',
    gridBorder: 'rgba(10, 10, 10, 0.08)',
    axisLabel: 'rgba(10, 10, 10, 0.60)',
  },
}

function getInitialTheme() {
  if (typeof window === 'undefined') return 'dark'
  const saved = localStorage.getItem(THEME_STORAGE_KEY)
  return saved === 'light' || saved === 'dark' ? saved : 'dark'
}

const currentTheme = ref(getInitialTheme())

function applyTheme(mode) {
  currentTheme.value = mode
  if (typeof document !== 'undefined') {
    document.documentElement.setAttribute('data-theme', mode)
  }
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem(THEME_STORAGE_KEY, mode)
  }
}

applyTheme(currentTheme.value)

export function useTheme() {
  const isDark = computed(() => currentTheme.value === 'dark')
  const palette = computed(() => PALETTES[currentTheme.value] || PALETTES.dark)

  const toggleTheme = () => {
    applyTheme(currentTheme.value === 'dark' ? 'light' : 'dark')
  }

  return {
    theme: currentTheme,
    isDark,
    palette,
    toggleTheme,
    setTheme: applyTheme,
  }
}
