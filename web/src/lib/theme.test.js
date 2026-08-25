import { afterEach, describe, expect, it } from 'vitest'
import { THEME_EVENT, THEME_KEY, applyTheme, normalizeTheme, persistTheme, readStoredTheme, toggleTheme } from './theme.js'

describe('normalizeTheme', () => {
  it('only accepts light or dark', () => {
    expect(normalizeTheme('light')).toBe('light')
    expect(normalizeTheme('dark')).toBe('dark')
    expect(normalizeTheme('nope')).toBe('dark')
  })
})

describe('theme persistence', () => {
  afterEach(() => {
    document.documentElement.classList.remove('light', 'dark')
    localStorage.removeItem(THEME_KEY)
  })

  it('applies light class and theme-color', () => {
    document.head.innerHTML = '<meta name="theme-color" content="#131313" />'
    applyTheme('light')
    expect(document.documentElement.classList.contains('light')).toBe(true)
    expect(document.documentElement.classList.contains('dark')).toBe(false)
    expect(document.querySelector('meta[name="theme-color"]').getAttribute('content')).toBe('#f4efee')
  })

  it('toggles stored preference', () => {
    const store = { value: 'dark', getItem() { return this.value }, setItem(_, v) { this.value = v } }
    expect(readStoredTheme(store)).toBe('dark')
    expect(toggleTheme('dark', store)).toBe('light')
    expect(store.value).toBe('light')
    expect(persistTheme('dark', store)).toBe('dark')
  })

  it('notifies other toggles when the theme changes', () => {
    const seen = []
    const onChange = (event) => seen.push(event.detail)
    window.addEventListener(THEME_EVENT, onChange)
    persistTheme('light')
    window.removeEventListener(THEME_EVENT, onChange)
    expect(seen).toEqual(['light'])
  })
})
