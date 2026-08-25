export const THEME_KEY = 'atelie-theme'
export const THEME_EVENT = 'atelie-theme'
export const THEME_DARK = 'dark'
export const THEME_LIGHT = 'light'

const COLORS = {
  [THEME_DARK]: '#131313',
  [THEME_LIGHT]: '#f4efee',
}

export function normalizeTheme(value) {
  return value === THEME_LIGHT ? THEME_LIGHT : THEME_DARK
}

export function applyTheme(theme, root = typeof document === 'undefined' ? null : document.documentElement) {
  const next = normalizeTheme(theme)
  if (!root) return next
  root.classList.toggle('light', next === THEME_LIGHT)
  root.classList.toggle('dark', next === THEME_DARK)
  const meta = root.ownerDocument?.querySelector('meta[name="theme-color"]')
  if (meta) meta.setAttribute('content', COLORS[next])
  return next
}

export function readStoredTheme(store = defaultStore()) {
  try {
    return normalizeTheme(store?.getItem(THEME_KEY))
  } catch {
    return THEME_DARK
  }
}

export function persistTheme(theme, store = defaultStore(), root) {
  const next = applyTheme(theme, root)
  try {
    store?.setItem(THEME_KEY, next)
  } catch {
    /* private mode */
  }
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent(THEME_EVENT, { detail: next }))
  }
  return next
}

export function toggleTheme(current, store = defaultStore(), root) {
  return persistTheme(normalizeTheme(current) === THEME_LIGHT ? THEME_DARK : THEME_LIGHT, store, root)
}

function defaultStore() {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage
  } catch {
    return null
  }
}
