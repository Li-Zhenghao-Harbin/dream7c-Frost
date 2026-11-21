import { reactive } from 'vue'

export interface Toast {
  id: number
  text: string
  kind: 'ok' | 'error'
}

export const toastState = reactive<{ items: Toast[] }>({ items: [] })

let seq = 0

export function toast(text: string, kind: 'ok' | 'error' = 'ok'): void {
  const id = ++seq
  toastState.items.push({ id, text, kind })
  window.setTimeout(() => {
    const index = toastState.items.findIndex(item => item.id === id)
    if (index >= 0) toastState.items.splice(index, 1)
  }, kind === 'error' ? 4200 : 2400)
}
