export interface ToastItem {
  id: number;
  message: string;
  error: boolean;
}

export const toasts = $state<ToastItem[]>([]);
let next = 0;

export function dismiss(id: number) {
  const index = toasts.findIndex((toast) => toast.id === id);
  if (index >= 0) toasts.splice(index, 1);
}

/** A success disappears after 3 s. */
export function success(message: string) {
  const id = ++next;
  toasts.push({ id, message, error: false });
  setTimeout(() => dismiss(id), 3000);
}

/** An error stays until dismissed. */
export function failure(message: string) {
  toasts.push({ id: ++next, message, error: true });
}
