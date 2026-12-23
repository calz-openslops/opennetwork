<template>
  <main class="flex-1 p-4 md:p-6">
    <div class="max-w-7xl mx-auto">
      <!-- Page Header -->
      <div class="mb-6 flex flex-wrap justify-between items-center gap-4 border-b border-on-border pb-5">
        <div>
          <div class="flex items-center gap-2.5">
            <h2 class="text-2xl font-bold text-on-text">Device Monitor Settings</h2>
            <span class="text-xs font-mono font-bold px-2 py-0.5 rounded-full bg-on-primary/15 text-on-primary-text border border-on-primary/30">
              v{{ appVersion }}
            </span>
          </div>
          <p class="text-on-muted mt-1 text-base">
            Manage ICMP ping hosts, Docker containers, and monitor groups for organized alerting.
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-3">
          <!-- Tab Switcher -->
          <div class="inline-flex bg-on-elevated p-1 rounded-xl border border-on-border-subtle gap-1">
            <button
              type="button"
              @click="switchTab('monitors')"
              class="px-3.5 py-1.5 rounded-lg text-sm font-bold transition cursor-pointer"
              :class="activeTab === 'monitors'
                ? 'bg-on-primary text-on-primary-fg shadow-sm'
                : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
            >
              Monitors ({{ monitors.length }})
            </button>
            <button
              type="button"
              @click="switchTab('groups')"
              class="px-3.5 py-1.5 rounded-lg text-sm font-bold transition cursor-pointer"
              :class="activeTab === 'groups'
                ? 'bg-on-primary text-on-primary-fg shadow-sm'
                : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
            >
              Groups ({{ groups.length }})
            </button>
          </div>

          <button
            v-if="canEdit && activeTab === 'monitors'"
            @click="openNewMonitorModal"
            class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold hover:opacity-90 transition text-sm shadow-sm cursor-pointer"
          >
            + Add Monitor
          </button>
          <button
            v-if="canEdit && activeTab === 'groups'"
            @click="openNewGroupModal"
            class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold hover:opacity-90 transition text-sm shadow-sm cursor-pointer"
          >
            + New Group
          </button>
        </div>
      </div>

      <!-- ========================================================= -->
      <!-- TAB 1: MONITORS DIRECTORY                                 -->
      <!-- ========================================================= -->
      <div v-if="activeTab === 'monitors'" class="space-y-4">
        <!-- Filter Bar -->
        <div class="flex flex-wrap items-center gap-3">
          <div class="relative flex-1 min-w-[220px] max-w-md">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 absolute left-3 top-1/2 -translate-y-1/2 text-on-subtle" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-4.35-4.35M11 18a7 7 0 100-14 7 7 0 000 14z" />
            </svg>
            <input
              v-model="monitorSearch"
              type="text"
              placeholder="Search monitors by name, IP, container, or group..."
              class="w-full bg-on-input border border-on-border rounded-lg pl-9 pr-3 py-2 text-sm text-on-text focus:border-on-primary outline-none transition placeholder:text-on-subtle"
            />
          </div>

          <div class="inline-flex bg-on-elevated p-1 rounded-lg border border-on-border-subtle gap-1">
            <button
              v-for="f in typeFilterOptions"
              :key="f.id"
              type="button"
              @click="settingsTypeFilter = f.id"
              class="px-3 py-1 rounded-md text-xs font-bold transition cursor-pointer"
              :class="settingsTypeFilter === f.id ? 'bg-on-primary text-on-primary-fg shadow-xs' : 'text-on-muted hover:text-on-text'"
            >
              {{ f.label }} ({{ f.count }})
            </button>
          </div>

          <select
            v-if="groups.length > 0"
            v-model="settingsGroupFilter"
            class="bg-on-input border border-on-border rounded-lg px-3 py-2 text-xs font-semibold text-on-text focus:border-on-primary outline-none transition"
          >
            <option value="all">All Groups ({{ monitors.length }})</option>
            <option v-for="g in groups" :key="g.id" :value="String(g.id)">
              {{ g.name }} ({{ g.total_count }})
            </option>
            <option value="ungrouped">Ungrouped ({{ ungroupedMonitorCount }})</option>
          </select>
        </div>

        <!-- Empty State -->
        <div
          v-if="filteredSettingsMonitors.length === 0"
          class="text-center py-14 px-6 border border-dashed border-on-border rounded-2xl bg-on-surface/50"
        >
          <p class="text-base font-bold text-on-text">
            {{ monitors.length === 0 ? 'No ping or Docker monitors added yet' : 'No monitors match the current filter' }}
          </p>
          <p class="text-sm text-on-muted mt-1">
            {{ monitors.length === 0 ? 'Click "+ Add Monitor" above to monitor an IP address or Docker container.' : 'Try adjusting your search or group filter.' }}
          </p>
        </div>

        <!-- Monitors Table / List -->
        <div v-else class="bg-on-surface border border-on-border rounded-2xl overflow-hidden shadow-xs">
          <div class="overflow-x-auto">
            <table class="w-full text-sm">
              <thead class="text-[11px] uppercase tracking-wider text-on-subtle bg-on-elevated border-b border-on-border-subtle">
                <tr>
                  <th class="text-left px-5 py-3 font-bold">Monitor</th>
                  <th class="text-left px-4 py-3 font-bold hidden md:table-cell">Group</th>
                  <th class="text-left px-4 py-3 font-bold hidden sm:table-cell">Schedule</th>
                  <th class="text-center px-4 py-3 font-bold">Status</th>
                  <th class="text-right px-5 py-3 font-bold">Actions</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="m in filteredSettingsMonitors"
                  :key="m.id"
                  class="border-t border-on-border-subtle hover:bg-on-hover/60 transition"
                >
                  <td class="px-5 py-3.5">
                    <div class="flex items-center gap-2.5">
                      <span
                        class="text-[10px] font-mono font-bold uppercase px-1.5 py-0.5 rounded border shrink-0"
                        :class="m.monitor_type === 'docker'
                          ? 'bg-on-secondary/15 text-on-secondary-text border-on-secondary/35'
                          : 'bg-on-primary/12 text-on-primary-text border-on-primary/30'"
                      >
                        {{ m.monitor_type === 'docker' ? 'DOCKER' : 'PING' }}
                      </span>
                      <div class="min-w-0">
                        <p class="font-bold text-on-text truncate">{{ m.name }}</p>
                        <p class="text-xs font-mono text-on-subtle truncate">
                          {{ m.monitor_type === 'docker' ? `${m.docker_container} @ ${m.docker_host}` : m.host }}
                        </p>
                      </div>
                    </div>
                  </td>
                  <td class="px-4 py-3.5 hidden md:table-cell">
                    <div v-if="m.group_name" class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-on-elevated border border-on-border-subtle text-xs font-semibold text-on-text">
                      <span class="w-2 h-2 rounded-full shrink-0" :style="{ backgroundColor: m.group_color || '#10b981' }"></span>
                      <span class="truncate max-w-[140px]">{{ m.group_name }}</span>
                      <span v-if="m.group_alert_mode === 'muted'" class="text-[10px] font-bold uppercase text-amber-500">&middot; Muted</span>
                      <span v-else-if="m.group_alert_mode === 'outage_only'" class="text-[10px] font-bold uppercase text-on-subtle">&middot; Outage</span>
                    </div>
                    <span v-else class="text-xs text-on-subtle">Ungrouped</span>
                  </td>
                  <td class="px-4 py-3.5 hidden sm:table-cell text-xs text-on-muted whitespace-nowrap">
                    every {{ formatInterval(m.interval_sec) }}
                    <span class="block text-[11px] text-on-subtle">
                      {{ m.notify ? `Alerts on (${(m.alert_cap ?? 1) === 0 ? '∞' : `${m.alert_cap ?? 1}×`})` : 'Alerts off' }} &middot; {{ m.retries }} {{ m.retries === 1 ? 'retry' : 'retries' }}
                    </span>
                  </td>
                  <td class="px-4 py-3.5 text-center">
                    <span class="text-xs font-bold uppercase px-2.5 py-0.5 rounded-full" :class="statusMeta(m.status).pill">
                      {{ statusMeta(m.status).label }}
                    </span>
                  </td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap">
                    <div class="inline-flex items-center gap-1.5">
                      <router-link
                        :to="{ path: '/devices', query: { id: m.id } }"
                        class="px-2.5 py-1.5 rounded-lg bg-on-elevated hover:bg-on-hover border border-on-border text-xs font-semibold text-on-muted hover:text-on-text transition"
                      >
                        Overview
                      </router-link>
                      <button
                        type="button"
                        @click="openEditMonitorModal(m)"
                        class="px-3 py-1.5 rounded-lg bg-on-primary/12 hover:bg-on-primary/20 border border-on-primary/35 text-xs font-bold text-on-primary-text transition cursor-pointer"
                      >
                        {{ canEdit ? 'Edit' : 'View' }}
                      </button>
                      <button
                        v-if="canEdit"
                        type="button"
                        @click="deleteMonitorTarget(m)"
                        title="Delete monitor"
                        class="p-1.5 rounded-lg bg-red-500/10 hover:bg-red-500/20 border border-red-500/25 text-red-500 transition cursor-pointer"
                      >
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                        </svg>
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- ========================================================= -->
      <!-- TAB 2: GROUPS DIRECTORY                                   -->
      <!-- ========================================================= -->
      <div v-else class="space-y-4">
        <div
          v-if="groups.length === 0"
          class="text-center py-14 px-6 border border-dashed border-on-border rounded-2xl bg-on-surface/50"
        >
          <p class="text-base font-bold text-on-text">No monitor groups created yet</p>
          <p class="text-sm text-on-muted mt-1">Create groups to organize devices by site/stack and control alerts together.</p>
        </div>

        <div v-else class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          <div
            v-for="g in groups"
            :key="g.id"
            class="bg-on-surface border border-on-border hover:border-on-primary/45 rounded-2xl p-5 transition flex flex-col justify-between gap-4 shadow-xs relative overflow-hidden"
          >
            <div class="absolute inset-x-0 top-0 h-[3px]" :style="{ backgroundColor: g.color }"></div>

            <div>
              <div class="flex items-start justify-between gap-2">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="w-3 h-3 rounded-full shrink-0" :style="{ backgroundColor: g.color }"></span>
                  <h4 class="font-bold text-base text-on-text truncate">{{ g.name }}</h4>
                </div>
                <span class="text-[11px] font-bold px-2.5 py-0.5 rounded-full shrink-0 tabular-nums" :class="groupStatusBadge(g)">
                  {{ g.total_count === 0 ? 'Empty' : `${g.up_count}/${g.total_count} up` }}
                </span>
              </div>

              <p v-if="g.description" class="text-xs text-on-muted mt-1.5 line-clamp-2">{{ g.description }}</p>

              <div class="flex flex-wrap items-center gap-2 mt-3">
                <span
                  class="text-[10px] font-bold uppercase px-2 py-0.5 rounded border"
                  :class="g.alert_mode === 'muted'
                    ? 'bg-amber-500/15 text-amber-500 border-amber-500/35'
                    : g.alert_mode === 'outage_only'
                      ? 'bg-on-secondary/15 text-on-secondary-text border-on-secondary/35'
                      : 'bg-on-primary/12 text-on-primary-text border-on-primary/30'"
                >
                  {{ alertModeLabel(g.alert_mode) }}
                </span>
                <span class="text-xs text-on-subtle">
                  {{ g.total_count }} {{ g.total_count === 1 ? 'monitor' : 'monitors' }}
                </span>
                <span v-if="g.paused_count > 0" class="text-xs text-on-subtle">&middot; {{ g.paused_count }} paused</span>
              </div>
            </div>

            <div class="flex flex-wrap items-center justify-between gap-2 pt-3 border-t border-on-border-subtle">
              <div v-if="canEdit" class="flex items-center gap-1.5">
                <button
                  type="button"
                  @click="runGroupBulkActionOn(g, g.alert_mode === 'muted' ? 'unmute' : 'mute')"
                  :disabled="isGroupActionRunning"
                  class="px-2.5 py-1 rounded-lg border text-[11px] font-bold transition cursor-pointer disabled:opacity-50"
                  :class="g.alert_mode === 'muted'
                    ? 'bg-amber-500/15 border-amber-500/40 text-amber-500 hover:bg-amber-500/25'
                    : 'bg-on-elevated border-on-border text-on-muted hover:text-on-text hover:bg-on-hover'"
                >
                  {{ g.alert_mode === 'muted' ? 'Unmute' : 'Mute' }}
                </button>
                <button
                  type="button"
                  @click="runGroupBulkActionOn(g, g.paused_count === g.total_count && g.total_count > 0 ? 'resume' : 'pause')"
                  :disabled="isGroupActionRunning || g.total_count === 0"
                  class="px-2.5 py-1 rounded-lg bg-on-elevated border border-on-border text-[11px] font-bold text-on-muted hover:text-on-text hover:bg-on-hover transition cursor-pointer disabled:opacity-40"
                >
                  {{ g.paused_count === g.total_count && g.total_count > 0 ? 'Resume All' : 'Pause All' }}
                </button>
              </div>
              <div v-else></div>

              <button
                type="button"
                @click="openEditGroupModal(g)"
                class="px-3 py-1.5 rounded-lg bg-on-primary/12 hover:bg-on-primary/20 border border-on-primary/35 text-xs font-bold text-on-primary-text transition cursor-pointer"
              >
                {{ canEdit ? 'Edit Group' : 'View' }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- ========================================================= -->
      <!-- MONITOR EDITOR POPUP MODAL                                -->
      <!-- ========================================================= -->
      <AppModal
        :open="showMonitorModal"
        :title="selectedId ? `Edit Monitor — ${form.name || 'Target'}` : 'Add New Monitor'"
        :subtitle="form.monitor_type === 'docker' ? 'Docker Container state & health monitoring' : 'ICMP Ping online/offline monitoring'"
        size="lg"
        @close="closeMonitorModal"
      >
        <template #header-extra>
          <div
            class="hidden sm:flex items-center gap-2 px-3 py-1 rounded-full border bg-on-elevated text-xs font-bold uppercase tracking-wider max-w-[240px]"
            :class="testState === 'ok'
              ? 'border-on-accent/60 text-on-accent-text'
              : testState === 'fail'
                ? 'border-red-500/40 text-red-500'
                : 'border-on-border text-on-muted'"
          >
            <span
              class="inline-flex rounded-full h-2 w-2 shrink-0"
              :class="testState === 'ok' ? 'bg-on-accent' : testState === 'fail' ? 'bg-red-500' : 'bg-on-subtle'"
            ></span>
            <span class="truncate">{{ testLabel }}</span>
          </div>
        </template>

        <div
          v-if="feedbackMsg"
          class="mb-4 px-4 py-3 rounded-lg text-sm font-semibold border"
          :class="feedbackType === 'error'
            ? 'bg-red-500/10 border-red-500/30 text-red-500'
            : 'bg-on-accent/10 border-on-accent/40 text-on-accent-text'"
        >
          {{ feedbackMsg }}
        </div>

        <form id="monitor-editor-form" @submit.prevent="saveMonitor" class="space-y-5">
          <!-- Monitor Type & Group Row -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 items-end">
            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-2">Monitor Type</label>
              <div
                class="inline-flex bg-on-elevated p-1 rounded-xl border border-on-border-subtle gap-1"
                :class="{ 'opacity-60 pointer-events-none': !canEdit }"
              >
                <button
                  type="button"
                  @click="switchMonitorType('ping')"
                  class="px-3.5 py-1.5 rounded-lg text-sm font-bold transition cursor-pointer flex items-center gap-2"
                  :class="form.monitor_type === 'ping'
                    ? 'bg-on-primary text-on-primary-fg shadow-sm'
                    : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
                >
                  ICMP Ping
                </button>
                <button
                  type="button"
                  @click="switchMonitorType('docker')"
                  class="px-3.5 py-1.5 rounded-lg text-sm font-bold transition cursor-pointer flex items-center gap-2"
                  :class="form.monitor_type === 'docker'
                    ? 'bg-on-primary text-on-primary-fg shadow-sm'
                    : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
                >
                  Docker Container
                </button>
              </div>
            </div>

            <div>
              <div class="flex items-center justify-between mb-1.5">
                <label class="block text-xs font-bold uppercase text-on-muted">Group</label>
                <button
                  v-if="canEdit"
                  type="button"
                  @click="openNewGroupFromMonitor"
                  class="text-xs font-bold text-on-primary-text hover:underline cursor-pointer"
                >
                  + Create Group
                </button>
              </div>
              <select
                v-model="form.group_id"
                :disabled="!canEdit"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-sm text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
              >
                <option :value="null">Ungrouped (No Group)</option>
                <option v-for="g in groups" :key="g.id" :value="g.id">
                  {{ g.name }} ({{ alertModeLabel(g.alert_mode) }})
                </option>
              </select>
            </div>
          </div>

          <!-- PING FIELDS -->
          <div v-if="form.monitor_type === 'ping'" class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Friendly Name</label>
              <input
                type="text"
                v-model="form.name"
                required
                :disabled="!canEdit"
                placeholder="e.g. Core Router, Office NAS"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 placeholder:text-on-subtle"
              />
            </div>

            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Hostname or IP Address</label>
              <input
                type="text"
                v-model="form.host"
                required
                :disabled="!canEdit"
                placeholder="e.g. 192.168.1.1 or 1.1.1.1"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text font-mono focus:border-on-primary outline-none transition disabled:opacity-60 placeholder:text-on-subtle"
              />
            </div>
          </div>

          <!-- DOCKER CONTAINER FIELDS -->
          <div v-else class="space-y-4 bg-on-elevated/60 border border-on-border-subtle rounded-xl p-4">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label class="block text-xs font-bold uppercase text-on-muted mb-1">Friendly Name</label>
                <input
                  type="text"
                  v-model="form.name"
                  required
                  :disabled="!canEdit"
                  placeholder="e.g. Nginx Proxy, Postgres DB"
                  class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 placeholder:text-on-subtle"
                />
              </div>

              <div>
                <label class="block text-xs font-bold uppercase text-on-muted mb-1">Container Name or ID</label>
                <input
                  type="text"
                  v-model="form.docker_container"
                  required
                  :disabled="!canEdit"
                  placeholder="e.g. opennetwork-monitor"
                  class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text font-mono focus:border-on-primary outline-none transition disabled:opacity-60 placeholder:text-on-subtle"
                />
              </div>
            </div>

            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Docker Host (Unix Socket or HTTP/TCP)</label>
              <div class="flex flex-col sm:flex-row gap-2">
                <input
                  type="text"
                  v-model="form.docker_host"
                  required
                  :disabled="!canEdit"
                  placeholder="/var/run/docker.sock or http://192.168.1.50:2375"
                  class="flex-1 bg-on-input border border-on-border rounded-lg p-2.5 text-on-text font-mono text-sm focus:border-on-primary outline-none transition disabled:opacity-60 placeholder:text-on-subtle"
                />
                <button
                  type="button"
                  @click="browseDockerContainers"
                  :disabled="isLoadingContainers"
                  class="px-3.5 py-2 bg-on-surface hover:bg-on-hover border border-on-border text-on-primary-text rounded-lg text-xs font-bold uppercase tracking-wider transition cursor-pointer shrink-0 disabled:opacity-50"
                >
                  {{ isLoadingContainers ? 'Loading...' : 'Browse Containers' }}
                </button>
              </div>
              <div class="flex flex-wrap items-center gap-2 mt-2">
                <button
                  type="button"
                  :disabled="!canEdit"
                  @click="form.docker_host = '/var/run/docker.sock'"
                  class="px-2 py-0.5 rounded text-xs font-semibold border transition cursor-pointer disabled:opacity-50"
                  :class="form.docker_host === '/var/run/docker.sock'
                    ? 'bg-on-primary text-on-primary-fg border-transparent'
                    : 'bg-on-surface text-on-muted border-on-border-subtle hover:text-on-text'"
                >
                  Local Socket (/var/run/docker.sock)
                </button>
                <button
                  type="button"
                  :disabled="!canEdit"
                  @click="form.docker_host = 'http://127.0.0.1:2375'"
                  class="px-2 py-0.5 rounded text-xs font-semibold border transition cursor-pointer disabled:opacity-50"
                  :class="form.docker_host.startsWith('http') || form.docker_host.startsWith('tcp')
                    ? 'bg-on-primary text-on-primary-fg border-transparent'
                    : 'bg-on-surface text-on-muted border-on-border-subtle hover:text-on-text'"
                >
                  Remote TCP / HTTP
                </button>
              </div>
            </div>

            <!-- Discovered Containers Picker -->
            <div v-if="discoveredContainers.length > 0" class="pt-3 border-t border-on-border-subtle">
              <div class="flex items-center justify-between mb-2">
                <span class="text-xs font-bold uppercase tracking-wider text-on-muted">
                  Select a Container ({{ discoveredContainers.length }} found)
                </span>
                <button type="button" @click="discoveredContainers = []" class="text-xs text-on-subtle hover:text-on-text cursor-pointer">
                  Hide
                </button>
              </div>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-44 overflow-y-auto pr-1 custom-scrollbar">
                <button
                  v-for="c in discoveredContainers"
                  :key="c.id"
                  type="button"
                  @click="pickDiscoveredContainer(c)"
                  class="p-2.5 rounded-lg border text-left transition cursor-pointer"
                  :class="form.docker_container === c.name
                    ? 'bg-on-primary/15 border-on-primary text-on-text'
                    : 'bg-on-surface border-on-border-subtle hover:border-on-primary/50 text-on-muted'"
                >
                  <div class="flex items-center justify-between gap-2">
                    <span class="text-xs font-bold text-on-text font-mono truncate">{{ c.name }}</span>
                    <span
                      class="text-[10px] font-bold uppercase px-1.5 py-0.5 rounded-full shrink-0"
                      :class="c.state === 'running' ? 'bg-on-accent text-on-accent-fg' : 'bg-red-500/20 text-red-500'"
                    >
                      {{ c.state }}
                    </span>
                  </div>
                  <p class="text-[11px] text-on-subtle truncate mt-0.5">{{ c.image }}</p>
                </button>
              </div>
            </div>
          </div>

          <!-- Timing Settings -->
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Heartbeat Interval (sec)</label>
              <input
                type="number"
                v-model.number="form.interval_sec"
                min="10"
                max="86400"
                required
                :disabled="!canEdit"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
              />
              <div class="flex gap-1.5 mt-1.5">
                <button
                  v-for="preset in [15, 30, 60, 300]"
                  :key="preset"
                  type="button"
                  :disabled="!canEdit"
                  @click="form.interval_sec = preset"
                  class="px-2 py-0.5 rounded text-xs font-semibold border transition cursor-pointer disabled:opacity-50"
                  :class="form.interval_sec === preset
                    ? 'bg-on-primary text-on-primary-fg border-transparent'
                    : 'bg-on-elevated text-on-muted border-on-border-subtle hover:text-on-text'"
                >
                  {{ formatInterval(preset) }}
                </button>
              </div>
            </div>

            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Retries Before Down</label>
              <input
                type="number"
                v-model.number="form.retries"
                min="0"
                max="10"
                required
                :disabled="!canEdit"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
              />
              <p class="text-[11px] text-on-subtle mt-1">Extra failed checks before alerting offline.</p>
            </div>

            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Check Timeout (sec)</label>
              <input
                type="number"
                v-model.number="form.timeout_sec"
                min="1"
                max="30"
                required
                :disabled="!canEdit"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
              />
              <p class="text-[11px] text-on-subtle mt-1">
                {{ form.monitor_type === 'docker' ? 'Wait time for Docker API reply.' : 'Wait time per ICMP echo packet.' }}
              </p>
            </div>
          </div>

          <!-- Alert Cap -->
          <div
            class="bg-on-elevated/70 border border-on-border-subtle rounded-xl p-4 space-y-2.5 transition"
            :class="{ 'opacity-50': !form.notify }"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <label class="block text-xs font-bold uppercase text-on-muted">Alert Cap (Max Offline Alerts Until Recovered)</label>
                <p class="text-[11px] text-on-subtle mt-0.5">
                  {{ (form.alert_cap ?? 1) === 0
                    ? 'Unlimited — resends offline alert on every failed check until back online.'
                    : (form.alert_cap ?? 1) === 1
                      ? 'Fires once when offline, then stays silent until back online.'
                      : `Fires at most ${form.alert_cap} times while offline, then stays silent until back online.` }}
                </p>
              </div>
              <input
                type="number"
                min="0"
                max="100"
                v-model.number="form.alert_cap"
                :disabled="!canEdit || !form.notify"
                class="w-20 bg-on-input border border-on-border rounded-lg p-1.5 text-sm text-on-text text-center font-mono outline-none focus:border-on-primary disabled:opacity-60"
              />
            </div>
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="cap in [1, 2, 3, 5, 0]"
                :key="cap"
                type="button"
                :disabled="!canEdit || !form.notify"
                @click="form.alert_cap = cap"
                class="px-2.5 py-1 rounded-md text-xs font-semibold border transition cursor-pointer disabled:opacity-50"
                :class="(form.alert_cap ?? 1) === cap
                  ? 'bg-on-primary text-on-primary-fg border-transparent'
                  : 'bg-on-surface text-on-muted border-on-border-subtle hover:text-on-text'"
              >
                {{ cap === 0 ? 'Unlimited' : cap === 1 ? '1× (Once)' : `${cap}×` }}
              </button>
            </div>
          </div>

          <!-- Toggles -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <label
              class="flex items-start gap-3 p-3.5 rounded-xl border border-on-border-subtle bg-on-elevated cursor-pointer"
              :class="{ 'opacity-60 pointer-events-none': !canEdit }"
            >
              <input type="checkbox" v-model="form.notify" class="mt-0.5 w-4 h-4 accent-on-primary rounded" />
              <div>
                <span class="block text-sm font-semibold text-on-text">Send Online / Offline Alerts</span>
                <span class="block text-xs text-on-subtle mt-0.5">
                  Dispatches to Telegram / Mattermost in
                  <router-link to="/settings" class="text-on-primary-text hover:underline" @click.stop>General Settings</router-link>.
                </span>
                <span v-if="selectedMonitorGroup && selectedMonitorGroup.alert_mode === 'muted'" class="block text-xs font-semibold text-amber-500 mt-1">
                  Group "{{ selectedMonitorGroup.name }}" is Muted — alerts silenced.
                </span>
                <span v-else-if="selectedMonitorGroup && selectedMonitorGroup.alert_mode === 'outage_only'" class="block text-xs font-semibold text-on-primary-text mt-1">
                  Group "{{ selectedMonitorGroup.name }}" uses Group Outage Only alerts.
                </span>
              </div>
            </label>

            <label
              class="flex items-start gap-3 p-3.5 rounded-xl border border-on-border-subtle bg-on-elevated cursor-pointer"
              :class="{ 'opacity-60 pointer-events-none': !canEdit }"
            >
              <input type="checkbox" v-model="form.enabled" class="mt-0.5 w-4 h-4 accent-on-primary rounded" />
              <div>
                <span class="block text-sm font-semibold text-on-text">Enable Monitoring</span>
                <span class="block text-xs text-on-subtle mt-0.5">Uncheck to pause checks without deleting history.</span>
              </div>
            </label>
          </div>
        </form>

        <template #footer>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <button
              type="button"
              @click="runLiveTest"
              :disabled="!canRunTest || isTesting"
              class="px-4 py-2 bg-on-surface hover:bg-on-hover border border-on-border text-on-text rounded-lg font-semibold text-sm transition cursor-pointer disabled:opacity-50"
            >
              {{ isTesting ? 'Testing...' : (form.monitor_type === 'docker' ? 'Test Container' : 'Test Ping') }}
            </button>

            <div class="flex flex-wrap items-center gap-2.5">
              <button
                v-if="selectedId && canEdit"
                type="button"
                @click="deleteMonitorTarget({ id: selectedId, name: form.name })"
                :disabled="isSaving"
                class="px-4 py-2 bg-red-500/15 hover:bg-red-500/25 text-red-500 border border-red-500/30 rounded-lg font-bold text-sm transition cursor-pointer disabled:opacity-50"
              >
                Delete
              </button>
              <button
                type="button"
                @click="closeMonitorModal"
                class="px-4 py-2 bg-on-surface hover:bg-on-hover border border-on-border text-on-muted rounded-lg font-semibold text-sm transition cursor-pointer"
              >
                Cancel
              </button>
              <button
                v-if="canEdit"
                type="submit"
                form="monitor-editor-form"
                :disabled="isSaving"
                class="px-5 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold text-sm transition shadow-sm cursor-pointer disabled:opacity-50"
              >
                {{ isSaving ? 'Saving...' : (selectedId ? 'Update Monitor' : 'Save Monitor') }}
              </button>
            </div>
          </div>
        </template>
      </AppModal>

      <!-- ========================================================= -->
      <!-- GROUP EDITOR POPUP MODAL                                  -->
      <!-- ========================================================= -->
      <AppModal
        :open="showGroupModal"
        :title="selectedGroupId ? `Edit Group — ${groupForm.name || 'Group'}` : 'Create New Group'"
        subtitle="Organize monitors into collapsible folders with shared alerting policies."
        size="lg"
        @close="closeGroupModal"
      >
        <template #title-prefix>
          <span class="w-3.5 h-3.5 rounded-full shrink-0" :style="{ backgroundColor: groupForm.color }"></span>
        </template>

        <div
          v-if="groupFeedbackMsg"
          class="mb-4 px-4 py-3 rounded-lg text-sm font-semibold border"
          :class="groupFeedbackType === 'error'
            ? 'bg-red-500/10 border-red-500/30 text-red-500'
            : 'bg-on-accent/10 border-on-accent/40 text-on-accent-text'"
        >
          {{ groupFeedbackMsg }}
        </div>

        <form id="group-editor-form" @submit.prevent="saveGroup" class="space-y-5">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Group Name</label>
              <input
                type="text"
                v-model="groupForm.name"
                required
                :disabled="!canEdit"
                placeholder="e.g. Core Network, Production Docker"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 placeholder:text-on-subtle"
              />
            </div>

            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Description (Optional)</label>
              <input
                type="text"
                v-model="groupForm.description"
                :disabled="!canEdit"
                placeholder="e.g. Floor 2 switches and access points"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 placeholder:text-on-subtle"
              />
            </div>
          </div>

          <!-- Color Tag Picker -->
          <div>
            <label class="block text-xs font-bold uppercase text-on-muted mb-2">Group Color Tag</label>
            <div class="flex flex-wrap items-center gap-2.5">
              <button
                v-for="swatch in groupColorSwatches"
                :key="swatch"
                type="button"
                :disabled="!canEdit"
                @click="groupForm.color = swatch"
                class="w-7 h-7 rounded-full transition cursor-pointer flex items-center justify-center disabled:opacity-50"
                :style="{ backgroundColor: swatch }"
                :class="groupForm.color === swatch ? 'ring-2 ring-offset-2 ring-offset-on-surface ring-on-text scale-110' : 'opacity-80 hover:opacity-100'"
              >
                <svg v-if="groupForm.color === swatch" xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-white drop-shadow" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="3" d="M5 13l4 4L19 7" />
                </svg>
              </button>
            </div>
          </div>

          <!-- Group Alert Policy -->
          <div>
            <label class="block text-xs font-bold uppercase text-on-muted mb-2">Group Alert Policy</label>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
              <button
                v-for="policy in alertPolicies"
                :key="policy.id"
                type="button"
                :disabled="!canEdit"
                @click="groupForm.alert_mode = policy.id"
                class="p-3 rounded-xl border text-left transition cursor-pointer disabled:opacity-50"
                :class="groupForm.alert_mode === policy.id
                  ? 'bg-on-primary/12 border-on-primary text-on-text shadow-xs'
                  : 'bg-on-elevated border-on-border-subtle text-on-muted hover:border-on-primary/40'"
              >
                <p class="text-sm font-bold text-on-text">{{ policy.title }}</p>
                <p class="text-xs text-on-subtle mt-1 leading-relaxed">{{ policy.desc }}</p>
              </button>
            </div>
          </div>

          <!-- Group Outage Alert Cap (shown when Group Outage Only is selected) -->
          <div
            v-if="groupForm.alert_mode === 'outage_only'"
            class="bg-on-elevated/70 border border-on-border-subtle rounded-xl p-4 space-y-2.5"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <label class="block text-xs font-bold uppercase text-on-muted">Group Outage Alert Cap (Until Recovered)</label>
                <p class="text-[11px] text-on-subtle mt-0.5">
                  {{ (groupForm.alert_cap ?? 1) === 0
                    ? 'Unlimited — resends group outage alerts while all devices stay offline.'
                    : (groupForm.alert_cap ?? 1) === 1
                      ? 'Fires once when the whole group goes offline, then stays silent until recovery.'
                      : `Fires at most ${groupForm.alert_cap} times during a full group outage until recovery.` }}
                </p>
              </div>
              <input
                type="number"
                min="0"
                max="100"
                v-model.number="groupForm.alert_cap"
                :disabled="!canEdit"
                class="w-20 bg-on-input border border-on-border rounded-lg p-1.5 text-sm text-on-text text-center font-mono outline-none focus:border-on-primary disabled:opacity-60"
              />
            </div>
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="cap in [1, 2, 3, 5, 0]"
                :key="cap"
                type="button"
                :disabled="!canEdit"
                @click="groupForm.alert_cap = cap"
                class="px-2.5 py-1 rounded-md text-xs font-semibold border transition cursor-pointer disabled:opacity-50"
                :class="(groupForm.alert_cap ?? 1) === cap
                  ? 'bg-on-primary text-on-primary-fg border-transparent'
                  : 'bg-on-surface text-on-muted border-on-border-subtle hover:text-on-text'"
              >
                {{ cap === 0 ? 'Unlimited' : cap === 1 ? '1× (Once)' : `${cap}×` }}
              </button>
            </div>
          </div>

          <!-- Assign Monitors Checklist -->
          <div class="bg-on-elevated/60 border border-on-border-subtle rounded-xl p-4 space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <label class="block text-xs font-bold uppercase text-on-muted">
                  Assigned Monitors ({{ groupForm.monitor_ids.length }} selected)
                </label>
                <p class="text-xs text-on-subtle">Check monitors to include them in this group.</p>
              </div>
              <div v-if="canEdit && monitors.length > 0" class="flex items-center gap-2">
                <button type="button" @click="selectAllChecklistMonitors" class="text-xs font-bold text-on-primary-text hover:underline cursor-pointer">
                  Select Visible
                </button>
                <span class="text-on-subtle">&middot;</span>
                <button type="button" @click="groupForm.monitor_ids = []" class="text-xs font-bold text-on-muted hover:text-on-text cursor-pointer">
                  Clear
                </button>
              </div>
            </div>

            <input
              v-if="monitors.length > 0"
              v-model="memberSearch"
              type="text"
              placeholder="Filter monitors to assign..."
              class="w-full bg-on-input border border-on-border rounded-lg px-3 py-2 text-xs text-on-text focus:border-on-primary outline-none transition placeholder:text-on-subtle"
            />

            <div v-if="monitors.length === 0" class="text-xs text-on-subtle py-4 text-center">
              No monitors created yet. You can save this group now and assign monitors later.
            </div>

            <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-52 overflow-y-auto pr-1 custom-scrollbar">
              <label
                v-for="m in filteredChecklistMonitors"
                :key="m.id"
                class="flex items-start gap-2.5 p-2.5 rounded-lg border transition cursor-pointer"
                :class="[
                  groupForm.monitor_ids.includes(m.id)
                    ? 'bg-on-primary/12 border-on-primary/50 text-on-text'
                    : 'bg-on-surface border-on-border-subtle text-on-muted hover:border-on-primary/35',
                  !canEdit ? 'opacity-60 pointer-events-none' : ''
                ]"
              >
                <input
                  type="checkbox"
                  :value="m.id"
                  v-model="groupForm.monitor_ids"
                  class="mt-0.5 w-4 h-4 accent-on-primary rounded shrink-0"
                />
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-1.5">
                    <span class="text-xs font-bold text-on-text truncate">{{ m.name }}</span>
                    <span
                      class="text-[9px] font-mono font-bold uppercase px-1 py-0.25 rounded border shrink-0"
                      :class="m.monitor_type === 'docker'
                        ? 'bg-on-secondary/15 text-on-secondary-text border-on-secondary/35'
                        : 'bg-on-primary/12 text-on-primary-text border-on-primary/30'"
                    >
                      {{ m.monitor_type === 'docker' ? 'DOCKER' : 'PING' }}
                    </span>
                  </div>
                  <p class="text-[11px] font-mono text-on-subtle truncate">
                    {{ m.monitor_type === 'docker' ? (m.docker_container || m.host) : m.host }}
                  </p>
                  <p v-if="m.group_id && m.group_id !== selectedGroupId" class="text-[10px] text-amber-500 mt-0.5 truncate">
                    Currently in "{{ m.group_name }}"
                  </p>
                </div>
              </label>
            </div>
          </div>
        </form>

        <template #footer>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <button
              v-if="selectedGroupId && canEdit"
              type="button"
              @click="deleteGroup"
              :disabled="isSavingGroup"
              class="px-4 py-2 bg-red-500/15 hover:bg-red-500/25 text-red-500 border border-red-500/30 rounded-lg font-bold text-sm transition cursor-pointer disabled:opacity-50"
            >
              Delete Group
            </button>
            <div v-else></div>

            <div class="flex items-center gap-2.5">
              <button
                type="button"
                @click="closeGroupModal"
                class="px-4 py-2 bg-on-surface hover:bg-on-hover border border-on-border text-on-muted rounded-lg font-semibold text-sm transition cursor-pointer"
              >
                Cancel
              </button>
              <button
                v-if="canEdit"
                type="submit"
                form="group-editor-form"
                :disabled="isSavingGroup"
                class="px-5 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold text-sm transition shadow-sm cursor-pointer disabled:opacity-50"
              >
                {{ isSavingGroup ? 'Saving...' : (selectedGroupId ? 'Update Group' : 'Create Group') }}
              </button>
            </div>
          </div>
        </template>
      </AppModal>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { statusMeta, formatInterval, formatLatency } from './status'
