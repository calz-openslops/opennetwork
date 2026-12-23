<template>
  <main class="flex-1 p-4 md:p-6">
    <div class="max-w-7xl mx-auto space-y-5">
      <!-- Page Header -->
      <div class="flex flex-wrap justify-between items-center gap-4 border-b border-on-border pb-5">
        <div>
          <div class="flex items-center gap-2.5">
            <h2 class="text-2xl font-bold text-on-text">Ping Performance Settings</h2>
            <span class="text-xs font-mono font-bold px-2 py-0.5 rounded-full bg-on-primary/15 text-on-primary-text border border-on-primary/30">
              v{{ appVersion }}
            </span>
          </div>
          <p class="text-on-muted mt-1 text-base">
            Configure DNS resolvers, URLs, or external servers to continuously measure latency, jitter, packet loss, and alerts.
          </p>
        </div>

        <button
          v-if="canEdit"
          @click="openNewTargetModal"
          class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold hover:opacity-90 transition text-sm shadow-sm cursor-pointer"
        >
          + Add Target
        </button>
      </div>

      <!-- Quick Presets Bar -->
      <div v-if="canEdit" class="bg-on-surface border border-on-border rounded-xl p-4">
        <p class="text-xs font-bold uppercase tracking-wider text-on-subtle mb-2.5">Quick-Add Common DNS &amp; Server Presets</p>
        <div class="flex flex-wrap gap-2">
          <button
            v-for="p in quickPresets"
            :key="p.target"
            type="button"
            @click="openPresetModal(p)"
            class="px-3 py-1.5 rounded-lg bg-on-elevated border border-on-border-subtle hover:border-on-primary/50 hover:bg-on-hover text-xs font-semibold text-on-text transition flex items-center gap-2 cursor-pointer"
          >
            <span class="w-2 h-2 rounded-full" :style="{ backgroundColor: p.color }"></span>
            <span>{{ p.name }}</span>
            <span class="font-mono text-on-subtle">{{ p.target }}</span>
          </button>
        </div>
      </div>

      <!-- Search Bar -->
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="relative flex-1 min-w-[220px] max-w-md">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 absolute left-3 top-1/2 -translate-y-1/2 text-on-subtle" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-4.35-4.35M11 18a7 7 0 100-14 7 7 0 000 14z" />
          </svg>
          <input
            v-model="targetSearch"
            type="text"
            placeholder="Search targets by name, IP, or URL..."
            class="w-full bg-on-input border border-on-border rounded-lg pl-9 pr-3 py-2 text-sm text-on-text focus:border-on-primary outline-none transition placeholder:text-on-subtle"
          />
        </div>
        <span class="text-xs font-bold uppercase tracking-wider text-on-subtle">
          {{ filteredTargets.length }} {{ filteredTargets.length === 1 ? 'target' : 'targets' }}
        </span>
      </div>

      <!-- Empty State -->
      <div
        v-if="filteredTargets.length === 0"
        class="text-center py-14 px-6 border border-dashed border-on-border rounded-2xl bg-on-surface/50"
      >
        <p class="text-base font-bold text-on-text">
          {{ targets.length === 0 ? 'No performance targets added yet' : 'No targets match your search' }}
        </p>
        <p class="text-sm text-on-muted mt-1">
          {{ targets.length === 0 ? 'Pick a quick preset above or click "+ Add Target" to track any DNS, IP, or URL.' : 'Try a different search term.' }}
        </p>
      </div>

      <!-- Full-Width Targets Directory Table -->
      <div v-else class="bg-on-surface border border-on-border rounded-2xl overflow-hidden shadow-xs">
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead class="text-[11px] uppercase tracking-wider text-on-subtle bg-on-elevated border-b border-on-border-subtle">
              <tr>
                <th class="text-left px-5 py-3 font-bold">Target</th>
                <th class="text-right px-4 py-3 font-bold">Latest / 24h Avg</th>
                <th class="text-left px-4 py-3 font-bold hidden md:table-cell">Schedule</th>
                <th class="text-left px-4 py-3 font-bold hidden lg:table-cell">Alerting</th>
                <th class="text-right px-5 py-3 font-bold">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="t in filteredTargets"
                :key="t.id"
                class="border-t border-on-border-subtle hover:bg-on-hover/60 transition"
              >
                <td class="px-5 py-3.5">
                  <div class="flex items-center gap-2.5">
                    <span class="w-3 h-3 rounded-full shrink-0" :style="{ backgroundColor: t.color }"></span>
                    <div class="min-w-0">
                      <div class="flex items-center gap-1.5">
                        <p class="font-bold text-on-text truncate">{{ t.name }}</p>
                        <span class="text-[9px] font-mono font-bold uppercase px-1.5 py-0.25 rounded border shrink-0 bg-on-elevated border-on-border text-on-muted">
                          {{ t.probe_type === 'http' ? 'HTTP' : 'ICMP' }}
                        </span>
                        <span
                          v-if="!t.enabled"
                          class="text-[9px] font-bold uppercase px-1.5 py-0.25 rounded-full bg-on-elevated border border-on-border text-on-subtle"
                        >
                          Paused
                        </span>
                      </div>
                      <p class="text-xs font-mono text-on-subtle truncate">{{ t.target }}</p>
                    </div>
                  </div>
                </td>
                <td class="px-4 py-3.5 text-right whitespace-nowrap">
                  <p class="font-bold tabular-nums text-on-primary-text">{{ t.enabled ? formatMs(t.last_avg_ms) : 'Paused' }}</p>
                  <p class="text-[11px] tabular-nums text-on-subtle">24h: {{ formatMs(t.avg_24h_ms) }}</p>
                </td>
                <td class="px-4 py-3.5 hidden md:table-cell text-xs text-on-muted whitespace-nowrap">
                  every {{ formatInterval(t.interval_sec) }}
                  <span v-if="t.probe_type !== 'http'" class="block text-[11px] text-on-subtle">{{ t.packet_count }} packets · {{ t.timeout_sec }}s timeout</span>
                  <span v-else class="block text-[11px] text-on-subtle">{{ t.timeout_sec }}s timeout</span>
                </td>
                <td class="px-4 py-3.5 hidden lg:table-cell">
                  <div class="flex items-center gap-2">
                    <span class="text-xs truncate max-w-[240px]" :class="t.notify ? 'text-on-muted' : 'text-on-subtle'">
                      {{ alertSummaryLabel(t) }}
                    </span>
                    <span
                      v-if="t.active_alert"
                      class="text-[9px] font-bold uppercase px-1.5 py-0.5 rounded-full bg-red-500 text-white shrink-0 animate-pulse"
                    >
                      {{ alertSeverityLabel(t.active_alert) }}
                    </span>
                  </div>
                </td>
                <td class="px-5 py-3.5 text-right whitespace-nowrap">
                  <div class="inline-flex items-center gap-1.5">
                    <router-link
                      :to="{ path: '/performance', query: { id: t.id } }"
                      class="px-2.5 py-1.5 rounded-lg bg-on-elevated hover:bg-on-hover border border-on-border text-xs font-semibold text-on-muted hover:text-on-text transition"
                    >
                      Graphs
                    </router-link>
                    <button
                      type="button"
                      @click="openEditTargetModal(t)"
                      class="px-3 py-1.5 rounded-lg bg-on-primary/12 hover:bg-on-primary/20 border border-on-primary/35 text-xs font-bold text-on-primary-text transition cursor-pointer"
                    >
                      {{ canEdit ? 'Edit' : 'View' }}
                    </button>
                    <button
                      v-if="canEdit"
                      type="button"
                      @click="deleteTargetItem(t)"
                      title="Delete target"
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

      <!-- ========================================================= -->
      <!-- PERFORMANCE TARGET EDITOR POPUP MODAL                     -->
      <!-- ========================================================= -->
      <AppModal
        :open="showTargetModal"
        :title="selectedId ? `Edit Target — ${form.name || 'Target'}` : 'Add Performance Target'"
        subtitle="Continuously record latency, jitter, packet loss, and threshold alerts."
        size="lg"
        @close="closeTargetModal"
      >
        <template #title-prefix>
          <span class="w-3.5 h-3.5 rounded-full shrink-0" :style="{ backgroundColor: form.color }"></span>
        </template>

        <template #header-extra>
          <div
            class="hidden sm:flex items-center gap-2 px-3 py-1 rounded-full border bg-on-elevated text-xs font-bold max-w-[260px]"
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

        <form id="perf-target-form" @submit.prevent="saveTarget" class="space-y-5">
          <!-- Probe Method -->
          <div>
            <label class="block text-xs font-bold uppercase text-on-muted mb-2">Probe Method</label>
            <div
              class="inline-flex bg-on-elevated p-1 rounded-xl border border-on-border-subtle gap-1"
              :class="{ 'opacity-60 pointer-events-none': !canEdit }"
            >
              <button
                type="button"
                @click="switchProbeType('icmp')"
                class="px-4 py-1.5 rounded-lg text-sm font-bold transition cursor-pointer"
                :class="form.probe_type === 'icmp'
                  ? 'bg-on-primary text-on-primary-fg shadow-sm'
                  : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
              >
                ICMP Ping (DNS / IP / Host)
              </button>
              <button
                type="button"
                @click="switchProbeType('http')"
                class="px-4 py-1.5 rounded-lg text-sm font-bold transition cursor-pointer"
                :class="form.probe_type === 'http'
                  ? 'bg-on-primary text-on-primary-fg shadow-sm'
                  : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
              >
                HTTP / HTTPS URL
              </button>
            </div>
          </div>

          <!-- Name & Target -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Friendly Name</label>
              <input
                type="text"
                v-model="form.name"
                required
                :disabled="!canEdit"
                placeholder="e.g. Google DNS, Cloudflare DNS"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 placeholder:text-on-subtle"
              />
            </div>

            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">
                {{ form.probe_type === 'http' ? 'Target URL' : 'IP Address, DNS, or Hostname' }}
              </label>
              <input
                type="text"
                v-model="form.target"
                required
                :disabled="!canEdit"
                :placeholder="form.probe_type === 'http' ? 'https://cloudflare.com' : '8.8.8.8 or google.com'"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text font-mono focus:border-on-primary outline-none transition disabled:opacity-60 placeholder:text-on-subtle"
              />
              <p class="text-[11px] text-on-subtle mt-1">
                {{ form.probe_type === 'http'
                  ? 'Measures full HTTP/HTTPS response latency & status code.'
                  : 'Supports IPs (8.8.8.8), hostnames (google.com), or pasted URLs.' }}
              </p>
            </div>
          </div>

          <!-- Chart Color Tag -->
          <div>
            <label class="block text-xs font-bold uppercase text-on-muted mb-2">Graph Line Color</label>
            <div class="flex flex-wrap items-center gap-2.5">
              <button
                v-for="swatch in colorSwatches"
                :key="swatch"
                type="button"
                :disabled="!canEdit"
                @click="form.color = swatch"
                class="w-7 h-7 rounded-full transition cursor-pointer flex items-center justify-center disabled:opacity-50"
                :style="{ backgroundColor: swatch }"
                :class="form.color === swatch ? 'ring-2 ring-offset-2 ring-offset-on-surface ring-on-text scale-110' : 'opacity-80 hover:opacity-100'"
              >
                <svg v-if="form.color === swatch" xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-white drop-shadow" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="3" d="M5 13l4 4L19 7" />
                </svg>
              </button>
            </div>
          </div>

          <!-- Timing Settings -->
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Probe Interval (sec)</label>
              <input
                type="number"
                v-model.number="form.interval_sec"
                min="15"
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

            <div v-if="form.probe_type === 'icmp'">
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Packets per Probe</label>
              <input
                type="number"
                v-model.number="form.packet_count"
                min="1"
                max="10"
                required
                :disabled="!canEdit"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
              />
              <p class="text-[11px] text-on-subtle mt-1">4 packets measures Min, Avg, Max, Jitter &amp; Loss.</p>
            </div>

            <div>
              <label class="block text-xs font-bold uppercase text-on-muted mb-1">Timeout (sec)</label>
              <input
                type="number"
                v-model.number="form.timeout_sec"
                min="1"
                max="15"
                required
                :disabled="!canEdit"
                class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
              />
              <p class="text-[11px] text-on-subtle mt-1">Max wait time per probe reply.</p>
            </div>
          </div>

          <!-- Performance Alerting Section -->
          <div class="bg-on-elevated/60 border border-on-border-subtle rounded-xl p-4 space-y-4">
            <div class="flex flex-wrap items-start justify-between gap-3 border-b border-on-border-subtle pb-3">
              <div>
                <h4 class="text-xs font-bold uppercase tracking-wider text-on-text">Performance Alerting</h4>
                <p class="text-xs text-on-subtle mt-0.5">
                  Dispatches issue &amp; recovery alerts to Telegram / Mattermost configured in
                  <router-link to="/settings" class="text-on-primary-text hover:underline">General Settings</router-link>.
                </p>
              </div>

              <label
                class="flex items-center gap-2 cursor-pointer"
                :class="{ 'opacity-60 pointer-events-none': !canEdit }"
              >
                <input type="checkbox" v-model="form.notify" class="w-4 h-4 accent-on-primary rounded" />
                <span class="text-sm font-bold text-on-text">Send Alerts</span>
              </label>
            </div>

            <div class="space-y-4" :class="{ 'opacity-50': !form.notify }">
              <label
                class="flex items-center gap-2.5 cursor-pointer"
                :class="{ 'pointer-events-none': !canEdit }"
              >
                <input type="checkbox" v-model="form.alert_on_down" class="w-4 h-4 accent-on-primary rounded" />
                <span class="text-sm font-semibold text-on-text">Alert when Target is Down / Unreachable (100% loss or HTTP failure)</span>
              </label>

              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <label class="block text-xs font-bold uppercase text-on-muted mb-1">High Latency Threshold (ms)</label>
                  <input
                    type="number"
                    step="1"
                    min="0"
                    max="30000"
                    v-model.number="form.latency_threshold_ms"
                    :disabled="!canEdit"
                    placeholder="0 = disabled"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2 text-sm text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
                  />
                  <div class="flex flex-wrap gap-1.5 mt-1.5">
                    <button
                      v-for="v in [0, 50, 100, 200, 500]"
                      :key="v"
                      type="button"
                      :disabled="!canEdit"
                      @click="form.latency_threshold_ms = v"
                      class="px-2 py-0.5 rounded text-[11px] font-semibold border transition cursor-pointer disabled:opacity-50"
                      :class="form.latency_threshold_ms === v
                        ? 'bg-on-primary text-on-primary-fg border-transparent'
                        : 'bg-on-surface text-on-muted border-on-border-subtle hover:text-on-text'"
                    >
                      {{ v === 0 ? 'Off' : `${v}ms` }}
                    </button>
                  </div>
                </div>

                <div>
                  <label class="block text-xs font-bold uppercase text-on-muted mb-1">Packet Loss Threshold (%)</label>
                  <input
                    type="number"
                    step="1"
                    min="0"
                    max="100"
                    v-model.number="form.loss_threshold_pct"
                    :disabled="!canEdit"
                    placeholder="0 = disabled"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2 text-sm text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
                  />
                  <div class="flex flex-wrap gap-1.5 mt-1.5">
                    <button
                      v-for="v in [0, 10, 20, 50]"
                      :key="v"
                      type="button"
                      :disabled="!canEdit"
                      @click="form.loss_threshold_pct = v"
                      class="px-2 py-0.5 rounded text-[11px] font-semibold border transition cursor-pointer disabled:opacity-50"
                      :class="form.loss_threshold_pct === v
                        ? 'bg-on-primary text-on-primary-fg border-transparent'
                        : 'bg-on-surface text-on-muted border-on-border-subtle hover:text-on-text'"
                    >
                      {{ v === 0 ? 'Off' : `${v}%` }}
                    </button>
                  </div>
                </div>

                <div>
                  <label class="block text-xs font-bold uppercase text-on-muted mb-1">High Jitter Threshold (ms)</label>
                  <input
                    type="number"
                    step="1"
                    min="0"
                    max="10000"
                    v-model.number="form.jitter_threshold_ms"
                    :disabled="!canEdit"
                    placeholder="0 = disabled"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2 text-sm text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
                  />
                  <div class="flex flex-wrap gap-1.5 mt-1.5">
                    <button
                      v-for="v in [0, 15, 30, 50]"
                      :key="v"
                      type="button"
                      :disabled="!canEdit"
                      @click="form.jitter_threshold_ms = v"
                      class="px-2 py-0.5 rounded text-[11px] font-semibold border transition cursor-pointer disabled:opacity-50"
                      :class="form.jitter_threshold_ms === v
                        ? 'bg-on-primary text-on-primary-fg border-transparent'
                        : 'bg-on-surface text-on-muted border-on-border-subtle hover:text-on-text'"
                    >
                      {{ v === 0 ? 'Off' : `${v}ms` }}
                    </button>
                  </div>
                </div>

                <div>
                  <label class="block text-xs font-bold uppercase text-on-muted mb-1">Consecutive Breaches Before Alert</label>
                  <input
                    type="number"
                    min="1"
                    max="10"
                    v-model.number="form.consecutive_breaches"
                    :disabled="!canEdit"
                    class="w-full bg-on-input border border-on-border rounded-lg p-2 text-sm text-on-text focus:border-on-primary outline-none transition disabled:opacity-60"
                  />
                  <p class="text-[11px] text-on-subtle mt-1.5">
                    Requires {{ form.consecutive_breaches || 1 }} back-to-back bad probe(s) before alerting.
                  </p>
                </div>
              </div>

              <!-- Alert Cap -->
              <div class="pt-3 border-t border-on-border-subtle space-y-2.5">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <label class="block text-xs font-bold uppercase text-on-muted">Alert Cap (Max Alerts Until Recovered)</label>
                    <p class="text-[11px] text-on-subtle mt-0.5">
                      {{ (form.alert_cap ?? 1) === 0
                        ? 'Unlimited — keeps alerting on ongoing breaches & escalations until recovered.'
                        : (form.alert_cap ?? 1) === 1
                          ? 'Fires once per incident, then stays silent until recovered.'
                          : `Fires at most ${form.alert_cap} times per incident, then stays silent until recovered.` }}
                    </p>
                  </div>
                  <input
                    type="number"
                    min="0"
                    max="100"
                    v-model.number="form.alert_cap"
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
            </div>
          </div>

          <!-- Enable Toggle -->
          <label
            class="flex items-start gap-3 p-3.5 rounded-xl border border-on-border-subtle bg-on-elevated cursor-pointer"
            :class="{ 'opacity-60 pointer-events-none': !canEdit }"
          >
            <input type="checkbox" v-model="form.enabled" class="mt-0.5 w-4 h-4 accent-on-primary rounded" />
            <div>
              <span class="block text-sm font-semibold text-on-text">Enable Background Collection</span>
              <span class="block text-xs text-on-subtle mt-0.5">Continuously record latency samples to PostgreSQL for 7-day and 30-day analysis.</span>
            </div>
          </label>
        </form>

        <template #footer>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <button
              type="button"
              @click="runLiveTest"
              :disabled="!form.target.trim() || isTesting"
              class="px-4 py-2 bg-on-surface hover:bg-on-hover border border-on-border text-on-text rounded-lg font-semibold text-sm transition cursor-pointer disabled:opacity-50"
            >
              {{ isTesting ? 'Probing...' : 'Test Probe Now' }}
            </button>

            <div class="flex flex-wrap items-center gap-2.5">
              <button
                v-if="selectedId && canEdit"
                type="button"
                @click="deleteTargetItem({ id: selectedId, name: form.name })"
                :disabled="isSaving"
                class="px-4 py-2 bg-red-500/15 hover:bg-red-500/25 text-red-500 border border-red-500/30 rounded-lg font-bold text-sm transition cursor-pointer disabled:opacity-50"
              >
                Delete
              </button>
              <button
                type="button"
                @click="closeTargetModal"
                class="px-4 py-2 bg-on-surface hover:bg-on-hover border border-on-border text-on-muted rounded-lg font-semibold text-sm transition cursor-pointer"
              >
                Cancel
              </button>
              <button
                v-if="canEdit"
                type="submit"
                form="perf-target-form"
                :disabled="isSaving"
                class="px-5 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold text-sm transition shadow-sm cursor-pointer disabled:opacity-50"
              >
                {{ isSaving ? 'Saving...' : (selectedId ? 'Update Target' : 'Save Target') }}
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
import { formatInterval } from '../devices/status'
import { useDialog } from '../../composables/useDialog'
import AppModal from '../../components/AppModal.vue'

