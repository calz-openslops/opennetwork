<template>
  <main class="flex-1 p-4 md:p-6">
    <div class="w-full max-w-[1600px] mx-auto space-y-5">
      <!-- ===== EMPTY STATE ===== -->
      <div v-if="loaded && targets.length === 0" class="text-center flex flex-col items-center justify-center min-h-[360px] border border-dashed border-on-border rounded-2xl bg-on-surface p-8">
        <div class="w-14 h-14 rounded-2xl bg-on-primary/15 border border-on-primary/35 text-on-primary-text flex items-center justify-center mb-4">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-7 w-7" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
          </svg>
        </div>
        <p class="text-xl font-bold text-on-text">No latency performance targets yet</p>
        <p class="text-base text-on-muted mt-1 max-w-lg">
          Track historical ping latency, jitter, and packet loss to DNS resolvers like <span class="font-mono text-on-text">8.8.8.8</span>, <span class="font-mono text-on-text">1.1.1.1</span>, or any URL/server to spot slowdowns over 24h, 7d, or 30d.
        </p>

        <div class="flex flex-wrap justify-center gap-2.5 mt-6">
          <button
            v-if="canEdit"
            type="button"
            @click="quickSeedPresets"
            :disabled="isSeeding"
            class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold text-sm hover:opacity-90 transition shadow-sm cursor-pointer disabled:opacity-50"
          >
            {{ isSeeding ? 'Adding...' : '+ Quick-Add Google (8.8.8.8) & Cloudflare (1.1.1.1)' }}
          </button>
          <router-link
            to="/performance/settings"
            class="px-4 py-2 bg-on-elevated border border-on-border text-on-text rounded-lg font-bold text-sm hover:bg-on-hover transition"
          >
            Configure Custom Target &rarr;
          </router-link>
        </div>
      </div>

      <template v-else-if="loaded">
        <!-- ===== TARGET CARDS STRIP ===== -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-3">
          <button
            v-for="t in targets"
            :key="t.id"
            type="button"
            @click="onSelectTargetCard(t)"
            class="text-left bg-on-surface border rounded-xl p-4 transition cursor-pointer relative overflow-hidden"
            :class="isCardActive(t.id)
              ? 'border-on-primary/70 bg-on-primary/8 shadow-sm'
              : 'border-on-border hover:border-on-primary/40'"
          >
            <div class="absolute inset-x-0 top-0 h-[2px]" :style="{ backgroundColor: t.color }"></div>

            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <span class="w-2.5 h-2.5 rounded-full shrink-0" :style="{ backgroundColor: t.color }"></span>
                  <span class="font-bold text-sm text-on-text truncate">{{ t.name }}</span>
                  <span class="text-[9px] font-mono font-bold uppercase px-1.5 py-0.25 rounded border shrink-0 bg-on-elevated border-on-border text-on-muted">
                    {{ t.probe_type === 'http' ? 'HTTP' : 'ICMP' }}
                  </span>
                </div>
                <p class="text-xs font-mono text-on-subtle truncate mt-0.5">{{ t.target }}</p>
              </div>

              <span
                v-if="t.active_alert"
                class="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full shrink-0 animate-pulse"
                :class="eventSeverityMeta(t.active_alert).pill"
              >
                {{ eventSeverityMeta(t.active_alert).label }}
              </span>
              <span v-else class="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full shrink-0" :class="verdictMeta(t.status === 'paused' ? 'paused' : t.verdict).pill">
                {{ verdictMeta(t.status === 'paused' ? 'paused' : t.verdict).label }}
              </span>
            </div>

            <div class="flex items-end justify-between gap-2 mt-3 pt-2.5 border-t border-on-border-subtle">
              <div>
                <p class="text-[10px] uppercase tracking-wider font-bold text-on-subtle">Latest</p>
                <p class="text-lg font-bold tabular-nums text-on-text leading-tight">
                  {{ formatMs(t.last_avg_ms) }}
                </p>
              </div>
              <div class="text-center">
                <p class="text-[10px] uppercase tracking-wider font-bold text-on-subtle">24h Avg</p>
                <p class="text-sm font-semibold tabular-nums text-on-muted leading-tight">
                  {{ formatMs(t.avg_24h_ms) }}
                </p>
              </div>
              <div class="text-right">
                <p class="text-[10px] uppercase tracking-wider font-bold text-on-subtle">7d Avg</p>
                <p class="text-sm font-semibold tabular-nums text-on-muted leading-tight">
                  {{ formatMs(t.avg_7d_ms) }}
                </p>
              </div>
            </div>
          </button>
        </div>

        <!-- ===== CONTROLS BAR (VIEW MODE + TIME RANGE + REFRESH) ===== -->
        <div class="bg-on-surface border border-on-border rounded-2xl p-4 flex flex-col xl:flex-row items-stretch xl:items-center justify-between gap-3">
          <!-- Mode Switcher -->
          <div class="flex items-center gap-2">
            <div class="inline-flex bg-on-elevated p-1 rounded-xl border border-on-border-subtle gap-1">
              <button
                type="button"
                @click="viewMode = 'single'"
                class="px-3 py-1 rounded-lg text-xs font-bold uppercase tracking-wider transition cursor-pointer"
                :class="viewMode === 'single' ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text'"
              >
                Single Target
              </button>
              <button
                type="button"
                @click="viewMode = 'compare'"
                class="px-3 py-1 rounded-lg text-xs font-bold uppercase tracking-wider transition cursor-pointer"
                :class="viewMode === 'compare' ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text'"
              >
                Compare All ({{ targets.filter(t => t.enabled).length }})
              </button>
            </div>

            <router-link
              v-if="canEdit && viewMode === 'single' && selectedTarget"
              :to="{ path: '/performance/settings', query: { edit: selectedTarget.id } }"
              class="px-3 py-1.5 rounded-lg bg-on-elevated border border-on-border text-xs font-semibold text-on-muted hover:text-on-text hover:bg-on-hover transition"
            >
              Edit Target
            </router-link>
          </div>

          <!-- Zabbix-style Time Range + Auto Refresh -->
          <div class="flex flex-wrap items-center gap-2 justify-end">
            <div class="flex items-center gap-1 bg-on-elevated p-1 rounded-lg border border-on-border-subtle overflow-x-auto">
              <button
                v-if="viewMode === 'single'"
                type="button"
                @click="selectLiveMode"
                class="px-2.5 py-1 rounded-md text-xs font-bold uppercase transition flex items-center gap-1.5 cursor-pointer whitespace-nowrap"
                :class="duration === 'live' ? 'bg-on-accent text-on-accent-fg shadow-sm' : 'text-on-accent-text hover:bg-on-hover'"
                title="Live 5-minute sliding window"
              >
                <span class="relative flex h-2 w-2">
                  <span v-if="duration === 'live'" class="animate-ping absolute inline-flex h-full w-full rounded-full opacity-75 bg-on-accent-fg"></span>
                  <span class="relative inline-flex rounded-full h-2 w-2" :class="duration === 'live' ? 'bg-on-accent-fg' : 'bg-on-accent'"></span>
                </span>
                LIVE
              </button>
              <span v-if="viewMode === 'single'" class="h-4 w-px bg-on-border mx-0.5 shrink-0"></span>

              <button
                v-for="dur in ['15m', '1h', '6h', '24h', '7d', '30d']"
                :key="dur"
                type="button"
                @click="selectPresetDuration(dur)"
                class="px-2.5 py-1 rounded-md text-xs font-bold uppercase transition cursor-pointer whitespace-nowrap"
                :class="duration === dur ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
              >
                {{ dur }}
              </button>

              <button
                type="button"
                @click="selectCustomDuration"
                class="px-2.5 py-1 rounded-md text-xs font-bold uppercase transition cursor-pointer whitespace-nowrap"
                :class="duration === 'custom' ? 'bg-on-primary text-on-primary-fg shadow-sm' : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
              >
                CSTM
              </button>
            </div>

            <!-- Auto-refresh & Manual Refresh -->
            <div class="flex items-center bg-on-elevated rounded-lg border border-on-border-subtle overflow-hidden shrink-0">
              <button
                type="button"
                @click="manualRefresh"
                :disabled="isFetching"
                class="px-2.5 py-1.5 text-on-muted hover:text-on-text hover:bg-on-hover transition cursor-pointer disabled:opacity-50 border-r border-on-border-subtle"
                title="Refresh now"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" :class="{ 'animate-spin text-on-primary-text': isFetching }" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                </svg>
              </button>
              <select
                v-model.number="refreshIntervalSec"
                class="bg-transparent text-on-text text-xs font-bold px-2 py-1.5 focus:outline-none cursor-pointer"
                aria-label="Auto-refresh interval"
              >
                <option :value="10" class="bg-on-surface text-on-text">10s</option>
                <option :value="30" class="bg-on-surface text-on-text">30s</option>
                <option :value="60" class="bg-on-surface text-on-text">1m</option>
                <option :value="300" class="bg-on-surface text-on-text">5m</option>
                <option :value="0" class="bg-on-surface text-on-text">Off</option>
              </select>
            </div>
          </div>
        </div>

        <!-- Custom Range Bar -->
        <div v-if="duration === 'custom'" class="bg-on-surface border border-on-border rounded-xl p-4 flex flex-wrap items-end gap-4">
          <div>
            <label class="block text-xs font-bold uppercase text-on-subtle mb-1">Start Date / Time</label>
            <input type="datetime-local" v-model="customStart" class="bg-on-input border border-on-border rounded-lg px-3 py-1.5 text-sm text-on-text focus:border-on-primary outline-none" />
          </div>
          <div>
            <label class="block text-xs font-bold uppercase text-on-subtle mb-1">End Date / Time</label>
            <input type="datetime-local" v-model="customEnd" class="bg-on-input border border-on-border rounded-lg px-3 py-1.5 text-sm text-on-text focus:border-on-primary outline-none" />
          </div>
          <button
            type="button"
            @click="refreshActiveView(false)"
            class="px-4 py-1.5 bg-on-primary text-on-primary-fg rounded-lg font-bold text-sm hover:opacity-90 transition cursor-pointer"
          >
            Apply Range
          </button>
        </div>

        <!-- ========================================================= -->
        <!-- SINGLE TARGET DEEP-DIVE VIEW                              -->
        <!-- ========================================================= -->
        <template v-if="viewMode === 'single' && selectedTarget">
          <!-- Performance Verdict Banner -->
          <div
            class="rounded-2xl border p-4 flex flex-col md:flex-row md:items-center justify-between gap-3"
            :class="verdictMeta(singleSummary.verdict).banner"
          >
            <div class="flex items-start gap-3 min-w-0">
              <span class="w-3 h-3 rounded-full mt-1.5 shrink-0" :style="{ backgroundColor: selectedTarget.color }"></span>
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <h3 class="text-lg font-bold text-on-text">{{ selectedTarget.name }}</h3>
                  <span class="text-xs font-mono text-on-muted">{{ selectedTarget.target }}</span>
                  <span class="text-[11px] font-bold uppercase px-2.5 py-0.5 rounded-full" :class="verdictMeta(singleSummary.verdict).pill">
                    {{ verdictMeta(singleSummary.verdict).label }}
                  </span>
                  <span
                    v-if="selectedTarget.active_alert"
                    class="text-[11px] font-bold uppercase px-2.5 py-0.5 rounded-full animate-pulse"
                    :class="eventSeverityMeta(selectedTarget.active_alert).pill"
                  >
                    Alert: {{ eventSeverityMeta(selectedTarget.active_alert).label }}
                  </span>
                  <span
                    v-else-if="selectedTarget.notify && selectedTarget.latency_threshold_ms > 0"
                    class="text-[11px] font-semibold px-2 py-0.5 rounded-full bg-on-elevated border border-on-border text-on-muted"
                  >
                    Threshold: {{ selectedTarget.latency_threshold_ms }} ms
                  </span>
                </div>
                <p class="text-sm text-on-muted mt-1">{{ verdictSentence }}</p>
              </div>
            </div>
            <div class="text-xs text-on-subtle shrink-0 text-left md:text-right">
              <p>{{ singleSummary.samples_count || 0 }} samples in window</p>
              <p v-if="bucketSec > 0">Bucketed every {{ Math.round(bucketSec / 60) }}m</p>
              <p v-else>Raw probe precision</p>
            </div>
          </div>

          <!-- KPI Cards -->
          <div class="grid grid-cols-2 md:grid-cols-3 xl:grid-cols-6 gap-3">
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-wider text-on-subtle">Avg Latency</p>
              <p class="text-xl font-bold tabular-nums text-on-text mt-1">{{ formatMs(singleSummary.avg_ms) }}</p>
            </div>
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-wider text-on-subtle">Min / Max</p>
              <p class="text-base font-bold tabular-nums text-on-text mt-1.5">
                {{ formatMs(singleSummary.min_ms) }} <span class="text-on-subtle font-normal">/</span> {{ formatMs(singleSummary.max_ms) }}
              </p>
            </div>
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-wider text-on-subtle">P95 Latency</p>
              <p class="text-xl font-bold tabular-nums text-on-primary-text mt-1">{{ formatMs(singleSummary.p95_ms) }}</p>
            </div>
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-wider text-on-subtle">Avg Jitter</p>
              <p class="text-xl font-bold tabular-nums text-on-text mt-1">{{ formatMs(singleSummary.avg_jitter_ms) }}</p>
            </div>
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-wider text-on-subtle">Packet Loss</p>
              <p
                class="text-xl font-bold tabular-nums mt-1"
                :class="singleSummary.avg_loss_pct >= 5 ? 'text-red-500' : singleSummary.avg_loss_pct > 0 ? 'text-amber-500' : 'text-on-accent-text'"
              >
                {{ formatPct(singleSummary.avg_loss_pct) }}
              </p>
            </div>
            <div class="bg-on-surface border border-on-border rounded-xl p-4 text-center">
              <p class="text-[11px] font-bold uppercase tracking-wider text-on-subtle">30d Baseline</p>
              <p class="text-xl font-bold tabular-nums text-on-muted mt-1">{{ formatMs(singleSummary.baseline_avg_ms) }}</p>
            </div>
          </div>

          <!-- Main Latency Graph -->
          <div class="bg-on-surface border border-on-border rounded-2xl p-5 shadow-md">
            <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
              <div>
                <h4 class="text-sm font-bold uppercase tracking-wider text-on-muted">
                  Latency Performance (Min / Avg / Max Peak)
                </h4>
                <p class="text-xs text-on-subtle mt-0.5">
                  Exact window: {{ formatWindowLabel(windowStartMs, windowEndMs) }}
                </p>
              </div>
              <span v-if="selectedTarget.last_message" class="text-xs font-mono text-on-subtle">
                Latest: {{ selectedTarget.last_message }}
              </span>
            </div>
            <div class="min-h-[300px]">
              <apexchart type="area" height="300" :options="latencyChartOptions" :series="latencyChartSeries" />
            </div>
          </div>

          <!-- Jitter & Packet Loss Graph -->
          <div class="bg-on-surface border border-on-border rounded-2xl p-5 shadow-md">
            <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
              <h4 class="text-sm font-bold uppercase tracking-wider text-on-muted">
                Jitter &amp; Packet Loss Stability
              </h4>
              <span class="text-xs text-on-subtle">Spikes indicate congestion or packet drops along the route</span>
            </div>
            <div class="min-h-[210px]">
              <apexchart type="line" height="210" :options="stabilityChartOptions" :series="stabilityChartSeries" />
            </div>
          </div>

          <!-- Performance Alert Events -->
          <div class="bg-on-surface border border-on-border rounded-2xl overflow-hidden shadow-md">
            <div class="px-5 py-4 border-b border-on-border-subtle flex items-center justify-between gap-2">
              <h4 class="text-sm font-bold uppercase tracking-wider text-on-muted">Performance Alert Events</h4>
              <router-link
                v-if="canEdit"
                :to="{ path: '/performance/settings', query: { edit: selectedTarget.id } }"
                class="text-xs font-bold text-on-primary-text hover:underline"
              >
                Configure Alert Thresholds &rarr;
              </router-link>
            </div>
            <div v-if="singleEvents.length === 0" class="px-5 py-8 text-center text-sm text-on-subtle">
              No performance alerts recorded for this target yet.
            </div>
            <div v-else class="overflow-x-auto">
              <table class="w-full text-sm">
                <thead class="text-[11px] uppercase tracking-wider text-on-subtle bg-on-elevated">
                  <tr>
                    <th class="text-left px-5 py-2 font-bold">Severity</th>
                    <th class="text-left px-4 py-2 font-bold">Date / Time</th>
                    <th class="text-right px-4 py-2 font-bold">Avg / Loss</th>
                    <th class="text-left px-5 py-2 font-bold hidden sm:table-cell">Message</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="e in singleEvents" :key="e.id" class="border-t border-on-border-subtle">
                    <td class="px-5 py-2.5">
                      <span class="text-[11px] font-bold uppercase px-2 py-0.5 rounded-full" :class="eventSeverityMeta(e.severity).pill">
                        {{ eventSeverityMeta(e.severity).label }}
                      </span>
                    </td>
                    <td class="px-4 py-2.5 text-on-text tabular-nums whitespace-nowrap">{{ formatDateTime(e.timestamp) }}</td>
                    <td class="px-4 py-2.5 text-right tabular-nums text-on-muted whitespace-nowrap">
                      {{ formatMs(e.avg_ms) }} &middot; {{ formatPct(e.packet_loss) }}
                    </td>
                    <td class="px-5 py-2.5 text-on-muted hidden sm:table-cell">{{ e.message }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </template>

        <!-- ========================================================= -->
        <!-- COMPARE ALL TARGETS VIEW                                  -->
        <!-- ========================================================= -->
        <template v-else-if="viewMode === 'compare'">
          <div class="bg-on-surface border border-on-border rounded-2xl p-5 shadow-md">
            <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
              <div>
                <h4 class="text-sm font-bold uppercase tracking-wider text-on-muted">
                  Multi-Target Latency Comparison (Average RTT)
                </h4>
                <p class="text-xs text-on-subtle mt-0.5">
                  Exact window: {{ formatWindowLabel(windowStartMs, windowEndMs) }} &middot; Click any target card above to inspect in detail
                </p>
              </div>
            </div>
            <div class="min-h-[340px]">
              <apexchart type="line" height="340" :options="compareChartOptions" :series="compareChartSeries" />
            </div>
          </div>

          <!-- Ranked Comparison Table -->
          <div class="bg-on-surface border border-on-border rounded-2xl overflow-hidden shadow-md">
            <div class="px-5 py-4 border-b border-on-border-subtle flex items-center justify-between">
              <h4 class="text-sm font-bold uppercase tracking-wider text-on-muted">Performance Ranking ({{ durationLabel }})</h4>
              <span class="text-xs text-on-subtle">Sorted fastest to slowest average latency</span>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-sm">
                <thead class="text-[11px] uppercase tracking-wider text-on-subtle bg-on-elevated">
                  <tr>
                    <th class="text-left px-5 py-2.5 font-bold">Target</th>
                    <th class="text-right px-4 py-2.5 font-bold">Avg</th>
                    <th class="text-right px-4 py-2.5 font-bold">Min / Max</th>
                    <th class="text-right px-4 py-2.5 font-bold">P95</th>
                    <th class="text-right px-4 py-2.5 font-bold">Jitter</th>
                    <th class="text-right px-4 py-2.5 font-bold">Loss</th>
                    <th class="text-right px-4 py-2.5 font-bold">vs 30d</th>
                    <th class="text-center px-4 py-2.5 font-bold">Status</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="row in sortedCompareRows"
                    :key="row.id"
                    @click="openSingleTarget(row.id)"
                    class="border-t border-on-border-subtle hover:bg-on-hover cursor-pointer transition"
                  >
                    <td class="px-5 py-3">
                      <div class="flex items-center gap-2">
                        <span class="w-2.5 h-2.5 rounded-full shrink-0" :style="{ backgroundColor: row.color }"></span>
                        <div>
                          <p class="font-bold text-on-text">{{ row.name }}</p>
                          <p class="text-xs font-mono text-on-subtle">{{ row.target }}</p>
                        </div>
                      </div>
                    </td>
                    <td class="px-4 py-3 text-right font-bold tabular-nums text-on-text">{{ formatMs(row.summary.avg_ms) }}</td>
                    <td class="px-4 py-3 text-right tabular-nums text-on-muted">
                      {{ formatMs(row.summary.min_ms) }} / {{ formatMs(row.summary.max_ms) }}
                    </td>
                    <td class="px-4 py-3 text-right font-semibold tabular-nums text-on-primary-text">{{ formatMs(row.summary.p95_ms) }}</td>
                    <td class="px-4 py-3 text-right tabular-nums text-on-muted">{{ formatMs(row.summary.avg_jitter_ms) }}</td>
                    <td
                      class="px-4 py-3 text-right font-semibold tabular-nums"
                      :class="row.summary.avg_loss_pct >= 5 ? 'text-red-500' : row.summary.avg_loss_pct > 0 ? 'text-amber-500' : 'text-on-accent-text'"
                    >
                      {{ formatPct(row.summary.avg_loss_pct) }}
                    </td>
                    <td class="px-4 py-3 text-right font-semibold tabular-nums" :class="deltaClass(row.summary.delta_ms)">
                      {{ formatDelta(row.summary.delta_ms) }}
                    </td>
                    <td class="px-4 py-3 text-center">
                      <span class="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full" :class="verdictMeta(row.summary.verdict).pill">
                        {{ verdictMeta(row.summary.verdict).label }}
                      </span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </template>
      </template>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTheme } from '../../composables/useTheme'