import { useDialog } from '../../composables/useDialog'
import AppModal from '../../components/AppModal.vue'

const route = useRoute()
const router = useRouter()
const dialog = useDialog()
const appVersion = typeof __APP_VERSION__ !== 'undefined' ? __APP_VERSION__ : '1.0.2'

const activeTab = ref('monitors')
const monitors = ref([])
const groups = ref([])
const monitorSearch = ref('')
const settingsTypeFilter = ref('all')
const settingsGroupFilter = ref('all')

const showMonitorModal = ref(false)
const showGroupModal = ref(false)
const selectedId = ref(null)
const selectedGroupId = ref(null)
const currentUserRole = ref('')
const isSaving = ref(false)
const isSavingGroup = ref(false)
const isGroupActionRunning = ref(false)
const isTesting = ref(false)
const isLoadingContainers = ref(false)
const discoveredContainers = ref([])
const testState = ref('idle')
const testLabel = ref('Not Tested')
const feedbackMsg = ref('')
const feedbackType = ref('success')
const groupFeedbackMsg = ref('')
const groupFeedbackType = ref('success')
const memberSearch = ref('')

const canEdit = computed(() => currentUserRole.value && currentUserRole.value !== 'guest')

const groupColorSwatches = ['#10b981', '#3b82f6', '#8b5cf6', '#06b6d4', '#f59e0b', '#f97316', '#ef4444', '#ec4899']

