<template>
  <main class="flex-1 p-6">
    <div class="max-w-7xl mx-auto">
      
      <div class="mb-8 flex justify-between items-center border-b border-on-border pb-6">
        <div>
          <div class="flex items-center gap-2.5">
            <h2 class="text-2xl font-bold text-on-text">{{ scope === 'general' ? 'General Settings' : 'Bandwidth Settings' }}</h2>
            <span v-if="scope === 'general'" class="text-xs font-mono font-bold px-2 py-0.5 rounded-full bg-on-primary/15 text-on-primary-text border border-on-primary/30">
              v{{ appVersion }}
            </span>
          </div>
          <p class="text-on-muted mt-1 text-base">
            {{ scope === 'general'
              ? 'Notification channels, data retention and user access shared by all tools.'
              : 'Manage SNMP hosts, monitored interfaces and traffic alert rules.' }}
          </p>
        </div>
        
        <button v-if="activeTab === 'hosts' && currentUserRole !== 'guest'" @click="openNewHostModal" class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold hover:opacity-90 transition text-sm shadow-sm cursor-pointer">
          + Add New Host
        </button>
        <button v-if="activeTab === 'alerts' && currentUserRole !== 'guest'" @click="openNewAlertModal" class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg font-bold hover:opacity-90 transition text-sm shadow-sm cursor-pointer">
          + Add New Rule
        </button>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-12 gap-8">
        
        <div class="lg:col-span-3 space-y-2">
          <h3 class="text-sm font-bold uppercase text-on-subtle tracking-wider px-3 mb-4">Configuration Menu</h3>
          
          <button v-if="scope === 'bandwidth'" @click="activeTab = 'hosts'" 
                  class="w-full text-left px-4 py-3 rounded-xl font-semibold transition flex items-center gap-3 cursor-pointer"
                  :class="activeTab === 'hosts' ? 'bg-on-primary/15 text-on-primary-text border border-on-primary/35' : 'text-on-muted hover:bg-on-hover hover:text-on-text border border-transparent'">
            <span class="text-lg">🖥️</span> Host Management
          </button>

          <button v-if="scope === 'bandwidth'" @click="activeTab = 'alerts'" 
                  class="w-full text-left px-4 py-3 rounded-xl font-semibold transition flex items-center gap-3 cursor-pointer"
                  :class="activeTab === 'alerts' ? 'bg-on-secondary/15 text-on-secondary-text border border-on-secondary/35' : 'text-on-muted hover:bg-on-hover hover:text-on-text border border-transparent'">
            <span class="text-lg">🚨</span> Alert Rules
          </button>

          <button v-if="scope === 'general'" @click="activeTab = 'webhooks'" 
                  class="w-full text-left px-4 py-3 rounded-xl font-semibold transition flex items-center gap-3 cursor-pointer"
                  :class="activeTab === 'webhooks' ? 'bg-on-primary/15 text-on-primary-text border border-on-primary/35' : 'text-on-muted hover:bg-on-hover hover:text-on-text border border-transparent'">
            <span class="text-lg">🪝</span> Webhook Integration
          </button>

          <button v-if="scope === 'general'" @click="activeTab = 'database'" 
                  class="w-full text-left px-4 py-3 rounded-xl font-semibold transition flex items-center gap-3 cursor-pointer"
                  :class="activeTab === 'database' ? 'bg-on-primary/15 text-on-primary-text border border-on-primary/35' : 'text-on-muted hover:bg-on-hover hover:text-on-text border border-transparent'">
            <span class="text-lg">💾</span> Database & History
          </button>

          <button v-if="scope === 'general'" @click="activeTab = 'users'" 
                  class="w-full text-left px-4 py-3 rounded-xl font-semibold transition flex items-center gap-3 cursor-pointer"
                  :class="activeTab === 'users' ? 'bg-on-primary/15 text-on-primary-text border border-on-primary/35' : 'text-on-muted hover:bg-on-hover hover:text-on-text border border-transparent'">
            <span class="text-lg">👥</span> User Access
          </button>

          <button v-if="scope === 'general'" @click="activeTab = 'security'" 
                  class="w-full text-left px-4 py-3 rounded-xl font-semibold transition flex items-center gap-3 cursor-pointer"
                  :class="activeTab === 'security' ? 'bg-on-primary/15 text-on-primary-text border border-on-primary/35' : 'text-on-muted hover:bg-on-hover hover:text-on-text border border-transparent'">
            <span class="text-lg">🛡️</span> Security (2FA)
          </button>

          <div class="mt-4 pt-4 border-t border-on-border-subtle px-3 flex items-center justify-between text-xs text-on-subtle">
            <span class="font-semibold">opennetwork</span>
            <span class="font-mono font-bold text-on-primary-text">v{{ appVersion }}</span>
          </div>
        </div>

        <div class="lg:col-span-9">
          
          <!-- ===== TOOL 1: HOSTS DIRECTORY + POPUP MODALS ===== -->
          <div v-if="activeTab === 'hosts'" class="space-y-4 animate-fade-in">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div class="relative flex-1 min-w-[220px] max-w-md">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 absolute left-3 top-1/2 -translate-y-1/2 text-on-subtle" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-4.35-4.35M11 18a7 7 0 100-14 7 7 0 000 14z" />
                </svg>
                <input
                  v-model="hostSearch"
                  type="text"
                  placeholder="Search hosts by name, IP, or template..."
                  class="w-full bg-on-input border border-on-border rounded-lg pl-9 pr-3 py-2 text-sm text-on-text focus:border-on-primary outline-none transition placeholder:text-on-subtle"
                />
              </div>
              <span class="text-xs font-bold uppercase tracking-wider text-on-subtle">
                {{ filteredHostsList.length }} {{ filteredHostsList.length === 1 ? 'device' : 'devices' }}
              </span>
            </div>

            <div v-if="hostsList.length === 0" class="text-center py-14 px-6 border border-dashed border-on-border rounded-2xl bg-on-surface/50">
              <p class="text-base font-bold text-on-text">No SNMP hosts configured yet</p>
              <p class="text-sm text-on-muted mt-1">Click "+ Add New Host" above to register your first router, switch, or access point.</p>
            </div>

            <div v-else-if="filteredHostsList.length === 0" class="text-center py-10 px-6 border border-dashed border-on-border rounded-2xl bg-on-surface/50 text-sm text-on-subtle">
              No hosts match "{{ hostSearch }}".
            </div>

            <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div
                v-for="h in filteredHostsList"
                :key="h.id"
                class="bg-on-surface border border-on-border hover:border-on-primary/45 rounded-xl p-4 transition flex flex-col justify-between gap-3 shadow-xs"
              >
                <div>
                  <div class="flex items-start justify-between gap-2">
                    <div class="min-w-0">
                      <h4 class="font-bold text-base text-on-text truncate">{{ h.name }}</h4>
                      <p class="text-xs font-mono text-on-muted mt-0.5 truncate">
                        {{ h.ip }}<span v-if="h.snmp_port && h.snmp_port !== 161">:{{ h.snmp_port }}</span>
                      </p>
                    </div>
                    <span
                      class="text-[11px] font-bold uppercase px-2.5 py-0.5 rounded-full shrink-0"
                      :class="h.enabled ? 'bg-on-accent text-on-accent-fg' : 'bg-on-elevated text-on-subtle border border-on-border'"
                    >
                      {{ h.enabled ? 'Active' : 'Disabled' }}
                    </span>
                  </div>

                  <div class="flex flex-wrap items-center gap-1.5 mt-3">
                    <span class="text-[11px] font-semibold px-2 py-0.5 rounded bg-on-elevated text-on-muted border border-on-border-subtle">
                      {{ templateShortLabel(h.device_template) }}
                    </span>
                    <span
                      class="text-[11px] font-mono font-bold uppercase px-2 py-0.5 rounded border"
                      :class="(h.snmp_version || 'v2c') === 'v3'
                        ? 'bg-on-secondary/15 text-on-secondary-text border-on-secondary/35'
                        : 'bg-on-primary/12 text-on-primary-text border-on-primary/30'"
                    >
                      SNMP {{ (h.snmp_version || 'v2c') === 'v3' ? 'v3' : 'v2c' }}
                    </span>
                  </div>
                </div>

                <div class="flex items-center justify-end gap-2 pt-3 border-t border-on-border-subtle">
                  <button
                    type="button"
                    @click="openPortsModal(h)"
                    class="px-3 py-1.5 rounded-lg bg-on-elevated hover:bg-on-hover border border-on-border text-xs font-bold text-on-text transition cursor-pointer flex items-center gap-1.5"
                  >
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5 text-on-primary-text" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 9l3 3-3 3m5 0h3M5 20h14a2 2 0 002-2V6a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                    </svg>
                    Ports
                  </button>
                  <button
                    type="button"
                    @click="openEditHostModal(h)"
                    class="px-3 py-1.5 rounded-lg bg-on-primary/12 hover:bg-on-primary/20 border border-on-primary/35 text-xs font-bold text-on-primary-text transition cursor-pointer"
                  >
                    {{ currentUserRole === 'guest' ? 'View' : 'Edit' }}
                  </button>
                </div>
              </div>
            </div>

            <!-- HOST EDITOR POPUP MODAL -->
            <AppModal
              :open="showHostModal"
              :title="selectedHostId ? `Edit Host — ${host.name || 'Device'}` : 'Register New SNMP Host'"
              :subtitle="selectedHostId ? `${host.ip}:${host.snmp_port || 161}` : 'Configure SNMP v2c or v3 credentials and device template'"
              size="lg"
              @close="showHostModal = false"
            >
              <template #header-extra>
                <div
                  class="hidden sm:flex items-center gap-2 px-3 py-1 rounded-full border bg-on-elevated text-xs font-bold uppercase tracking-wider"
                  :class="status === 'online' ? 'border-on-accent/60 text-on-accent-text' :
                          status === 'offline' ? 'border-red-500/40 text-red-500' :
                          status === 'testing' ? 'border-on-primary/50 text-on-primary-text' :
                          'border-on-border text-on-muted'"
                >
                  <span class="relative flex h-2 w-2">
                    <span v-if="status === 'online' || status === 'testing'" class="animate-ping absolute inline-flex h-full w-full rounded-full opacity-75" :class="status === 'online' ? 'bg-on-accent' : 'bg-on-primary'"></span>
                    <span class="relative inline-flex rounded-full h-2 w-2" :class="status === 'online' ? 'bg-on-accent' : status === 'offline' ? 'bg-red-500' : status === 'testing' ? 'bg-on-primary' : 'bg-on-subtle'"></span>
                  </span>
                  <span>{{ status === 'online' ? 'Connected' : status === 'offline' ? 'Failed' : status === 'testing' ? 'Testing...' : 'Not Tested' }}</span>
                </div>
              </template>

              <div
                v-if="testDetails"
                class="mb-5 px-4 py-3 rounded-xl border text-sm"
                :class="status === 'online'
                  ? 'bg-on-accent/10 border-on-accent/35 text-on-text'
                  : 'bg-red-500/10 border-red-500/30 text-red-500'"
              >
                <div v-if="status === 'online'">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <div>
                      <span class="font-bold text-on-accent-text">SNMP Reply:</span>
                      <span v-if="testDetails.sys_name" class="font-semibold ml-1.5">{{ testDetails.sys_name }}</span>
                    </div>
                    <div v-if="testDetails.detected_template" class="flex items-center gap-2 text-xs">
                      <span class="px-2 py-0.5 rounded-full bg-on-primary/15 text-on-primary-text font-bold border border-on-primary/30">
                        Detected: {{ templateShortLabel(testDetails.detected_template) }}
                      </span>
                      <button
                        v-if="!isHostFormLocked && host.device_template !== testDetails.detected_template"
                        type="button"
                        @click="host.device_template = testDetails.detected_template"
                        class="underline text-on-primary-text font-semibold cursor-pointer"
                      >
                        Use template
                      </button>
                    </div>
                  </div>
                  <p v-if="testDetails.sys_descr" class="text-xs text-on-muted mt-1 break-words">{{ testDetails.sys_descr }}</p>
                </div>
                <div v-else class="font-semibold break-words">{{ testDetails.error }}</div>
              </div>

              <form id="host-editor-form" @submit.prevent="saveHost" class="space-y-5">
                <div class="grid grid-cols-1 md:grid-cols-12 gap-4">
                  <div class="md:col-span-5">
                    <label class="block text-xs font-bold uppercase text-on-muted mb-1">Device Name</label>
                    <input type="text" v-model="host.name" required placeholder="e.g. Mikrotik Core"
                           :disabled="isHostFormLocked"
                           class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                  </div>
                  <div class="md:col-span-5">
                    <label class="block text-xs font-bold uppercase text-on-muted mb-1">IP Address / Hostname</label>
                    <input type="text" v-model="host.ip" required placeholder="192.168.88.1"
                           :disabled="isHostFormLocked"
                           class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text font-mono focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                  </div>
                  <div class="md:col-span-2">
                    <label class="block text-xs font-bold uppercase text-on-muted mb-1">Port</label>
                    <input type="number" v-model.number="host.snmp_port" min="1" max="65535" required placeholder="161"
                           :disabled="isHostFormLocked"
                           class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text font-mono focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                  </div>
                </div>

                <div class="grid grid-cols-1 md:grid-cols-12 gap-4 items-start">
                  <div class="md:col-span-5">
                    <label class="block text-xs font-bold uppercase text-on-muted mb-2">SNMP Version</label>
                    <div class="inline-flex bg-on-elevated p-1 rounded-xl border border-on-border-subtle gap-1"
                         :class="{ 'opacity-60 pointer-events-none': isHostFormLocked }">
                      <button
                        type="button"
                        @click="host.snmp_version = 'v2c'"
                        class="px-4 py-1.5 rounded-lg text-sm font-bold transition cursor-pointer"
                        :class="host.snmp_version === 'v2c'
                          ? 'bg-on-primary text-on-primary-fg shadow-sm'
                          : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
                      >
                        SNMP v2c
                      </button>
                      <button
                        type="button"
                        @click="host.snmp_version = 'v3'"
                        class="px-4 py-1.5 rounded-lg text-sm font-bold transition cursor-pointer"
                        :class="host.snmp_version === 'v3'
                          ? 'bg-on-primary text-on-primary-fg shadow-sm'
                          : 'text-on-muted hover:text-on-text hover:bg-on-hover'"
                      >
                        SNMP v3
                      </button>
                    </div>
                  </div>

                  <div class="md:col-span-7">
                    <label class="block text-xs font-bold uppercase text-on-muted mb-2">Device Template (CPU / RAM / Temp / Ports)</label>
                    <select v-model="host.device_template" :disabled="isHostFormLocked"
                            class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-sm text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                      <option v-for="tpl in deviceTemplates" :key="tpl.id" :value="tpl.id">
                        {{ tpl.label }}
                      </option>
                    </select>
                    <p class="text-xs text-on-subtle mt-1">{{ selectedTemplateDescription }}</p>
                  </div>
                </div>

                <!-- SNMP v2c Fields -->
                <div v-if="host.snmp_version === 'v2c'" class="bg-on-elevated/60 border border-on-border-subtle rounded-xl p-4">
                  <label class="block text-xs font-bold uppercase text-on-muted mb-1">Community String</label>
                  <input type="text" v-model="host.community" required placeholder="public"
                         :disabled="isHostFormLocked"
                         class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                  <p class="text-xs text-on-subtle mt-1.5">
                    Read-only SNMP community string (UDP port {{ host.snmp_port || 161 }}).
                  </p>
                </div>

                <!-- SNMP v3 Fields -->
                <div v-else class="bg-on-elevated/60 border border-on-border-subtle rounded-xl p-4 space-y-4">
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div>
                      <label class="block text-xs font-bold uppercase text-on-muted mb-1">SNMPv3 Username</label>
                      <input type="text" v-model="host.snmp_v3_username" required placeholder="e.g. opennetwork-ro"
                             :disabled="isHostFormLocked"
                             class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                    </div>
                    <div>
                      <label class="block text-xs font-bold uppercase text-on-muted mb-1">Security Level</label>
                      <select v-model="host.snmp_v3_security_level" :disabled="isHostFormLocked"
                              class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                        <option value="noAuthNoPriv">noAuthNoPriv (Username only)</option>
                        <option value="authNoPriv">authNoPriv (Authentication)</option>
                        <option value="authPriv">authPriv (Authentication + Encryption)</option>
                      </select>
                    </div>
                  </div>

                  <div v-if="host.snmp_v3_security_level === 'authNoPriv' || host.snmp_v3_security_level === 'authPriv'"
                       class="grid grid-cols-1 md:grid-cols-2 gap-4 pt-3 border-t border-on-border-subtle">
                    <div>
                      <label class="block text-xs font-bold uppercase text-on-muted mb-1">Auth Protocol</label>
                      <select v-model="host.snmp_v3_auth_protocol" :disabled="isHostFormLocked"
                              class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                        <option value="SHA">SHA (SHA-1)</option>
                        <option value="SHA256">SHA-256</option>
                        <option value="SHA512">SHA-512</option>
                        <option value="SHA384">SHA-384</option>
                        <option value="SHA224">SHA-224</option>
                        <option value="MD5">MD5</option>
                      </select>
                    </div>
                    <div>
                      <label class="block text-xs font-bold uppercase text-on-muted mb-1">Auth Password</label>
                      <div class="relative">
                        <input :type="showV3Secrets ? 'text' : 'password'" v-model="host.snmp_v3_auth_password" required placeholder="Authentication passphrase"
                               :disabled="isHostFormLocked"
                               class="w-full bg-on-input border border-on-border rounded-lg p-2.5 pr-16 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                        <button type="button" @click="showV3Secrets = !showV3Secrets"
                                class="absolute right-2.5 top-1/2 -translate-y-1/2 text-xs font-bold uppercase text-on-muted hover:text-on-text cursor-pointer">
                          {{ showV3Secrets ? 'Hide' : 'Show' }}
                        </button>
                      </div>
                    </div>
                  </div>

                  <div v-if="host.snmp_v3_security_level === 'authPriv'"
                       class="grid grid-cols-1 md:grid-cols-2 gap-4 pt-3 border-t border-on-border-subtle">
                    <div>
                      <label class="block text-xs font-bold uppercase text-on-muted mb-1">Privacy Protocol</label>
                      <select v-model="host.snmp_v3_priv_protocol" :disabled="isHostFormLocked"
                              class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                        <option value="AES">AES (AES-128)</option>
                        <option value="AES256">AES-256</option>
                        <option value="AES192">AES-192</option>
                        <option value="DES">DES</option>
                      </select>
                    </div>
                    <div>
                      <label class="block text-xs font-bold uppercase text-on-muted mb-1">Privacy Password</label>
                      <div class="relative">
                        <input :type="showV3Secrets ? 'text' : 'password'" v-model="host.snmp_v3_priv_password" required placeholder="Encryption passphrase"
                               :disabled="isHostFormLocked"
                               class="w-full bg-on-input border border-on-border rounded-lg p-2.5 pr-16 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                        <button type="button" @click="showV3Secrets = !showV3Secrets"
                                class="absolute right-2.5 top-1/2 -translate-y-1/2 text-xs font-bold uppercase text-on-muted hover:text-on-text cursor-pointer">
                          {{ showV3Secrets ? 'Hide' : 'Show' }}
                        </button>
                      </div>
                    </div>
                  </div>
                </div>

                <label class="flex items-center gap-3 p-3.5 rounded-xl border border-on-border-subtle bg-on-elevated cursor-pointer" :class="{'opacity-60 pointer-events-none': isHostFormLocked}">
                  <input type="checkbox" v-model="host.enabled" class="w-4 h-4 accent-on-primary rounded">
                  <span class="text-sm font-semibold text-on-text">Enable Polling Engine for this Host</span>
                </label>
              </form>

              <template #footer>
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <button type="button" @click="testConnection" :disabled="status === 'testing' || !host.ip"
                          class="px-4 py-2 bg-on-surface hover:bg-on-hover border border-on-border text-on-text rounded-lg font-semibold text-sm transition cursor-pointer disabled:opacity-50">
                    {{ status === 'testing' ? 'Testing SNMP...' : 'Test Connection' }}
                  </button>
                  <div class="flex flex-wrap items-center gap-2.5">
                    <button v-if="selectedHostId && currentUserRole !== 'guest'" type="button" @click="deleteHost"
                            class="px-4 py-2 bg-red-500/15 hover:bg-red-500/25 text-red-500 border border-red-500/30 rounded-lg font-bold text-sm transition cursor-pointer">
                      Delete Host
                    </button>
                    <button type="button" @click="showHostModal = false"
                            class="px-4 py-2 bg-on-surface hover:bg-on-hover border border-on-border text-on-muted rounded-lg font-semibold text-sm transition cursor-pointer">
                      Cancel
                    </button>
                    <button v-if="currentUserRole !== 'guest'" type="submit" form="host-editor-form"
                            class="px-5 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold text-sm transition shadow-sm cursor-pointer">
                      {{ selectedHostId ? 'Update Host' : 'Save Host' }}
                    </button>
                  </div>
                </div>
              </template>
            </AppModal>

            <!-- NETWORK INTERFACES (PORTS) POPUP MODAL -->
            <AppModal
              :open="showPortsModal"
              :title="`Network Interfaces — ${host.name}`"
              subtitle="Toggle which ports should be actively graphed on the Bandwidth Dashboard."
              size="lg"
              @close="showPortsModal = false"
            >
              <template #header-extra>
                <button
                  @click="refreshHostPorts"
                  :disabled="isLoadingInterfaces"
                  type="button"
                  class="px-3 py-1.5 bg-on-elevated hover:bg-on-hover text-on-text text-xs font-bold uppercase tracking-wider rounded-lg border border-on-border transition cursor-pointer disabled:opacity-50"
                >
                  {{ isLoadingInterfaces ? 'Discovering...' : 'Refresh Ports' }}
                </button>
              </template>

              <div v-if="isLoadingInterfaces" class="flex justify-center items-center py-12">
                <div class="w-8 h-8 border-2 border-on-primary border-t-transparent rounded-full animate-spin"></div>
              </div>

              <div v-else-if="hostInterfaces.length === 0" class="bg-on-elevated border border-on-border-subtle p-8 rounded-xl text-center">
                <span class="block text-on-muted text-sm font-semibold">No interfaces found for this device.</span>
                <span class="block text-on-subtle text-xs mt-1">Click "Refresh Ports" above or verify SNMP connectivity in Edit Host.</span>
              </div>

              <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div
                  v-for="iface in hostInterfaces"
                  :key="iface.id"
                  class="flex items-center justify-between p-3.5 rounded-xl border transition"
                  :class="iface.monitoring ? 'bg-on-primary/10 border-on-primary/40 shadow-xs' : 'bg-on-elevated border-on-border-subtle hover:border-on-border'"
                >
                  <div class="flex items-center gap-3 overflow-hidden">
                    <div :class="iface.monitoring ? 'text-on-primary-text' : 'text-on-subtle'">
                      <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 9l3 3-3 3m5 0h3M5 20h14a2 2 0 002-2V6a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" /></svg>
                    </div>
                    <div class="truncate">
                      <div class="text-sm font-bold text-on-text truncate" :title="iface.name">{{ iface.name }}</div>
                    </div>
                  </div>

                  <label v-if="currentUserRole !== 'guest'" class="relative inline-flex items-center cursor-pointer ml-4 shrink-0">
                    <input type="checkbox" v-model="iface.monitoring" @change="toggleInterface(iface)" class="sr-only peer">
                    <div class="w-9 h-5 bg-on-border peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-on-accent"></div>
                  </label>
                  <span v-else class="text-xs text-on-subtle uppercase">{{ iface.monitoring ? 'Monitored' : 'Ignored' }}</span>
                </div>
              </div>
            </AppModal>
          </div>

          <!-- ===== TOOL 1: ALERT RULES DIRECTORY + POPUP MODAL ===== -->
          <div v-if="activeTab === 'alerts'" class="animate-fade-in space-y-4">
            <div v-if="globalAlerts.length === 0" class="text-center py-14 px-6 border border-dashed border-on-border rounded-2xl bg-on-surface/50">
              <p class="text-base font-bold text-on-text">No bandwidth alert rules configured yet</p>
              <p class="text-sm text-on-muted mt-1">Click "+ Add New Rule" above to alert when interface traffic exceeds your threshold.</p>
            </div>

            <div v-else class="space-y-3">
              <div
                v-for="(rule, index) in globalAlerts"
                :key="index"
                class="bg-on-surface border border-on-border hover:border-on-primary/40 rounded-xl p-4 transition flex flex-col md:flex-row md:items-center justify-between gap-4 shadow-xs"
              >
                <div class="min-w-0 flex-1 space-y-1.5">
                  <div class="flex flex-wrap items-center gap-2">
                    <span
                      class="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full"
                      :class="rule.enabled ? 'bg-on-accent text-on-accent-fg' : 'bg-on-elevated text-on-subtle border border-on-border'"
                    >
                      {{ rule.enabled ? 'Enabled' : 'Paused' }}
                    </span>
                    <span class="font-bold text-on-text">{{ hostNameById(rule.host_id) }}</span>
                    <span class="text-xs font-mono px-2 py-0.5 rounded bg-on-elevated border border-on-border-subtle text-on-muted">
                      {{ (rule.ports || []).filter(Boolean).join(' + ') || 'No interface' }}
                    </span>
                    <span class="text-[10px] font-bold uppercase px-2 py-0.5 rounded bg-on-primary/12 text-on-primary-text border border-on-primary/30">
                      {{ rule.direction }}
                    </span>
                  </div>
                  <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-on-muted">
                    <span class="flex items-center gap-1.5">
                      <span class="w-2 h-2 rounded-full bg-red-500"></span>
                      Alert &gt; <strong class="text-on-text">{{ rule.alert_threshold_mbps }} Mbps</strong> for {{ rule.alert_duration_mins }}m
                    </span>
                    <span class="flex items-center gap-1.5">
                      <span class="w-2 h-2 rounded-full bg-on-accent"></span>
                      Recover &lt; <strong class="text-on-text">{{ rule.recovery_threshold_mbps }} Mbps</strong> for {{ rule.recovery_duration_mins }}m
                    </span>
                    <span class="text-[11px] font-mono px-2 py-0.5 rounded bg-on-elevated border border-on-border-subtle text-on-muted">
                      {{ (rule.alert_cap ?? 1) === 0 ? 'Cap: Unlimited' : `Cap: ${rule.alert_cap ?? 1}× until recovered` }}
                    </span>
                  </div>
                </div>

                <div class="flex items-center gap-2 shrink-0">
                  <button
                    v-if="currentUserRole !== 'guest'"
                    type="button"
                    @click="openEditAlertModal(index)"
                    class="px-3 py-1.5 rounded-lg bg-on-primary/12 hover:bg-on-primary/20 border border-on-primary/35 text-xs font-bold text-on-primary-text transition cursor-pointer"
                  >
                    Edit
                  </button>
                  <button
                    v-if="!rule.is_default && currentUserRole !== 'guest'"
                    type="button"
                    @click="deleteAlertRuleAt(index)"
                    class="px-3 py-1.5 rounded-lg bg-red-500/10 hover:bg-red-500/20 border border-red-500/25 text-xs font-bold text-red-500 transition cursor-pointer"
                  >
                    Delete
                  </button>
                </div>
              </div>
            </div>

            <!-- ALERT RULE EDITOR POPUP MODAL -->
            <AppModal
              :open="showAlertModal"
              :title="editingAlertIndex !== null ? 'Edit Bandwidth Alert Rule' : 'Add Bandwidth Alert Rule'"
              subtitle="Triggers Telegram / Mattermost alerts when interface traffic breaches and recovers."
              size="lg"
              @close="showAlertModal = false"
            >
              <form id="alert-rule-form" @submit.prevent="saveAlertRuleModal" class="space-y-5">
                <div class="grid grid-cols-1 md:grid-cols-12 gap-4">
                  <div class="md:col-span-5">
                    <label class="block text-xs font-bold uppercase text-on-muted mb-1">Target Host</label>
                    <select v-model="alertForm.host_id" @change="updatePortsForRule(alertForm)" required class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-sm text-on-text focus:border-on-primary outline-none">
                      <option value="" disabled>Select Host...</option>
                      <option v-for="h in hostsList" :key="h.id" :value="h.id">{{ h.name }}</option>
                    </select>
                  </div>

                  <div class="md:col-span-4">
                    <label class="block text-xs font-bold uppercase text-on-muted mb-1">Target Interface(s)</label>
                    <div class="flex flex-col gap-2">
                      <div v-for="(p, pIndex) in alertForm.ports" :key="pIndex" class="flex items-center gap-1.5">
                        <select v-model="alertForm.ports[pIndex]" required class="bg-on-input text-on-text text-sm border border-on-border rounded-lg px-2.5 py-2.5 focus:outline-none focus:border-on-primary w-full">
                          <option disabled value="" v-if="!portCache[alertForm.host_id] || portCache[alertForm.host_id].length === 0">No interfaces found</option>
                          <option v-for="iface in portCache[alertForm.host_id]" :key="iface.id" :value="iface.name">{{ iface.name }}</option>
                        </select>
                        <button v-if="alertForm.ports.length > 1" @click="alertForm.ports.splice(pIndex, 1)" type="button" class="p-2 bg-red-500/10 text-red-500 hover:bg-red-500/20 rounded-lg border border-red-500/25 transition cursor-pointer" title="Remove Interface">
                          <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 12H4" /></svg>
                        </button>
                        <button v-if="pIndex === alertForm.ports.length - 1" @click="alertForm.ports.push('')" type="button" class="p-2 bg-on-primary/15 text-on-primary-text hover:bg-on-primary/25 rounded-lg border border-on-primary/35 transition cursor-pointer" title="Add Interface to Sum">
                          <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" /></svg>
                        </button>
                      </div>
                    </div>
                  </div>

                  <div class="md:col-span-3">
                    <label class="block text-xs font-bold uppercase text-on-muted mb-1">Direction</label>
                    <select v-model="alertForm.direction" class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-sm text-on-text focus:border-on-primary outline-none">
                      <option value="download">Download</option>
                      <option value="upload">Upload</option>
                    </select>
                  </div>
                </div>

                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div class="space-y-3 bg-red-500/5 p-4 rounded-xl border border-red-500/20">
                    <div class="flex items-center flex-wrap gap-2">
                      <h4 class="text-xs font-bold uppercase text-red-500 flex items-center gap-1.5 mr-1">
                        <span class="w-2 h-2 rounded-full bg-red-500"></span> Alert Trigger
                      </h4>
                      <span class="text-on-muted text-xs">If &gt;</span>
                      <input type="number" v-model.number="alertForm.alert_threshold_mbps" class="w-16 bg-on-input border border-on-border rounded-lg p-1 text-sm text-on-text text-center outline-none focus:border-red-500">
                      <span class="text-on-muted text-xs">Mbps for</span>
                      <input type="number" v-model.number="alertForm.alert_duration_mins" class="w-14 bg-on-input border border-on-border rounded-lg p-1 text-sm text-on-text text-center outline-none focus:border-red-500">
                      <span class="text-on-muted text-xs">m</span>
                    </div>
                    <textarea v-model="alertForm.alert_template" rows="2" class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text text-xs focus:border-red-500 outline-none resize-y"></textarea>
                  </div>

                  <div class="space-y-3 bg-on-accent/5 p-4 rounded-xl border border-on-accent/30">
                    <div class="flex items-center flex-wrap gap-2">
                      <h4 class="text-xs font-bold uppercase text-on-text flex items-center gap-1.5 mr-1">
                        <span class="w-2 h-2 rounded-full bg-on-accent"></span> Recovery Trigger
                      </h4>
                      <span class="text-on-muted text-xs">Drops &lt;</span>
                      <input type="number" v-model.number="alertForm.recovery_threshold_mbps" class="w-16 bg-on-input border border-on-border rounded-lg p-1 text-sm text-on-text text-center outline-none focus:border-on-primary">
                      <span class="text-on-muted text-xs">Mbps for</span>
                      <input type="number" v-model.number="alertForm.recovery_duration_mins" class="w-14 bg-on-input border border-on-border rounded-lg p-1 text-sm text-on-text text-center outline-none focus:border-on-primary">
                      <span class="text-on-muted text-xs">m</span>
                    </div>
                    <textarea v-model="alertForm.recovery_template" rows="2" class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text text-xs focus:border-on-primary outline-none resize-y"></textarea>
                  </div>
                </div>

                <!-- Alert Cap -->
                <div class="bg-on-elevated/70 border border-on-border-subtle rounded-xl p-4 space-y-2.5">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <div>
                      <label class="block text-xs font-bold uppercase text-on-muted">Alert Cap (Max Alerts Until Recovered)</label>
                      <p class="text-[11px] text-on-subtle mt-0.5">
                        {{ (alertForm.alert_cap ?? 1) === 0
                          ? 'Unlimited — repeats every breach duration window until traffic recovers.'
                          : (alertForm.alert_cap ?? 1) === 1
                            ? 'Fires once when triggered, then stays silent until recovered.'
                            : `Fires at most ${alertForm.alert_cap} times while breaching, then stays silent until recovered.` }}
                      </p>
                    </div>
                    <input
                      type="number"
                      min="0"
                      max="100"
                      v-model.number="alertForm.alert_cap"
                      class="w-20 bg-on-input border border-on-border rounded-lg p-1.5 text-sm text-on-text text-center font-mono outline-none focus:border-on-primary"
                    />
                  </div>
                  <div class="flex flex-wrap gap-1.5">
                    <button
                      v-for="cap in [1, 2, 3, 5, 0]"
                      :key="cap"
                      type="button"
                      @click="alertForm.alert_cap = cap"
                      class="px-2.5 py-1 rounded-md text-xs font-semibold border transition cursor-pointer"
                      :class="(alertForm.alert_cap ?? 1) === cap
                        ? 'bg-on-primary text-on-primary-fg border-transparent'
                        : 'bg-on-surface text-on-muted border-on-border-subtle hover:text-on-text'"
                    >
                      {{ cap === 0 ? 'Unlimited' : cap === 1 ? '1× (Once)' : `${cap}×` }}
                    </button>
                  </div>
                </div>

                <label class="flex items-center gap-3 p-3.5 rounded-xl border border-on-border-subtle bg-on-elevated cursor-pointer">
                  <input type="checkbox" v-model="alertForm.enabled" class="w-4 h-4 accent-on-primary rounded">
                  <span class="text-sm font-semibold text-on-text">Rule Enabled</span>
                </label>
              </form>

              <template #footer>
                <div class="flex justify-end gap-2.5">
                  <button type="button" @click="showAlertModal = false" class="px-4 py-2 bg-on-surface hover:bg-on-hover border border-on-border text-on-muted rounded-lg font-semibold text-sm transition cursor-pointer">
                    Cancel
                  </button>
                  <button type="submit" form="alert-rule-form" class="px-5 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold text-sm transition shadow-sm cursor-pointer">
                    Save Rule
                  </button>
                </div>
              </template>
            </AppModal>
          </div>

          <div v-if="activeTab === 'webhooks'" class="animate-fade-in space-y-6">
             <div class="bg-on-surface border border-on-border rounded-xl p-8 shadow-xl">
              <div class="mb-8 border-b border-on-border-subtle pb-4 flex items-center gap-4">
                <h3 class="text-xl font-bold text-on-text">Webhook Integrations</h3>
                <button v-if="!isEditingWebhooks && currentUserRole !== 'guest'" @click="isEditingWebhooks = true" 
                        class="text-sm bg-on-elevated hover:bg-on-hover text-on-text border border-on-border px-3 py-1 rounded-full transition cursor-pointer">
                  ✏️ Edit
                </button>
              </div>
              
              <div v-if="currentUserRole === 'guest'" class="flex flex-col items-center justify-center p-12 border border-on-border-subtle bg-on-elevated rounded-xl">
                <span class="text-4xl mb-4">🔒</span>
                <h4 class="text-lg font-bold text-on-text mb-1">Access Restricted</h4>
                <p class="text-sm text-on-muted">Your role does not have permission to view or manage Webhook secrets.</p>
              </div>

              <div v-else class="space-y-10 max-w-3xl">
                <!-- TELEGRAM SECTION -->
                <div class="space-y-6">
                  <div class="flex items-center gap-3 p-4 bg-on-primary/10 border border-on-primary/25 rounded-xl" :class="{'opacity-60 pointer-events-none': !isEditingWebhooks}">
                    <input type="checkbox" id="telegramEnabled" v-model="telegram.enabled" class="w-5 h-5 accent-on-primary rounded">
                    <label for="telegramEnabled" class="text-base font-semibold text-on-text flex items-center gap-2">
                      <svg class="w-5 h-5 text-on-primary-text" fill="currentColor" viewBox="0 0 24 24"><path d="M12 0C5.373 0 0 5.373 0 12s5.373 12 12 12 12-5.373 12-12S18.627 0 12 0zm5.894 8.221l-1.97 9.28c-.145.658-.537.818-1.084.508l-3-2.21-1.446 1.394c-.14.18-.357.295-.6.295-.002 0-.003 0-.005 0l.213-3.054 5.56-5.022c.24-.213-.054-.334-.373-.121l-6.869 4.326-2.96-.924c-.64-.203-.658-.64.135-.954l11.566-4.458c.538-.196 1.006.128.832.94z"/></svg>
                      Enable Telegram Alerts
                    </label>
                  </div>

                  <div class="space-y-5">
                    <div>
                      <label class="block text-sm font-bold uppercase text-on-muted mb-2">Bot Token</label>
                      <input type="text" v-model="telegram.bot_token" 
                             :disabled="!isEditingWebhooks || !telegram.enabled"
                             placeholder="e.g. 123456789:ABCdefGhIJKlmNoPQRstuVwxyZ" 
                             class="w-full bg-on-input border border-on-border rounded-lg p-3 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                    </div>
                    <div>
                      <label class="block text-sm font-bold uppercase text-on-muted mb-2">Chat ID</label>
                      <input type="text" v-model="telegram.chat_id" 
                             :disabled="!isEditingWebhooks || !telegram.enabled"
                             placeholder="e.g. 987654321" 
                             class="w-full bg-on-input border border-on-border rounded-lg p-3 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                    </div>
                    <div class="flex justify-end">
                       <button @click="testTelegramConnection" 
                              :disabled="!telegram.enabled || !telegram.bot_token || !telegram.chat_id"
                              class="px-4 py-2 bg-on-elevated hover:bg-on-hover border border-on-border text-on-text text-sm rounded-lg font-semibold transition disabled:opacity-50 disabled:cursor-not-allowed cursor-pointer">
                        Test Telegram
                      </button>
                    </div>
                  </div>
                </div>

                <div class="border-t border-on-border-subtle"></div>

                <!-- MATTERMOST SECTION -->
                <div class="space-y-6">
                  <div class="flex items-center gap-3 p-4 bg-on-secondary/10 border border-on-secondary/25 rounded-xl" :class="{'opacity-60 pointer-events-none': !isEditingWebhooks}">
                    <input type="checkbox" id="mattermostEnabled" v-model="mattermost.enabled" class="w-5 h-5 accent-on-secondary rounded">
                    <label for="mattermostEnabled" class="text-base font-semibold text-on-text flex items-center gap-2">
                      <svg class="w-5 h-5 text-on-secondary-text" viewBox="0 0 24 24" fill="currentColor"><path d="M21.5 5.5l-8.5-5-8.5 5v8.5l8.5 5 8.5-5v-8.5z" opacity="0.2"/><path d="M12 21.35l-8.5-5V6.65l8.5-5 8.5 5v9.7l-8.5 5z" fill="none" stroke="currentColor" stroke-width="2"/><path d="M9 11v4h2v-4h2v4h2v-4a2 2 0 0 0-4 0h-2z" fill="currentColor"/></svg>
                      Enable Mattermost Alerts
                    </label>
                  </div>

                  <div class="space-y-5">
                    <div>
                      <label class="block text-sm font-bold uppercase text-on-muted mb-2">Mattermost Webhook URL</label>
                      <input type="text" v-model="mattermost.webhook_url" 
                             :disabled="!isEditingWebhooks || !mattermost.enabled"
                             placeholder="https://your-mattermost-server.com/hooks/xxx-generatedkey-xxx" 
                             class="w-full bg-on-input border border-on-border rounded-lg p-3 text-on-text focus:border-on-primary outline-none transition disabled:opacity-60 disabled:cursor-not-allowed">
                    </div>
                    <div class="flex justify-end">
                       <button @click="testMattermostConnection" 
                              :disabled="!mattermost.enabled || !mattermost.webhook_url"
                              class="px-4 py-2 bg-on-elevated hover:bg-on-hover border border-on-border text-on-text text-sm rounded-lg font-semibold transition disabled:opacity-50 disabled:cursor-not-allowed cursor-pointer">
                        Test Mattermost
                      </button>
                    </div>
                  </div>
                </div>

                <div class="pt-8 flex justify-end gap-3 border-t border-on-border-subtle mt-8">
                  <button v-if="isEditingWebhooks" @click="cancelWebhooksEdit" class="px-6 py-2.5 bg-red-500/15 hover:bg-red-500/25 text-red-500 border border-red-500/30 rounded-lg font-semibold transition cursor-pointer">
                    Cancel
                  </button>
                  <button v-if="isEditingWebhooks" @click="saveWebhooksSettings" 
                          class="px-6 py-2.5 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold transition shadow-sm cursor-pointer">
                    Save Webhook Settings
                  </button>
                </div>
              </div>
            </div>
          </div>

          <div v-if="activeTab === 'database'" class="animate-fade-in space-y-6">
            <div class="bg-on-surface border border-on-border rounded-xl p-8 shadow-xl">
              <div class="mb-8 border-b border-on-border-subtle pb-4 flex items-center gap-4">
                <h3 class="text-xl font-bold text-on-text">Database & History</h3>
                <button v-if="!isEditingDb && currentUserRole !== 'guest'" @click="isEditingDb = true" 
                        class="text-sm bg-on-elevated hover:bg-on-hover text-on-text border border-on-border px-3 py-1 rounded-full transition cursor-pointer">
                  ✏️ Edit
                </button>
              </div>
              
              <div class="space-y-8 max-w-3xl">
                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div class="bg-on-elevated border border-on-border rounded-xl p-5">
                    <div class="flex items-center justify-between mb-2">
                      <span class="text-xs font-bold uppercase tracking-wider text-on-muted">Primary Database</span>
                      <span class="inline-flex items-center gap-1.5 text-xs font-semibold px-2.5 py-0.5 rounded-full bg-emerald-500/15 text-emerald-500 border border-emerald-500/30">
                        <span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>
                        {{ dbStats.db_engine || 'PostgreSQL' }}
                      </span>
                    </div>
                    <div class="text-2xl font-bold text-on-text font-mono">{{ dbStats.database_size_mb || '—' }}</div>
                    <div class="text-xs text-on-muted mt-1.5 flex flex-wrap gap-x-3 gap-y-1">
                      <span v-if="dbStats.postgres_version">v{{ dbStats.postgres_version }}</span>
                      <span>{{ (dbStats.total_metrics ?? 0).toLocaleString() }} metric rows</span>
                      <span>{{ dbStats.total_hosts ?? 0 }} SNMP hosts</span>
                    </div>
                  </div>

                  <div class="bg-on-elevated border border-on-border rounded-xl p-5">
                    <div class="flex items-center justify-between mb-2">
                      <span class="text-xs font-bold uppercase tracking-wider text-on-muted">Cache &amp; Stream Broker</span>
                      <span
                        class="inline-flex items-center gap-1.5 text-xs font-semibold px-2.5 py-0.5 rounded-full border"
                        :class="dbStats.redis_connected
                          ? 'bg-emerald-500/15 text-emerald-500 border-emerald-500/30'
                          : 'bg-amber-500/15 text-amber-500 border-amber-500/30'"
                      >
                        <span class="w-1.5 h-1.5 rounded-full" :class="dbStats.redis_connected ? 'bg-emerald-500' : 'bg-amber-500'"></span>
                        {{ dbStats.redis_connected ? 'Redis Connected' : 'Redis Offline' }}
                      </span>
                    </div>
                    <div class="text-2xl font-bold text-on-text font-mono">{{ dbStats.redis_memory || '—' }}</div>
                    <div class="text-xs text-on-muted mt-1.5 flex flex-wrap gap-x-3 gap-y-1">
                      <span v-if="dbStats.redis_addr" class="font-mono">{{ dbStats.redis_addr }}</span>
                      <span v-if="dbStats.redis_connected">{{ dbStats.redis_keys ?? 0 }} cached keys</span>
                    </div>
                  </div>
                </div>

                <div class="bg-on-elevated border border-on-border rounded-xl p-6">
                  <h4 class="text-lg font-bold text-on-text mb-2">Data Retention Policy</h4>
                  <p class="text-sm text-on-muted mb-6">Select how long history should be kept (bandwidth graphs and device heartbeats). The background housekeeper runs once daily to sweep old data.</p>
                  
                  <div class="flex items-center gap-4">
                    <select v-model.number="dbSettings.retention_days" :disabled="!isEditingDb || currentUserRole === 'guest'" class="w-48 bg-on-input border border-on-border rounded-lg p-3 text-on-text focus:border-on-primary outline-none disabled:opacity-60">
                      <option value="1">1 Day</option>
                      <option value="3">3 Days</option>
                      <option value="7">7 Days</option>
                      <option value="14">14 Days</option>
                      <option value="30">30 Days</option>
                      <option value="90">90 Days</option>
                      <option value="180">180 Days</option>
                      <option value="365">1 Year</option>
                    </select>
                    
                    <div v-if="isEditingDb" class="flex gap-2">
                      <button @click="saveDbSettings" class="px-4 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold transition shadow-sm cursor-pointer">Save</button>
                      <button @click="cancelDbEdit" class="px-4 py-2 bg-red-500/15 hover:bg-red-500/25 text-red-500 border border-red-500/30 rounded-lg font-semibold transition cursor-pointer">Cancel</button>
                    </div>
                  </div>
                </div>

                <div class="bg-red-500/5 border border-red-500/25 rounded-xl p-6">
                  <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
                    <div>
                      <h4 class="text-lg font-bold text-red-500 mb-1">Manual Purge</h4>
                      <p class="text-sm text-on-muted">Instantly delete graph data older than your current retention policy.</p>
                    </div>
                    <button @click="triggerManualPurge" :disabled="isPurging || currentUserRole === 'guest'" class="px-6 py-2.5 bg-red-500/15 hover:bg-red-500/30 text-red-500 border border-red-500/40 rounded-lg font-bold transition disabled:opacity-50 min-w-[140px] cursor-pointer">
                      {{ isPurging ? 'Purging...' : 'Purge Now 🧹' }}
                    </button>
                  </div>
                </div>

              </div>
            </div>
          </div>

          <div v-if="activeTab === 'users'" class="animate-fade-in space-y-6">
            <div class="bg-on-surface border border-on-border rounded-xl p-6 shadow-xl">
              <div class="flex justify-between items-center mb-6 border-b border-on-border-subtle pb-4">
                <div>
                  <h3 class="text-xl font-bold text-on-text">Access Management</h3>
                  <p class="text-sm text-on-muted mt-1">Control who can access opennetwork.</p>
                </div>
                <button v-if="currentUserRole !== 'guest'" @click="openUserModal()" class="px-4 py-2 bg-on-primary text-on-primary-fg rounded-lg text-sm font-bold hover:opacity-90 transition cursor-pointer shadow-sm">
                  + Create User
                </button>
              </div>

              <div class="overflow-x-auto rounded-lg border border-on-border">
                <table class="w-full text-left text-sm text-on-muted">
                  <thead class="bg-on-elevated text-sm uppercase text-on-subtle border-b border-on-border">
                    <tr>
                      <th class="px-4 py-3">ID</th>
                      <th class="px-4 py-3">Username</th>
                      <th class="px-4 py-3">Role</th>
                      <th class="px-4 py-3">2FA</th>
                      <th class="px-4 py-3 text-right">Actions</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="user in usersList" :key="user.id" class="border-b border-on-border-subtle hover:bg-on-hover transition-colors">
                      <td class="px-4 py-3 font-mono text-on-subtle">#{{ user.id }}</td>
                      <td class="px-4 py-3 font-semibold text-on-text">
                        {{ user.username }}
                        <span v-if="user.id === 1" class="ml-2 text-[10px] bg-red-500/15 text-red-500 px-2 py-0.5 rounded uppercase font-bold tracking-wider">Sudo</span>
                        <span v-if="currentUsername === user.username" class="ml-2 text-[10px] bg-on-primary/15 text-on-primary-text px-2 py-0.5 rounded uppercase font-bold tracking-wider">You</span>
                      </td>
                      <td class="px-4 py-3 uppercase text-sm tracking-wider font-bold" :class="user.role === 'admin' ? 'text-on-primary-text' : 'text-on-muted'">{{ user.role }}</td>
                      <td class="px-4 py-3">
                        <span
                          class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[11px] font-bold uppercase border"
                          :class="user.totp_enabled
                            ? 'bg-emerald-500/15 text-emerald-500 border-emerald-500/35'
                            : 'bg-on-elevated text-on-subtle border-on-border-subtle'"
                        >
                          {{ user.totp_enabled ? '2FA On' : 'Off' }}
                        </span>
                      </td>
                      <td class="px-4 py-3 text-right whitespace-nowrap">
                        <button
                          v-if="user.totp_enabled && canEditUser(user)"
                          @click="resetUser2FA(user)"
                          class="text-xs font-semibold text-amber-500 hover:text-amber-400 mr-3 transition cursor-pointer"
                          title="Reset 2FA if user lost their authenticator device"
                        >
                          Reset 2FA
                        </button>
                        <button v-if="canEditUser(user)" @click="openUserModal(user)" class="text-on-muted hover:text-on-primary-text mx-2 transition cursor-pointer">✏️ Edit</button>
                        <button v-if="canDeleteUser(user)" @click="deleteUser(user.id)" class="text-on-muted hover:text-red-500 transition cursor-pointer">🗑️</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <div v-if="showUserModal" class="fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center z-50 p-4">
              <div class="bg-on-surface border border-on-border rounded-xl p-6 w-full max-w-md shadow-2xl">
                <h3 class="text-xl font-bold text-on-text mb-4">{{ isEditingUser ? 'Edit User' : 'Create New User' }}</h3>
                
                <form @submit.prevent="saveUser" class="space-y-4">
                  <div>
                    <label class="block text-sm font-bold uppercase text-on-muted mb-1">Username</label>
                    <input type="text" v-model="userForm.username" required :disabled="isEditingUser" class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-50">
                  </div>
                  
                  <div>
                    <label class="block text-sm font-bold uppercase text-on-muted mb-1">
                      Password <span v-if="isEditingUser" class="text-on-subtle font-normal lowercase">(Leave blank to keep current)</span>
                    </label>
                    <input type="password" v-model="userForm.password" :required="!isEditingUser" class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition">
                  </div>

                  <div>
                    <label class="block text-sm font-bold uppercase text-on-muted mb-1">Role</label>
                    <select v-model="userForm.role" :disabled="isEditingUser && userForm.id === 1" class="w-full bg-on-input border border-on-border rounded-lg p-2.5 text-on-text focus:border-on-primary outline-none transition disabled:opacity-50">
                      <option value="admin">Administrator</option>
                      <option value="guest">Guest (Read-Only)</option>
                    </select>
                  </div>

                  <div class="pt-4 flex justify-end gap-3 border-t border-on-border-subtle mt-4">
                    <button type="button" @click="showUserModal = false" class="px-4 py-2 bg-on-elevated hover:bg-on-hover border border-on-border text-on-text rounded-lg font-semibold transition cursor-pointer">Cancel</button>
                    <button type="submit" class="px-4 py-2 bg-on-primary hover:opacity-90 text-on-primary-fg rounded-lg font-bold transition shadow-sm cursor-pointer">Save User</button>
                  </div>
                </form>
              </div>
            </div>
          </div>

          <div v-if="activeTab === 'security'" class="animate-fade-in space-y-6">
            <TwoFactorPanel :username="currentUsername" @changed="fetchUsers" />
          </div>

        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDialog } from '../composables/useDialog'
