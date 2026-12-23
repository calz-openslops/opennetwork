<template>
  <div class="flex-1 flex flex-col font-sans">
    <main class="flex-1 p-6">
      <div class="w-full max-w-[1800px] mx-auto px-4">
        <!-- Header Controls -->
        <div class="mb-4 flex flex-col xl:flex-row justify-between items-start xl:items-center gap-4">
          <div>
            <h2 class="text-xl font-bold text-on-text">Live Throughput &amp; Hardware</h2>
            <p class="text-sm text-on-muted mt-0.5">Drag and resize SNMP traffic graphs and device health cards freely.</p>
          </div>

          <div class="flex flex-wrap items-center gap-3 sm:gap-4 bg-on-surface border border-on-border rounded-xl p-3 backdrop-blur-sm shadow-sm">
            <div class="flex items-center gap-2 border-r border-on-border pr-3 sm:pr-4">
              <div class="w-2.5 h-2.5 rounded-full bg-on-accent animate-pulse"></div>
              <span class="text-sm font-semibold text-on-text">System Online</span>
            </div>

            <div class="items-center gap-2 border-r border-on-border pr-4 hidden md:flex">
              <span class="text-on-subtle text-sm uppercase font-bold tracking-wide">Discovered:</span>
              <span class="text-on-text font-bold text-base">{{ discoveredCount }}</span>
            </div>

            <div class="items-center gap-2 border-r border-on-border pr-4 hidden md:flex">
              <span class="text-on-subtle text-sm uppercase font-bold tracking-wide">Monitored:</span>
              <span class="text-on-primary-text font-bold text-base">{{ monitoredCount }}</span>
            </div>

            <template v-if="canEditActive">
              <button
                @click="addHealthWidget"
                type="button"
                :disabled="healthList.length === 0"
                :class="[
                  'flex items-center gap-1.5 text-sm font-bold uppercase px-3 py-1.5 rounded-lg border transition-all',
                  healthList.length === 0
                    ? 'text-on-subtle bg-on-elevated border-on-border-subtle cursor-not-allowed opacity-60'
                    : 'bg-on-secondary/15 hover:bg-on-secondary/25 border-on-secondary/40 text-on-secondary-text cursor-pointer shadow-sm'
                ]"
                title="Add a resizable CPU / RAM / Temp / Ports card"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2zM9 9h6v6H9V9z" />
                </svg>
                Add Hardware
              </button>

              <button
                @click="addWidget"
                type="button"
                :disabled="monitoredInterfaces.length === 0"
                :class="[
                  'flex items-center gap-1.5 text-sm font-bold uppercase px-3 py-1.5 rounded-lg transition-all',
                  monitoredInterfaces.length === 0
                    ? 'text-on-subtle bg-on-elevated cursor-not-allowed opacity-60'
                    : 'bg-on-accent text-on-accent-fg hover:opacity-90 cursor-pointer shadow-sm'
                ]"
                title="Add a resizable bandwidth throughput graph"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M12 4v16m8-8H4" />
                </svg>
                Add Graph
              </button>
            </template>

            <button
              v-else
              @click="openCreateModal(true)"
              type="button"
              class="flex items-center gap-1.5 text-sm font-bold uppercase px-3 py-1.5 rounded-lg bg-on-primary text-on-primary-fg hover:opacity-90 transition-all cursor-pointer shadow-sm"
              title="Create your own editable copy of this dashboard"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z" />
              </svg>
              Customize Copy
            </button>
          </div>
        </div>

        <!-- DASHBOARD SWITCHER BAR -->
        <div
          v-if="dashboards.length > 0"
          class="mb-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-on-surface border border-on-border rounded-xl px-4 py-2.5 shadow-sm"
        >
          <div class="flex flex-wrap items-center gap-2.5 min-w-0">
            <div class="flex items-center gap-2 text-on-subtle shrink-0">
              <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-on-primary-text" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 5a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1H5a1 1 0 01-1-1V5zM14 5a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1h-4a1 1 0 01-1-1V5zM4 15a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1H5a1 1 0 01-1-1v-4zM14 15a1 1 0 011-1h4a1 1 0 011 1v4a1 1 0 01-1 1h-4a1 1 0 01-1-1v-4z" />
              </svg>
              <span class="text-xs font-bold uppercase tracking-wider">Dashboard</span>
            </div>

            <div class="relative min-w-[200px] max-w-xs flex-1 sm:flex-initial">
              <select
                :value="activeDashboardId"
                @change="onSelectDashboard(Number($event.target.value))"
                class="w-full appearance-none bg-on-elevated border border-on-border rounded-lg pl-3 pr-8 py-1.5 text-sm font-semibold text-on-text focus:outline-none focus:border-on-primary cursor-pointer truncate"
                aria-label="Select dashboard"
              >
                <option
                  v-for="d in dashboards"
                  :key="d.id"
                  :value="d.id"
                  class="bg-on-surface text-on-text"
                >
                  {{ d.name }}{{ d.is_default ? ' (Default)' : '' }}{{ d.is_primary ? ' ★' : '' }}
                </option>
              </select>
              <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-on-muted absolute right-2.5 top-1/2 -translate-y-1/2 pointer-events-none" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
              </svg>
            </div>

            <!-- Status Badges -->
            <span
              v-if="activeDashboard?.is_default && !activeDashboard?.can_edit"
              class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-on-elevated border border-on-border text-on-muted"
              title="Prepared by Sudo Administrator. Create your own dashboard to customize widgets."
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
              </svg>
              Admin Default · Read-Only
            </span>

            <span
              v-else-if="activeDashboard?.is_default && activeDashboard?.can_edit"
              class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-on-primary/15 border border-on-primary/35 text-on-primary-text"
              title="Changes saved here are shown by default to all users on login."
            >
              Shared Default (Sudo)
            </span>

            <span
              v-if="activeDashboard?.is_primary"
              class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-on-accent/15 border border-on-accent/40 text-on-accent-text"
              title="This dashboard loads automatically when you log in."
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-3 w-3 fill-current" viewBox="0 0 20 20">
                <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
              </svg>
              Primary
            </span>

            <span
              v-if="canEditActive && widgets.length > 0"
              class="hidden xl:inline-flex items-center gap-1.5 text-xs text-on-subtle pl-1"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-on-muted" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 8V4m0 0h4M4 4l5 5m11-1V4m0 0h-4m4 0l-5 5M4 16v4m0 0h4m-4 0l5-5m11 5l-5-5m5 5v-4m0 4h-4" />
              </svg>
              Drag header to move &middot; Drag corner to resize
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-2 shrink-0">
            <button
              v-if="activeDashboard && !activeDashboard.is_primary"
              type="button"
              @click="setPrimary(activeDashboard.id)"
              :disabled="isSavingPrimary"
              class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-bold bg-on-elevated hover:bg-on-hover border border-on-border text-on-text transition cursor-pointer disabled:opacity-50"
              title="Load this dashboard automatically whenever you log in"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-on-accent-text" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11.049 2.927c.3-.921 1.603-.921 1.902 0l1.519 4.674a1 1 0 00.95.69h4.915c.969 0 1.371 1.24.588 1.81l-3.976 2.888a1 1 0 00-.363 1.118l1.518 4.674c.3.921-.755 1.688-1.538 1.118l-3.976-2.888a1 1 0 00-1.176 0l-3.976 2.888c-.783.57-1.838-.197-1.538-1.118l1.518-4.674a1 1 0 00-.363-1.118l-3.976-2.888c-.784-.57-.38-1.81.588-1.81h4.914a1 1 0 00.951-.69l1.519-4.674z" />
              </svg>
              Set Primary
            </button>

            <button
              type="button"
              @click="openCreateModal(false)"
              class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-bold bg-on-primary/15 hover:bg-on-primary/25 border border-on-primary/35 text-on-primary-text transition cursor-pointer"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M12 4v16m8-8H4" />
              </svg>
              New Dashboard
            </button>

            <button
              v-if="activeDashboard && !activeDashboard.is_default && activeDashboard.can_edit"
              type="button"
              @click="openRenameModal"
              class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-bold bg-on-elevated hover:bg-on-hover border border-on-border text-on-muted hover:text-on-text transition cursor-pointer"
              title="Rename this dashboard"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
              </svg>
              Rename
            </button>

            <button
              v-if="activeDashboard && activeDashboard.can_delete"
              type="button"
              @click="confirmDeleteDashboard"
              class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-bold bg-red-500/10 hover:bg-red-500/20 border border-red-500/25 text-red-500 transition cursor-pointer"
              title="Delete this custom dashboard"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
              </svg>
              Delete
            </button>
          </div>
        </div>

        <!-- UNIFIED DYNAMIC DRAG & RESIZE DASHBOARD CANVAS (Hardware + Throughput Graphs) -->
        <div
          v-if="(monitoredInterfaces.length > 0 || healthList.length > 0) && widgets.length > 0"
          :class="['opennetwork-grid -mx-4', !canEditActive ? 'opennetwork-grid--readonly' : '']"
        >
          <GridLayout
            ref="gridLayoutRef"
            :key="`grid-${activeDashboardId}-${gridMountKey}`"
            v-model:layout="widgets"
            :col-num="12"
            :row-height="36"
            :margin="[16, 16]"
            :is-draggable="canEditActive"
            :is-resizable="canEditActive"
            :vertical-compact="true"
            :use-css-transforms="true"
            :responsive="true"
            :breakpoints="{ lg: 1200, md: 900, sm: 640, xs: 480, xxs: 0 }"
            :cols="{ lg: 12, md: 12, sm: 6, xs: 4, xxs: 2 }"
            @breakpoint-changed="onBreakpointChanged"
          >
            <GridItem
              v-for="(widget, index) in widgets"
              :key="widget.i"
              :x="widget.x"
              :y="widget.y"
              :w="widget.w"
              :h="widget.h"
              :i="widget.i"
              :min-w="widget.minW || 3"
              :min-h="widget.minH || (widget.type === 'health' ? 4 : 8)"
              :max-w="12"
              drag-allow-from=".widget-drag-handle"
              drag-ignore-from="select, button, input, option, a"
              @moved="onWidgetMovedOrResized"
              @resized="onWidgetMovedOrResized"
            >
              <HardwareWidget
                v-if="widget.type === 'health'"
                :healthList="healthList"
                :widgetId="widget.id"
                :widgetConfig="widget"
                :canDelete="canEditActive"
                :readOnly="!canEditActive"
                :isFullWidth="widget.w >= 12"
                @remove="removeWidget(index)"
                @toggle-expand="toggleWidgetExpand(index)"
                @update-widget-config="updateWidgetConfig(index, $event)"
                @open-history="historyHost = $event"
                @refresh-health="fetchHealth"
              />
              <GraphWidget
                v-else
                :monitoredInterfaces="monitoredInterfaces"
                :widgetId="widget.id"
                :widgetConfig="widget"
                :canDelete="canEditActive"
                :readOnly="!canEditActive"
                :isFullWidth="widget.w >= 12"
                @remove="removeWidget(index)"
                @toggle-expand="toggleWidgetExpand(index)"
                @update-widget-config="updateWidgetConfig(index, $event)"
              />
            </GridItem>
          </GridLayout>
        </div>

        <!-- EMPTY DASHBOARD STATE -->
        <div
          v-else-if="(monitoredInterfaces.length > 0 || healthList.length > 0) && widgets.length === 0"
          class="text-center text-on-muted mt-12 flex flex-col items-center justify-center min-h-[260px] border border-dashed border-on-border rounded-2xl bg-on-surface p-8"
        >
          <svg xmlns="http://www.w3.org/2000/svg" class="h-12 w-12 mb-3 text-on-primary-text/60" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
          </svg>
          <p class="text-lg font-bold text-on-text">No widgets on "{{ activeDashboard?.name || 'Dashboard' }}" yet.</p>
          <p v-if="canEditActive" class="text-sm text-on-muted mt-1">
            Add resizable hardware cards or bandwidth throughput graphs to build your view.
          </p>
          <p v-else class="text-sm text-on-muted mt-1 max-w-md">
            The Sudo Administrator hasn't added widgets to the Default Dashboard yet. You can create your own custom dashboard right now.
          </p>
          <div v-if="canEditActive" class="mt-4 flex flex-wrap items-center justify-center gap-2.5">
            <button
              v-if="healthList.length > 0"
              type="button"
              @click="addHealthWidget"
              class="px-4 py-2 rounded-lg bg-on-secondary/15 hover:bg-on-secondary/25 border border-on-secondary/40 text-on-secondary-text text-sm font-bold transition cursor-pointer"
            >
              + Add Hardware Card
            </button>
            <button
              v-if="monitoredInterfaces.length > 0"
              type="button"
              @click="addWidget"
              class="px-4 py-2 rounded-lg bg-on-accent text-on-accent-fg text-sm font-bold hover:opacity-90 transition cursor-pointer"
            >
              + Add Bandwidth Graph
            </button>
          </div>
          <button
            v-else
            type="button"
            @click="openCreateModal(false)"
            class="mt-4 px-4 py-2 rounded-lg bg-on-primary text-on-primary-fg text-sm font-bold hover:opacity-90 transition cursor-pointer"
          >
            + Create My Dashboard
          </button>
        </div>

        <!-- NO MONITORED HOSTS / INTERFACES EMPTY STATE -->
        <div v-else class="text-center text-on-muted mt-20 flex flex-col items-center justify-center min-h-[300px] border border-dashed border-on-border rounded-2xl bg-on-surface p-8">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-16 w-16 mb-4 text-on-primary-text/60 animate-pulse" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2m-2-4h.01M17 16h.01" />
          </svg>
          <p class="text-xl font-bold text-on-text">No active monitored hosts or interfaces found.</p>
          <p class="text-base text-on-muted mt-1">Add hosts and enable interface monitoring in <router-link to="/bandwidth/settings" class="text-on-primary-text font-semibold hover:underline">Bandwidth → Settings</router-link>.</p>
        </div>
      </div>
    </main>

    <!-- HARDWARE HEALTH TRENDS MODAL (Teleported to body) -->
    <HostHealthHistoryModal :host="historyHost" @close="historyHost = null" />

    <!-- CREATE DASHBOARD MODAL -->
    <AppModal
      :open="isCreateModalOpen"
      title="Create Custom Dashboard"
      subtitle="Build and save your own bandwidth &amp; hardware view without changing the admin default."
      size="md"
      @close="isCreateModalOpen = false"
    >
      <form id="create-dashboard-form" @submit.prevent="submitCreateDashboard" class="space-y-4">
        <div>
          <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1.5">Dashboard Name</label>
          <input
            v-model="createForm.name"
            type="text"
            required
            maxlength="80"
            placeholder="e.g. Core WAN Links, Branch Routers"
            class="w-full bg-on-input border border-on-border rounded-lg px-3.5 py-2.5 text-sm text-on-text focus:outline-none focus:border-on-primary"
          />
        </div>

        <label class="flex items-start gap-2.5 p-3 rounded-xl bg-on-elevated border border-on-border-subtle cursor-pointer">
          <input
            v-model="createForm.cloneCurrent"
            type="checkbox"
            class="mt-0.5 rounded accent-on-primary cursor-pointer"
          />
          <span class="text-sm">
            <span class="font-semibold text-on-text block">Copy current widgets &amp; layout</span>
            <span class="text-xs text-on-muted">Start from the graphs, hardware cards, and sizes currently shown on screen instead of a blank canvas.</span>
          </span>
        </label>

        <label class="flex items-start gap-2.5 p-3 rounded-xl bg-on-elevated border border-on-border-subtle cursor-pointer">
          <input
            v-model="createForm.setPrimary"
            type="checkbox"
            class="mt-0.5 rounded accent-on-primary cursor-pointer"
          />
          <span class="text-sm">
            <span class="font-semibold text-on-text block">Set as my primary dashboard</span>
            <span class="text-xs text-on-muted">Automatically open this dashboard whenever you log in.</span>
          </span>
        </label>
      </form>

      <template #footer>
        <div class="flex justify-end gap-2.5">
          <button
            type="button"
            @click="isCreateModalOpen = false"
            class="px-4 py-2 rounded-lg text-sm font-semibold bg-on-elevated hover:bg-on-hover border border-on-border text-on-muted hover:text-on-text transition cursor-pointer"
          >
            Cancel
          </button>
          <button
            type="submit"
            form="create-dashboard-form"
            :disabled="isSubmittingModal"
            class="px-4 py-2 rounded-lg text-sm font-bold bg-on-primary text-on-primary-fg hover:opacity-90 transition cursor-pointer disabled:opacity-50"
          >
            {{ isSubmittingModal ? 'Creating...' : 'Create Dashboard' }}
          </button>
        </div>
      </template>
    </AppModal>

    <!-- RENAME DASHBOARD MODAL -->
    <AppModal
      :open="isRenameModalOpen"
      title="Rename Dashboard"
      subtitle="Update the name of your personal dashboard."
      size="md"
      @close="isRenameModalOpen = false"
    >
      <form id="rename-dashboard-form" @submit.prevent="submitRenameDashboard" class="space-y-4">
        <div>
          <label class="block text-xs font-bold uppercase tracking-wider text-on-muted mb-1.5">New Name</label>
          <input
            v-model="renameFormName"
            type="text"
            required
            maxlength="80"
            class="w-full bg-on-input border border-on-border rounded-lg px-3.5 py-2.5 text-sm text-on-text focus:outline-none focus:border-on-primary"
          />
        </div>
      </form>

      <template #footer>
        <div class="flex justify-end gap-2.5">
          <button
            type="button"
            @click="isRenameModalOpen = false"
            class="px-4 py-2 rounded-lg text-sm font-semibold bg-on-elevated hover:bg-on-hover border border-on-border text-on-muted hover:text-on-text transition cursor-pointer"
          >
            Cancel
          </button>
          <button
            type="submit"
            form="rename-dashboard-form"
            :disabled="isSubmittingModal"
            class="px-4 py-2 rounded-lg text-sm font-bold bg-on-primary text-on-primary-fg hover:opacity-90 transition cursor-pointer disabled:opacity-50"
          >
            {{ isSubmittingModal ? 'Saving...' : 'Save Name' }}
          </button>
        </div>
      </template>
    </AppModal>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { GridLayout, GridItem } from 'grid-layout-plus'