const alertPolicies = [
  {
    id: 'individual',
    title: 'Per Device + Group Tag',
    desc: 'Alert when any target goes offline or recovers, tagged with the group name and live up/total count.'
  },
  {
    id: 'outage_only',
    title: 'Group Outage Only',
    desc: 'Prevent alert storms: send one alert only when ALL enabled targets in this group are offline.'
  },
  {
    id: 'muted',
    title: 'Muted / Maintenance',
    desc: 'Silence all offline & recovery alerts for every monitor inside this group.'
  }
]

const alertModeLabel = (mode) => {
  if (mode === 'muted') return 'Muted'
  if (mode === 'outage_only') return 'Outage Only'
  return 'Per Device'
}

const groupStatusBadge = (g) => {
  if (g.total_count === 0) return 'bg-on-elevated text-on-subtle border border-on-border'
  if (g.down_count > 0) return 'bg-red-500 text-white'
  if (g.pending_count > 0) return 'bg-amber-500 text-slate-950'
  if (g.up_count > 0) return 'bg-on-accent text-on-accent-fg'
  return 'bg-on-elevated text-on-subtle border border-on-border'
}

const defaultForm = () => ({
  id: 0,
  name: '',
  host: '',
  monitor_type: 'ping',
  docker_host: '/var/run/docker.sock',
  docker_container: '',
  group_id: null,
  interval_sec: 60,
  retries: 1,
  timeout_sec: 2,
  notify: true,
  alert_cap: 1,
  enabled: true
})

