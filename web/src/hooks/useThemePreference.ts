import { useSavePreference } from './useSavePreference'
import { useTheme, type Theme } from './useTheme'

/** The theme, applied at once and then saved to the logged-in account. */
export function useThemePreference() {
  const [theme, setTheme] = useTheme()
  const [error, save, saved] = useSavePreference('theme')

  function choose(next: Theme) {
    setTheme(next)
    save(next)
  }

  return { theme, choose, error, saved }
}