import GraphWidget from './GraphWidget.vue'
import HardwareWidget from './HardwareWidget.vue'
import HostHealthHistoryModal from '../components/HostHealthHistoryModal.vue'
import AppModal from '../components/AppModal.vue'
import { useDialog } from '../composables/useDialog'

const dialog = useDialog()

const GRID_COLS = 12
const DEFAULT_GRAPH_W = 6
const DEFAULT_GRAPH_H = 11
const MIN_GRAPH_W = 3
const MIN_GRAPH_H = 8

const DEFAULT_HEALTH_W = 4
const DEFAULT_HEALTH_H = 6
const MIN_HEALTH_W = 3
const MIN_HEALTH_H = 4

// --- MULTI-DASHBOARD STATE ---
const dashboards = ref([])
const activeDashboardId = ref(null)
const gridLayoutRef = ref(null)
const gridMountKey = ref(0)
const currentBreakpoint = ref('lg')
const isSavingPrimary = ref(false)
const isSubmittingModal = ref(false)
const historyHost = ref(null)

const activeDashboard = computed(() =>
  dashboards.value.find(d => d.id === activeDashboardId.value) || null
)
const canEditActive = computed(() => Boolean(activeDashboard.value?.can_edit))

// --- DYNAMIC GRID WIDGET STATE ---
const widgets = ref([])
let suppressAutoSave = true
let saveTimeout = null
let pendingSaveTarget = null