const defaultGroupForm = () => ({
  id: 0,
  name: '',
  description: '',
  color: '#10b981',
  alert_mode: 'individual',
  alert_cap: 1,
  sort_order: 0,
  monitor_ids: []
})

const form = ref(defaultForm())
const groupForm = ref(defaultGroupForm())

const typeFilterOptions = computed(() => [
  { id: 'all', label: 'All', count: monitors.value.length },
  { id: 'ping', label: 'Ping', count: monitors.value.filter(m => (m.monitor_type || 'ping') === 'ping').length },
  { id: 'docker', label: 'Docker', count: monitors.value.filter(m => m.monitor_type === 'docker').length }
])

const ungroupedMonitorCount = computed(() => monitors.value.filter(m => !m.group_id).length)

const filteredSettingsMonitors = computed(() => {
  const q = monitorSearch.value.trim().toLowerCase()
  return monitors.value.filter(m => {
    const mType = m.monitor_type || 'ping'
    if (settingsTypeFilter.value !== 'all' && mType !== settingsTypeFilter.value) return false
    if (settingsGroupFilter.value === 'ungrouped' && m.group_id) return false
    if (settingsGroupFilter.value !== 'all' && settingsGroupFilter.value !== 'ungrouped' && String(m.group_id || '') !== settingsGroupFilter.value) return false
    if (!q) return true
    return (
      m.name.toLowerCase().includes(q) ||
      m.host.toLowerCase().includes(q) ||
      (m.docker_container && m.docker_container.toLowerCase().includes(q)) ||
      (m.group_name && m.group_name.toLowerCase().includes(q))
    )
  })
})

