import Icon from '../../components/Icon'
import LanguagePicker from '../../components/LanguagePicker'
import Segmented from '../../components/Segmented'
import ThemePicker from '../../components/ThemePicker'
import { arrowKeys } from '../../hooks/arrowKeys'
import { useLanguagePreference } from '../../hooks/useLanguagePreference'
import { useThemePreference } from '../../hooks/useThemePreference'
import { useUiScale } from '../../hooks/useUiScale'
import { t } from '../../i18n'
import ControllerIcons from './ControllerIcons'
import NavTabs from './NavTabs'

const SCALES = ['auto', 'desktop', 'tv'] as const

export default function Appearance() {
  const { theme, choose, error, saved } = useThemePreference()
  const [scale, setScale] = useUiScale()
  const language = useLanguagePreference()

  return (
    <>
      {/* first, with a globe: findable in a language picked by mistake */}
      <div className="card flex flex-col gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <Icon name="globe" />
          <h3 id="language-label" className="eyebrow mr-auto">{t('settings.language')}</h3>
          <span className="badge text-info">{t('settings.synced')}</span>
        </div>
        <p className="text-sm text-muted">{t('settings.languageAutoHint')}</p>
        <LanguagePicker labelledBy="language-label" language={language.language} onChange={language.choose} />
        {language.error && <p role="alert" className="notice text-sm">{t('settings.languageNotSaved', { error: language.error })}</p>}
        <p role="status" className="sr-only">{language.saved && t('settings.languageSaved')}</p>
      </div>
      <div className="card flex flex-col gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <h3 id="theme-label" className="eyebrow mr-auto">{t('settings.theme')}</h3>
          <span className="badge text-info">{t('settings.synced')}</span>
        </div>
        <p className="text-sm text-muted">{t('settings.syncedHint')}</p>
        <ThemePicker labelledBy="theme-label" theme={theme} onChange={choose} />
        {error && <p role="alert" className="notice text-sm">{t('settings.themeNotSaved', { error })}</p>}
        <p role="status" className="sr-only">{saved && t('settings.themeSaved')}</p>
      </div>
      <div className="card flex flex-col gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <h3 className="eyebrow mr-auto">{t('settings.scale')}</h3>
          <span className="badge">{t('common.thisDevice')}</span>
        </div>
        <div onKeyDown={arrowKeys}>
          <Segmented label={t('settings.scale')} options={SCALES.map((id) => [id, t(`scale.${id}`)] as const)} value={scale} onChange={setScale} />
        </div>
        <p className="text-sm text-muted">{t('settings.scaleHint')}</p>
      </div>
      <ControllerIcons />
      <NavTabs />
    </>
  )
}