const clamp = (val, min, max) => Math.max(min, Math.min(max, val))

const makeDefaultHealthWidgets = (hosts) => {
  if (!Array.isArray(hosts) || hosts.length === 0) return []
  const count = hosts.length
  const w = count === 1 ? 6 : count === 2 ? 6 : count === 3 ? 4 : 3
  const h = DEFAULT_HEALTH_H
  let cx = 0
  let cy = 0
  return hosts.map((host, idx) => {
    if (cx + w > GRID_COLS) {
      cx = 0
      cy += h
    }
    const id = `hw-${host.host_id}-${idx}`
    const item = {
      i: id,
      id,
      type: 'health',
      hostId: host.host_id,
      x: cx,
      y: cy,
      w,
      h,
      minW: MIN_HEALTH_W,
      minH: MIN_HEALTH_H,
      maxW: GRID_COLS
    }
    cx += w
    return item
  })
}

// Normalize saved widgets (migrating legacy layouts & upgrading pre-v3 dashboards to include hardware cards)
const normalizeWidgets = (parsed, availableHealth) => {
  const rawWidgets = Array.isArray(parsed?.widgets) ? parsed.widgets : []
  const layoutVersion = Number(parsed?.layout_version || 0)
  const legacyCols = clamp(Number(parsed?.grid_cols) || 2, 1, 4)
  const fallbackGraphW = clamp(Math.floor(GRID_COLS / legacyCols), MIN_GRAPH_W, GRID_COLS)

  let cursorX = 0
  let cursorY = 0
  let rowMaxH = 0

  const normalized = rawWidgets.map((raw, idx) => {
    const type = raw.type === 'health' ? 'health' : 'graph'
    const minW = type === 'health' ? MIN_HEALTH_W : MIN_GRAPH_W
    const minH = type === 'health' ? MIN_HEALTH_H : MIN_GRAPH_H
    const defaultH = type === 'health' ? DEFAULT_HEALTH_H : DEFAULT_GRAPH_H
    const id = raw.id ?? (Date.now() + idx)

    const hasCoords =
      Number.isFinite(Number(raw.x)) &&
      Number.isFinite(Number(raw.y)) &&
      Number.isFinite(Number(raw.w)) &&
      Number.isFinite(Number(raw.h)) &&
      Number(raw.w) > 0 &&
      Number(raw.h) > 0

    let x, y, w, h
    if (hasCoords) {
      w = clamp(Math.round(Number(raw.w)), minW, GRID_COLS)
      h = Math.max(minH, Math.round(Number(raw.h)))
      x = clamp(Math.round(Number(raw.x)), 0, GRID_COLS - w)
      y = Math.max(0, Math.round(Number(raw.y)))
    } else {
      w = raw.isExpanded ? GRID_COLS : (type === 'health' ? DEFAULT_HEALTH_W : fallbackGraphW)
      h = defaultH
      if (cursorX + w > GRID_COLS) {
        cursorX = 0
        cursorY += rowMaxH
        rowMaxH = 0
      }
      x = cursorX
      y = cursorY
      cursorX += w
      rowMaxH = Math.max(rowMaxH, h)
    }

    if (type === 'health') {
      return {
        i: String(id),
        id,
        type: 'health',
        hostId: raw.hostId ?? null,
        x,
        y,
        w,
        h,
        minW,
        minH,
        maxW: GRID_COLS,
        prevW: Number.isFinite(Number(raw.prevW)) ? Number(raw.prevW) : undefined
      }
    }

    return {
      i: String(id),
      id,
      type: 'graph',
      x,
      y,
      w,
      h,
      minW,
      minH,
      maxW: GRID_COLS,
      prevW: Number.isFinite(Number(raw.prevW)) ? Number(raw.prevW) : undefined,
      portId: raw.portId ?? null,
      duration: raw.duration || 'live',
      refreshIntervalSec: raw.refreshIntervalSec !== undefined ? Number(raw.refreshIntervalSec) : (raw.duration === 'live' ? 5 : 60),
      startDateTime: raw.startDateTime || '',
      endDateTime: raw.endDateTime || ''
    }
  })

  // Upgrade pre-v3 dashboards automatically by placing existing SNMP hosts as top-row hardware cards
  const hasAnyHealth = normalized.some(w => w.type === 'health')
  if (layoutVersion < 3 && !hasAnyHealth && Array.isArray(availableHealth) && availableHealth.length > 0) {
    const hwCards = makeDefaultHealthWidgets(availableHealth)
    let hwBottom = 0
    for (const hw of hwCards) {
      hwBottom = Math.max(hwBottom, hw.y + hw.h)
    }
    const shiftedGraphs = normalized.map(w => ({ ...w, y: w.y + hwBottom }))
    return [...hwCards, ...shiftedGraphs]
  }

  return normalized
}

