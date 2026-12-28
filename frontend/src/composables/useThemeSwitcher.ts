import { useTheme } from 'vuetify'

export const themes = [
  { value: 'light', icon: 'mdi-white-balance-sunny' },
  { value: 'dark', icon: 'mdi-moon-waning-crescent' },
  { value: 'system', icon: 'mdi-laptop' },
]

// The redesigned pages follow the theme through the `dark` class on <html>,
// the same switch Vuetify's own theme uses.
function applyDarkClass(th: string) {
  const dark = th === 'dark' || (th === 'system' && typeof window.matchMedia === 'function' && window.matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.classList.toggle('dark', dark)
}

export function initTheme() {
  const saved = localStorage.getItem('theme') ?? 'system'
  applyDarkClass(saved)
  if (typeof window.matchMedia === 'function') {
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
      if ((localStorage.getItem('theme') ?? 'system') === 'system') applyDarkClass('system')
    })
  }
}

export function useThemeSwitcher() {
  const theme = useTheme()

  const changeTheme = (th: string) => {
    theme.change(th)
    localStorage.setItem('theme', th)
    applyDarkClass(th)
  }

  const isActiveTheme = (th: string) => {
    return (localStorage.getItem('theme') ?? 'system') === th
  }

  return { themes, changeTheme, isActiveTheme }
}