const selectedMonitorGroup = computed(() => {
  if (!form.value.group_id) return null
  return groups.value.find(g => g.id === form.value.group_id) || null
})

const filteredChecklistMonitors = computed(() => {
  const q = memberSearch.value.trim().toLowerCase()
  if (!q) return monitors.value
  return monitors.value.filter(m =>
    m.name.toLowerCase().includes(q) ||
    m.host.toLowerCase().includes(q) ||
    (m.docker_container && m.docker_container.toLowerCase().includes(q))
  )
})

const canRunTest = computed(() => {
  if (form.value.monitor_type === 'docker') {
    return Boolean(form.value.docker_container.trim())
  }
  return Boolean(form.value.host.trim())
})

const switchTab = (tab) => {
  activeTab.value = tab
}

const resetTestState = () => {
  testState.value = 'idle'
  testLabel.value = 'Not Tested'
}

const switchMonitorType = (type) => {
  form.value.monitor_type = type
  if (type === 'docker' && !form.value.docker_host) {
    form.value.docker_host = '/var/run/docker.sock'
  }
  resetTestState()
  feedbackMsg.value = ''
}

const openNewMonitorModal = () => {
  selectedId.value = null
  form.value = defaultForm()
  if (settingsGroupFilter.value !== 'all' && settingsGroupFilter.value !== 'ungrouped') {
    form.value.group_id = Number(settingsGroupFilter.value)
  }
  discoveredContainers.value = []
  feedbackMsg.value = ''
  resetTestState()
  showMonitorModal.value = true
}

