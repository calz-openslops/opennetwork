<template>
  <main class="flex-1 p-4 md:p-6">
    <div class="w-full max-w-[1600px] mx-auto">
      <!-- ===== SUMMARY ===== -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 md:gap-4 mb-6">
        <div v-for="card in summaryCards" :key="card.key" class="bg-on-surface border border-on-border rounded-xl px-4 py-3 flex items-center justify-between">
          <div>
            <p class="text-[11px] font-bold uppercase tracking-widest text-on-subtle">{{ card.label }}</p>
            <p class="text-2xl font-bold tabular-nums mt-0.5" :class="card.count > 0 ? card.text : 'text-on-text'">{{ card.count }}</p>
          </div>
          <span class="w-2.5 h-2.5 rounded-full" :class="[card.dot, card.key === 'down' && card.count > 0 ? 'animate-pulse' : '']"></span>
        </div>
      </div>

      <!-- ===== EMPTY STATE ===== -->
      <div v-if="loaded && monitors.length === 0" class="text-center flex flex-col items-center justify-center min-h-[320px] border border-dashed border-on-border rounded-2xl bg-on-surface p-8">
        <div class="w-14 h-14 rounded-2xl bg-on-primary/15 border border-on-primary/35 text-on-primary-text flex items-center justify-center mb-4">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-7 w-7" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2m-2-4h.01M17 16h.01" />
          </svg>
        </div>
        <p class="text-xl font-bold text-on-text">No monitors configured yet</p>
        <p class="text-base text-on-muted mt-1 max-w-md">Add an ICMP ping device or a Docker container and opennetwork will track uptime and alert you when it goes offline or comes back online.</p>
        <router-link to="/devices/settings" class="mt-5 px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold text-sm hover:opacity-90 transition">
          + Add your first monitor
        </router-link>
      </div>

      <div v-else class="grid grid-cols-1 lg:grid-cols-12 gap-6">
        <!-- ===== MONITOR LIST ===== -->
        <section class="lg:col-span-5 xl:col-span-4 bg-on-surface border border-on-border rounded-2xl flex flex-col lg:max-h-[calc(100vh-190px)] lg:sticky lg:top-[84px]">
          <div class="p-3 border-b border-on-border-subtle space-y-2.5">
            <div class="relative">
              <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 absolute left-3 top-1/2 -translate-y-1/2 text-on-subtle" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-4.35-4.35M11 18a7 7 0 100-14 7 7 0 000 14z" />
              </svg>
              <input v-model="search" type="text" placeholder="Search devices, containers, groups..."
                class="w-full bg-on-input border border-on-border rounded-lg pl-9 pr-3 py-2 text-sm text-on-text focus:border-on-primary outline-none transition placeholder:text-on-subtle" />
            </div>

            <!-- Type Filter Pills -->
            <div class="flex gap-1 bg-on-elevated p-1 rounded-lg border border-on-border-subtle">
              <button
                v-for="f in typeFilterOptions"
                :key="f.id"
                type="button"
                @click="typeFilter = f.id"
                class="flex-1 py-1 rounded-md text-xs font-bold transition cursor-pointer"
                :class="typeFilter === f.id ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text'"
              >
                {{ f.label }} ({{ f.count }})
              </button>
            </div>

            <!-- Group Filter & Collapse Controls (shown when groups exist) -->
            <div v-if="groups.length > 0" class="flex items-center gap-1.5">
              <select
                v-model="groupFilter"
                class="flex-1 bg-on-input border border-on-border rounded-lg px-2.5 py-1.5 text-xs font-semibold text-on-text focus:border-on-primary outline-none transition"
              >
                <option value="all">All Groups ({{ groups.length }})</option>
                <option v-for="g in groups" :key="g.id" :value="String(g.id)">
                  {{ g.name }} ({{ g.up_count }}/{{ g.total_count }} up){{ g.alert_mode === 'muted' ? ' · Muted' : g.alert_mode === 'outage_only' ? ' · Outage' : '' }}
                </option>
                <option v-if="ungroupedCount > 0" value="ungrouped">Ungrouped ({{ ungroupedCount }})</option>
              </select>

              <button
                type="button"
                @click="toggleAllGroups"
                :title="allGroupsCollapsed ? 'Expand all groups' : 'Collapse all groups'"
                class="px-2 py-1.5 rounded-lg bg-on-elevated border border-on-border-subtle text-on-muted hover:text-on-text hover:bg-on-hover text-xs font-bold transition cursor-pointer shrink-0"
              >
                {{ allGroupsCollapsed ? 'Expand' : 'Collapse' }}
              </button>

              <router-link
                v-if="canEdit"
                :to="{ path: '/devices/settings', query: { tab: 'groups' } }"
                title="Manage Groups"
                class="p-1.5 rounded-lg bg-on-elevated border border-on-border-subtle text-on-muted hover:text-on-primary-text hover:bg-on-hover transition shrink-0"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />
                </svg>
              </router-link>
            </div>
          </div>

          <div class="flex-1 overflow-y-auto p-2 space-y-2 custom-scrollbar">
            <p v-if="filteredMonitors.length === 0" class="text-sm text-on-subtle text-center py-6">No matching monitors</p>

            <!-- Grouped View (when at least one group exists) -->
            <template v-else-if="groups.length > 0">
              <div
                v-for="section in groupedSections"
                :key="section.key"
                class="rounded-xl border border-on-border-subtle bg-on-elevated/35 overflow-hidden"
              >
                <!-- Group Folder Header -->
                <div class="flex items-center justify-between gap-2 px-2.5 py-2 bg-on-elevated/80 border-b border-on-border-subtle/70">
                  <button
                    type="button"
                    @click="toggleGroupCollapse(section.key)"
                    class="flex items-center gap-2 min-w-0 flex-1 text-left cursor-pointer"
                  >
                    <svg
                      xmlns="http://www.w3.org/2000/svg"
                      class="h-3.5 w-3.5 text-on-subtle shrink-0 transition-transform duration-150"
                      :class="{ '-rotate-90': collapsedGroups[section.key] }"
                      fill="none" viewBox="0 0 24 24" stroke="currentColor"
                    >
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M19 9l-7 7-7-7" />
                    </svg>
                    <span
                      class="w-2.5 h-2.5 rounded-full shrink-0"
                      :style="{ backgroundColor: section.color }"
                    ></span>
                    <span class="text-xs font-bold uppercase tracking-wider text-on-text truncate">
                      {{ section.name }}
                    </span>
                    <span
                      v-if="section.alertMode === 'muted'"
                      title="Alerts muted for this group"
                      class="text-[9px] font-bold uppercase px-1.5 py-0.25 rounded bg-on-surface border border-on-border text-on-subtle shrink-0"
                    >
                      Muted
                    </span>
                    <span
                      v-else-if="section.alertMode === 'outage_only'"
                      title="Alerts only when all monitors in this group go offline"
                      class="text-[9px] font-bold uppercase px-1.5 py-0.25 rounded bg-amber-500/15 border border-amber-500/35 text-amber-500 shrink-0"
                    >
                      Outage
                    </span>
                  </button>

                  <div class="flex items-center gap-1.5 shrink-0">
                    <!-- Quick Mute/Unmute Toggle -->
                    <button
                      v-if="canEdit && section.id"
                      type="button"
                      @click.stop="quickToggleGroupMute(section)"
                      :title="section.alertMode === 'muted' ? 'Unmute group alerts' : 'Mute group alerts'"
                      class="p-1 rounded hover:bg-on-hover text-on-subtle hover:text-on-text transition cursor-pointer"
                    >
                      <svg v-if="section.alertMode === 'muted'" xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-amber-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5.586 15H4a1 1 0 01-1-1v-4a1 1 0 011-1h1.586l4.707-4.707C10.923 3.663 12 4.109 12 5v14c0 .891-1.077 1.337-1.707.707L5.586 15z" />
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2" />
                      </svg>
                      <svg v-else xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
                      </svg>
                    </button>

                    <!-- Group Health Rollup Pill -->
                    <span
                      class="text-[10px] font-bold px-2 py-0.5 rounded-full tabular-nums"
                      :class="groupPillClass(section)"
                    >
                      <template v-if="section.downCount > 0">{{ section.downCount }} down · </template>{{ section.upCount }}/{{ section.items.length }}
                    </span>
                  </div>
                </div>

                <!-- Group Monitors -->
                <div
                  v-show="!collapsedGroups[section.key]"
                  class="p-1.5 space-y-1 border-l-2"
                  :style="{ borderLeftColor: section.color }"
                >
                  <button
                    v-for="m in section.items"
                    :key="m.id"
                    @click="selectMonitor(m.id)"
                    class="w-full text-left px-2.5 py-2 rounded-lg border transition cursor-pointer"
                    :class="selectedId === m.id ? 'bg-on-primary/12 border-on-primary/45' : 'border-transparent hover:bg-on-hover'"
                  >
                    <div class="flex items-center gap-2.5">
                      <span class="min-w-[54px] text-center text-[11px] font-bold px-1.5 py-0.5 rounded-full tabular-nums" :class="statusMeta(m.status).pill">
                        {{ m.status === 'paused' ? 'Paused' : formatUptime(m.uptime_24h) }}
                      </span>
                      <div class="min-w-0 flex-1">
                        <div class="flex items-center gap-1.5">
                          <p class="text-sm font-semibold text-on-text truncate">{{ m.name }}</p>
                          <span
                            class="text-[9px] font-mono font-bold uppercase px-1.5 py-0.25 rounded border shrink-0"
                            :class="m.monitor_type === 'docker'
                              ? 'bg-on-secondary/15 text-on-secondary-text border-on-secondary/35'
                              : 'bg-on-primary/12 text-on-primary-text border-on-primary/30'"
                          >
                            {{ m.monitor_type === 'docker' ? 'DOCKER' : 'PING' }}
                          </span>
                        </div>
                        <p class="text-xs text-on-subtle font-mono truncate">
                          {{ m.monitor_type === 'docker' ? (m.docker_container || m.host) : m.host }}
                        </p>
                      </div>
                    </div>
                    <div class="mt-2" :class="{ 'opacity-40': m.status === 'paused' }">
                      <HeartbeatBar :beats="m.beats" :max="32" />
                    </div>
                  </button>
                </div>
              </div>
            </template>

            <!-- Flat View (when no groups have been created yet) -->
            <template v-else>
              <button
                v-for="m in filteredMonitors"
                :key="m.id"
                @click="selectMonitor(m.id)"
                class="w-full text-left px-3 py-2.5 rounded-xl border transition cursor-pointer"
                :class="selectedId === m.id ? 'bg-on-primary/10 border-on-primary/40' : 'border-transparent hover:bg-on-hover'"
              >
                <div class="flex items-center gap-3">
                  <span class="min-w-[58px] text-center text-xs font-bold px-2 py-0.5 rounded-full tabular-nums" :class="statusMeta(m.status).pill">
                    {{ m.status === 'paused' ? 'Paused' : formatUptime(m.uptime_24h) }}
                  </span>
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-1.5">
                      <p class="text-sm font-semibold text-on-text truncate">{{ m.name }}</p>
                      <span
                        class="text-[9px] font-mono font-bold uppercase px-1.5 py-0.25 rounded border shrink-0"
                        :class="m.monitor_type === 'docker'
                          ? 'bg-on-secondary/15 text-on-secondary-text border-on-secondary/35'
                          : 'bg-on-primary/12 text-on-primary-text border-on-primary/30'"
                      >
                        {{ m.monitor_type === 'docker' ? 'DOCKER' : 'PING' }}
                      </span>
                    </div>
                    <p class="text-xs text-on-subtle font-mono truncate">
                      {{ m.monitor_type === 'docker' ? (m.docker_container || m.host) : m.host }}
                    </p>
                  </div>
                </div>
                <div class="mt-2" :class="{ 'opacity-40': m.status === 'paused' }">
                  <HeartbeatBar :beats="m.beats" :max="32" />
                </div>
              </button>
            </template>
          </div>
        </section>

        <!-- ===== DETAIL ===== -->
        <section v-if="detail" class="lg:col-span-7 xl:col-span-8 space-y-5 min-w-0">
          <!-- Header -->
          <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <h3 class="text-2xl font-bold text-on-text truncate">{{ detail.name }}</h3>
                <span
                  class="text-xs font-mono font-bold uppercase px-2 py-0.5 rounded-full border shrink-0"
                  :class="detail.monitor_type === 'docker'
                    ? 'bg-on-secondary/15 text-on-secondary-text border-on-secondary/35'
                    : 'bg-on-primary/12 text-on-primary-text border-on-primary/30'"
                >
                  {{ detail.monitor_type === 'docker' ? 'Docker Container' : 'ICMP Ping' }}
                </span>
                <router-link
                  v-if="detail.group_name"
                  :to="{ path: '/devices/settings', query: { tab: 'groups', group: detail.group_id } }"
                  class="inline-flex items-center gap-1.5 text-xs font-semibold px-2.5 py-0.5 rounded-full bg-on-elevated border border-on-border text-on-text hover:border-on-primary/50 transition shrink-0"
                >
                  <span class="w-2 h-2 rounded-full" :style="{ backgroundColor: detail.group_color || '#10b981' }"></span>
                  <span>{{ detail.group_name }}</span>
                  <span v-if="detail.group_alert_mode === 'muted'" class="text-[10px] text-amber-500 font-bold uppercase">&middot; Muted</span>
                  <span v-else-if="detail.group_alert_mode === 'outage_only'" class="text-[10px] text-on-muted font-bold uppercase">&middot; Outage Only</span>
                </router-link>
              </div>
              <p class="text-sm text-on-muted mt-1 flex flex-wrap items-center gap-x-2 gap-y-1">
                <span class="font-mono text-on-primary-text">
                  {{ detail.monitor_type === 'docker' ? `${detail.docker_container} @ ${detail.docker_host}` : detail.host }}
                </span>
                <span class="text-on-subtle">&middot;</span>
                <span>{{ detail.monitor_type === 'docker' ? 'Check' : 'Ping' }} every {{ formatInterval(detail.interval_sec) }}</span>
                <span class="text-on-subtle">&middot;</span>
                <span>Last check {{ timeAgo(detail.last_check) }}</span>
              </p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <button
                v-if="canEdit"
                @click="togglePause"
                :disabled="isToggling"
                class="px-3 py-1.5 rounded-lg text-sm font-semibold border transition cursor-pointer disabled:opacity-50 flex items-center gap-1.5"
                :class="detail.enabled ? 'bg-on-elevated border-on-border text-on-text hover:bg-on-hover' : 'bg-on-accent border-transparent text-on-accent-fg hover:opacity-90'"
              >
                <svg v-if="detail.enabled" xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="currentColor" viewBox="0 0 24 24"><path d="M7 5h3v14H7zM14 5h3v14h-3z" /></svg>
                <svg v-else xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="currentColor" viewBox="0 0 24 24"><path d="M8 5v14l11-7z" /></svg>
                {{ detail.enabled ? 'Pause' : 'Resume' }}
              </button>
              <router-link
                v-if="canEdit"
                :to="{ path: '/devices/settings', query: { edit: detail.id } }"
                class="px-3 py-1.5 rounded-lg text-sm font-semibold bg-on-elevated border border-on-border text-on-text hover:bg-on-hover transition flex items-center gap-1.5"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536M9 13l6.232-6.232a2.5 2.5 0 113.536 3.536L12.536 16.536 9 17l.464-3.536z" /></svg>
                Edit
              </router-link>
            </div>
          </div>

          <!-- Heartbeat strip -->
          <div class="bg-on-surface border border-on-border rounded-2xl p-5">
            <div class="flex items-center gap-4">
              <div class="flex-1 min-w-0 overflow-hidden" :class="{ 'opacity-40': detail.status === 'paused' }">
                <HeartbeatBar :beats="detail.beats" :max="heartbeatSlots" size="lg" />
              </div>
              <span class="shrink-0 text-sm font-bold px-3 py-1 rounded-full" :class="statusMeta(detail.status).pill">
                {{ statusMeta(detail.status).label }}
              </span>
            </div>
            <p class="text-xs text-on-subtle mt-3 truncate">
              {{ detail.status === 'paused' ? 'Monitoring is paused.' : (detail.last_message || 'Waiting for the first heartbeat...') }}
            </p>
          </div>

          <!-- Stats -->
          <div class="grid grid-cols-2 xl:grid-cols-4 gap-3 md:gap-4">
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-widest text-on-subtle">Response</p>
              <p class="text-[11px] text-on-subtle">(current)</p>
              <p class="text-xl font-bold text-on-text tabular-nums mt-1">{{ formatLatency(detail.last_latency_ms) }}</p>
            </div>
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-widest text-on-subtle">Avg. Response</p>
              <p class="text-[11px] text-on-subtle">(24-hour)</p>
              <p class="text-xl font-bold text-on-text tabular-nums mt-1">{{ formatLatency(detail.avg_latency_24h) }}</p>
            </div>
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-widest text-on-subtle">Uptime</p>
              <p class="text-[11px] text-on-subtle">(24-hour)</p>
              <p class="text-xl font-bold tabular-nums mt-1" :class="uptimeClass(detail.uptime_24h)">{{ formatUptime(detail.uptime_24h) }}</p>
            </div>
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-widest text-on-subtle">Uptime</p>
              <p class="text-[11px] text-on-subtle">(30-day)</p>
              <p class="text-xl font-bold tabular-nums mt-1" :class="uptimeClass(detail.uptime_30d)">{{ formatUptime(detail.uptime_30d) }}</p>
            </div>
          </div>

          <!-- Latency chart -->
          <div class="bg-on-surface border border-on-border rounded-2xl p-5">
            <div class="flex flex-wrap items-center justify-between gap-3 mb-3">
              <h4 class="text-sm font-bold uppercase tracking-wider text-on-muted">Response Time</h4>
              <div class="flex gap-1 bg-on-elevated p-1 rounded-lg border border-on-border-subtle">
                <button
                  v-for="d in ['1h', '3h', '24h', '7d']"
                  :key="d"
                  @click="chartDuration = d"
                  class="px-2.5 py-0.5 rounded-md text-sm font-bold uppercase transition cursor-pointer"
                  :class="chartDuration === d ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
                >
                  {{ d }}
                </button>
              </div>
            </div>
            <div class="min-h-[260px]">
              <apexchart type="area" height="260" :options="chartOptions" :series="chartSeries" />
            </div>
          </div>

          <!-- Events -->
          <div class="bg-on-surface border border-on-border rounded-2xl overflow-hidden">
            <div class="px-5 py-4 border-b border-on-border-subtle">
              <h4 class="text-sm font-bold uppercase tracking-wider text-on-muted">Important Events</h4>
            </div>
            <div v-if="events.length === 0" class="px-5 py-8 text-center text-sm text-on-subtle">No status changes recorded yet.</div>
            <table v-else class="w-full text-sm">
              <thead class="text-[11px] uppercase tracking-wider text-on-subtle bg-on-elevated">
                <tr>
                  <th class="text-left px-5 py-2 font-bold">Status</th>
                  <th class="text-left px-5 py-2 font-bold">Date / Time</th>
                  <th class="text-left px-5 py-2 font-bold hidden sm:table-cell">Message</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(e, i) in events" :key="i" class="border-t border-on-border-subtle">
                  <td class="px-5 py-2.5">
                    <span class="text-xs font-bold px-2 py-0.5 rounded-full" :class="statusMeta(e.status).pill">{{ statusMeta(e.status).label }}</span>
                  </td>
                  <td class="px-5 py-2.5 text-on-text tabular-nums whitespace-nowrap">{{ formatDateTime(e.timestamp) }}</td>
                  <td class="px-5 py-2.5 text-on-muted hidden sm:table-cell">{{ e.message }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import HeartbeatBar from './HeartbeatBar.vue'
import { useTheme } from '../../composables/useTheme'
import { useDialog } from '../../composables/useDialog'
import {
  statusMeta, formatUptime, formatLatency, formatDateTime, timeAgo, formatInterval, STATUS_META
} from './status'

const route = useRoute()
const router = useRouter()
const { palette } = useTheme()
const dialog = useDialog()

const monitors = ref([])
const groups = ref([])
const loaded = ref(false)
const search = ref('')
const typeFilter = ref('all') // 'all' | 'ping' | 'docker'
const groupFilter = ref('all') // 'all' | 'ungrouped' | '<groupId>'
const collapsedGroups = ref({})
const selectedId = ref(route.query.id ? Number(route.query.id) : null)
const detail = ref(null)
const events = ref([])
const chartDuration = ref('3h')
const chartBeats = ref([])
const isToggling = ref(false)
const currentUserRole = ref('')
const heartbeatSlots = ref(60)

const canEdit = computed(() => currentUserRole.value && currentUserRole.value !== 'guest')

// --- Summary ---
const summaryCards = computed(() => {
  const count = (s) => monitors.value.filter(m => m.status === s).length
  return [
    { key: 'up', label: 'Up', count: count('up'), ...STATUS_META.up },
    { key: 'down', label: 'Down', count: count('down'), ...STATUS_META.down },
    { key: 'pending', label: 'Pending', count: count('pending') + count('unknown'), ...STATUS_META.pending },
    { key: 'paused', label: 'Paused', count: count('paused'), ...STATUS_META.paused }
  ]
})

const typeFilterOptions = computed(() => [
  { id: 'all', label: 'All', count: monitors.value.length },
  { id: 'ping', label: 'Ping', count: monitors.value.filter(m => (m.monitor_type || 'ping') === 'ping').length },
  { id: 'docker', label: 'Docker', count: monitors.value.filter(m => m.monitor_type === 'docker').length }
])

const ungroupedCount = computed(() => monitors.value.filter(m => !m.group_id).length)

// Down devices float to the top, like Kuma
const statusOrder = { down: 0, pending: 1, unknown: 2, up: 3, paused: 4 }
const filteredMonitors = computed(() => {
  const q = search.value.trim().toLowerCase()
  return monitors.value
    .filter(m => {
      const mType = m.monitor_type || 'ping'
      if (typeFilter.value !== 'all' && mType !== typeFilter.value) return false
      if (groupFilter.value === 'ungrouped' && m.group_id) return false
      if (groupFilter.value !== 'all' && groupFilter.value !== 'ungrouped' && String(m.group_id || '') !== groupFilter.value) return false
      if (!q) return true
      return (
        m.name.toLowerCase().includes(q) ||
        m.host.toLowerCase().includes(q) ||
        (m.docker_container && m.docker_container.toLowerCase().includes(q)) ||
        (m.docker_host && m.docker_host.toLowerCase().includes(q)) ||
        (m.group_name && m.group_name.toLowerCase().includes(q))
      )
    })
    .sort((a, b) => (statusOrder[a.status] ?? 9) - (statusOrder[b.status] ?? 9) || a.name.localeCompare(b.name))
})

const groupedSections = computed(() => {
  const byGroup = new Map()
  const ungrouped = []

  for (const m of filteredMonitors.value) {
    if (m.group_id) {
      if (!byGroup.has(m.group_id)) byGroup.set(m.group_id, [])
      byGroup.get(m.group_id).push(m)
    } else {
      ungrouped.push(m)
    }
  }

  const sections = []
  for (const g of groups.value) {
    const items = byGroup.get(g.id) || []
    if (items.length === 0) continue
    const downCount = items.filter(i => i.status === 'down').length
    const pendingCount = items.filter(i => i.status === 'pending' || i.status === 'unknown').length
    const upCount = items.filter(i => i.status === 'up').length
    sections.push({
      key: `group-${g.id}`,
      id: g.id,
      name: g.name,
      color: g.color || '#10b981',
      alertMode: g.alert_mode || 'individual',
      sortOrder: g.sort_order || 0,
      items,
      downCount,
      pendingCount,
      upCount
    })
  }

  // Float groups with DOWN or PENDING monitors to the top
  sections.sort((a, b) => {
    const aSev = a.downCount > 0 ? 0 : a.pendingCount > 0 ? 1 : 2
    const bSev = b.downCount > 0 ? 0 : b.pendingCount > 0 ? 1 : 2
    if (aSev !== bSev) return aSev - bSev
    if (a.sortOrder !== b.sortOrder) return a.sortOrder - b.sortOrder
    return a.name.localeCompare(b.name)
  })

  if (ungrouped.length > 0) {
    sections.push({
      key: 'ungrouped',
      id: null,
      name: 'Ungrouped',
      color: '#64748b',
      alertMode: 'individual',
      sortOrder: 999999,
      items: ungrouped,
      downCount: ungrouped.filter(i => i.status === 'down').length,
      pendingCount: ungrouped.filter(i => i.status === 'pending' || i.status === 'unknown').length,
      upCount: ungrouped.filter(i => i.status === 'up').length
    })
  }

  return sections
})

const allGroupsCollapsed = computed(() =>
  groupedSections.value.length > 0 && groupedSections.value.every(s => collapsedGroups.value[s.key])
)

const toggleGroupCollapse = (key) => {
  collapsedGroups.value = {
    ...collapsedGroups.value,
    [key]: !collapsedGroups.value[key]
  }
}

const toggleAllGroups = () => {
  const next = !allGroupsCollapsed.value
  const map = {}
  for (const s of groupedSections.value) {
    map[s.key] = next
  }
  collapsedGroups.value = map
}

const groupPillClass = (section) => {
  if (section.downCount > 0) return 'bg-red-500 text-white animate-pulse'
  if (section.pendingCount > 0) return 'bg-amber-500 text-slate-950'
  if (section.upCount > 0) return 'bg-on-accent text-on-accent-fg'
  return 'bg-on-surface border border-on-border text-on-subtle'
}

const quickToggleGroupMute = async (section) => {
  if (!section.id) return
  const action = section.alertMode === 'muted' ? 'unmute' : 'mute'
  try {
    const res = await fetch(`/api/pingmon/groups/${section.id}/action`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ action })
    })
    if (res.ok) {
      dialog.toast.info(
        action === 'mute' ? 'Group alerts muted' : 'Group alerts enabled',
        action === 'mute'
          ? `Alerts silenced for "${section.name}".`
          : `Per-device alerts re-enabled for "${section.name}".`
      )
      await Promise.all([fetchMonitors(), fetchDetail()])
    } else {
      dialog.toast.error('Action failed', 'Could not update group alert mode.')
    }
  } catch (e) {
    dialog.toast.error('Network error', 'Could not reach backend.')
  }
}

