import Check from '../../components/Check'
import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import type { ScoreCard } from '../../hooks/useScoreCard'
import { THEMES } from '../../hooks/useTheme'
import { t } from '../../i18n'
import { ASPECTS, CARD_STYLES, type CardStyle } from '../../scorecard/card'

const FORMATS = { '9:16': 'scorecard.story', '1:1': 'scorecard.square', '16:9': 'scorecard.wide' } as const
const TOGGLES = [['showPlayer', 'scorecard.player'], ['showCharter', 'scorecard.charter'], ['showWatermark', 'scorecard.watermark']] as const

function styleName(style: CardStyle) {
  if (style === 'light') return t('scorecard.lightStyle')
  const theme = THEMES.find(([id]) => id === style)![1]
  return 'name' in theme ? theme.name : t(theme.key)
}

/** The format, the style and what else the card shows. */
export default function CardOptions({ card: { prefs, change } }: { card: ScoreCard }) {
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-col gap-1.5">
        <h3 className="eyebrow">{t('scorecard.format')}</h3>
        <div onKeyDown={arrowKeys}>
          <Segmented label={t('scorecard.format')} options={ASPECTS.map((id) => [id, id] as const)} value={prefs.aspect} onChange={(aspect) => change({ aspect })} />
        </div>
        <p className="text-sm text-muted">{t(FORMATS[prefs.aspect])}</p>
      </div>
      <div className="flex flex-col gap-1.5">
        <h3 className="eyebrow">{t('scorecard.style')}</h3>
        <div onKeyDown={arrowKeys}>
          <Segmented label={t('scorecard.style')} options={CARD_STYLES.map((id) => [id, styleName(id)] as const)} value={prefs.style} onChange={(style) => change({ style })} className="grid-cols-2" />
        </div>
      </div>
      <label className="field">
        {t('scorecard.player')}
        <input className="input" data-focusable maxLength={32} autoComplete="nickname" value={prefs.player} onChange={(e) => change({ player: e.target.value })} />
      </label>
      <div className="flex flex-col gap-1">
        <h3 className="eyebrow">{t('scorecard.showOnCard')}</h3>
        <div className="flex flex-wrap gap-x-4">
          {TOGGLES.map(([key, label]) => (
            <Check key={key} checked={prefs[key]} label={t(label)} className="min-h-11 px-1" onClick={() => change({ [key]: !prefs[key] })}>
              {t(label)}
            </Check>
          ))}
        </div>
      </div>
    </div>
  )
}
