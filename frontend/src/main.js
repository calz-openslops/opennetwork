import { createApp } from 'vue'
import App from './App.vue'
import './style.css'
import './composables/useTheme'
import router from './router'
import VueApexCharts from 'vue3-apexcharts'

// Global fetch interceptor attaches auth token to API requests
const originalFetch = window.fetch
window.fetch = async (...args) => {
  let [resource, config] = args
  if (!config) config = {}

  if (!config.headers) config.headers = {}

  const token = localStorage.getItem('opennetwork_token')
  if (token) {
    config.headers['Authorization'] = `Bearer ${token}`
  }

  return originalFetch(resource, config)
}

const app = createApp(App)
app.use(router)
app.use(VueApexCharts)
app.mount('#app')
