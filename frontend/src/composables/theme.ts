// 主题只有两套：明亮与暗黑。
// 界面颜色全在 theme.css 的变量里，这里只管「切哪一套」和编辑器默认配色。

import type { Settings, ThemeName } from '../types'
import { api } from '../api'

export interface ThemePreset {
  label: string
  textColor: string
  backgroundColor: string
}

/** 每套主题的编辑器默认配色；用户自己改过颜色就不再跟随。 */
export const THEME_PRESETS: Record<ThemeName, ThemePreset> = {
  light: { label: '明亮', textColor: '#0f172a', backgroundColor: '#ffffff' },
  dark: { label: '暗黑', textColor: '#e3e7ef', backgroundColor: '#1b1d24' },
}

export const THEME_OPTIONS: { value: ThemeName; label: string }[] = [
  { value: 'light', label: THEME_PRESETS.light.label },
  { value: 'dark', label: THEME_PRESETS.dark.label },
]

const STORAGE_KEY = 'frost-theme'

export function normalizeTheme(value: string | undefined): ThemeName {
  return value === 'dark' ? 'dark' : 'light'
}

export function applyTheme(theme: ThemeName): void {
  document.documentElement.dataset.theme = theme
  try {
    localStorage.setItem(STORAGE_KEY, theme)
  } catch {
    /* 隐私模式写不了本地存储，忽略即可 */
  }
  // 原生窗口（标题栏、缩放露出的边框）跟着换色，浏览器预览里没有后端，静默忽略。
  void api.setWindowTheme(theme).catch(() => undefined)
}

/** 启动时先用上次的主题，免得暗色用户看到一帧白屏。 */
export function restoreTheme(): void {
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (saved) applyTheme(normalizeTheme(saved))
  } catch {
    /* 读不到就保持明亮 */
  }
}

/**
 * 切主题时同步编辑器配色：某个颜色还等于旧主题的默认值，说明用户没自定义过，
 * 就跟着换到新主题；用户改过的颜色原样保留。
 */
export function withThemeColors(settings: Settings, next: ThemeName): Settings {
  const prev = THEME_PRESETS[normalizeTheme(settings.theme)]
  const target = THEME_PRESETS[next]
  return {
    ...settings,
    theme: next,
    textColor: settings.textColor.toLowerCase() === prev.textColor ? target.textColor : settings.textColor,
    backgroundColor:
      settings.backgroundColor.toLowerCase() === prev.backgroundColor ? target.backgroundColor : settings.backgroundColor,
  }
}