const uptimeClass = (v) => {
  if (v === null || v === undefined) return 'text-on-text'
  if (v >= 99) return 'text-on-accent-text'
  if (v >= 95) return 'text-amber-500'
  return 'text-red-500'
}

// --- Data loading ---
const fetchMonitors = async () => {
  try {
    const [mRes, gRes] = await Promise.all([
      fetch('/api/pingmon/monitors'),
      fetch('/api/pingmon/groups')
    ])
    const [mData, gData] = await Promise.all([mRes.json(), gRes.json()])
    if (Array.isArray(gData)) {
      groups.value = gData
    }
    if (Array.isArray(mData)) {
      monitors.value = mData
      if (!mData.find(m => m.id === selectedId.value)) {
        selectedId.value = filteredMonitors.value.length ? filteredMonitors.value[0].id : (mData.length ? mData[0].id : null)
      }
    }
  } catch (e) {
    console.error('Failed to load monitors', e)
  } finally {
    loaded.value = true
  }
}

const fetchDetail = async () => {
  if (!selectedId.value) { detail.value = null; return }
  try {
    const res = await fetch(`/api/pingmon/monitors/${selectedId.value}`)
    if (!res.ok) return
    const data = await res.json()
    detail.value = data.monitor
    events.value = data.events || []
  } catch (e) {
    console.error('Failed to load monitor detail', e)
  }
}

