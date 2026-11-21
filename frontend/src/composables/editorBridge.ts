const editors = new Map<number, HTMLTextAreaElement>()

export function registerEditor(pane: number, element: HTMLTextAreaElement | null): void {
  if (element) {
    editors.set(pane, element)
  } else {
    editors.delete(pane)
  }
}

export function editorFor(pane: number): HTMLTextAreaElement | null {
  return editors.get(pane) ?? null
}

export function selectionOf(pane: number): { start: number; end: number } {
  const el = editorFor(pane)
  if (!el) return { start: 0, end: 0 }
  return { start: el.selectionStart, end: el.selectionEnd }
}

export function restoreSelection(pane: number, start: number, end: number): void {
  const el = editorFor(pane)
  if (!el) return
  el.focus()
  el.setSelectionRange(start, end)
}
