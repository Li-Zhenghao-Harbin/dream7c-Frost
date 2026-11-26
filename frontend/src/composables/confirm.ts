import { reactive } from 'vue'

export interface ConfirmOptions {
  title: string
  message: string
  confirmText?: string
  cancelText?: string
  danger?: boolean
  /** 不显示「取消」按钮：只能点右上角 × 放弃。 */
  hideCancel?: boolean
}

interface ConfirmState extends ConfirmOptions {
  open: boolean
  resolve: ((value: boolean) => void) | null
}

export const confirmState = reactive<ConfirmState>({
  open: false,
  title: '',
  message: '',
  confirmText: '确认',
  cancelText: '取消',
  danger: false,
  hideCancel: false,
  resolve: null,
})

export function askConfirm(options: ConfirmOptions): Promise<boolean> {
  if (confirmState.resolve) {
    confirmState.resolve(false)
  }
  confirmState.title = options.title
  confirmState.message = options.message
  confirmState.confirmText = options.confirmText ?? '确认'
  confirmState.cancelText = options.cancelText ?? '取消'
  confirmState.danger = options.danger ?? false
  confirmState.hideCancel = options.hideCancel ?? false
  confirmState.open = true
  return new Promise<boolean>(resolve => {
    confirmState.resolve = resolve
  })
}

export function resolveConfirm(value: boolean): void {
  confirmState.open = false
  const resolve = confirmState.resolve
  confirmState.resolve = null
  resolve?.(value)
}
