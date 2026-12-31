import Segmented from '../../components/Segmented'
import ThemePicker from '../../components/ThemePicker'
import { arrowKeys } from '../../hooks/arrowKeys'
import { useThemePreference } from '../../hooks/useThemePreference'
import { useUiScale } from '../../hooks/useUiScale'

const SCALES = [['auto', 'Auto'], ['desktop', 'Desktop'], ['tv', 'TV']] as const

export default function Appearance() {
  const { theme, choose, error } = useThemePreference()
  const [scale, setScale] = useUiScale()

  return (
    <>
      <div className="card flex flex-col gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <h3 id="theme-label" className="eyebrow mr-auto">Theme</h3>
          <span className="badge text-info">Synced</span>
        </div>
        <p className="text-sm text-muted">Follows your account to every device that signs in to this node.</p>
        <ThemePicker labelledBy="theme-label" theme={theme} onChange={choose} />
        {error && <p role="alert" className="notice text-sm">Theme applied here, but not saved to your account: {error}</p>}
      </div>
      <div className="card flex flex-col gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <h3 className="eyebrow mr-auto">UI scale</h3>
          <span className="badge">This device</span>
        </div>
        <div onKeyDown={arrowKeys}>
          <Segmented label="UI scale" options={SCALES} value={scale} onChange={setScale} />
        </div>
        <p className="text-sm text-muted">Only affects this device.</p>
      </div>
    </>
  )
}