const findNextSlot = (w, h) => {
  if (widgets.value.length === 0) return { x: 0, y: 0 }

  let maxBottom = 0
  for (const item of widgets.value) {
    maxBottom = Math.max(maxBottom, (item.y || 0) + (item.h || h))
  }

  const last = widgets.value[widgets.value.length - 1]
  if (last && (last.x + last.w + w) <= GRID_COLS) {
    const candidateX = last.x + last.w
    const candidateY = last.y
    const overlaps = widgets.value.some(it =>
      candidateX < it.x + it.w &&
      candidateX + w > it.x &&
      candidateY < it.y + it.h &&
      candidateY + h > it.y
    )
    if (!overlaps) {
      return { x: candidateX, y: candidateY }
    }
  }

  return { x: 0, y: maxBottom }
}

const addWidget = () => {
  if (!canEditActive.value) return
  const id = Date.now() + Math.floor(Math.random() * 1000)
  const slot = findNextSlot(DEFAULT_GRAPH_W, DEFAULT_GRAPH_H)
  widgets.value = [
    ...widgets.value,
    {
      i: String(id),
      id,
      type: 'graph',
      x: slot.x,
      y: slot.y,
      w: DEFAULT_GRAPH_W,
      h: DEFAULT_GRAPH_H,
      minW: MIN_GRAPH_W,
      minH: MIN_GRAPH_H,
      maxW: GRID_COLS,
      portId: null,
      duration: 'live',
      refreshIntervalSec: 5,
      startDateTime: '',
      endDateTime: ''
    }
  ]
  scheduleAutoSave()
}

