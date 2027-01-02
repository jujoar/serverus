import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import { useUiScale } from '../../hooks/useUiScale'
import { t } from '../../i18n'
import ControllerIcons from './ControllerIcons'
import LanguageSelect from './LanguageSelect'
import NavTabs from './NavTabs'
import SpotifyPlaylists from './SpotifyPlaylists'
import ThemeSelect from './ThemeSelect'

const SCALES = ['auto', 'desktop', 'tv'] as const

export default function Appearance({ isAdmin }: { isAdmin: boolean }) {
  const [scale, setScale] = useUiScale()

  return (
    <>
      <LanguageSelect />
      <ThemeSelect />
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
      {isAdmin && <SpotifyPlaylists />}
    </>
  )
}