import { useDialog } from '../../composables/useDialog'
import { formatDateTime } from '../devices/status'

const route = useRoute()
const router = useRouter()
const { palette } = useTheme()
const dialog = useDialog()

const targets = ref([])
const loaded = ref(false)
const currentUserRole = ref('')
const canEdit = computed(() => currentUserRole.value && currentUserRole.value !== 'guest')

const viewMode = ref('single') // 'single' | 'compare'
const selectedId = ref(route.query.id ? Number(route.query.id) : null)
const duration = ref('24h') // 'live' | '15m' | '1h' | '6h' | '24h' | '7d' | '30d' | 'custom'
const customStart = ref('')
const customEnd = ref('')
const refreshIntervalSec = ref(30)
const isFetching = ref(false)
const isSeeding = ref(false)

const windowStartMs = ref(Date.now() - 24 * 3600 * 1000)
const windowEndMs = ref(Date.now())
const bucketSec = ref(0)
const singlePoints = ref([])
const singleEvents = ref([])
const singleSummary = ref({
  samples_count: 0,
  min_ms: null,
  avg_ms: null,
  max_ms: null,
  p95_ms: null,
  avg_jitter_ms: null,
  avg_loss_pct: 0,
  baseline_avg_ms: null,
  delta_ms: null,
  verdict: 'nodata'
})
const compareSeriesRaw = ref([])

