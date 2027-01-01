import Check from '../../components/Check'
import type { Custom } from '../../hooks/useScoreCard'
import { t, tValue } from '../../i18n'
import { capitalize, instrumentName } from '../../scorecard/stats'

const INSTRUMENTS = ['guitar', 'bass', 'rhythm', 'guitarcoop', 'keys', 'drums', 'drumsPro', 'guitarghl', 'bassghl']
const DIFFICULTIES = ['expert', 'hard', 'medium', 'easy']
const STARS = ['7', '6', '5', '4', '3', '2', '1', '0']
const NUMBERS = [['score', 'scorecard.score', 999_999_999], ['percent', 'scorecard.accuracy', 100], ['speed', 'scorecard.speed', 9999]] as const

/** The fields of a score typed in; all optional. */
export default function CustomScore({ value, onChange }: { value: Custom; onChange: (next: Custom) => void }) {
  const set = (change: Partial<Custom>) => onChange({ ...value, ...change })
  const select = (field: 'instrument' | 'difficulty' | 'stars', label: string, options: string[], name: (id: string) => string) => (
    <label className="field">
      {label}
      <select className="input" data-focusable value={value[field]} onChange={(e) => set({ [field]: e.target.value })}>
        <option value="">{t('scorecard.unset')}</option>
        {options.map((id) => <option key={id} value={id}>{name(id)}</option>)}
      </select>
    </label>
  )

  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-2 text-sm text-muted">{t('scorecard.optional')}</legend>
      <div className="grid grid-cols-[repeat(auto-fit,minmax(9rem,1fr))] gap-2">
        {select('instrument', t('scorecard.instrument'), INSTRUMENTS, (id) => capitalize(instrumentName(id)))}
        {select('difficulty', t('scorecard.difficulty'), DIFFICULTIES, (id) => tValue('difficulty', id))}
        {NUMBERS.map(([field, label, max]) => (
          <label key={field} className="field">
            {t(label)}
            <input className="input" data-focusable type="number" inputMode="numeric" min={0} max={max} value={value[field]} onChange={(e) => set({ [field]: e.target.value })} />
          </label>
        ))}
        {select('stars', t('scorecard.stars'), STARS, (id) => `${id}★`)}
      </div>
      <Check checked={value.fullCombo} label={t('scorecard.fc')} className="min-h-11 justify-start self-start px-1" onClick={() => set({ fullCombo: !value.fullCombo })}>
        {t('scorecard.fc')}
      </Check>
    </fieldset>
  )
}