import AppModal from '../components/AppModal.vue'
import TwoFactorPanel from '../components/TwoFactorPanel.vue'

const dialog = useDialog()
const appVersion = typeof __APP_VERSION__ !== 'undefined' ? __APP_VERSION__ : '1.0.2'

const props = defineProps({
  // 'bandwidth' = Tool 1 settings (hosts, alert rules); 'general' = shared settings
  scope: { type: String, default: 'bandwidth' }
})

// --- NAVIGATION STATE ---
const activeTab = ref(props.scope === 'general' ? 'webhooks' : 'hosts')

// --- USER CONTEXT & MANAGEMENT ---
const currentUserRole = ref('')
const currentUsername = ref('')
const usersList = ref([])
const showUserModal = ref(false)
const isEditingUser = ref(false)
const userForm = ref({ id: null, username: '', password: '', role: 'guest' })

// --- EDIT STATE & MODALS ---
const showHostModal = ref(false)
const showPortsModal = ref(false)
const showAlertModal = ref(false)
const editingAlertIndex = ref(null)
const alertForm = ref({})
const hostSearch = ref('')
const isEditingWebhooks = ref(false)
const isEditingDb = ref(false)

const hostsList = ref([])
const selectedHostId = ref(null)
const status = ref('unknown')
const testDetails = ref(null)
const showV3Secrets = ref(false)

