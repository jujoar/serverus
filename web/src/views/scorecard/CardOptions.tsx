import Segmented from '../../components/Segmented'
import Switch from '../../components/Switch'
import { arrowKeys } from '../../hooks/arrowKeys'
import { FIELDS, type Field, type ScoreCard } from '../../hooks/useScoreCard'
import { THEMES } from '../../hooks/useTheme'
import { t, tValue, type Key } from '../../i18n'
import { ASPECTS, CARD_STYLES, type CardStyle } from '../../scorecard/card'
import { capitalize, instrumentName } from '../../scorecard/stats'

const FORMATS = { '9:16': 'scorecard.story', '1:1': 'scorecard.square', '16:9': 'scorecard.wide' } as const
const LABELS: Record<Field, Key> = {
  showPlayer: 'scorecard.player',
  showScore: 'scorecard.score',
  showPercent: 'scorecard.percentage',
  showNotes: 'scorecard.notes',
  showStars: 'scorecard.starsFc',
  showInstrument: 'scorecard.instrumentDifficulty',
  showSpeed: 'scorecard.songSpeed',
  showDetails: 'scorecard.details',
  showBranding: 'scorecard.branding',
}

function styleName(style: CardStyle) {
  if (style === 'light') return t('scorecard.lightStyle')
  const theme = THEMES.find(([id]) => id === style)![1]
  return 'name' in theme ? theme.name : t(theme.key)
}

/** Who of a game of several is on the card, and the band's result. */
function Players({ card: { lineup, present, togglePlayer, prefs, change } }: { card: ScoreCard }) {
  if (!lineup) return null
  return (
    <div className="flex flex-col gap-1" data-card-players>
      <h3 className="eyebrow">{t('scorecard.players')}</h3>
      {lineup.map((s, i) => (
        <Switch key={i} checked={present(i)} onChange={() => togglePlayer(i)} hint={`${capitalize(instrumentName(s.instrument))} · ${tValue('difficulty', s.difficulty)}`}>
          {s.player || t('scorecard.playerN', { number: i + 1 })}
        </Switch>
      ))}
      {!!lineup[0].band_score && (
        <Switch checked={prefs.showBand} onChange={(showBand) => change({ showBand })}>{t('scorecard.band')}</Switch>
      )}
    </div>
  )
}

/** The format, the style and what else the card shows. */
export default function CardOptions({ card }: { card: ScoreCard }) {
  const { prefs, change, lineup, notes } = card
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-col gap-1.5">
        <h3 className="eyebrow">{t('scorecard.format')}</h3>
        <div onKeyDown={arrowKeys} data-card-format>
          <Segmented label={t('scorecard.format')} options={ASPECTS.map((id) => [id, id === '9:16' ? t('scorecard.storyShort') : id] as const)} value={prefs.aspect} onChange={(aspect) => change({ aspect })} />
        </div>
        <p className="text-sm text-muted">{t(FORMATS[prefs.aspect])}</p>
      </div>
      <div className="flex flex-col gap-1.5">
        <h3 className="eyebrow">{t('scorecard.style')}</h3>
        <div onKeyDown={arrowKeys}>
          <Segmented label={t('scorecard.style')} options={CARD_STYLES.map((id) => [id, styleName(id)] as const)} value={prefs.style} onChange={(style) => change({ style })} className="grid-cols-2" />
        </div>
      </div>
      <Players card={card} />
      <div className="flex flex-col gap-1" data-card-fields>
        <h3 className="eyebrow">{t('scorecard.showOnCard')}</h3>
        {FIELDS.map((field) => {
          const missing = field === 'showNotes' && !notes
          return (
            <Switch key={field} checked={prefs[field] && !missing} disabled={missing} hint={missing ? t('scorecard.notesUnavailable') : undefined} onChange={(on) => change({ [field]: on })}>
              {t(LABELS[field])}
            </Switch>
          )
        })}
      </div>
      {/* YARG names the players of a game of several. */}
      {!lineup && prefs.showPlayer && (
        <label className="field">
          {t('scorecard.player')}
          <input className="input" data-focusable maxLength={32} autoComplete="nickname" placeholder={card.data.players[0]?.name} value={prefs.player} onChange={(e) => change({ player: e.target.value })} />
        </label>
      )}
    </div>
  )
}
