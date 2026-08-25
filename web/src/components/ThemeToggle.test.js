import { render, screen } from '@testing-library/svelte'
import { afterEach, describe, expect, it } from 'vitest'
import ThemeToggle from './ThemeToggle.svelte'
import { THEME_KEY } from '../lib/theme.js'

describe('ThemeToggle', () => {
  afterEach(() => {
    document.documentElement.classList.remove('light', 'dark')
    localStorage.removeItem(THEME_KEY)
  })

  it('switches the document to light mode', async () => {
    render(ThemeToggle)
    const button = screen.getByRole('button', { name: /Ativar modo claro/i })
    await button.click()
    expect(document.documentElement.classList.contains('light')).toBe(true)
    expect(screen.getByRole('button', { name: /Ativar modo escuro/i })).toBeInTheDocument()
  })

  it('renders an icon-only control for the sidebar', () => {
    render(ThemeToggle, { props: { variant: 'icon' } })
    const button = screen.getByRole('button', { name: /Ativar modo claro/i })
    expect(button.textContent.trim()).toBe('')
    expect(button.querySelector('svg')).toBeTruthy()
  })
})
