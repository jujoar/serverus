import { arrowKeys } from '../hooks/arrowKeys'
import { browserLocale, LANGUAGES, t, type Language } from '../i18n'
import Icon from './Icon'

interface Props {
  labelledBy: string
  language: Language
  onChange: (language: Language) => void
}

/** A radio group that behaves like ThemePicker's. */
export default function LanguagePicker({ labelledBy, language, onChange }: Props) {
  const detected = LANGUAGES.find(([id]) => id === browserLocale())![1]
  const options: (readonly [Language, string])[] = [['', t('settings.languageAuto', { language: detected })], ...LANGUAGES]

  return (
    <div className="grid grid-cols-1 gap-2 sm:grid-cols-2" role="radiogroup" aria-labelledby={labelledBy} onKeyDown={arrowKeys}>
      {options.map(([id, name]) => (
        <button
          key={id}
          type="button"
          role="radio"
          aria-checked={language === id}
          tabIndex={language === id ? 0 : -1}
          // A language's own name is read out in that language.
          lang={id || undefined}
          className="btn-toggle flex items-center gap-3 px-3 text-sm"
          data-focusable
          onClick={() => onChange(id)}
        >
          <span className="mr-auto min-w-0">{name}</span>
          {language === id && <Icon name="check" className="size-5 text-accent" />}
        </button>
      ))}
    </div>
  )
}