const route = useRoute()
const router = useRouter()
const dialog = useDialog()
const appVersion = typeof __APP_VERSION__ !== 'undefined' ? __APP_VERSION__ : '1.0.2'

const targets = ref([])
const targetSearch = ref('')
const showTargetModal = ref(false)
const selectedId = ref(null)
const currentUserRole = ref('')
const isSaving = ref(false)
const isTesting = ref(false)
const testState = ref('idle')
const testLabel = ref('Not Tested')
const feedbackMsg = ref('')
const feedbackType = ref('success')

const canEdit = computed(() => currentUserRole.value && currentUserRole.value !== 'guest')

const colorSwatches = ['#38bdf8', '#3b82f6', '#10b981', '#f97316', '#8b5cf6', '#ec4899', '#f59e0b', '#ef4444']

const quickPresets = [
  { name: 'Google DNS', target: '8.8.8.8', probe_type: 'icmp', color: '#3b82f6' },
  { name: 'Cloudflare DNS', target: '1.1.1.1', probe_type: 'icmp', color: '#f97316' },
  { name: 'Quad9 DNS', target: '9.9.9.9', probe_type: 'icmp', color: '#8b5cf6' },
  { name: 'OpenDNS', target: '208.67.222.222', probe_type: 'icmp', color: '#10b981' },
  { name: 'Google.com', target: 'google.com', probe_type: 'icmp', color: '#38bdf8' },
  { name: 'Cloudflare HTTPS', target: 'https://cloudflare.com', probe_type: 'http', color: '#ec4899' }
]

