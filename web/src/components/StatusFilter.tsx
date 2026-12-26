import type { ReviewStatus } from '../api'

interface Props {
  value: ReviewStatus
  disabled?: boolean
  onChange: (value: ReviewStatus) => void
}

export default function StatusFilter({ value, disabled, onChange }: Props) {
  return (
    <select className="input capitalize" aria-label="Filter by status" value={value} disabled={disabled} onChange={(e) => onChange(e.target.value as ReviewStatus)}>
      {(['pending', 'approved', 'denied'] as const).map((s) => (
        <option key={s} value={s}>{s}</option>
      ))}
    </select>
  )
}