const openEditMonitorModal = (m) => {
  selectedId.value = m.id
  form.value = {
    id: m.id,
    name: m.name,
    host: m.host,
    monitor_type: m.monitor_type || 'ping',
    docker_host: m.docker_host || '/var/run/docker.sock',
    docker_container: m.docker_container || '',
    group_id: m.group_id || null,
    interval_sec: m.interval_sec,
    retries: m.retries,
    timeout_sec: m.timeout_sec,
    notify: m.notify,
    alert_cap: Number.isFinite(Number(m.alert_cap)) ? Number(m.alert_cap) : 1,
    enabled: m.enabled
  }
  discoveredContainers.value = []
  feedbackMsg.value = ''
  resetTestState()
  showMonitorModal.value = true
}

const closeMonitorModal = () => {
  showMonitorModal.value = false
  if (route.query.edit) router.replace({ query: {} })
}

const openNewGroupModal = () => {
  selectedGroupId.value = null
  groupForm.value = defaultGroupForm()
  groupFeedbackMsg.value = ''
  memberSearch.value = ''
  showGroupModal.value = true
}

const openEditGroupModal = (g) => {
  selectedGroupId.value = g.id
  groupForm.value = {
    id: g.id,
    name: g.name,
    description: g.description || '',
    color: g.color || '#10b981',
    alert_mode: g.alert_mode || 'individual',
    alert_cap: Number.isFinite(Number(g.alert_cap)) ? Number(g.alert_cap) : 1,
    sort_order: g.sort_order || 0,
    monitor_ids: monitors.value.filter(m => m.group_id === g.id).map(m => m.id)
  }
  groupFeedbackMsg.value = ''
  memberSearch.value = ''
  showGroupModal.value = true
}