const addHealthWidget = () => {
  if (!canEditActive.value || healthList.value.length === 0) return
  // Prefer the first SNMP host not already represented on this dashboard
  const usedHostIds = new Set(widgets.value.filter(w => w.type === 'health').map(w => w.hostId))
  const nextHost = healthList.value.find(h => !usedHostIds.has(h.host_id)) || healthList.value[0]
  const id = `hw-${Date.now()}-${Math.floor(Math.random() * 1000)}`
  const slot = findNextSlot(DEFAULT_HEALTH_W, DEFAULT_HEALTH_H)
  widgets.value = [
    ...widgets.value,
    {
      i: id,
      id,
      type: 'health',
      hostId: nextHost ? nextHost.host_id : null,
      x: slot.x,
      y: slot.y,
      w: DEFAULT_HEALTH_W,
      h: DEFAULT_HEALTH_H,
      minW: MIN_HEALTH_W,
      minH: MIN_HEALTH_H,
      maxW: GRID_COLS
    }
  ]
  scheduleAutoSave()
}

const removeWidget = (index) => {
  if (!canEditActive.value) return
  widgets.value = widgets.value.filter((_, idx) => idx !== index)
  scheduleAutoSave()
}

const toggleWidgetExpand = (index) => {
  if (!canEditActive.value) return
  const target = widgets.value[index]
  if (!target) return
  const minW = target.type === 'health' ? MIN_HEALTH_W : MIN_GRAPH_W
  const fallbackW = target.type === 'health' ? DEFAULT_HEALTH_W : DEFAULT_GRAPH_W

  if (target.w >= GRID_COLS) {
    const restoredW = clamp(target.prevW || fallbackW, minW, GRID_COLS - 1)
    target.w = restoredW
    target.x = clamp(target.x, 0, GRID_COLS - restoredW)
  } else {
    target.prevW = target.w
    target.x = 0
    target.w = GRID_COLS
  }
  nextTick(() => {
    gridLayoutRef.value?.layoutUpdate?.()
    scheduleAutoSave()
    setTimeout(() => window.dispatchEvent(new Event('resize')), 120)
  })
}

