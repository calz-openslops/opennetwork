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
            @click="resetFormForNew"
            class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold hover:opacity-90 transition text-sm shadow-sm cursor-pointer"
          >
            + Add Monitor
          </button>
          <button
            v-if="canEdit && activeTab === 'groups'"
            @click="resetGroupFormForNew"
            class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold hover:opacity-90 transition text-sm shadow-sm cursor-pointer"
          >
            + New Group
          </button>
        </div>
      </div>

      <!-- ========================================================= -->
      <!-- TAB 1: MONITORS                                           -->
      <!-- ========================================================= -->
      <div v-if="activeTab === 'monitors'" class="grid grid-cols-1 xl:grid-cols-12 gap-6">
        <!-- Left Column: Monitor List -->
        <div class="xl:col-span-4 space-y-3">
          <div class="flex items-center justify-between px-1">
            <h3 class="text-sm font-bold uppercase text-on-muted tracking-wider">Monitored Targets</h3>
            <span class="text-xs font-semibold text-on-subtle">{{ filteredSettingsMonitors.length }} / {{ monitors.length }}</span>
          </div>

          <div v-if="groups.length > 0">
            <select
              v-model="settingsGroupFilter"
              class="w-full bg-on-input border border-on-border rounded-lg px-3 py-2 text-xs font-semibold text-on-text focus:border-on-primary outline-none transition"
            >
              <option value="all">All Groups ({{ monitors.length }})</option>
              <option v-for="g in groups" :key="g.id" :value="String(g.id)">
                {{ g.name }} ({{ g.total_count }})
              </option>
              <option value="ungrouped">Ungrouped ({{ ungroupedMonitorCount }})</option>
            </select>
          </div>

          <div
            v-if="filteredSettingsMonitors.length === 0"
            class="text-sm text-on-subtle p-6 border border-dashed border-on-border rounded-xl text-center bg-on-surface/50"
          >
            {{ monitors.length === 0 ? 'No ping or Docker monitors added yet.' : 'No monitors in this group.' }}
          </div>

          <div class="space-y-2 max-h-[600px] overflow-y-auto pr-1 custom-scrollbar">
            <button
              v-for="m in filteredSettingsMonitors"
              :key="m.id"
              type="button"
              @click="selectMonitor(m)"
              class="w-full p-4 border rounded-xl cursor-pointer transition text-left"
              :class="selectedId === m.id
                ? 'bg-on-primary/12 border-on-primary/60 text-on-text shadow-sm'
                : 'bg-on-surface border-on-border hover:border-on-primary/40 text-on-muted'"
            >
              <div class="flex justify-between items-center gap-2">
                <div class="flex items-center gap-2 min-w-0">
                  <span
                    class="text-[10px] font-mono font-bold uppercase px-1.5 py-0.5 rounded border shrink-0"
                    :class="m.monitor_type === 'docker'
                      ? 'bg-on-secondary/15 text-on-secondary-text border-on-secondary/35'
                      : 'bg-on-primary/12 text-on-primary-text border-on-primary/30'"
                  >
                    {{ m.monitor_type === 'docker' ? 'DOCKER' : 'PING' }}
                  </span>
                  <span class="font-bold text-on-text block truncate">{{ m.name }}</span>
                </div>
                <span
                  class="text-xs font-bold uppercase px-2 py-0.5 rounded-full shrink-0"
                  :class="statusMeta(m.status).pill"
                >
                  {{ statusMeta(m.status).label }}
                </span>
              </div>
              <div class="flex items-center justify-between gap-2 mt-1.5 text-xs text-on-muted">
                <span class="font-mono truncate">
                  {{ m.monitor_type === 'docker' ? (m.docker_container || m.host) : m.host }}
                </span>
                <span class="text-on-subtle shrink-0">every {{ formatInterval(m.interval_sec) }}</span>
              </div>
              <div v-if="m.group_name" class="mt-2 flex items-center gap-1.5">
                <span class="w-2 h-2 rounded-full shrink-0" :style="{ backgroundColor: m.group_color || '#10b981' }"></span>
                <span class="text-[11px] font-semibold text-on-muted truncate">{{ m.group_name }}</span>
                <span v-if="m.group_alert_mode === 'muted'" class="text-[10px] font-bold uppercase text-amber-500">&middot; Muted</span>
                <span v-else-if="m.group_alert_mode === 'outage_only'" class="text-[10px] font-bold uppercase text-on-subtle">&middot; Outage</span>
              </div>
            </button>
          </div>
        </div>

        <!-- Right Column: Monitor Editor -->
        <div class="xl:col-span-8">
          <div class="bg-on-surface border border-on-border rounded-2xl p-6 shadow-md">
            <div class="flex flex-wrap justify-between items-center gap-3 mb-6 border-b border-on-border-subtle pb-4">
              <div class="flex items-center gap-3">
                <h3 class="text-xl font-bold text-on-text">
                  {{ selectedId ? 'Edit Monitor' : 'Add New Monitor' }}
                </h3>
                <router-link
                  v-if="selectedId"
                  :to="{ path: '/devices', query: { id: selectedId } }"
                  class="text-xs font-semibold text-on-primary-text hover:underline"
                >
                  View in Overview &rarr;
                </router-link>
              </div>

              <!-- Live Test Result Pill -->
              <div
                class="flex items-center gap-2 px-3 py-1 rounded-full border bg-on-elevated text-xs font-bold uppercase tracking-wider max-w-full"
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
            </div>

            <div
              v-if="feedbackMsg"
              class="mb-5 px-4 py-3 rounded-lg text-sm font-semibold border"
              :class="feedbackType === 'error'
                ? 'bg-red-500/10 border-red-500/30 text-red-500'
                : 'bg-on-accent/10 border-on-accent/40 text-on-accent-text'"
            >
              {{ feedbackMsg }}
            </div>

            <form @submit.prevent="saveMonitor" class="space-y-5">
              <!-- Monitor Type & Group Row -->
              <div class="grid grid-cols-1 md:grid-cols-2 gap-5 items-end">
                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-2">Monitor Type</label>
                  <div
                    class="inline-flex bg-on-elevated p-1 rounded-xl border border-on-border-subtle gap-1"
                    :class="{ 'opacity-60 pointer-events-none': !canEdit }"
                  >
                    <button
                      type="button"
                      @click="switchMonitorType('ping')"
                      class="px-4 py-1.5 rounded-lg text-sm font-bold transition cursor-pointer flex items-center gap-2"
                      :class="form.monitor_type === 'ping'
                        ? 'bg-on-primary text-on-primary-fg shadow-sm'
                        : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
                    >
                      <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.111 16.404a5.5 5.5 0 017.778 0M12 20h.01m-7.08-7.071c3.904-3.905 10.236-3.905 14.14 0M1.394 9.393c5.857-5.857 15.355-5.857 21.213 0" />
                      </svg>
                      ICMP Ping
                    </button>
                    <button
                      type="button"
                      @click="switchMonitorType('docker')"
                      class="px-4 py-1.5 rounded-lg text-sm font-bold transition cursor-pointer flex items-center gap-2"
                      :class="form.monitor_type === 'docker'
                        ? 'bg-on-primary text-on-primary-fg shadow-sm'
                        : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
                    >
                      <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4" />
                      </svg>
                      Docker Container
                    </button>
                  </div>
                </div>

                <!-- Group Picker -->
                <div>
                  <div class="flex items-center justify-between mb-1.5">
                    <label class="block text-sm font-bold uppercase text-on-muted">Group</label>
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
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-sm text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed"
                  >
                    <option :value="null">Ungrouped (No Group)</option>
                    <option v-for="g in groups" :key="g.id" :value="g.id">
                      {{ g.name }} ({{ alertModeLabel(g.alert_mode) }})
                    </option>
                  </select>
                </div>
              </div>

              <!-- PING FIELDS -->
              <div v-if="form.monitor_type === 'ping'" class="grid grid-cols-1 md:grid-cols-2 gap-5">
                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Friendly Name</label>
                  <input
                    type="text"
                    v-model="form.name"
                    required
                    :disabled="!canEdit"
                    placeholder="e.g. Core Router, Office NAS"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed placeholder:text-on-subtle"
                  />
                </div>

                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Hostname or IP Address</label>
                  <input
                    type="text"
                    v-model="form.host"
                    required
                    :disabled="!canEdit"
                    placeholder="e.g. 192.168.1.1 or 1.1.1.1"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text font-mono focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed placeholder:text-on-subtle"
                  />
                </div>
              </div>

              <!-- DOCKER CONTAINER FIELDS -->
              <div v-else class="space-y-4 bg-on-elevated/60 border border-on-border-subtle rounded-xl p-4">
                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Friendly Name</label>
                    <input
                      type="text"
                      v-model="form.name"
                      required
                      :disabled="!canEdit"
                      placeholder="e.g. Nginx Proxy, Postgres DB"
                      class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed placeholder:text-on-subtle"
                    />
                  </div>

                  <div>
                    <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Container Name or ID</label>
                    <input
                      type="text"
                      v-model="form.docker_container"
                      required
                      :disabled="!canEdit"
                      placeholder="e.g. opennetwork-monitor"
                      class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text font-mono focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed placeholder:text-on-subtle"
                    />
                  </div>
                </div>

                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Docker Host (Unix Socket or HTTP/TCP)</label>
                  <div class="flex flex-col sm:flex-row gap-2">
                    <input
                      type="text"
                      v-model="form.docker_host"
                      required
                      :disabled="!canEdit"
                      placeholder="/var/run/docker.sock or http://192.168.1.50:2375"
                      class="flex-1 bg-on-input border border-on-border rounded-lg p-2.5 text-on-text font-mono text-sm focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed placeholder:text-on-subtle"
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
                    <button
                      type="button"
                      @click="discoveredContainers = []"
                      class="text-xs text-on-subtle hover:text-on-text cursor-pointer"
                    >
                      Hide
                    </button>
                  </div>
                  <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-48 overflow-y-auto pr-1 custom-scrollbar">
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
              <div class="grid grid-cols-1 md:grid-cols-3 gap-5">
                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Heartbeat Interval (sec)</label>
                  <input
                    type="number"
                    v-model.number="form.interval_sec"
                    min="10"
                    max="86400"
                    required
                    :disabled="!canEdit"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
                  />
                  <div class="flex gap-1.5 mt-2">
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
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Retries Before Down</label>
                  <input
                    type="number"
                    v-model.number="form.retries"
                    min="0"
                    max="10"
                    required
                    :disabled="!canEdit"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
                  />
                  <p class="text-xs text-on-subtle mt-1.5">Extra failed checks before alerting offline.</p>
                </div>

                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Check Timeout (sec)</label>
                  <input
                    type="number"
                    v-model.number="form.timeout_sec"
                    min="1"
                    max="30"
                    required
                    :disabled="!canEdit"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
                  />
                  <p class="text-xs text-on-subtle mt-1.5">
                    {{ form.monitor_type === 'docker' ? 'Wait time for Docker API reply.' : 'Wait time per ICMP echo packet.' }}
                  </p>
                </div>
              </div>

              <!-- Toggles -->
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4 pt-2">
                <label
                  class="flex items-start gap-3 p-4 rounded-xl border border-on-border-subtle bg-on-elevated cursor-pointer"
                  :class="{ 'opacity-60 pointer-events-none': !canEdit }"
                >
                  <input type="checkbox" v-model="form.notify" class="mt-0.5 w-4 h-4 accent-on-primary rounded" />
                  <div>
                    <span class="block text-sm font-semibold text-on-text">Send Online / Offline Alerts</span>
                    <span class="block text-xs text-on-subtle mt-0.5">
                      Dispatches to Telegram / Mattermost configured in
                      <router-link to="/settings" class="text-on-primary-text hover:underline" @click.stop>General Settings</router-link>.
                    </span>
                    <span v-if="selectedMonitorGroup && selectedMonitorGroup.alert_mode === 'muted'" class="block text-xs font-semibold text-amber-500 mt-1.5">
                      Group "{{ selectedMonitorGroup.name }}" is Muted — alerts are currently silenced.
                    </span>
                    <span v-else-if="selectedMonitorGroup && selectedMonitorGroup.alert_mode === 'outage_only'" class="block text-xs font-semibold text-on-primary-text mt-1.5">
                      Group "{{ selectedMonitorGroup.name }}" uses Group Outage Only alerts.
                    </span>
                  </div>
                </label>

                <label
                  class="flex items-start gap-3 p-4 rounded-xl border border-on-border-subtle bg-on-elevated cursor-pointer"
                  :class="{ 'opacity-60 pointer-events-none': !canEdit }"
                >
                  <input type="checkbox" v-model="form.enabled" class="mt-0.5 w-4 h-4 accent-on-primary rounded" />
                  <div>
                    <span class="block text-sm font-semibold text-on-text">Enable Monitoring</span>
                    <span class="block text-xs text-on-subtle mt-0.5">Uncheck to pause checks without deleting history.</span>
                  </div>
                </label>
              </div>

              <!-- Action Row -->
              <div class="pt-5 flex flex-wrap justify-between items-center gap-3 border-t border-on-border-subtle">
                <button
                  type="button"
                  @click="runLiveTest"
                  :disabled="!canRunTest || isTesting"
                  class="px-4 py-2 bg-on-elevated hover:bg-on-hover border border-on-border text-on-text rounded-lg font-semibold text-sm transition cursor-pointer disabled:opacity-50"
                >
                  {{ isTesting ? 'Testing...' : (form.monitor_type === 'docker' ? 'Test Container' : 'Test Ping') }}
                </button>

                <div class="flex flex-wrap items-center gap-3">
                  <button
                    v-if="selectedId && canEdit"
                    type="button"
                    @click="deleteMonitor"
                    :disabled="isSaving"
                    class="px-4 py-2 bg-red-500/15 hover:bg-red-500/25 text-red-500 border border-red-500/30 rounded-lg font-bold text-sm transition cursor-pointer disabled:opacity-50"
                  >
                    Delete Monitor
                  </button>

                  <button
                    v-if="canEdit"
                    type="submit"
                    :disabled="isSaving"
                    class="px-5 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold text-sm transition shadow-sm cursor-pointer disabled:opacity-50"
                  >
                    {{ isSaving ? 'Saving...' : (selectedId ? 'Update Monitor' : 'Save Monitor') }}
                  </button>
                </div>
              </div>
            </form>
          </div>
        </div>
      </div>

      <!-- ========================================================= -->
      <!-- TAB 2: GROUPS MANAGER                                     -->
      <!-- ========================================================= -->
      <div v-else class="grid grid-cols-1 xl:grid-cols-12 gap-6">
        <!-- Left Column: Group List -->
        <div class="xl:col-span-4 space-y-3">
          <div class="flex items-center justify-between px-1">
            <h3 class="text-sm font-bold uppercase text-on-muted tracking-wider">Monitor Groups</h3>
            <span class="text-xs font-semibold text-on-subtle">{{ groups.length }} total</span>
          </div>

          <div
            v-if="groups.length === 0"
            class="text-sm text-on-subtle p-6 border border-dashed border-on-border rounded-xl text-center bg-on-surface/50"
          >
            No groups yet. Create a group to organize devices and control alerts together.
          </div>

          <div class="space-y-2 max-h-[620px] overflow-y-auto pr-1 custom-scrollbar">
            <button
              v-for="g in groups"
              :key="g.id"
              type="button"
              @click="selectGroup(g)"
              class="w-full p-4 border rounded-xl cursor-pointer transition text-left"
              :class="selectedGroupId === g.id
                ? 'bg-on-primary/12 border-on-primary/60 text-on-text shadow-sm'
                : 'bg-on-surface border-on-border hover:border-on-primary/40 text-on-muted'"
            >
              <div class="flex items-center justify-between gap-2">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="w-3 h-3 rounded-full shrink-0" :style="{ backgroundColor: g.color }"></span>
                  <span class="font-bold text-on-text truncate">{{ g.name }}</span>
                </div>
                <span
                  class="text-[11px] font-bold px-2 py-0.5 rounded-full shrink-0 tabular-nums"
                  :class="groupStatusBadge(g)"
                >
                  {{ g.total_count === 0 ? 'Empty' : `${g.up_count}/${g.total_count} up` }}
                </span>
              </div>

              <p v-if="g.description" class="text-xs text-on-subtle truncate mt-1">{{ g.description }}</p>

              <div class="flex items-center justify-between gap-2 mt-2">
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
              </div>
            </button>
          </div>
        </div>

        <!-- Right Column: Group Editor -->
        <div class="xl:col-span-8">
          <div class="bg-on-surface border border-on-border rounded-2xl p-6 shadow-md">
            <div class="flex flex-wrap justify-between items-center gap-3 mb-6 border-b border-on-border-subtle pb-4">
              <div class="flex items-center gap-2.5">
                <span class="w-3.5 h-3.5 rounded-full" :style="{ backgroundColor: groupForm.color }"></span>
                <h3 class="text-xl font-bold text-on-text">
                  {{ selectedGroupId ? 'Edit Group' : 'Create New Group' }}
                </h3>
              </div>

              <!-- Quick Bulk Actions (when editing an existing group) -->
              <div v-if="selectedGroupId && canEdit" class="flex flex-wrap items-center gap-1.5">
                <button
                  type="button"
                  @click="runGroupBulkAction('pause')"
                  :disabled="isGroupActionRunning"
                  class="px-2.5 py-1 rounded-lg bg-on-elevated border border-on-border text-xs font-semibold text-on-text hover:bg-on-hover transition cursor-pointer disabled:opacity-50"
                >
                  Pause All
                </button>
                <button
                  type="button"
                  @click="runGroupBulkAction('resume')"
                  :disabled="isGroupActionRunning"
                  class="px-2.5 py-1 rounded-lg bg-on-elevated border border-on-border text-xs font-semibold text-on-accent-text hover:bg-on-hover transition cursor-pointer disabled:opacity-50"
                >
                  Resume All
                </button>
                <button
                  type="button"
                  @click="runGroupBulkAction(groupForm.alert_mode === 'muted' ? 'unmute' : 'mute')"
                  :disabled="isGroupActionRunning"
                  class="px-2.5 py-1 rounded-lg border text-xs font-semibold transition cursor-pointer disabled:opacity-50"
                  :class="groupForm.alert_mode === 'muted'
                    ? 'bg-amber-500/15 border-amber-500/40 text-amber-500 hover:bg-amber-500/25'
                    : 'bg-on-elevated border-on-border text-on-muted hover:text-on-text hover:bg-on-hover'"
                >
                  {{ groupForm.alert_mode === 'muted' ? 'Unmute Alerts' : 'Mute Alerts' }}
                </button>
              </div>
            </div>

            <div
              v-if="groupFeedbackMsg"
              class="mb-5 px-4 py-3 rounded-lg text-sm font-semibold border"
              :class="groupFeedbackType === 'error'
                ? 'bg-red-500/10 border-red-500/30 text-red-500'
                : 'bg-on-accent/10 border-on-accent/40 text-on-accent-text'"
            >
              {{ groupFeedbackMsg }}
            </div>

            <form @submit.prevent="saveGroup" class="space-y-5">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Group Name</label>
                  <input
                    type="text"
                    v-model="groupForm.name"
                    required
                    :disabled="!canEdit"
                    placeholder="e.g. Core Network, Production Docker, Branch Office"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 placeholder:text-on-subtle"
                  />
                </div>

                <div>
                  <label class="block text-sm font-bold uppercase text-on-muted mb-1.5">Description (Optional)</label>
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
                <label class="block text-sm font-bold uppercase text-on-muted mb-2">Group Color Tag</label>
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
                <label class="block text-sm font-bold uppercase text-on-muted mb-2">Group Alert Policy</label>
                <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
                  <button
                    v-for="policy in alertPolicies"
                    :key="policy.id"
                    type="button"
                    :disabled="!canEdit"
                    @click="groupForm.alert_mode = policy.id"
                    class="p-3.5 rounded-xl border text-left transition cursor-pointer disabled:opacity-50"
                    :class="groupForm.alert_mode === policy.id
                      ? 'bg-on-primary/12 border-on-primary text-on-text shadow-sm'
                      : 'bg-on-elevated border-on-border-subtle text-on-muted hover:border-on-primary/40'"
                  >
                    <p class="text-sm font-bold text-on-text">{{ policy.title }}</p>
                    <p class="text-xs text-on-subtle mt-1 leading-relaxed">{{ policy.desc }}</p>
                  </button>
                </div>
              </div>

              <!-- Assign Monitors Checklist -->
              <div class="bg-on-elevated/60 border border-on-border-subtle rounded-xl p-4 space-y-3">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <label class="block text-sm font-bold uppercase text-on-muted">
                      Assigned Monitors ({{ groupForm.monitor_ids.length }} selected)
                    </label>
                    <p class="text-xs text-on-subtle">Check monitors to include them in this group.</p>
                  </div>
                  <div v-if="canEdit && monitors.length > 0" class="flex items-center gap-2">
                    <button
                      type="button"
                      @click="selectAllChecklistMonitors"
                      class="text-xs font-bold text-on-primary-text hover:underline cursor-pointer"
                    >
                      Select Visible
                    </button>
                    <span class="text-on-subtle">&middot;</span>
                    <button
                      type="button"
                      @click="groupForm.monitor_ids = []"
                      class="text-xs font-bold text-on-muted hover:text-on-text cursor-pointer"
                    >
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

                <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-56 overflow-y-auto pr-1 custom-scrollbar">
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
                      <p
                        v-if="m.group_id && m.group_id !== selectedGroupId"
                        class="text-[10px] text-amber-500 mt-0.5 truncate"
                      >
                        Currently in "{{ m.group_name }}"
                      </p>
                    </div>
                  </label>
                </div>
              </div>

              <!-- Group Action Row -->
              <div class="pt-5 flex flex-wrap justify-between items-center gap-3 border-t border-on-border-subtle">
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

                <button
                  v-if="canEdit"
                  type="submit"
                  :disabled="isSavingGroup"
                  class="px-5 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold text-sm transition shadow-sm cursor-pointer disabled:opacity-50"
                >
                  {{ isSavingGroup ? 'Saving...' : (selectedGroupId ? 'Update Group' : 'Create Group') }}
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { statusMeta, formatInterval, formatLatency } from './status'
import { useDialog } from '../../composables/useDialog'