const closeGroupModal = () => {
  showGroupModal.value = false
  if (route.query.group) router.replace({ query: { tab: 'groups' } })
}

const openNewGroupFromMonitor = () => {
  showMonitorModal.value = false
  activeTab.value = 'groups'
  openNewGroupModal()
}

const selectAllChecklistMonitors = () => {
  const set = new Set(groupForm.value.monitor_ids)
  for (const m of filteredChecklistMonitors.value) {
    set.add(m.id)
  }
  groupForm.value.monitor_ids = Array.from(set)
}

const fetchAllData = async () => {
  try {
    const [mRes, gRes] = await Promise.all([
      fetch('/api/pingmon/monitors'),
      fetch('/api/pingmon/groups')
    ])
    const [mData, gData] = await Promise.all([mRes.json(), gRes.json()])
    if (Array.isArray(mData)) monitors.value = mData
    if (Array.isArray(gData)) groups.value = gData
  } catch (e) {
    console.error('Failed to load Tool 2 settings data:', e)
  }
}

const browseDockerContainers = async () => {
  isLoadingContainers.value = true
  feedbackMsg.value = ''
  try {
    const res = await fetch('/api/pingmon/docker/containers', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        docker_host: form.value.docker_host.trim() || '/var/run/docker.sock',
        timeout_sec: Math.max(3, Number(form.value.timeout_sec) || 3)
      })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      feedbackMsg.value = data.error || 'Could not list Docker containers.'
      feedbackType.value = 'error'
      dialog.toast.error('Docker discovery failed', feedbackMsg.value)
      discoveredContainers.value = []
      return
    }
    discoveredContainers.value = Array.isArray(data) ? data : []
    if (discoveredContainers.value.length === 0) {
      dialog.toast.info('No containers found', 'Docker daemon connected, but no containers exist.')
    } else {
      dialog.toast.success('Containers loaded', `Found ${discoveredContainers.value.length} container(s).`)
    }
  } catch (e) {
    dialog.toast.error('Network error', 'Could not reach backend for Docker discovery.')
  } finally {
    isLoadingContainers.value = false
  }
}

const pickDiscoveredContainer = (c) => {
  form.value.docker_container = c.name
  if (!form.value.name.trim()) form.value.name = c.name
  resetTestState()
}

const runLiveTest = async () => {
  isTesting.value = true
  testState.value = 'idle'
  testLabel.value = form.value.monitor_type === 'docker' ? 'Inspecting...' : 'Pinging...'
  try {
    if (form.value.monitor_type === 'docker') {
      const res = await fetch('/api/pingmon/docker/test', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          docker_host: form.value.docker_host.trim() || '/var/run/docker.sock',
          docker_container: form.value.docker_container.trim(),
          timeout_sec: Number(form.value.timeout_sec) || 2
        })
      })
      const data = await res.json().catch(() => ({}))
      if (res.ok && data.ok) {
        testState.value = 'ok'
        testLabel.value = `Online · ${data.message || 'running'}`
        dialog.toast.success('Container is online', data.message || form.value.docker_container)
      } else {
        testState.value = 'fail'
        const msg = data.message || data.error || 'Container offline'
        testLabel.value = msg
        dialog.toast.error('Container check failed', msg)
      }
      return
    }

    const host = form.value.host.trim()
    const res = await fetch('/api/pingmon/test', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ host, timeout_sec: form.value.timeout_sec || 2 })
    })
    const data = await res.json().catch(() => ({}))
    if (res.ok && data.ok) {
      testState.value = 'ok'
      testLabel.value = `Online · ${formatLatency(data.latency_ms)}`
      dialog.toast.success('Ping succeeded', `${host} replied in ${formatLatency(data.latency_ms)}`)
    } else {
      testState.value = 'fail'
      const msg = data.message || data.error || 'Unreachable'
      testLabel.value = msg
      dialog.toast.error('Ping failed', msg)
    }
  } catch (e) {
    testState.value = 'fail'
    testLabel.value = 'Request Failed'
    dialog.toast.error('Network error', 'Could not reach backend.')
  } finally {
    isTesting.value = false
  }
}