const defaultForm = () => ({
  id: 0,
  name: '',
  target: '',
  probe_type: 'icmp',
  color: '#38bdf8',
  interval_sec: 60,
  packet_count: 4,
  timeout_sec: 2,
  notify: true,
  alert_on_down: true,
  latency_threshold_ms: 100,
  loss_threshold_pct: 20,
  jitter_threshold_ms: 0,
  consecutive_breaches: 2,
  alert_cap: 1,
  enabled: true
})

const form = ref(defaultForm())

const filteredTargets = computed(() => {
  const q = targetSearch.value.trim().toLowerCase()
  if (!q) return targets.value
  return targets.value.filter(t =>
    t.name.toLowerCase().includes(q) ||
    t.target.toLowerCase().includes(q) ||
    (t.probe_type || 'icmp').toLowerCase().includes(q)
  )
})

const formatMs = (v) => (v === null || v === undefined ? '—' : `${Number(v).toFixed(1)} ms`)

const alertSeverityLabel = (sev) => ({
  down: 'DOWN',
  packet_loss: 'LOSS',
  high_latency: 'HIGH RTT',
  high_jitter: 'JITTER'
}[sev] || sev)

const alertSummaryLabel = (t) => {
  if (!t.notify) return 'Alerts Off'
  const parts = []
  if (t.alert_on_down) parts.push('Down')
  if (t.latency_threshold_ms > 0) parts.push(`>${t.latency_threshold_ms}ms`)
  if (t.loss_threshold_pct > 0) parts.push(`>${t.loss_threshold_pct}% loss`)
  if (t.jitter_threshold_ms > 0) parts.push(`>${t.jitter_threshold_ms}ms jitter`)
  const cap = Number.isFinite(Number(t.alert_cap)) ? Number(t.alert_cap) : 1
  const capText = cap === 0 ? 'cap ∞' : `cap ${cap}×`
  return parts.length ? `Alerts: ${parts.join(' · ')} (${capText})` : `Alerts On (${capText})`
}