const selectedTarget = computed(() => targets.value.find(t => t.id === selectedId.value) || null)

const isCardActive = (id) => viewMode.value === 'single' && selectedId.value === id

const durationLabel = computed(() => {
  if (duration.value === 'live') return 'Live 5m'
  if (duration.value === 'custom') return 'Custom Range'
  return `Last ${duration.value}`
})

const VERDICT_STYLES = {
  fast: {
    label: 'Faster',
    pill: 'bg-on-accent text-on-accent-fg',
    banner: 'bg-on-accent/10 border-on-accent/35'
  },
  normal: {
    label: 'Normal',
    pill: 'bg-on-primary/15 text-on-primary-text border border-on-primary/35',
    banner: 'bg-on-surface border-on-border'
  },
  slow: {
    label: 'Slower',
    pill: 'bg-amber-500 text-slate-950',
    banner: 'bg-amber-500/10 border-amber-500/40'
  },
  degraded: {
    label: 'Degraded',
    pill: 'bg-amber-500 text-slate-950',
    banner: 'bg-amber-500/10 border-amber-500/40'
  },
  offline: {
    label: 'Offline',
    pill: 'bg-red-500 text-white',
    banner: 'bg-red-500/10 border-red-500/40'
  },
  paused: {
    label: 'Paused',
    pill: 'bg-on-elevated text-on-subtle border border-on-border',
    banner: 'bg-on-surface border-on-border'
  },
  nodata: {
    label: 'Collecting',
    pill: 'bg-on-elevated text-on-muted border border-on-border',
    banner: 'bg-on-surface border-on-border'
  }
}

