import Dropdown from '../../components/Dropdown'
import Icon from '../../components/Icon'
import { useLanguagePreference } from '../../hooks/useLanguagePreference'
import { browserLocale, LANGUAGES, previewLanguage, t, type Language } from '../../i18n'

const code = (id: string) => <span className="font-mono text-xs text-muted uppercase">{id}</span>

/** The account's language. Looking through the list shows each before it is picked. */
export default function LanguageSelect() {
  const { language, choose, error, saved } = useLanguagePreference()
  const detected = LANGUAGES.find(([id]) => id === browserLocale())![1]
  const options = [
    { id: '' as Language, label: t('settings.languageAuto', { language: detected }), preview: <Icon name="globe" /> },
    // Each in its own language, so that it can always be found.
    ...LANGUAGES.map(([id, name]) => ({ id: id as Language, label: name, lang: id, preview: code(id) })),
  ]

  return (
    <div className="card flex flex-col gap-3" data-language-select>
      {/* first in the panel, with a globe: findable in a language picked by mistake */}
      <div className="flex flex-wrap items-center gap-2">
        <Icon name="globe" />
        <h3 id="language-label" className="eyebrow mr-auto">{t('settings.language')}</h3>
        <span className="badge text-info">{t('settings.synced')}</span>
      </div>
      <Dropdown labelledBy="language-label" options={options} value={language} onSelect={choose} onPreview={previewLanguage} />
      <p className="text-sm text-muted">{t('settings.languageAutoHint')}</p>
      {error && <p role="alert" className="notice text-sm">{t('settings.languageNotSaved', { error })}</p>}
      <p role="status" className="sr-only">{saved && t('settings.languageSaved')}</p>
    </div>
  )
}