const resetTest = () => {
  testState.value = 'idle'
  testLabel.value = 'Not Tested'
}

const switchProbeType = (type) => {
  form.value.probe_type = type
  if (type === 'http' && form.value.timeout_sec < 5) {
    form.value.timeout_sec = 5
  } else if (type === 'icmp' && form.value.timeout_sec > 5) {
    form.value.timeout_sec = 2
  }
  resetTest()
}

const openNewTargetModal = () => {
  selectedId.value = null
  form.value = defaultForm()
  feedbackMsg.value = ''
  resetTest()
  showTargetModal.value = true
}

const openPresetModal = (p) => {
  selectedId.value = null
  form.value = {
    ...defaultForm(),
    name: p.name,
    target: p.target,
    probe_type: p.probe_type,
    color: p.color,
    timeout_sec: p.probe_type === 'http' ? 5 : 2
  }
  feedbackMsg.value = ''
  resetTest()
  showTargetModal.value = true
}

const openEditTargetModal = (t) => {
  selectedId.value = t.id
  form.value = {
    id: t.id,
    name: t.name,
    target: t.target,
    probe_type: t.probe_type || 'icmp',
    color: t.color || '#38bdf8',
    interval_sec: t.interval_sec,
    packet_count: t.packet_count || 4,
    timeout_sec: t.timeout_sec || 2,
    notify: Boolean(t.notify),
    alert_on_down: Boolean(t.alert_on_down),
    latency_threshold_ms: Number(t.latency_threshold_ms) || 0,
    loss_threshold_pct: Number(t.loss_threshold_pct) || 0,
    jitter_threshold_ms: Number(t.jitter_threshold_ms) || 0,
    consecutive_breaches: Number(t.consecutive_breaches) || 2,
    alert_cap: Number.isFinite(Number(t.alert_cap)) ? Number(t.alert_cap) : 1,
    enabled: t.enabled
  }
  feedbackMsg.value = ''
  resetTest()
  showTargetModal.value = true
}

