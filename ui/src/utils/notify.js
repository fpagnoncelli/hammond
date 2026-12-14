// Toasts, confirmation dialogs and modals through Oruga's programmatic API
// (they replace this.$buefy.toast / dialog / modal).
import { useOruga } from '@oruga-ui/oruga-next'
import { errorText } from './error-text'

function open(message, variant, { duration = 3000, position = 'top' } = {}) {
  return useOruga().notification.open({
    rootClass: 'toast toast-notification',
    message: message == null ? '' : String(message),
    variant,
    duration,
    position,
    queue: true,
  })
}

export function toastSuccess(message, options) {
  return open(message, 'success', options)
}

// Takes a message or an error.
export function toastError(message, { duration = 5000, position = 'bottom' } = {}) {
  return open(message instanceof Error ? errorText(message) : message, 'danger', { duration, position })
}

export function confirmDialog({ title, message, confirmText, cancelText, onConfirm }) {
  return useOruga().dialog.open({
    title,
    content: message,
    confirmButton: confirmText,
    confirmVariant: 'primary',
    cancelButton: cancelText,
    buttonPosition: 'right',
    closeable: true,
    closeOnConfirm: true,
    closeOnEscape: true,
    closeOnBackdrop: true,
    onConfirm: () => onConfirm(),
  })
}

export function openModal(options) {
  return useOruga().modal.open(options)
}
