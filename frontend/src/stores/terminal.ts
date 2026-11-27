/**
 * 终端页签的会话状态：日志、命令历史、CGFC 的当前选择（图形 / 函数）与 ans。
 * 放在 store 里，收起面板或切到「输出」页签都不会丢。
 */
import { defineStore } from 'pinia'
import { ref } from 'vue'

import { defaultCgfcState, runCgfc, VERSION_LINE, type CgfcLine, type CgfcState } from '../tools/cgfc'

export type TermKind = 'in' | 'out' | 'err' | 'hint'

export interface TermLine {
  kind: TermKind
  text: string
}

export const useTerminal = defineStore('terminal', () => {
  const lines = ref<TermLine[]>([
    { kind: 'hint', text: `${VERSION_LINE}　几何 / 函数命令行` },
    { kind: 'hint', text: 'g.shape 0,1 · g.method 0 · g.print 3,4,5　｜　f.type 0 · f.print 2,1 · f.calc 3　｜　cls · ver · exit' },
  ])
  const state = ref<CgfcState>(defaultCgfcState())
  const history = ref<string[]>([])

  /** 执行一条命令；返回是否要收起终端（exit）。 */
  function run(raw: string): boolean {
    const text = raw.trim()
    if (!text) return false
    if (history.value[history.value.length - 1] !== text) history.value.push(text)
    if (history.value.length > 100) history.value.shift()

    const result = runCgfc(text, state.value)
    if (result.clear) {
      lines.value = []
    } else {
      lines.value.push(...result.lines)
    }
    if (lines.value.length > 500) lines.value.splice(0, lines.value.length - 500)
    return Boolean(result.exit)
  }

  function clear(): void {
    lines.value = []
  }

  return { lines, state, history, run, clear }
})

export type { CgfcLine, CgfcState }