const route = useRoute()
const router = useRouter()
const dialog = useDialog()
const appVersion = typeof __APP_VERSION__ !== 'undefined' ? __APP_VERSION__ : '0.0.7'

const activeTab = ref('monitors') // 'monitors' | 'groups'
const monitors = ref([])
const groups = ref([])
const settingsGroupFilter = ref('all')
const selectedId = ref(null)
const selectedGroupId = ref(null)
const currentUserRole = ref('')
const isSaving = ref(false)
const isSavingGroup = ref(false)
const isGroupActionRunning = ref(false)
const isTesting = ref(false)
const isLoadingContainers = ref(false)
const discoveredContainers = ref([])
const testState = ref('idle') // idle | ok | fail
const testLabel = ref('Not Tested')
const feedbackMsg = ref('')
const feedbackType = ref('success')
const groupFeedbackMsg = ref('')
const groupFeedbackType = ref('success')
const memberSearch = ref('')

const canEdit = computed(() => currentUserRole.value && currentUserRole.value !== 'guest')

const groupColorSwatches = [
  '#10b981', // Emerald
  '#3b82f6', // Blue
  '#8b5cf6', // Violet
  '#06b6d4', // Cyan
  '#f59e0b', // Amber
  '#f97316', // Orange
  '#ef4444', // Red
  '#ec4899'  // Pink
]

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
  enabled: true
})