const updateWidgetConfig = (index, newConfig) => {
  if (!canEditActive.value) return
  const target = widgets.value[index]
  if (!target) return
  Object.assign(target, newConfig)
  scheduleAutoSave()
}

const onBreakpointChanged = (newBreakpoint) => {
  currentBreakpoint.value = newBreakpoint
}

const onWidgetMovedOrResized = () => {
  if (!canEditActive.value) return
  setTimeout(() => window.dispatchEvent(new Event('resize')), 80)
  if (currentBreakpoint.value === 'lg' || currentBreakpoint.value === 'md') {
    scheduleAutoSave()
  }
}

const serializeCurrentConfig = () => JSON.stringify({
  layout_version: 3,
  widgets: widgets.value.map(w => {
    if (w.type === 'health') {
      return {
        id: w.id,
        type: 'health',
        hostId: w.hostId,
        x: w.x,
        y: w.y,
        w: w.w,
        h: w.h,
        prevW: w.prevW
      }
    }
    return {
      id: w.id,
      type: 'graph',
      x: w.x,
      y: w.y,
      w: w.w,
      h: w.h,
      prevW: w.prevW,
      portId: w.portId,
      duration: w.duration,
      refreshIntervalSec: w.refreshIntervalSec,
      startDateTime: w.startDateTime,
      endDateTime: w.endDateTime
    }
  })
})

const applyDashboardState = async (dash) => {
  suppressAutoSave = true
  activeDashboardId.value = dash ? dash.id : null

  let parsed = {}
  if (dash && dash.config) {
    try {
      parsed = JSON.parse(dash.config) || {}
    } catch {
      parsed = {}
    }
  }

  let normalized = normalizeWidgets(parsed, healthList.value)

  // Only auto-seed a starter graph on completely uninitialized legacy dashboards (layout_version < 3)
  if (normalized.length === 0 && dash?.can_edit && Number(parsed?.layout_version || 0) < 3) {
    const id = Date.now()
    normalized = [{
      i: String(id),
      id,
      type: 'graph',
      x: 0,
      y: 0,
      w: DEFAULT_GRAPH_W,
      h: DEFAULT_GRAPH_H,
      minW: MIN_GRAPH_W,
      minH: MIN_GRAPH_H,
      maxW: GRID_COLS,
      portId: null,
      duration: 'live',
      refreshIntervalSec: 5,
      startDateTime: '',
      endDateTime: ''
    }]
  }

  widgets.value = normalized
  gridMountKey.value++

  await nextTick()
  suppressAutoSave = false
}

const authHeaders = () => ({
  'Authorization': `Bearer ${localStorage.getItem('opennetwork_token') || ''}`,
  'Content-Type': 'application/json'
})

const persistDashboardConfig = async (dashId, configJson) => {
  if (!dashId) return
  try {
    const res = await fetch(`/api/dashboards/${dashId}`, {
      method: 'PUT',
      headers: authHeaders(),
      body: JSON.stringify({ config: configJson })
    })
    if (res.ok) {
      const updated = await res.json()
      const idx = dashboards.value.findIndex(d => d.id === dashId)
      if (idx !== -1) {
        dashboards.value[idx] = { ...dashboards.value[idx], ...updated }
      }
    }
  } catch (e) {
    console.error('Failed to save dashboard config', e)
  }
}