const isHostFormLocked = computed(() => currentUserRole.value === 'guest')

const filteredHostsList = computed(() => {
  const q = hostSearch.value.trim().toLowerCase()
  if (!q) return hostsList.value
  return hostsList.value.filter(h =>
    h.name.toLowerCase().includes(q) ||
    h.ip.toLowerCase().includes(q) ||
    templateShortLabel(h.device_template).toLowerCase().includes(q)
  )
})

const hostNameById = (id) => {
  const found = hostsList.value.find(h => h.id === id)
  return found ? found.name : (id ? `Host #${id}` : 'Unassigned Host')
}

const deviceTemplates = ref([
  { id: 'auto', label: 'Auto-Detect (Recommended)', vendor: 'Auto', description: 'Automatically identifies MikroTik, FortiGate, Cisco, UniFi, Ruijie, or TP-Link via SNMP.' },
  { id: 'mikrotik', label: 'MikroTik (RouterOS)', vendor: 'MikroTik', description: 'RouterOS v6/v7 CPU, RAM, temperature gauges, and physical ports.' },
  { id: 'fortigate', label: 'FortiGate (FortiOS)', vendor: 'Fortinet', description: 'FortiOS CPU, RAM, hardware thermal sensors, and ports.' },
  { id: 'cisco', label: 'Cisco Switch (IOS / Catalyst)', vendor: 'Cisco', description: 'Cisco process CPU, memory pools, ENVMON/Entity temperature, and switch ports.' },
  { id: 'unifi', label: 'UniFi AP (Ubiquiti)', vendor: 'Ubiquiti', description: 'UniFi CPU, RAM, temperature sensors, and ethernet/radio ports.' },
  { id: 'ruijie', label: 'Ruijie Switch (RGOS)', vendor: 'Ruijie', description: 'Ruijie RGOS CPU, memory utilization, chassis temperature, and switch ports.' },
  { id: 'tplink', label: 'TP-Link Switch (JetStream / Omada)', vendor: 'TP-Link', description: 'TP-Link SysMonitor CPU & RAM, Entity sensors, and switch ports.' },
  { id: 'generic', label: 'Generic SNMP (Standard MIB)', vendor: 'Generic', description: 'Standard HOST-RESOURCES-MIB, UCD-SNMP-MIB, ENTITY-SENSOR-MIB, and IF-MIB.' }
])

