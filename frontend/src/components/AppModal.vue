<template>
  <Teleport to="body">
    <Transition name="app-modal">
      <div
        v-if="open"
        class="fixed inset-0 z-[90] flex items-center justify-center p-4 sm:p-6 bg-black/60 backdrop-blur-xs"
        @mousedown.self="handleBackdrop"
        role="dialog"
        aria-modal="true"
      >
        <div
          class="app-modal-panel bg-on-surface border border-on-border rounded-2xl shadow-2xl w-full flex flex-col max-h-[90vh] overflow-hidden"
          :class="sizeClass"
        >
          <!-- Sticky Header -->
          <div class="flex items-start justify-between gap-4 px-6 py-4 border-b border-on-border-subtle shrink-0 bg-on-surface">
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2.5">
                <slot name="title-prefix" />
                <h3 class="text-lg sm:text-xl font-bold text-on-text truncate">{{ title }}</h3>
                <slot name="title-badge" />
              </div>
              <p v-if="subtitle" class="text-xs sm:text-sm text-on-muted mt-0.5 truncate">{{ subtitle }}</p>
            </div>

            <div class="flex items-center gap-2.5 shrink-0">
              <slot name="header-extra" />
              <button
                type="button"
                @click="$emit('close')"
                class="p-1.5 rounded-lg text-on-muted hover:text-on-text hover:bg-on-hover border border-transparent hover:border-on-border-subtle transition cursor-pointer"
                aria-label="Close modal"
                title="Close (Esc)"
              >
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>
          </div>

          <!-- Scrollable Body -->
          <div class="px-6 py-5 overflow-y-auto flex-1 custom-scrollbar">
            <slot />
          </div>

          <!-- Optional Sticky Footer -->
          <div
            v-if="$slots.footer"
            class="px-6 py-4 border-t border-on-border-subtle bg-on-elevated/40 shrink-0"
          >
            <slot name="footer" />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { computed, watch, onUnmounted } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: '' },
  subtitle: { type: String, default: '' },
  size: { type: String, default: 'lg' }, // 'md' | 'lg' | 'xl'
  closeOnBackdrop: { type: Boolean, default: true }
})

const emit = defineEmits(['close'])

const sizeClass = computed(() => {
  if (props.size === 'md') return 'max-w-xl'
  if (props.size === 'xl') return 'max-w-4xl'
  return 'max-w-3xl'
})

const handleBackdrop = () => {
  if (props.closeOnBackdrop) emit('close')
}

const onKeydown = (e) => {
  if (e.key === 'Escape' && props.open) {
    emit('close')
  }
}

watch(() => props.open, (isOpen) => {
  if (isOpen) {
    window.addEventListener('keydown', onKeydown)
    document.body.style.overflow = 'hidden'
  } else {
    window.removeEventListener('keydown', onKeydown)
    document.body.style.overflow = ''
  }
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = ''
})
</script>

<style scoped>
.app-modal-enter-active,
.app-modal-leave-active {
  transition: opacity 0.16s ease;
}
.app-modal-enter-active .app-modal-panel,
.app-modal-leave-active .app-modal-panel {
  transition: transform 0.16s ease, opacity 0.16s ease;
}
.app-modal-enter-from,
.app-modal-leave-to {
  opacity: 0;
}
.app-modal-enter-from .app-modal-panel,
.app-modal-leave-to .app-modal-panel {
  opacity: 0;
  transform: scale(0.97) translateY(8px);
}
.custom-scrollbar::-webkit-scrollbar { width: 6px; }
.custom-scrollbar::-webkit-scrollbar-track { background: transparent; }
.custom-scrollbar::-webkit-scrollbar-thumb { background: var(--theme-border); border-radius: 4px; }
</style>