const fetchChart = async () => {
  if (!selectedId.value) { chartBeats.value = []; return }
  try {
    const res = await fetch(`/api/pingmon/monitors/${selectedId.value}/heartbeats?duration=${chartDuration.value}`)
    const data = await res.json()
    chartBeats.value = Array.isArray(data) ? data : []
  } catch (e) {
    console.error('Failed to load heartbeats', e)
  }
}

const selectMonitor = (id) => {
  selectedId.value = id
}

watch(selectedId, (id) => {
  router.replace({ query: id ? { id } : {} })
  fetchDetail()
  fetchChart()
})
watch(chartDuration, fetchChart)

const togglePause = async () => {
  if (!detail.value) return
  const nextEnabled = !detail.value.enabled
  const name = detail.value.name
  isToggling.value = true
  try {
    const res = await fetch(`/api/pingmon/monitors/${detail.value.id}/toggle`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ enabled: nextEnabled })
    })
    if (res.ok) {
      dialog.toast.info(nextEnabled ? 'Monitoring resumed' : 'Monitoring paused', name)
    } else {
      dialog.toast.error('Action failed', 'Could not update monitor state.')
    }
    await Promise.all([fetchMonitors(), fetchDetail()])
  } finally {
    isToggling.value = false
  }
}

// --- Chart ---
const chartSeries = computed(() => [{
  name: 'Response',
  data: chartBeats.value.map(b => [new Date(b.timestamp).getTime(), b.latency_ms === null ? null : Number(b.latency_ms.toFixed(2))])
}])

