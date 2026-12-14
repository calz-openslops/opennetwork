import { reactive } from 'vue'

// Singleton reactive state shared across the entire application
export const dialogState = reactive({
  modal: null, // { type: 'confirm'|'alert', variant: 'danger'|'warning'|'info'|'success', title, message, confirmText, cancelText, resolve }
  toasts: []   // [{ id, variant, title, message, duration }]
})

let toastSeq = 0

function openModal(options) {
  return new Promise((resolve) => {
    // If another modal is somehow open, safely dismiss it first
    if (dialogState.modal && dialogState.modal.resolve) {
      dialogState.modal.resolve(false)
    }
    dialogState.modal = {
      type: options.type || 'confirm',
      variant: options.variant || 'warning',
      title: options.title || 'Are you sure?',
      message: options.message || '',
      confirmText: options.confirmText || 'Confirm',
      cancelText: options.cancelText || 'Cancel',
      resolve
    }
  })
}

export function resolveModal(result) {
  if (!dialogState.modal) return
  const { resolve } = dialogState.modal
  dialogState.modal = null
  if (resolve) resolve(result)
}

export function dismissToast(id) {
  const idx = dialogState.toasts.findIndex((t) => t.id === id)
  if (idx !== -1) dialogState.toasts.splice(idx, 1)
}

function pushToast(variant, title, message = '', duration = 4200) {
  const id = ++toastSeq
  dialogState.toasts.push({ id, variant, title, message, duration })
  if (duration > 0) {
    setTimeout(() => dismissToast(id), duration)
  }
  return id
}

export function useDialog() {
  return {
    confirm: (options) =>
      openModal({
        type: 'confirm',
        variant: 'warning',
        confirmText: 'Confirm',
        cancelText: 'Cancel',
        ...(typeof options === 'string' ? { message: options } : options)
      }),
    alert: (options) =>
      openModal({
        type: 'alert',
        variant: 'info',
        confirmText: 'OK',
        ...(typeof options === 'string' ? { message: options } : options)
      }),
    toast: {
      success: (title, message = '', duration = 4000) => pushToast('success', title, message, duration),
      error: (title, message = '', duration = 5500) => pushToast('error', title, message, duration),
      warning: (title, message = '', duration = 4800) => pushToast('warning', title, message, duration),
      info: (title, message = '', duration = 4000) => pushToast('info', title, message, duration)
    }
  }
}