const closeTargetModal = () => {
  showTargetModal.value = false
  if (route.query.edit) router.replace({ query: {} })
}

const fetchTargets = async () => {
  try {
    const res = await fetch('/api/perfmon/targets')
    const data = await res.json()
    if (Array.isArray(data)) targets.value = data
  } catch (e) {
    console.error('Failed loading perf targets', e)
  }
}

const runLiveTest = async () => {
  isTesting.value = true
  testState.value = 'idle'
  testLabel.value = 'Probing...'
  try {
    const res = await fetch('/api/perfmon/test', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        probe_type: form.value.probe_type,
        target: form.value.target.trim(),
        packet_count: Number(form.value.packet_count) || 3,
        timeout_sec: Number(form.value.timeout_sec) || 2
      })
    })
    const data = await res.json().catch(() => ({}))
    if (res.ok && data.ok) {
      testState.value = 'ok'
      testLabel.value = data.message || `Avg ${formatMs(data.avg_ms)}`
      dialog.toast.success('Probe succeeded', testLabel.value)
    } else {
      testState.value = 'fail'
      testLabel.value = data.message || data.error || 'Probe failed'
      dialog.toast.error('Probe failed', testLabel.value)
    }
  } catch (e) {
    testState.value = 'fail'
    testLabel.value = 'Request failed'
    dialog.toast.error('Network error', 'Could not reach backend.')
  } finally {
    isTesting.value = false
  }
}

