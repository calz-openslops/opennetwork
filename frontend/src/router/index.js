import { createRouter, createWebHistory } from 'vue-router'
import Dashboard from '../views/Dashboard.vue'
import Settings from '../views/Settings.vue'
import DeviceMonitor from '../views/devices/DeviceMonitor.vue'
import DeviceSettings from '../views/devices/DeviceSettings.vue'
import PingPerformance from '../views/perf/PingPerformance.vue'
import PingPerformanceSettings from '../views/perf/PingPerformanceSettings.vue'
import SpeedTest from '../views/speedtest/SpeedTest.vue'
import SpeedTestSettings from '../views/speedtest/SpeedTestSettings.vue'
import RouterLogs from '../views/logs/RouterLogs.vue'
import RouterLogsSettings from '../views/logs/RouterLogsSettings.vue'

// Each route belongs to a "tool". The sidebar switches tools,
// the header tabs switch between a tool's Overview and Settings.
const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/bandwidth' },

    // Tool 1: Bandwidth Monitor
    {
      path: '/bandwidth',
      name: 'dashboard',
      component: Dashboard,
      meta: { tool: 'bandwidth', section: 'overview' }
    },
    {
      path: '/bandwidth/settings',
      name: 'bandwidth-settings',
      component: Settings,
      props: { scope: 'bandwidth' },
      meta: { tool: 'bandwidth', section: 'settings' }
    },

    // Tool 2: Device Monitor (ping up/down)
    {
      path: '/devices',
      name: 'devices',
      component: DeviceMonitor,
      meta: { tool: 'devices', section: 'overview' }
    },
    {
      path: '/devices/settings',
      name: 'devices-settings',
      component: DeviceSettings,
      meta: { tool: 'devices', section: 'settings' }
    },

    // Tool 3: Ping Performance Monitor (DNS / URL latency analytics)
    {
      path: '/performance',
      name: 'performance',
      component: PingPerformance,
      meta: { tool: 'performance', section: 'overview' }
    },
    {
      path: '/performance/settings',
      name: 'performance-settings',
      component: PingPerformanceSettings,
      meta: { tool: 'performance', section: 'settings' }
    },

    // Tool 4: Speed Test (Local & Global bandwidth test)
    {
      path: '/speedtest',
      name: 'speedtest',
      component: SpeedTest,
      meta: { tool: 'speedtest', section: 'overview' }
    },
    {
      path: '/speedtest/settings',
      name: 'speedtest-settings',
      component: SpeedTestSettings,
      meta: { tool: 'speedtest', section: 'settings' }
    },

    // Tool 5: Router Log Record (MikroTik, FortiGate, UniFi OS & Local Docker Controller)
    {
      path: '/logs',
      name: 'logs',
      component: RouterLogs,
      meta: { tool: 'logs', section: 'overview' }
    },
    {
      path: '/logs/settings',
      name: 'logs-settings',
      component: RouterLogsSettings,
      meta: { tool: 'logs', section: 'settings' }
    },

    // Shared: notifications, database, users
    {
      path: '/settings',
      name: 'settings',
      component: Settings,
      props: { scope: 'general' },
      meta: { tool: 'general', section: 'settings' }
    },

    { path: '/:pathMatch(.*)*', redirect: '/bandwidth' }
  ]
})

export default router
