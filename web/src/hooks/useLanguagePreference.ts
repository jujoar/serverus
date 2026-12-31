import { setLanguage, useLanguage, type Language } from '../i18n'
import { useSavePreference } from './useSavePreference'

/** The language, applied at once and then saved to the logged-in account. */
export function useLanguagePreference() {
  const language = useLanguage()
  const [error, save, saved] = useSavePreference('language')

  function choose(next: Language) {
    setLanguage(next)
    save(next)
  }

  return { language, choose, error, saved }
}
