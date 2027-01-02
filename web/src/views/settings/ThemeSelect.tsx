import Dropdown from '../../components/Dropdown'
import { previewTheme, THEMES, type Theme } from '../../hooks/useTheme'
import { useThemePreference } from '../../hooks/useThemePreference'
import { t } from '../../i18n'

// data-theme makes the swatch resolve that theme's tokens.
const swatch = (id: Theme) => (
  <span data-theme={id} className="flex h-6 w-12 shrink-0 items-center justify-center gap-1 rounded border border-line-strong bg-page">
    <span className="size-2.5 rounded-full bg-surface-hover ring-1 ring-line-strong" />
    <span className="size-2.5 rounded-full bg-fg" />
    <span className="size-2.5 rounded-full bg-accent" />
  </span>
)

/** The account's theme. Looking through the list shows each before it is picked. */
export default function ThemeSelect() {
  const { theme, choose, error, saved } = useThemePreference()
  const options = THEMES.map(([id, label]) => ({ id, label: 'key' in label ? t(label.key) : label.name, preview: swatch(id) }))

  return (
    <div className="card flex flex-col gap-3" data-theme-select>
      <div className="flex flex-wrap items-center gap-2">
        <h3 id="theme-label" className="eyebrow mr-auto">{t('settings.theme')}</h3>
        <span className="badge text-info">{t('settings.synced')}</span>
      </div>
      <p className="text-sm text-muted">{t('settings.syncedHint')}</p>
      <Dropdown labelledBy="theme-label" options={options} value={theme} onSelect={choose} onPreview={previewTheme} />
      {error && <p role="alert" className="notice text-sm">{t('settings.themeNotSaved', { error })}</p>}
      <p role="status" className="sr-only">{saved && t('settings.themeSaved')}</p>
    </div>
  )
}