const defaultGroupForm = () => ({
  id: 0,
  name: '',
  description: '',
  color: '#10b981',
  alert_mode: 'individual',
  sort_order: 0,
  monitor_ids: []
})

const form = ref(defaultForm())
const groupForm = ref(defaultGroupForm())

const ungroupedMonitorCount = computed(() => monitors.value.filter(m => !m.group_id).length)

const filteredSettingsMonitors = computed(() => {
  if (settingsGroupFilter.value === 'all') return monitors.value
  if (settingsGroupFilter.value === 'ungrouped') return monitors.value.filter(m => !m.group_id)
  return monitors.value.filter(m => String(m.group_id || '') === settingsGroupFilter.value)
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
  feedbackMsg.value = ''
  groupFeedbackMsg.value = ''
}

const openNewGroupFromMonitor = () => {
  activeTab.value = 'groups'
  resetGroupFormForNew()
}

const setFeedback = (msg, type = 'success') => {
  feedbackMsg.value = msg
  feedbackType.value = type
}

const setGroupFeedback = (msg, type = 'success') => {
  groupFeedbackMsg.value = msg
  groupFeedbackType.value = type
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

const resetFormForNew = () => {
  selectedId.value = null
  form.value = defaultForm()
  if (settingsGroupFilter.value !== 'all' && settingsGroupFilter.value !== 'ungrouped') {
    form.value.group_id = Number(settingsGroupFilter.value)
  }
  discoveredContainers.value = []
  feedbackMsg.value = ''
  resetTestState()
  if (route.query.edit) {
    router.replace({ query: {} })
  }
}

const selectMonitor = (m) => {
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
    enabled: m.enabled
  }
  discoveredContainers.value = []
  feedbackMsg.value = ''
  resetTestState()
}

const resetGroupFormForNew = () => {
  selectedGroupId.value = null
  groupForm.value = defaultGroupForm()
  groupFeedbackMsg.value = ''
  memberSearch.value = ''
}

const selectGroup = (g) => {
  selectedGroupId.value = g.id
  groupForm.value = {
    id: g.id,
    name: g.name,
    description: g.description || '',
    color: g.color || '#10b981',
    alert_mode: g.alert_mode || 'individual',
    sort_order: g.sort_order || 0,
    monitor_ids: monitors.value.filter(m => m.group_id === g.id).map(m => m.id)
  }
  groupFeedbackMsg.value = ''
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
      const errMsg = data.error || 'Could not list Docker containers.'
      setFeedback(errMsg, 'error')
      dialog.toast.error('Docker discovery failed', errMsg)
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
  if (!form.value.name.trim()) {
    form.value.name = c.name
  }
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
        enabled: Boolean(form.value.enabled)
      })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      const errMsg = data.error || 'Failed to save monitor.'
      setFeedback(errMsg, 'error')
      dialog.toast.error('Save failed', errMsg)
      return
    }
    const savedName = form.value.name.trim()
    const kindLabel = form.value.monitor_type === 'docker' ? 'Docker monitor' : 'Ping monitor'
    await fetchAllData()
    const saved = monitors.value.find(m => m.id === data.id)
    if (saved) selectMonitor(saved)
    dialog.toast.success(
      isUpdate ? `${kindLabel} updated` : `${kindLabel} added`,
      `"${savedName}" is saved and queued for its next check.`
    )
  } catch (e) {
    setFeedback('Network error while saving monitor.', 'error')
    dialog.toast.error('Network error', 'Could not save monitor configuration.')
  } finally {
    isSaving.value = false
  }
}