const flushPendingSave = async () => {
  if (saveTimeout) {
    clearTimeout(saveTimeout)
    saveTimeout = null
  }
  if (pendingSaveTarget) {
    const { id, config } = pendingSaveTarget
    pendingSaveTarget = null
    await persistDashboardConfig(id, config)
  }
}

const scheduleAutoSave = () => {
  if (suppressAutoSave || !canEditActive.value || !activeDashboardId.value) return
  const targetId = activeDashboardId.value
  const payload = serializeCurrentConfig()

  const idx = dashboards.value.findIndex(d => d.id === targetId)
  if (idx !== -1) {
    dashboards.value[idx] = { ...dashboards.value[idx], config: payload }
  }

  pendingSaveTarget = { id: targetId, config: payload }
  clearTimeout(saveTimeout)
  saveTimeout = setTimeout(() => {
    flushPendingSave()
  }, 700)
}

// --- LOAD DASHBOARDS ---
const fetchDashboards = async () => {
  try {
    const res = await fetch('/api/dashboards', {
      headers: { 'Authorization': `Bearer ${localStorage.getItem('opennetwork_token') || ''}` }
    })
    if (!res.ok) throw new Error('Failed to fetch dashboards')
    const data = await res.json()
    dashboards.value = Array.isArray(data.dashboards) ? data.dashboards : []

    const targetId = data.primary_dashboard_id || data.default_dashboard_id
    const initial = dashboards.value.find(d => d.id === targetId) || dashboards.value[0] || null
    await applyDashboardState(initial)
  } catch (e) {
    console.error('Failed to load dashboards', e)
    dialog.toast.error('Dashboard error', 'Could not load dashboard list.')
  }
}

const onSelectDashboard = async (id) => {
  if (id === activeDashboardId.value) return
  await flushPendingSave()
  const target = dashboards.value.find(d => d.id === id)
  if (target) {
    await applyDashboardState(target)
  }
}

// --- SET PRIMARY ---
const setPrimary = async (id) => {
  if (!id || isSavingPrimary.value) return
  isSavingPrimary.value = true
  try {
    const res = await fetch(`/api/dashboards/${id}/primary`, {
      method: 'POST',
      headers: authHeaders()
    })
    if (!res.ok) {
      const err = await res.json().catch(() => ({}))
      throw new Error(err.error || 'Failed to update primary dashboard')
    }
    dashboards.value = dashboards.value.map(d => ({
      ...d,
      is_primary: d.id === id
    }))
    const picked = dashboards.value.find(d => d.id === id)
    dialog.toast.success('Primary dashboard saved', `"${picked?.name || 'Dashboard'}" will load automatically on login.`)
  } catch (e) {
    dialog.toast.error('Failed to set primary', e.message)
  } finally {
    isSavingPrimary.value = false
  }
}

// --- CREATE DASHBOARD MODAL ---
const isCreateModalOpen = ref(false)
const createForm = ref({
  name: '',
  cloneCurrent: true,
  setPrimary: true
})

const openCreateModal = (cloneCurrent = false) => {
  createForm.value = {
    name: '',
    cloneCurrent: cloneCurrent || widgets.value.length > 0,
    setPrimary: true
  }
  isCreateModalOpen.value = true
}