// Shade periods where the device was down
const downAnnotations = computed(() => {
  const ranges = []
  let start = null
  const beats = chartBeats.value
  beats.forEach((b, i) => {
    const t = new Date(b.timestamp).getTime()
    if (b.status === 0 && start === null) start = t
    if (b.status !== 0 && start !== null) { ranges.push([start, t]); start = null }
    if (i === beats.length - 1 && start !== null) ranges.push([start, t])
  })
  return ranges.map(([x, x2]) => ({ x, x2: x2 === x ? x + 30000 : x2, fillColor: '#ef4444', opacity: 0.15, borderColor: 'transparent' }))
})

const chartOptions = computed(() => ({
  chart: {
    id: 'device-latency',
    fontFamily: 'Inter, sans-serif',
    background: 'transparent',
    toolbar: { show: false },
    zoom: { enabled: false },
    animations: { enabled: false }
  },
  colors: [palette.value.chartDownload],
  theme: { mode: palette.value.mode },
  stroke: { curve: 'smooth', width: 2 },
  fill: { type: 'gradient', gradient: { shadeIntensity: 1, opacityFrom: 0.35, opacityTo: 0.03, stops: [0, 100] } },
  dataLabels: { enabled: false },
  grid: { borderColor: palette.value.gridBorder, strokeDashArray: 4 },
  annotations: { xaxis: downAnnotations.value },
  noData: { text: 'No heartbeats in this range yet', style: { color: palette.value.axisLabel } },
  xaxis: {
    type: 'datetime',
    labels: { datetimeUTC: false, style: { colors: palette.value.axisLabel } },
    tooltip: { enabled: false }
  },
  yaxis: {
    min: 0,
    labels: { style: { colors: palette.value.axisLabel }, formatter: (v) => (v === null || v === undefined ? '' : `${Math.round(v)} ms`) }
  },
  tooltip: { x: { format: 'dd MMM HH:mm:ss' }, y: { formatter: (v) => (v === null || v === undefined ? 'no reply' : `${v} ms`) } }
}))

// --- Responsive heartbeat slots ---
const updateSlots = () => {
  const w = window.innerWidth
  heartbeatSlots.value = w < 640 ? 30 : w < 1280 ? 50 : 70
}

// --- Lifecycle ---
let listTimer = null
let chartTimer = null

onMounted(async () => {
  updateSlots()
  window.addEventListener('resize', updateSlots)
  try {
    const res = await fetch('/api/auth/check')
    const data = await res.json()
    currentUserRole.value = data.role || ''
  } catch (e) { /* ignore */ }

  await fetchMonitors()
  fetchDetail()
  fetchChart()
  listTimer = setInterval(() => { fetchMonitors(); fetchDetail() }, 10000)
  chartTimer = setInterval(fetchChart, 30000)
})

onUnmounted(() => {
  window.removeEventListener('resize', updateSlots)
  clearInterval(listTimer)
  clearInterval(chartTimer)
})
</script>

<style scoped>
.custom-scrollbar::-webkit-scrollbar { width: 6px; }
.custom-scrollbar::-webkit-scrollbar-track { background: transparent; }
.custom-scrollbar::-webkit-scrollbar-thumb { background: var(--theme-border); border-radius: 4px; }
</style>