const deleteMonitor = async () => {
  if (!selectedId.value) return
  const targetName = form.value.name
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: `Delete "${targetName}"?`,
    message: 'This will permanently remove this monitor along with all recorded heartbeats and uptime events.',
    confirmText: 'Delete Monitor',
    cancelText: 'Cancel'
  })
  if (!confirmed) return

  isSaving.value = true
  try {
    const res = await fetch(`/api/pingmon/monitors/${selectedId.value}`, { method: 'DELETE' })
    if (!res.ok) {
      const data = await res.json().catch(() => ({}))
      const errMsg = data.error || 'Failed to delete monitor.'
      setFeedback(errMsg, 'error')
      dialog.toast.error('Delete failed', errMsg)
      return
    }
    await fetchAllData()
    resetFormForNew()
    dialog.toast.success('Monitor deleted', `"${targetName}" and its history were removed.`)
  } catch (e) {
    setFeedback('Network error while deleting monitor.', 'error')
    dialog.toast.error('Network error', 'Could not delete monitor.')
  } finally {
    isSaving.value = false
  }
}

// --- Group CRUD & Bulk Actions ---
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
        sort_order: Number(groupForm.value.sort_order) || 0,
        monitor_ids: groupForm.value.monitor_ids
      })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      const errMsg = data.error || 'Failed to save group.'
      setGroupFeedback(errMsg, 'error')
      dialog.toast.error('Save failed', errMsg)
      return
    }
    const savedName = groupForm.value.name.trim()
    await fetchAllData()
    const saved = groups.value.find(g => g.id === data.id)
    if (saved) selectGroup(saved)
    dialog.toast.success(
      isUpdate ? 'Group updated' : 'Group created',
      `"${savedName}" saved with ${groupForm.value.monitor_ids.length} assigned monitor(s).`
    )
  } catch (e) {
    setGroupFeedback('Network error while saving group.', 'error')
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
      const errMsg = data.error || 'Failed to delete group.'
      setGroupFeedback(errMsg, 'error')
      dialog.toast.error('Delete failed', errMsg)
      return
    }
    await fetchAllData()
    if (groups.value.length > 0) {
      selectGroup(groups.value[0])
    } else {
      resetGroupFormForNew()
    }
    dialog.toast.success('Group deleted', `"${targetName}" removed. Monitors were kept as Ungrouped.`)
  } catch (e) {
    setGroupFeedback('Network error while deleting group.', 'error')
    dialog.toast.error('Network error', 'Could not delete group.')
  } finally {
    isSavingGroup.value = false
  }
}

