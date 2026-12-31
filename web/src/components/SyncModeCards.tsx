import type { SyncMode } from '../api'
import { t } from '../i18n'

const MODES = [
  { value: 'read_write', title: 'syncMode.readWriteTitle', description: 'syncMode.readWriteBody' },
  { value: 'read_only', title: 'syncMode.readOnlyTitle', description: 'syncMode.readOnlyBody' },
] as const

interface Props {
  value: SyncMode
  disabled?: boolean
  onChange: (value: SyncMode) => void
}

export default function SyncModeCards({ value, disabled, onChange }: Props) {
  return (
    <div role="group" aria-label={t('syncMode.label')} className="flex flex-col gap-2">
      <p className="text-sm font-semibold">{t('syncMode.label')}</p>
      {MODES.map((m) => (
        <button key={m.value} type="button" className="btn-toggle" aria-pressed={value === m.value} disabled={disabled} onClick={() => onChange(m.value)}>
          <strong className="block">{t(m.title)}</strong>
          <span className="block text-sm font-normal text-muted">{t(m.description)}</span>
        </button>
      ))}
    </div>
  )
}