const TEMPLATE_SHORT_LABELS = {
  auto: 'Auto',
  mikrotik: 'MikroTik',
  fortigate: 'FortiGate',
  cisco: 'Cisco',
  unifi: 'UniFi',
  ruijie: 'Ruijie',
  tplink: 'TP-Link',
  generic: 'Generic'
}

const templateShortLabel = (id) => TEMPLATE_SHORT_LABELS[id || 'auto'] || 'Auto'

const selectedTemplateDescription = computed(() => {
  const match = deviceTemplates.value.find(t => t.id === (host.value.device_template || 'auto'))
  return match ? match.description : ''
})

const defaultHostForm = () => ({
  id: null,
  name: '',
  ip: '',
  community: 'public',
  enabled: true,
  snmp_version: 'v2c',
  snmp_port: 161,
  snmp_v3_security_level: 'noAuthNoPriv',
  snmp_v3_username: '',
  snmp_v3_auth_protocol: 'SHA',
  snmp_v3_auth_password: '',
  snmp_v3_priv_protocol: 'AES',
  snmp_v3_priv_password: '',
  device_template: 'auto'
})

const host = ref(defaultHostForm())

// --- INTERFACE MONITORING STATE ---
const hostInterfaces = ref([])
const isLoadingInterfaces = ref(false)

