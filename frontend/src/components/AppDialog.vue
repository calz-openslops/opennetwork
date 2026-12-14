<template>
  <!-- ============ NATIVE CONFIRM / WARNING MODAL ============ -->
  <Transition name="dialog-fade">
    <div
      v-if="dialogState.modal"
      class="fixed inset-0 z-[200] flex items-center justify-center bg-black/65 backdrop-blur-sm px-4"
      @click.self="handleCancel"
    >
      <div
        role="alertdialog"
        aria-modal="true"
        class="bg-on-surface border border-on-border rounded-2xl w-full max-w-md shadow-2xl relative overflow-hidden dialog-card"
      >
        <!-- Top accent hairline -->
        <div class="h-[3px] w-full" :class="modalStyle.bar"></div>

        <div class="p-6">
          <div class="flex items-start gap-4">
            <!-- Icon badge -->
            <div
              class="w-11 h-11 rounded-xl border flex items-center justify-center shrink-0"
              :class="modalStyle.iconBox"
            >
              <!-- Danger / Warning triangle -->
              <svg
                v-if="dialogState.modal.variant === 'danger' || dialogState.modal.variant === 'warning'"
                xmlns="http://www.w3.org/2000/svg"
                class="h-5 w-5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M12 9v2m0 4h.01M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"
                />
              </svg>
              <!-- Success check -->
              <svg
                v-else-if="dialogState.modal.variant === 'success'"
                xmlns="http://www.w3.org/2000/svg"
                class="h-5 w-5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.2" d="M5 13l4 4L19 7" />
              </svg>
              <!-- Info circle -->
              <svg
                v-else
                xmlns="http://www.w3.org/2000/svg"
                class="h-5 w-5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
                />
              </svg>
            </div>

            <div class="min-w-0 flex-1">
              <h3 class="text-lg font-bold text-on-text leading-snug">
                {{ dialogState.modal.title }}
              </h3>
              <p v-if="dialogState.modal.message" class="text-sm text-on-muted mt-1.5 leading-relaxed whitespace-pre-line">
                {{ dialogState.modal.message }}
              </p>
            </div>
          </div>

          <div class="mt-6 pt-4 border-t border-on-border-subtle flex justify-end gap-2.5">
            <button
              v-if="dialogState.modal.type === 'confirm'"
              type="button"
              @click="resolveModal(false)"
              class="px-4 py-2 rounded-lg text-sm font-semibold bg-on-elevated hover:bg-on-hover border border-on-border text-on-text transition cursor-pointer"
            >
              {{ dialogState.modal.cancelText }}
            </button>
            <button
              ref="confirmBtnRef"
              type="button"
              @click="resolveModal(true)"
              class="px-4 py-2 rounded-lg text-sm font-bold transition shadow-sm cursor-pointer"
              :class="modalStyle.confirmBtn"
            >
              {{ dialogState.modal.confirmText }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </Transition>

  <!-- ============ NATIVE TOAST POPUPS ============ -->
  <div class="fixed top-4 right-4 z-[210] flex flex-col gap-2.5 w-[calc(100vw-2rem)] max-w-sm pointer-events-none">
    <TransitionGroup name="toast-slide">
      <div
        v-for="t in dialogState.toasts"
        :key="t.id"
        class="pointer-events-auto bg-on-surface/95 backdrop-blur-md border border-on-border rounded-xl shadow-xl overflow-hidden"
      >
        <div class="flex items-start gap-3 p-3.5 relative">
          <div class="absolute inset-y-0 left-0 w-1" :class="toastStyle(t.variant).bar"></div>

          <div
            class="w-7 h-7 rounded-lg flex items-center justify-center shrink-0 ml-1"
            :class="toastStyle(t.variant).iconBox"
          >
            <svg v-if="t.variant === 'success'" xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.4" d="M5 13l4 4L19 7" />
            </svg>
            <svg v-else-if="t.variant === 'error'" xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.2" d="M6 18L18 6M6 6l12 12" />
            </svg>
            <svg v-else-if="t.variant === 'warning'" xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z" />
            </svg>
            <svg v-else xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
          </div>

          <div class="min-w-0 flex-1 pt-0.5">
            <p class="text-sm font-bold text-on-text leading-tight">{{ t.title }}</p>
            <p v-if="t.message" class="text-xs text-on-muted mt-1 leading-relaxed">{{ t.message }}</p>
          </div>

          <button
            type="button"
            @click="dismissToast(t.id)"
            class="text-on-subtle hover:text-on-text p-1 rounded-md hover:bg-on-hover transition cursor-pointer shrink-0"
            aria-label="Dismiss notification"
          >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
      </div>
    </TransitionGroup>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { dialogState, resolveModal, dismissToast } from '../composables/useDialog'

const confirmBtnRef = ref(null)

const VARIANT_STYLES = {
  danger: {
    bar: 'bg-red-500',
    iconBox: 'bg-red-500/12 border-red-500/30 text-red-500',
    confirmBtn: 'bg-red-600 hover:bg-red-500 text-white'
  },
  warning: {
    bar: 'bg-amber-400',
    iconBox: 'bg-amber-400/15 border-amber-400/35 text-amber-500',
    confirmBtn: 'bg-amber-400 hover:opacity-90 text-black'
  },
  success: {
    bar: 'bg-on-accent',
    iconBox: 'bg-on-accent/15 border-on-accent/40 text-on-accent-text',
    confirmBtn: 'bg-on-accent hover:opacity-90 text-on-accent-fg'
  },
  error: {
    bar: 'bg-red-500',
    iconBox: 'bg-red-500/12 border-red-500/30 text-red-500',
    confirmBtn: 'bg-red-600 hover:bg-red-500 text-white'
  },
  info: {
    bar: 'bg-on-primary',
    iconBox: 'bg-on-primary/15 border-on-primary/35 text-on-primary-text',
    confirmBtn: 'bg-on-primary hover:opacity-90 text-on-primary-fg'
  }
}

const modalStyle = computed(() => {
  const v = dialogState.modal?.variant || 'warning'
  return VARIANT_STYLES[v] || VARIANT_STYLES.info
})

const toastStyle = (variant) => VARIANT_STYLES[variant] || VARIANT_STYLES.info

const handleCancel = () => {
  if (!dialogState.modal) return
  resolveModal(dialogState.modal.type === 'alert')
}

const onKeyDown = (e) => {
  if (!dialogState.modal) return
  if (e.key === 'Escape') {
    e.preventDefault()
    handleCancel()
  }
}

watch(
  () => dialogState.modal,
  async (val) => {
    if (val) {
      await nextTick()
      confirmBtnRef.value?.focus()
    }
  }
)

onMounted(() => window.addEventListener('keydown', onKeyDown))
onUnmounted(() => window.removeEventListener('keydown', onKeyDown))
</script>

<style scoped>
.dialog-fade-enter-active,
.dialog-fade-leave-active {
  transition: opacity 0.18s ease;
}
.dialog-fade-enter-active .dialog-card,
.dialog-fade-leave-active .dialog-card {
  transition: transform 0.18s ease, opacity 0.18s ease;
}
.dialog-fade-enter-from,
.dialog-fade-leave-to {
  opacity: 0;
}
.dialog-fade-enter-from .dialog-card,
.dialog-fade-leave-to .dialog-card {
  opacity: 0;
  transform: scale(0.95) translateY(6px);
}

.toast-slide-enter-active,
.toast-slide-leave-active {
  transition: all 0.22s ease;
}
.toast-slide-enter-from {
  opacity: 0;
  transform: translateX(24px);
}
.toast-slide-leave-to {
  opacity: 0;
  transform: translateX(24px);
}
</style>