const verdictMeta = (v) => VERDICT_STYLES[v] || VERDICT_STYLES.nodata

const EVENT_SEVERITY_STYLES = {
  down: { label: 'Down', pill: 'bg-red-500 text-white' },
  packet_loss: { label: 'Packet Loss', pill: 'bg-amber-500 text-slate-950' },
  high_latency: { label: 'High Latency', pill: 'bg-amber-500 text-slate-950' },
  high_jitter: { label: 'High Jitter', pill: 'bg-yellow-400 text-slate-950' },
  recovered: { label: 'Recovered', pill: 'bg-on-accent text-on-accent-fg' }
}
const eventSeverityMeta = (sev) => EVENT_SEVERITY_STYLES[sev] || { label: sev || 'Event', pill: 'bg-on-elevated text-on-muted' }

const formatMs = (v) => (v === null || v === undefined ? '—' : `${Number(v).toFixed(1)} ms`)
const formatPct = (v) => (v === null || v === undefined ? '0%' : `${Number(v).toFixed(1)}%`)
const formatDelta = (d) => {
  if (d === null || d === undefined) return '—'
  const sign = d > 0 ? '+' : ''
  return `${sign}${Number(d).toFixed(1)} ms`
}
const deltaClass = (d) => {
  if (d === null || d === undefined) return 'text-on-subtle'
  if (d >= 10) return 'text-amber-500'
  if (d <= -3) return 'text-on-accent-text'
  return 'text-on-muted'
}