// --- ALERT STATE ---
const globalAlerts = ref([])
const portCache = ref({}) 

// --- WEBHOOKS & DATABASE STATE ---
const telegram = ref({ bot_token: '', chat_id: '', enabled: false })
const mattermost = ref({ webhook_url: '', enabled: false })
const dbSettings = ref({ retention_days: 7 })
const dbStats = ref({
  db_engine: 'PostgreSQL',
  postgres_version: '',
  database_size_mb: '',
  total_metrics: 0,
  total_hosts: 0,
  redis_connected: false,
  redis_addr: '',
  redis_keys: 0,
  redis_memory: ''
})
const isPurging = ref(false)

// ==========================================
// 1. AUTHORIZATION HEADERS 
// ==========================================
const getAuthHeaders = () => {
  return {
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${localStorage.getItem('opennetwork_token')}`
  }
}

const getAuthHeadersGet = () => {
  return {
    'Authorization': `Bearer ${localStorage.getItem('opennetwork_token')}`
  }
}

// ==========================================
// 2. USER SECURITY FUNCTIONS
// ==========================================
const loadUserContext = async () => {
  try {
    const res = await fetch('/api/auth/check', { headers: getAuthHeadersGet() })
    const data = await res.json()
    if (data.authenticated) {
      currentUserRole.value = data.role
      currentUsername.value = data.username
    }
  } catch (error) {
    console.error("Failed fetching context", error)
  }
}

const fetchUsers = async () => {
  if (currentUserRole.value === 'guest') return
  try {
    const res = await fetch('/api/users', { headers: getAuthHeadersGet() })
    if (res.ok) usersList.value = await res.json()
  } catch (e) { console.error("Failed fetching users", e) }
}

const openUserModal = (existingUser = null) => {
  if (existingUser) {
    isEditingUser.value = true
    userForm.value = { id: existingUser.id, username: existingUser.username, password: '', role: existingUser.role }
  } else {
    isEditingUser.value = false
    userForm.value = { id: null, username: '', password: '', role: 'guest' }
  }
  showUserModal.value = true
}

const saveUser = async () => {
  const method = isEditingUser.value ? 'PUT' : 'POST'
  const url = isEditingUser.value
    ? `/api/users/${userForm.value.id}`
    : '/api/users'

  try {
    const res = await fetch(url, { method, headers: getAuthHeaders(), body: JSON.stringify(userForm.value) })
    if (res.ok) {
      const action = isEditingUser.value ? 'updated' : 'created'
      showUserModal.value = false
      fetchUsers()
      dialog.toast.success(`User ${action}`, `Account "${userForm.value.username}" has been ${action}.`)
    } else {
      const data = await res.json()
      dialog.toast.error('Unable to save user', data.error || 'Please check the user details and try again.')
    }
  } catch (e) {
    console.error("User save failed:", e)
    dialog.toast.error('Network error', 'Could not reach the backend server.')
  }
}

const deleteUser = async (id) => {
  const target = usersList.value.find(u => u.id === id)
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: 'Delete user account?',
    message: `Are you sure you want to permanently remove "${target ? target.username : 'this user'}"? They will lose access immediately.`,
    confirmText: 'Delete User',
    cancelText: 'Cancel'
  })
  if (!confirmed) return
  try {
    const res = await fetch(`/api/users/${id}`, { method: 'DELETE', headers: getAuthHeadersGet() })
    if (res.ok) {
      fetchUsers()
      dialog.toast.success('User deleted', `Account "${target ? target.username : ''}" was removed.`)
    } else {
      const data = await res.json().catch(() => ({}))
      dialog.toast.error('Delete failed', data.error || 'Could not delete user.')
    }
  } catch (e) {
    console.error("Delete failed:", e)
    dialog.toast.error('Network error', 'Could not connect to backend.')
  }
}

const resetUser2FA = async (user) => {
  const confirmed = await dialog.confirm({
    variant: 'warning',
    title: `Reset 2FA for "${user.username}"?`,
    message: `This will disable two-factor authentication and clear backup codes for "${user.username}" so they can sign in with their password again.`,
    confirmText: 'Reset 2FA',
    cancelText: 'Cancel'
  })
  if (!confirmed) return
  try {
    const res = await fetch(`/api/users/${user.id}/reset-2fa`, {
      method: 'POST',
      headers: getAuthHeadersGet()
    })
    const data = await res.json().catch(() => ({}))
    if (res.ok) {
      fetchUsers()
      dialog.toast.success('2FA reset', `Two-factor authentication was disabled for "${user.username}".`)
    } else {
      dialog.toast.error('Reset failed', data.error || 'Could not reset 2FA.')
    }
  } catch (e) {
    console.error("2FA reset failed:", e)
    dialog.toast.error('Network error', 'Could not connect to backend.')
  }
}

const canEditUser = (user) => {
  if (currentUserRole.value === 'guest') return false
  if (user.id === 1 && currentUsername.value !== 'admin') return false 
  return true
}

const canDeleteUser = (user) => {
  if (currentUserRole.value === 'guest') return false
  if (user.id === 1) return false 
  if (user.username === currentUsername.value) return false 
  return true
}

// ==========================================
// 3. HOSTS AND INTERFACES
// ==========================================
const fetchHosts = async () => {
  try {
    const apiUrl = '/api/hosts'
    const res = await fetch(apiUrl, { headers: getAuthHeadersGet() })
    if (res.ok) {
      hostsList.value = await res.json()
    }
  } catch (err) { console.error("Failed fetching hosts:", err) }
}

const fetchInterfaces = async (hostId) => {
  if (!hostId) return
  isLoadingInterfaces.value = true
  try {
    const res = await fetch(`/api/interfaces?host_id=${hostId}`, { headers: getAuthHeadersGet() })
    const data = await res.json()
    hostInterfaces.value = Array.isArray(data) ? data : []
  } catch (err) {
    console.error("Failed fetching interfaces:", err)
    hostInterfaces.value = []
  } finally {
    isLoadingInterfaces.value = false
  }
}

const toggleInterface = async (iface) => {
  try {
    const res = await fetch(`/api/interfaces/${iface.id}`, {
      method: 'PUT', 
      headers: getAuthHeaders(),
      body: JSON.stringify({ ...iface, monitoring: iface.monitoring })
    })
    if (!res.ok) throw new Error("Failed to update database")
    dialog.toast.info(
      iface.monitoring ? 'Interface monitoring enabled' : 'Interface monitoring paused',
      iface.name
    )
  } catch (err) {
    console.error("Failed toggling interface:", err)
    iface.monitoring = !iface.monitoring
    dialog.toast.error('Update failed', 'Could not update interface monitoring status. Check connection.')
  }
}

const selectHost = (target) => {
  selectedHostId.value = target.id
  status.value = 'unknown'
  testDetails.value = null
  showV3Secrets.value = false
  host.value = {
    ...defaultHostForm(),
    ...target,
    snmp_version: target.snmp_version || 'v2c',
    snmp_port: target.snmp_port || 161,
    snmp_v3_security_level: target.snmp_v3_security_level || 'noAuthNoPriv',
    snmp_v3_auth_protocol: target.snmp_v3_auth_protocol || 'SHA',
    snmp_v3_priv_protocol: target.snmp_v3_priv_protocol || 'AES',
    device_template: target.device_template || 'auto'
  }
}

const openEditHostModal = (target) => {
  selectHost(target)
  showHostModal.value = true
}

const openNewHostModal = () => {
  selectedHostId.value = null
  status.value = 'unknown'
  testDetails.value = null
  showV3Secrets.value = false
  host.value = defaultHostForm()
  showHostModal.value = true
}

const openPortsModal = (target) => {
  selectHost(target)
  showPortsModal.value = true
  fetchInterfaces(target.id)
}

const deleteHost = async () => {
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: `Delete "${host.value.name}"?`,
    message: 'This will permanently delete the host along with all associated interfaces and historical bandwidth data.',
    confirmText: 'Delete Host',
    cancelText: 'Cancel'
  })
  if (!confirmed) return

  try {
    const res = await fetch(`/api/hosts/${selectedHostId.value}`, { 
      method: 'DELETE',
      headers: getAuthHeaders() 
    })
    
    if (res.ok) {
      const deletedName = host.value.name
      dialog.toast.success('Host deleted', `"${deletedName}" and its ports were removed.`)
      showHostModal.value = false
      selectedHostId.value = null
      await fetchHosts()
    } else {
      const data = await res.json().catch(() => ({}))
      dialog.toast.error('Failed to delete host', data.error || 'Unknown error.')
    }
  } catch (err) {
    console.error("Failed to delete host:", err)
    dialog.toast.error('Network error', 'Could not connect to backend.')
  }
}

const resetFormForNew = () => {
  selectedHostId.value = null
  status.value = 'unknown'
  testDetails.value = null
  showV3Secrets.value = false
  host.value = defaultHostForm()
  isEditingHost.value = true
}

const cancelHostEdit = () => {
  const original = hostsList.value.find(h => h.id === selectedHostId.value)
  if (original) selectHost(original)
  else isEditingHost.value = false
}

const testConnection = async () => {
  status.value = 'testing'
  testDetails.value = null
  try {
    const res = await fetch('/api/hosts/test', {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(host.value)
    })
    const data = await res.json().catch(() => ({}))
    if (res.ok && data.ok) {
      status.value = 'online'
      testDetails.value = {
        sys_name: data.sys_name,
        sys_descr: data.sys_descr,
        detected_template: data.detected_template
      }
      const det = data.detected_template ? ` (${templateShortLabel(data.detected_template)})` : ''
      dialog.toast.success('SNMP connection succeeded', `${data.sys_name || host.value.ip}${det}`)
    } else {
      status.value = 'offline'
      const errMsg = data.error || 'SNMP target did not respond.'
      testDetails.value = { error: errMsg }
      dialog.toast.error('SNMP connection failed', errMsg)
    }
  } catch (err) {
    status.value = 'offline'
    testDetails.value = { error: 'Could not reach opennetwork backend.' }
    dialog.toast.error('Network error', 'Could not reach backend to run SNMP test.')
  }
}

const refreshHostPorts = async () => {
  if (!selectedHostId.value) return
  isLoadingInterfaces.value = true
  try {
    if (currentUserRole.value !== 'guest') {
      const res = await fetch(`/api/hosts/${selectedHostId.value}/discover`, {
        method: 'POST',
        headers: getAuthHeaders()
      })
      if (!res.ok) {
        const data = await res.json().catch(() => ({}))
        dialog.toast.error('Port discovery failed', data.error || 'Check SNMP credentials and reachability.')
      } else {
        dialog.toast.success('Ports refreshed', 'SNMP interface discovery completed.')
      }
    }
    await fetchInterfaces(selectedHostId.value)
  } catch (err) {
    console.error('Failed refreshing ports:', err)
    dialog.toast.error('Network error', 'Could not trigger SNMP interface discovery.')
    isLoadingInterfaces.value = false
  }
}

const saveHost = async () => {
  const isUpdate = Boolean(selectedHostId.value)
  try {
    const apiUrl = '/api/hosts'
    const res = await fetch(apiUrl, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(host.value)
    })
    const data = await res.json().catch(() => ({}))
    if (res.ok) {
      dialog.toast.success(
        isUpdate ? 'Host updated' : 'Host added',
        `"${host.value.name}" (${host.value.snmp_version.toUpperCase()}) saved and SNMP interface discovery started.`
      )
      showHostModal.value = false
      await fetchHosts()
    } else {
      dialog.toast.error('Failed to save host', data.error || 'Check device details and try again.')
    }
  } catch (err) {
    console.error(err)
    dialog.toast.error('Network error', 'Could not save host configuration.')
  }
}

// ==========================================
// 4. ALERTS 
// ==========================================
const createDefaultRule = () => ({
  host_id: '', 
  ports: [''], 
  direction: 'download', 
  alert_threshold_mbps: 15, 
  alert_duration_mins: 5,
  alert_template: '🚨 ALERT: [DEVICE] port [PORT] download maxed out! Hit [SPEED] Mbps.',
  recovery_threshold_mbps: 5, 
  recovery_duration_mins: 5,
  recovery_template: '✅ RECOVERY: [DEVICE] port [PORT] has calmed down to [SPEED] Mbps.',
  alert_cap: 1,
  enabled: true, 
  is_default: false
})

const fetchAllAlerts = async () => {
  try {
    const apiUrl = '/api/alerts'
    const res = await fetch(apiUrl, { headers: getAuthHeadersGet() }) 
    if (res.ok) {
      const data = await res.json()
      globalAlerts.value = data || []
      for (const rule of globalAlerts.value) {
        if (rule.host_id) await fetchPortsForHost(rule.host_id)
      }
    }
  } catch (err) { console.error("Failed fetching alerts:", err) }
}

const fetchPortsForHost = async (hostId) => {
  if (!hostId || portCache.value[hostId]) return; 
  try {
    const apiUrl = `/api/interfaces?host_id=${hostId}`
    const res = await fetch(apiUrl, { headers: getAuthHeadersGet() })
    if (res.ok) {
      const interfaces = await res.json()
      portCache.value[hostId] = interfaces || []
    }
  } catch (err) { console.error(`Failed fetching ports for host ${hostId}:`, err) }
}

const updatePortsForRule = async (rule) => {
  rule.ports = ['']
  if (rule.host_id) await fetchPortsForHost(rule.host_id)
}

const openNewAlertModal = () => {
  editingAlertIndex.value = null
  alertForm.value = createDefaultRule()
  showAlertModal.value = true
}

const openEditAlertModal = async (index) => {
  const rule = globalAlerts.value[index]
  if (!rule) return
  editingAlertIndex.value = index
  alertForm.value = {
    ...rule,
    alert_cap: Number.isFinite(Number(rule.alert_cap)) ? Number(rule.alert_cap) : 1,
    ports: Array.isArray(rule.ports) && rule.ports.length ? [...rule.ports] : ['']
  }
  if (alertForm.value.host_id) {
    await fetchPortsForHost(alertForm.value.host_id)
  }
  showAlertModal.value = true
}

const saveAlertRuleModal = async () => {
  const nextRules = globalAlerts.value.map(r => ({ ...r, ports: [...(r.ports || [])] }))
  const cleanRule = {
    ...alertForm.value,
    alert_cap: Number.isFinite(Number(alertForm.value.alert_cap)) && Number(alertForm.value.alert_cap) >= 0
      ? Math.min(100, Math.floor(Number(alertForm.value.alert_cap)))
      : 1,
    ports: (alertForm.value.ports || []).filter(Boolean)
  }
  if (!cleanRule.ports.length) cleanRule.ports = ['']
  if (editingAlertIndex.value !== null) {
    nextRules[editingAlertIndex.value] = cleanRule
  } else {
    nextRules.push(cleanRule)
  }
  const ok = await persistAlerts(nextRules, editingAlertIndex.value !== null ? 'Alert rule updated' : 'Alert rule added')
  if (ok) showAlertModal.value = false
}

const deleteAlertRuleAt = async (index) => {
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: 'Delete alert rule?',
    message: 'This bandwidth alert rule will be permanently removed.',
    confirmText: 'Delete Rule',
    cancelText: 'Cancel'
  })
  if (!confirmed) return
  const nextRules = globalAlerts.value.filter((_, i) => i !== index)
  await persistAlerts(nextRules, 'Alert rule deleted')
}

const persistAlerts = async (rulesPayload, toastTitle) => {
  try {
    const res = await fetch('/api/alerts', {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(rulesPayload)
    })
    if (res.ok) {
      dialog.toast.success(toastTitle, 'Bandwidth alert rules have been saved.')
      await fetchAllAlerts()
      return true
    }
    dialog.toast.error('Save failed', 'Could not save alert rules to the database.')
    return false
  } catch (err) {
    console.error("Failed saving alerts:", err)
    dialog.toast.error('Network error', 'Could not reach backend to save alert rules.')
    return false
  }
}

// ==========================================
// 5. WEBHOOKS (TELEGRAM & MATTERMOST)
// ==========================================
const fetchWebhooksSettings = async () => {
  try {
    // Fetch Telegram
    const tgRes = await fetch('/api/settings/telegram', { headers: getAuthHeadersGet() })
    if (tgRes.ok) telegram.value = await tgRes.json()

    // Fetch Mattermost
    const mmRes = await fetch('/api/settings/mattermost', { headers: getAuthHeadersGet() })
    if (mmRes.ok) mattermost.value = await mmRes.json()
  } catch (err) { console.error("Failed fetching webhook settings:", err) }
}

const cancelWebhooksEdit = () => {
  fetchWebhooksSettings() 
  isEditingWebhooks.value = false
}

const saveWebhooksSettings = async () => {
  try {
    // Save Telegram
    const tgRes = await fetch('/api/settings/telegram', {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(telegram.value)
    })

    // Save Mattermost
    const mmRes = await fetch('/api/settings/mattermost', {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(mattermost.value)
    })

    if (tgRes.ok && mmRes.ok) {
      dialog.toast.success('Webhooks saved', 'Notification channel settings have been updated.')
      isEditingWebhooks.value = false
      await fetchWebhooksSettings() 
    } else {
      dialog.toast.error('Save incomplete', 'Failed to save one or more webhook settings.')
    }
  } catch (err) {
    console.error("Failed saving webhook settings:", err)
    dialog.toast.error('Network error', 'Could not save webhook settings.')
  }
}

const testTelegramConnection = async () => {
  try {
    const res = await fetch('/api/settings/telegram/test', {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(telegram.value)
    })
    if (res.ok) {
      dialog.toast.success('Telegram test sent', 'Check your Telegram chat for the confirmation message.')
    } else {
      const data = await res.json().catch(() => ({}))
      dialog.toast.error('Telegram test failed', data.error || 'Verify your Bot Token and Chat ID.')
    }
  } catch (err) {
    console.error("Failed running telegram test:", err)
    dialog.toast.error('Network error', 'Could not trigger Telegram test.')
  }
}

const testMattermostConnection = async () => {
  try {
    const res = await fetch('/api/settings/mattermost/test', {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(mattermost.value)
    })
    if (res.ok) {
      dialog.toast.success('Mattermost test sent', 'Check your Mattermost channel for the confirmation message.')
    } else {
      const data = await res.json().catch(() => ({}))
      dialog.toast.error('Mattermost test failed', data.error || 'Verify your Webhook URL.')
    }
  } catch (err) {
    console.error("Failed running mattermost test:", err)
    dialog.toast.error('Network error', 'Could not trigger Mattermost test.')
  }
}

// ==========================================
// 6. DATABASE SETTINGS
// ==========================================
const fetchDbSettings = async () => {
  try {
    const apiUrl = '/api/settings/database'
    const res = await fetch(apiUrl, { headers: getAuthHeadersGet() })
    if (res.ok) {
      const data = await res.json()
      if (data) {
        if (data.retention_days) {
          dbSettings.value.retention_days = parseInt(data.retention_days, 10)
        }
        dbStats.value = {
          db_engine: data.db_engine || 'PostgreSQL',
          postgres_version: data.postgres_version || '',
          database_size_mb: data.database_size_mb || '—',
          total_metrics: data.total_metrics ?? 0,
          total_hosts: data.total_hosts ?? 0,
          redis_connected: !!data.redis_connected,
          redis_addr: data.redis_addr || '',
          redis_keys: data.redis_keys ?? 0,
          redis_memory: data.redis_memory || ''
        }
      }
    }
  } catch (err) { console.error("Failed fetching database settings:", err) }
}

const cancelDbEdit = () => {
  fetchDbSettings()
  isEditingDb.value = false
}

const saveDbSettings = async () => {
  try {
    const apiUrl = '/api/settings/database'
    const res = await fetch(apiUrl, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify(dbSettings.value) 
    })
    if (res.ok) {
      dialog.toast.success('Retention policy saved', `Historical data will be kept for ${dbSettings.value.retention_days} day(s).`)
      isEditingDb.value = false
    } else {
      dialog.toast.error('Save failed', 'Could not update database retention policy.')
    }
  } catch (err) {
    console.error(err)
    dialog.toast.error('Network error', 'Could not communicate with backend.')
  }
}

const triggerManualPurge = async () => {
  const confirmed = await dialog.confirm({
    variant: 'danger',
    title: 'Purge historical data?',
    message: `This will permanently delete all bandwidth graphs and device heartbeats older than ${dbSettings.value.retention_days} day(s) and vacuum the database.`,
    confirmText: 'Purge Now',
    cancelText: 'Cancel'
  })
  if (!confirmed) return
  isPurging.value = true
  try {
    const res = await fetch('/api/settings/database/purge', {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify({ retention_days: dbSettings.value.retention_days })
    })
    if (res.ok) {
      const data = await res.json().catch(() => ({}))
      dialog.toast.success('Purge complete', data.message || 'Old historical records have been cleaned.')
      fetchDbSettings()
    } else {
      const data = await res.json().catch(() => ({}))
      dialog.toast.error('Purge failed', data.error || 'Could not purge database records.')
    }
  } catch (err) {
    console.error(err)
    dialog.toast.error('Network error', 'Error communicating with backend.')
  } finally {
    isPurging.value = false
  }
}

// ==========================================
// LIFECYCLE
// ==========================================
onMounted(async () => {
  await loadUserContext()
  if (props.scope === 'general') {
    if (currentUserRole.value === 'guest') {
      activeTab.value = 'security'
    } else {
      fetchWebhooksSettings()
      fetchDbSettings()
      fetchUsers()
    }
  } else {
    fetchHosts()
    fetchAllAlerts()
  }
})
</script>

<style scoped>
.animate-fade-in {
  animation: fadeIn 0.3s ease-out forwards;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}

.custom-scrollbar::-webkit-scrollbar {
  width: 6px;
}
.custom-scrollbar::-webkit-scrollbar-track {
  background: var(--theme-border-subtle);
  border-radius: 4px;
}
.custom-scrollbar::-webkit-scrollbar-thumb {
  background: var(--theme-border);
  border-radius: 4px;
}
.custom-scrollbar::-webkit-scrollbar-thumb:hover {
  background: var(--theme-primary);
}
</style>