const submitCreateDashboard = async () => {
  const name = createForm.value.name.trim()
  if (!name) return
  await flushPendingSave()

  const initialConfig = createForm.value.cloneCurrent
    ? serializeCurrentConfig()
    : JSON.stringify({ layout_version: 3, widgets: [] })

  isSubmittingModal.value = true
  try {
    const res = await fetch('/api/dashboards', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify({
        name,
        config: initialConfig,
        set_primary: createForm.value.setPrimary
      })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(data.error || 'Could not create dashboard')

    if (data.is_primary) {
      dashboards.value = dashboards.value.map(d => ({ ...d, is_primary: false }))
    }
    dashboards.value.push(data)
    isCreateModalOpen.value = false
    await applyDashboardState(data)
    dialog.toast.success('Dashboard created', `Switched to "${data.name}".`)
  } catch (e) {
    dialog.toast.error('Create failed', e.message)
  } finally {
    isSubmittingModal.value = false
  }
}

// --- RENAME DASHBOARD MODAL ---
const isRenameModalOpen = ref(false)
const renameFormName = ref('')

const openRenameModal = () => {
  if (!activeDashboard.value || activeDashboard.value.is_default) return
  renameFormName.value = activeDashboard.value.name
  isRenameModalOpen.value = true
}

const submitRenameDashboard = async () => {
  const dash = activeDashboard.value
  const name = renameFormName.value.trim()
  if (!dash || !name) return

  isSubmittingModal.value = true
  try {
    const res = await fetch(`/api/dashboards/${dash.id}`, {
      method: 'PUT',
      headers: authHeaders(),
      body: JSON.stringify({ name })
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(data.error || 'Could not rename dashboard')

    const idx = dashboards.value.findIndex(d => d.id === dash.id)
    if (idx !== -1) {
      dashboards.value[idx] = { ...dashboards.value[idx], ...data }
    }
    isRenameModalOpen.value = false
    dialog.toast.success('Dashboard renamed', `Renamed to "${data.name}".`)
  } catch (e) {
    dialog.toast.error('Rename failed', e.message)
  } finally {
    isSubmittingModal.value = false
  }
}

// --- DELETE DASHBOARD ---
const confirmDeleteDashboard = async () => {
  const dash = activeDashboard.value
  if (!dash || !dash.can_delete) return

  const ok = await dialog.confirm({
    title: 'Delete Dashboard',
    message: `Delete "${dash.name}"? This cannot be undone.${dash.is_primary ? ' Your primary dashboard will revert to the Default Dashboard.' : ''}`,
    confirmText: 'Delete Dashboard',
    variant: 'danger'
  })
  if (!ok) return

  if (pendingSaveTarget?.id === dash.id) {
    clearTimeout(saveTimeout)
    saveTimeout = null
    pendingSaveTarget = null
  }

  try {
    const res = await fetch(`/api/dashboards/${dash.id}`, {
      method: 'DELETE',
      headers: authHeaders()
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(data.error || 'Could not delete dashboard')

    dashboards.value = dashboards.value
      .filter(d => d.id !== dash.id)
      .map(d => ({
        ...d,
        is_primary: d.id === data.primary_dashboard_id
      }))

    const fallback = dashboards.value.find(d => d.id === data.primary_dashboard_id) || dashboards.value[0] || null
    await applyDashboardState(fallback)
    dialog.toast.success('Dashboard deleted', `"${dash.name}" has been removed.`)
  } catch (e) {
    dialog.toast.error('Delete failed', e.message)
  }
}

// --- DASHBOARD DATA STATE (Hosts, Interfaces, Hardware Health) ---
const hosts = ref([])
const interfaces = ref([])
const healthList = ref([])

const discoveredCount = computed(() => Array.isArray(interfaces.value) ? interfaces.value.length : 0)
const monitoredCount = computed(() => Array.isArray(interfaces.value) ? interfaces.value.filter(i => i.monitoring).length : 0)
const monitoredInterfaces = computed(() => Array.isArray(interfaces.value) ? interfaces.value.filter(i => i.monitoring) : [])

let interfacePollInterval = null
let healthPollInterval = null

const fetchHealth = async () => {
  try {
    const token = localStorage.getItem('opennetwork_token') || ''
    const res = await fetch('/api/hosts/health', {
      headers: { 'Authorization': `Bearer ${token}` }
    })
    if (!res.ok) return
    const data = await res.json()
    if (Array.isArray(data)) {
      healthList.value = data
    }
  } catch (error) {
    console.error('Failed fetching host health:', error)
  }
}

const fetchHosts = async () => {
  try {
    const token = localStorage.getItem('opennetwork_token') || ''
    const response = await fetch('/api/hosts', {
      headers: { 'Authorization': `Bearer ${token}` }
    })
    const data = await response.json()
    if (Array.isArray(data) && data.length > 0) {
      hosts.value = data
      await fetchInterfaces()
    }
  } catch (error) {
    console.error('Failed to fetch hosts:', error)
  }
}

const fetchInterfaces = async () => {
  if (!hosts.value || hosts.value.length === 0) return

  try {
    const token = localStorage.getItem('opennetwork_token') || ''
    const promises = hosts.value.map(async (host) => {
      const response = await fetch(`/api/interfaces?host_id=${host.id}`, {
        headers: { 'Authorization': `Bearer ${token}` }
      })
      const data = await response.json()
      if (Array.isArray(data)) {
        return data.map(iface => ({ ...iface, hostName: host.name }))
      }
      return []
    })

    const results = await Promise.all(promises)
    interfaces.value = results.flat()
  } catch (error) {
    console.error('Failed to fetch interfaces:', error)
    interfaces.value = []
  }
}

onMounted(async () => {
  // Load hardware health before hydrating dashboards so pre-v3 dashboards cleanly include existing hosts
  await Promise.all([fetchHealth(), fetchHosts()])
  await fetchDashboards()
  interfacePollInterval = setInterval(fetchInterfaces, 60000)
  healthPollInterval = setInterval(fetchHealth, 30000)
})

onUnmounted(() => {
  flushPendingSave()
  if (interfacePollInterval) clearInterval(interfacePollInterval)
  if (healthPollInterval) clearInterval(healthPollInterval)
})
</script>

<style>
.opennetwork-grid {
  --vgl-placeholder-bg: var(--theme-primary);
  --vgl-placeholder-opacity: 0.16;
  --vgl-resizer-border-color: var(--theme-primary);
  --vgl-resizer-border-width: 2.5px;
  --vgl-resizer-size: 12px;
}

.opennetwork-grid .vgl-item--placeholder {
  border-radius: 1rem;
  border: 2px dashed var(--theme-primary);
}

.opennetwork-grid .vgl-item--dragging,
.opennetwork-grid .vgl-item--resizing {
  z-index: 30 !important;
}

.opennetwork-grid .vgl-item--dragging > div,
.opennetwork-grid .vgl-item--resizing > div {
  box-shadow: 0 20px 35px -10px rgba(0, 0, 0, 0.35), 0 0 0 2px var(--theme-primary);
}

.opennetwork-grid .vgl-item__resizer {
  right: 8px;
  bottom: 8px;
  z-index: 25;
  opacity: 0.55;
  transition: opacity 0.15s ease, transform 0.15s ease;
}

.opennetwork-grid .vgl-item:hover .vgl-item__resizer,
.opennetwork-grid .vgl-item--resizing .vgl-item__resizer {
  opacity: 1;
  transform: scale(1.1);
}

.opennetwork-grid--readonly .vgl-item__resizer {
  display: none !important;
}
</style>
