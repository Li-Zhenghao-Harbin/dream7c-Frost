/**
 * 拖拽通用：按下后监听 window 的 mousemove / mouseup，松手即解绑。
 * 拖拽期间给 body 加 `dragging`，全局光标与选区都由样式统一接管。
 */
import { ref } from 'vue'

export function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value))
}

export function beginDrag(onMove: (event: MouseEvent) => void): void {
  document.body.classList.add('dragging')
  const move = (event: MouseEvent) => onMove(event)
  const stop = () => {
    document.body.classList.remove('dragging')
    window.removeEventListener('mousemove', move)
    window.removeEventListener('mouseup', stop)
  }
  window.addEventListener('mousemove', move)
  window.addEventListener('mouseup', stop)
}

/**
 * 左右两栏之间拖拽调宽：宽度按像素记住，下次打开沿用。
 * 上限同时受窗口宽度约束，窄窗口下不会把图形区挤没。
 */
export function useSplitWidth(storageKey: string, initial: number, min = 260, max = 560) {
  const stored = Number(localStorage.getItem(storageKey) ?? '')
  const width = ref(Number.isFinite(stored) && stored > 0 ? clamp(stored, min, max) : initial)

  function onDown(event: MouseEvent): void {
    event.preventDefault()
    const startX = event.clientX
    const startWidth = width.value
    beginDrag(now => {
      const upper = Math.max(min, Math.min(max, window.innerWidth * 0.5))
      width.value = clamp(startWidth + now.clientX - startX, min, upper)
    })
    // 松手才落盘，拖动过程中不写 localStorage。
    window.addEventListener('mouseup', () => localStorage.setItem(storageKey, String(Math.round(width.value))), {
      once: true,
    })
  }

  return { width, onDown }
}