const saveMonitor = async () => {
  const isUpdate = Boolean(selectedId.value)
  isSaving.value = true
  feedbackMsg.value = ''
  try {
    const res = await fetch('/api/pingmon/monitors', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        id: selectedId.value || 0,
        name: form.value.name.trim(),
        host: form.value.host.trim(),
        monitor_type: form.value.monitor_type,
        docker_host: form.value.docker_host.trim(),
        docker_container: form.value.docker_container.trim(),
        group_id: form.value.group_id ? Number(form.value.group_id) : null,
        interval_sec: Number(form.value.interval_sec) || 60,
        retries: Number(form.value.retries) || 0,
        timeout_sec: Number(form.value.timeout_sec) || 2,
        notify: Boolean(form.value.notify),
        alert_cap: Number.isFinite(Number(form.value.alert_cap)) && Number(form.value.alert_cap) >= 0
          ? Math.min(100, Math.floor(Number(form.value.alert_cap)))
          : 1,
        enabled: Boolean(form.value.enabled)
      })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      feedbackMsg.value = data.error || 'Failed to save monitor.'
      feedbackType.value = 'error'
      dialog.toast.error('Save failed', feedbackMsg.value)
      return
    }
    const savedName = form.value.name.trim()
    const kindLabel = form.value.monitor_type === 'docker' ? 'Docker monitor' : 'Ping monitor'
    await fetchAllData()
    closeMonitorModal()
    dialog.toast.success(
      isUpdate ? `${kindLabel} updated` : `${kindLabel} added`,
      `"${savedName}" is saved and queued for its next check.`
    )
  } catch (e) {
    feedbackMsg.value = 'Network error while saving monitor.'
    feedbackType.value = 'error'
    dialog.toast.error('Network error', 'Could not save monitor configuration.')
  } finally {
    isSaving.value = false
  }
}

const deleteMonitorTarget = async (m) => {
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: `Delete "${m.name}"?`,
    message: 'This will permanently remove this monitor along with all recorded heartbeats and uptime events.',
    confirmText: 'Delete Monitor',
    cancelText: 'Cancel'
  })
  if (!confirmed) return

  isSaving.value = true
  try {
    const res = await fetch(`/api/pingmon/monitors/${m.id}`, { method: 'DELETE' })
    if (!res.ok) {
      const data = await res.json().catch(() => ({}))
      dialog.toast.error('Delete failed', data.error || 'Failed to delete monitor.')
      return
    }
    await fetchAllData()
    if (selectedId.value === m.id) closeMonitorModal()
    dialog.toast.success('Monitor deleted', `"${m.name}" and its history were removed.`)
  } catch (e) {
    dialog.toast.error('Network error', 'Could not delete monitor.')
  } finally {
    isSaving.value = false
  }
}

const saveGroup = async () => {
  const isUpdate = Boolean(selectedGroupId.value)
  isSavingGroup.value = true
  groupFeedbackMsg.value = ''
  try {
    const res = await fetch('/api/pingmon/groups', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        id: selectedGroupId.value || 0,
        name: groupForm.value.name.trim(),
        description: groupForm.value.description.trim(),
        color: groupForm.value.color,
        alert_mode: groupForm.value.alert_mode,
        alert_cap: Number.isFinite(Number(groupForm.value.alert_cap)) && Number(groupForm.value.alert_cap) >= 0
          ? Math.min(100, Math.floor(Number(groupForm.value.alert_cap)))
          : 1,
        sort_order: Number(groupForm.value.sort_order) || 0,
        monitor_ids: groupForm.value.monitor_ids
      })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      groupFeedbackMsg.value = data.error || 'Failed to save group.'
      groupFeedbackType.value = 'error'
      dialog.toast.error('Save failed', groupFeedbackMsg.value)
      return
    }
    const savedName = groupForm.value.name.trim()
    const memberCount = groupForm.value.monitor_ids.length
    await fetchAllData()
    closeGroupModal()
    dialog.toast.success(
      isUpdate ? 'Group updated' : 'Group created',
      `"${savedName}" saved with ${memberCount} assigned monitor(s).`
    )
  } catch (e) {
    groupFeedbackMsg.value = 'Network error while saving group.'
    groupFeedbackType.value = 'error'
    dialog.toast.error('Network error', 'Could not save group.')
  } finally {
    isSavingGroup.value = false
  }
}

const deleteGroup = async () => {
  if (!selectedGroupId.value) return
  const targetName = groupForm.value.name
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: `Delete group "${targetName}"?`,
    message: 'Monitors inside this group will NOT be deleted — they will simply be moved back to Ungrouped.',
    confirmText: 'Delete Group',
    cancelText: 'Cancel'
  })
  if (!confirmed) return

  isSavingGroup.value = true
  try {
    const res = await fetch(`/api/pingmon/groups/${selectedGroupId.value}`, { method: 'DELETE' })
    if (!res.ok) {
      const data = await res.json().catch(() => ({}))
      dialog.toast.error('Delete failed', data.error || 'Failed to delete group.')
      return
    }
    await fetchAllData()
    closeGroupModal()
    dialog.toast.success('Group deleted', `"${targetName}" removed. Monitors were kept as Ungrouped.`)
  } catch (e) {
    dialog.toast.error('Network error', 'Could not delete group.')
  } finally {
    isSavingGroup.value = false
  }
}

const runGroupBulkActionOn = async (g, action) => {
  if (action === 'pause') {
    const confirmed = await dialog.confirm({
      variant: 'warning',
      title: `Pause all monitors in "${g.name}"?`,
      message: 'All ping and Docker checks in this group will pause until resumed.',
      confirmText: 'Pause All',
      cancelText: 'Cancel'
    })
    if (!confirmed) return
  }

  isGroupActionRunning.value = true
  try {
    const res = await fetch(`/api/pingmon/groups/${g.id}/action`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ action })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      dialog.toast.error('Action failed', data.error || 'Could not run group action.')
      return
    }
    await fetchAllData()
    dialog.toast.success('Group updated', data.message || `Applied "${action}" to "${g.name}".`)
  } catch (e) {
    dialog.toast.error('Network error', 'Could not reach backend.')
  } finally {
    isGroupActionRunning.value = false
  }
}

onMounted(async () => {
  try {
    const res = await fetch('/api/auth/check')
    const data = await res.json()
    currentUserRole.value = data.role || ''
  } catch (e) { /* ignore */ }

  await fetchAllData()

  if (route.query.tab === 'groups') {
    activeTab.value = 'groups'
    const qGroup = route.query.group ? Number(route.query.group) : null
    if (qGroup) {
      const targetG = groups.value.find(g => g.id === qGroup)
      if (targetG) openEditGroupModal(targetG)
    }
    return
  }

  const editId = route.query.edit ? Number(route.query.edit) : null
  if (editId) {
    const target = monitors.value.find(m => m.id === editId)
    if (target) openEditMonitorModal(target)
  }
})
</script>

<style scoped>
.custom-scrollbar::-webkit-scrollbar { width: 6px; }
.custom-scrollbar::-webkit-scrollbar-track { background: transparent; }
.custom-scrollbar::-webkit-scrollbar-thumb { background: var(--theme-border); border-radius: 4px; }
</style>