const runGroupBulkAction = async (action) => {
  if (!selectedGroupId.value) return
  const targetName = groupForm.value.name
  if (action === 'pause') {
    const confirmed = await dialog.confirm({
      variant: 'warning',
      title: `Pause all monitors in "${targetName}"?`,
      message: 'All ping and Docker checks in this group will pause until resumed.',
      confirmText: 'Pause All',
      cancelText: 'Cancel'
    })
    if (!confirmed) return
  }

  isGroupActionRunning.value = true
  try {
    const res = await fetch(`/api/pingmon/groups/${selectedGroupId.value}/action`, {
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
    const updated = groups.value.find(g => g.id === selectedGroupId.value)
    if (updated) selectGroup(updated)
    dialog.toast.success('Group updated', data.message || `Applied "${action}" to "${targetName}".`)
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
    const targetG = qGroup ? groups.value.find(g => g.id === qGroup) : groups.value[0]
    if (targetG) selectGroup(targetG)
    return
  }

  const editId = route.query.edit ? Number(route.query.edit) : null
  if (editId) {
    const target = monitors.value.find(m => m.id === editId)
    if (target) selectMonitor(target)
  } else if (monitors.value.length > 0) {
    selectMonitor(monitors.value[0])
  }

  if (groups.value.length > 0) {
    selectGroup(groups.value[0])
  }
})
</script>

<style scoped>
.custom-scrollbar::-webkit-scrollbar { width: 6px; }
.custom-scrollbar::-webkit-scrollbar-track { background: transparent; }
.custom-scrollbar::-webkit-scrollbar-thumb { background: var(--theme-border); border-radius: 4px; }
</style>
