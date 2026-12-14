import { createRouter, createWebHistory } from 'vue-router'
import Dashboard from '../views/Dashboard.vue'
import Settings from '../views/Settings.vue'
import DeviceMonitor from '../views/devices/DeviceMonitor.vue'
import DeviceSettings from '../views/devices/DeviceSettings.vue'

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