const saveTarget = async () => {
  const isUpdate = Boolean(selectedId.value)
  isSaving.value = true
  feedbackMsg.value = ''
  try {
    const res = await fetch('/api/perfmon/targets', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        id: selectedId.value || 0,
        name: form.value.name.trim(),
        target: form.value.target.trim(),
        probe_type: form.value.probe_type,
        color: form.value.color,
        interval_sec: Number(form.value.interval_sec) || 60,
        packet_count: Number(form.value.packet_count) || 4,
        timeout_sec: Number(form.value.timeout_sec) || 2,
        notify: Boolean(form.value.notify),
        alert_on_down: Boolean(form.value.alert_on_down),
        latency_threshold_ms: Number(form.value.latency_threshold_ms) || 0,
        loss_threshold_pct: Number(form.value.loss_threshold_pct) || 0,
        jitter_threshold_ms: Number(form.value.jitter_threshold_ms) || 0,
        consecutive_breaches: Number(form.value.consecutive_breaches) || 2,
        alert_cap: Number.isFinite(Number(form.value.alert_cap)) && Number(form.value.alert_cap) >= 0
          ? Math.min(100, Math.floor(Number(form.value.alert_cap)))
          : 1,
        enabled: Boolean(form.value.enabled)
      })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      feedbackMsg.value = data.error || 'Failed to save target.'
      feedbackType.value = 'error'
      dialog.toast.error('Save failed', feedbackMsg.value)
      return
    }
    const savedName = form.value.name.trim()
    await fetchTargets()
    closeTargetModal()
    dialog.toast.success(
      isUpdate ? 'Target updated' : 'Target added',
      `"${savedName}" is saved and collecting latency performance data.`
    )
  } catch (e) {
    feedbackMsg.value = 'Network error while saving target.'
    feedbackType.value = 'error'
    dialog.toast.error('Network error', 'Could not save target.')
  } finally {
    isSaving.value = false
  }
}