const formatWindowLabel = (startMs, endMs) => {
  if (!startMs || !endMs) return ''
  const fmt = (ms) => new Date(ms).toLocaleString([], { month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit' })
  return `${fmt(startMs)} → ${fmt(endMs)}`
}

const verdictSentence = computed(() => {
  const s = singleSummary.value
  const t = selectedTarget.value
  if (!t) return ''
  if (!s.samples_count) {
    return `Waiting for latency samples in ${durationLabel.value.toLowerCase()}...`
  }
  if (s.avg_ms === null) {
    return `${t.name} had 100% packet loss across ${s.samples_count} probe(s) in ${durationLabel.value.toLowerCase()}.`
  }
  const baseText = s.baseline_avg_ms !== null
    ? ` (${formatDelta(s.delta_ms)} vs 30d baseline of ${formatMs(s.baseline_avg_ms)})`
    : ''
  const lossText = s.avg_loss_pct > 0 ? ` · ${formatPct(s.avg_loss_pct)} packet loss` : ''
  return `In ${durationLabel.value.toLowerCase()}, averaged ${formatMs(s.avg_ms)} with P95 at ${formatMs(s.p95_ms)}${baseText}${lossText}.`
})

// Insert null gap breaks when timestamps jump by more than 2.5x expected step (Zabbix-style)
const buildGapSeries = (points, getter, stepSec) => {
  const result = []
  const expectedGapMs = Math.max((stepSec || 60) * 2.5 * 1000, 180 * 1000)
  for (let i = 0; i < points.length; i++) {
    const ts = new Date(points[i].timestamp).getTime()
    const val = getter(points[i])
    if (i > 0) {
      const prevTs = new Date(points[i - 1].timestamp).getTime()
      if (ts - prevTs > expectedGapMs) {
        result.push([prevTs + Math.floor((ts - prevTs) / 2), null])
      }
    }
    result.push([ts, val === null || val === undefined ? null : Number(Number(val).toFixed(2))])
  }
  return result
}

const activeStepSec = computed(() => {
  if (bucketSec.value > 0) return bucketSec.value
  return selectedTarget.value ? selectedTarget.value.interval_sec : 60
})

// --- Single Target Latency Chart ---
const latencyChartSeries = computed(() => {
  const pts = singlePoints.value
  const step = activeStepSec.value
  return [
    { name: 'Avg Latency', data: buildGapSeries(pts, p => p.avg_ms, step) },
    { name: 'Max Peak', data: buildGapSeries(pts, p => p.max_ms, step) },
    { name: 'Min Latency', data: buildGapSeries(pts, p => p.min_ms, step) }
  ]
})

const latencyChartOptions = computed(() => ({
  chart: {
    id: 'perf-latency',
    fontFamily: 'Inter, sans-serif',
    background: 'transparent',
    toolbar: { show: false },
    zoom: { enabled: false },
    animations: { enabled: false }
  },
  colors: [selectedTarget.value?.color || palette.value.chartDownload, '#f59e0b', '#10b981'],
  theme: { mode: palette.value.mode },
  stroke: {
    curve: 'smooth',
    width: [2.5, 1.5, 1.5],
    dashArray: [0, 5, 0]
  },
  fill: {
    type: ['gradient', 'solid', 'solid'],
    opacity: [0.35, 0, 0],
    gradient: { shadeIntensity: 1, opacityFrom: 0.35, opacityTo: 0.03, stops: [0, 100] }
  },
  dataLabels: { enabled: false },
  legend: { position: 'top', horizontalAlign: 'left', labels: { colors: palette.value.axisLabel } },
  grid: { borderColor: palette.value.gridBorder, strokeDashArray: 4 },
  annotations: {
    yaxis: (selectedTarget.value?.latency_threshold_ms > 0)
      ? [{
          y: selectedTarget.value.latency_threshold_ms,
          borderColor: '#ef4444',
          strokeDashArray: 4,
          label: {
            borderColor: '#ef4444',
            style: { color: '#fff', background: '#ef4444', fontSize: '10px', fontWeight: 700 },
            text: `Alert: ${selectedTarget.value.latency_threshold_ms} ms`
          }
        }]
      : []
  },
  noData: { text: 'No latency samples in this time window yet', style: { color: palette.value.axisLabel } },
  xaxis: {
    type: 'datetime',
    min: windowStartMs.value,
    max: windowEndMs.value,
    labels: { datetimeUTC: false, style: { colors: palette.value.axisLabel } },
    tooltip: { enabled: false }
  },
  yaxis: {
    min: 0,
    labels: {
      style: { colors: palette.value.axisLabel },
      formatter: (v) => (v === null || v === undefined ? '' : `${Number(v).toFixed(1)} ms`)
    }
  },
  tooltip: {
    shared: true,
    x: { format: 'dd MMM HH:mm:ss' },
    y: { formatter: (v) => (v === null || v === undefined ? 'no data' : `${Number(v).toFixed(2)} ms`) }
  }
}))

// --- Jitter & Packet Loss Chart ---
const stabilityChartSeries = computed(() => {
  const pts = singlePoints.value
  const step = activeStepSec.value
  return [
    { name: 'Jitter (ms)', type: 'line', data: buildGapSeries(pts, p => p.jitter_ms, step) },
    { name: 'Packet Loss (%)', type: 'column', data: buildGapSeries(pts, p => p.packet_loss, step) }
  ]
})

const stabilityChartOptions = computed(() => ({
  chart: {
    id: 'perf-stability',
    fontFamily: 'Inter, sans-serif',
    background: 'transparent',
    toolbar: { show: false },
    zoom: { enabled: false },
    animations: { enabled: false }
  },
  colors: ['#8b5cf6', '#ef4444'],
  theme: { mode: palette.value.mode },
  stroke: { curve: 'smooth', width: [2, 0] },
  plotOptions: { bar: { columnWidth: '60%', borderRadius: 2 } },
  dataLabels: { enabled: false },
  legend: { position: 'top', horizontalAlign: 'left', labels: { colors: palette.value.axisLabel } },
  grid: { borderColor: palette.value.gridBorder, strokeDashArray: 4 },
  noData: { text: 'No jitter or packet loss data in this range', style: { color: palette.value.axisLabel } },
  xaxis: {
    type: 'datetime',
    min: windowStartMs.value,
    max: windowEndMs.value,
    labels: { datetimeUTC: false, style: { colors: palette.value.axisLabel } },
    tooltip: { enabled: false }
  },
  yaxis: [
    {
      min: 0,
      title: { text: 'Jitter (ms)', style: { color: palette.value.axisLabel, fontSize: '11px' } },
      labels: { style: { colors: palette.value.axisLabel }, formatter: (v) => (v == null ? '' : `${Number(v).toFixed(1)} ms`) }
    },
    {
      opposite: true,
      min: 0,
      max: 100,
      title: { text: 'Loss (%)', style: { color: '#ef4444', fontSize: '11px' } },
      labels: { style: { colors: '#ef4444' }, formatter: (v) => (v == null ? '' : `${Math.round(v)}%`) }
    }
  ],
  tooltip: {
    shared: true,
    x: { format: 'dd MMM HH:mm:ss' }
  }
}))

// --- Compare Chart ---
const compareChartSeries = computed(() =>
  compareSeriesRaw.value.map(s => ({
    name: `${s.name} (${s.target})`,
    data: buildGapSeries(s.points || [], p => p.avg_ms, bucketSec.value || 60)
  }))
)

const compareChartOptions = computed(() => ({
  chart: {
    id: 'perf-compare',
    fontFamily: 'Inter, sans-serif',
    background: 'transparent',
    toolbar: { show: false },
    zoom: { enabled: false },
    animations: { enabled: false }
  },
  colors: compareSeriesRaw.value.map(s => s.color || '#38bdf8'),
  theme: { mode: palette.value.mode },
  stroke: { curve: 'smooth', width: 2.2 },
  dataLabels: { enabled: false },
  legend: { position: 'top', horizontalAlign: 'left', labels: { colors: palette.value.axisLabel } },
  grid: { borderColor: palette.value.gridBorder, strokeDashArray: 4 },
  noData: { text: 'No comparison data in this time window yet', style: { color: palette.value.axisLabel } },
  xaxis: {
    type: 'datetime',
    min: windowStartMs.value,
    max: windowEndMs.value,
    labels: { datetimeUTC: false, style: { colors: palette.value.axisLabel } },
    tooltip: { enabled: false }
  },
  yaxis: {
    min: 0,
    labels: { style: { colors: palette.value.axisLabel }, formatter: (v) => (v == null ? '' : `${Number(v).toFixed(1)} ms`) }
  },
  tooltip: {
    shared: true,
    x: { format: 'dd MMM HH:mm:ss' },
    y: { formatter: (v) => (v == null ? 'no data' : `${Number(v).toFixed(2)} ms`) }
  }
}))

const sortedCompareRows = computed(() =>
  [...compareSeriesRaw.value].sort((a, b) => {
    const av = a.summary?.avg_ms ?? 999999
    const bv = b.summary?.avg_ms ?? 999999
    return av - bv
  })
)

// --- Data Fetching ---
const buildWindowQuery = (liveProbe = false) => {
  const params = new URLSearchParams()
  if (duration.value === 'live') {
    params.set('duration', '5m')
    if (liveProbe) params.set('live', '1')
  } else if (duration.value === 'custom') {
    params.set('duration', 'custom')
    if (customStart.value) params.set('start', new Date(customStart.value).toISOString())
    if (customEnd.value) params.set('end', new Date(customEnd.value).toISOString())
  } else {
    params.set('duration', duration.value)
  }
  return params.toString()
}

const fetchTargets = async () => {
  try {
    const res = await fetch('/api/perfmon/targets')
    const data = await res.json()
    if (Array.isArray(data)) {
      targets.value = data
      if (!data.find(t => t.id === selectedId.value)) {
        selectedId.value = data.length ? data[0].id : null
      }
    }
  } catch (e) {
    console.error('Failed loading perf targets', e)
  } finally {
    loaded.value = true
  }
}

const fetchSingleMetrics = async (liveProbe = false) => {
  if (!selectedId.value) return
  isFetching.value = true
  try {
    const res = await fetch(`/api/perfmon/targets/${selectedId.value}/metrics?${buildWindowQuery(liveProbe)}`)
    if (!res.ok) return
    const data = await res.json()
    windowStartMs.value = new Date(data.window_start).getTime()
    windowEndMs.value = new Date(data.window_end).getTime()
    bucketSec.value = data.bucket_sec || 0
    singlePoints.value = Array.isArray(data.points) ? data.points : []
    singleEvents.value = Array.isArray(data.events) ? data.events : []
    singleSummary.value = data.summary || singleSummary.value
  } catch (e) {
    console.error('Failed loading perf metrics', e)
  } finally {
    isFetching.value = false
  }
}

const fetchCompareMetrics = async () => {
  isFetching.value = true
  try {
    const res = await fetch(`/api/perfmon/compare?${buildWindowQuery(false)}`)
    if (!res.ok) return
    const data = await res.json()
    windowStartMs.value = new Date(data.window_start).getTime()
    windowEndMs.value = new Date(data.window_end).getTime()
    bucketSec.value = data.bucket_sec || 0
    compareSeriesRaw.value = Array.isArray(data.series) ? data.series : []
  } catch (e) {
    console.error('Failed loading compare metrics', e)
  } finally {
    isFetching.value = false
  }
}

const refreshActiveView = async (liveProbe = false) => {
  await fetchTargets()
  if (viewMode.value === 'compare') {
    await fetchCompareMetrics()
  } else if (selectedId.value) {
    await fetchSingleMetrics(liveProbe)
  }
}

const onSelectTargetCard = (t) => {
  selectedId.value = t.id
  if (viewMode.value === 'compare') {
    viewMode.value = 'single'
  }
}

const openSingleTarget = (id) => {
  selectedId.value = id
  viewMode.value = 'single'
}

const selectLiveMode = () => {
  duration.value = 'live'
  refreshIntervalSec.value = 10
  refreshActiveView(true)
}

const selectPresetDuration = (dur) => {
  duration.value = dur
  refreshActiveView(false)
}

const toLocalInput = (d) => {
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

const selectCustomDuration = () => {
  if (!customStart.value || !customEnd.value) {
    const now = new Date()
    customEnd.value = toLocalInput(now)
    customStart.value = toLocalInput(new Date(now.getTime() - 24 * 3600 * 1000))
  }
  duration.value = 'custom'
  refreshActiveView(false)
}

const manualRefresh = () => {
  refreshActiveView(duration.value === 'live')
}

const quickSeedPresets = async () => {
  isSeeding.value = true
  try {
    const presets = [
      {
        name: 'Google DNS', target: '8.8.8.8', probe_type: 'icmp', color: '#3b82f6',
        interval_sec: 60, packet_count: 4, timeout_sec: 2,
        notify: true, alert_on_down: true, latency_threshold_ms: 100, loss_threshold_pct: 20, jitter_threshold_ms: 0, consecutive_breaches: 2,
        enabled: true
      },
      {
        name: 'Cloudflare DNS', target: '1.1.1.1', probe_type: 'icmp', color: '#f97316',
        interval_sec: 60, packet_count: 4, timeout_sec: 2,
        notify: true, alert_on_down: true, latency_threshold_ms: 100, loss_threshold_pct: 20, jitter_threshold_ms: 0, consecutive_breaches: 2,
        enabled: true
      }
    ]
    for (const p of presets) {
      await fetch('/api/perfmon/targets', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(p)
      })
    }
    dialog.toast.success('Targets added', 'Google DNS (8.8.8.8) & Cloudflare DNS (1.1.1.1) are now collecting latency data.')
    await refreshActiveView(true)
  } catch (e) {
    dialog.toast.error('Setup failed', 'Could not create default DNS targets.')
  } finally {
    isSeeding.value = false
  }
}

// --- Auto-Refresh Timer ---
let timer = null
const restartTimer = () => {
  if (timer) { clearInterval(timer); timer = null }
  if (refreshIntervalSec.value > 0 && duration.value !== 'custom') {
    timer = setInterval(() => {
      refreshActiveView(duration.value === 'live')
    }, refreshIntervalSec.value * 1000)
  }
}

watch(selectedId, (id) => {
  router.replace({ query: id ? { id } : {} })
  if (viewMode.value === 'single') fetchSingleMetrics(duration.value === 'live')
})

watch(viewMode, (mode) => {
  if (mode === 'compare' && duration.value === 'live') {
    duration.value = '24h'
  }
  refreshActiveView(false)
})

watch([refreshIntervalSec, duration], restartTimer)

onMounted(async () => {
  try {
    const res = await fetch('/api/auth/check')
    const data = await res.json()
    currentUserRole.value = data.role || ''
  } catch (e) { /* ignore */ }

  await refreshActiveView(false)
  restartTimer()
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>