const deleteTargetItem = async (t) => {
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: `Delete "${t.name}"?`,
    message: 'This will permanently remove this performance target and all of its stored latency history.',
    confirmText: 'Delete Target',
    cancelText: 'Cancel'
  })
  if (!confirmed) return

  isSaving.value = true
  try {
    const res = await fetch(`/api/perfmon/targets/${t.id}`, { method: 'DELETE' })
    if (!res.ok) {
      const data = await res.json().catch(() => ({}))
      dialog.toast.error('Delete failed', data.error || 'Could not delete target.')
      return
    }
    await fetchTargets()
    if (selectedId.value === t.id) closeTargetModal()
    dialog.toast.success('Target deleted', `"${t.name}" and its latency history were removed.`)
  } catch (e) {
    dialog.toast.error('Network error', 'Could not delete target.')
  } finally {
    isSaving.value = false
  }
}

onMounted(async () => {
  try {
    const res = await fetch('/api/auth/check')
    const data = await res.json()
    currentUserRole.value = data.role || ''
  } catch (e) { /* ignore */ }

  await fetchTargets()
  const editId = route.query.edit ? Number(route.query.edit) : null
  if (editId) {
    const target = targets.value.find(t => t.id === editId)
    if (target) openEditTargetModal(target)
  }
})
</script>
