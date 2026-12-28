import type { ReviewStatus } from '../api'
import Segmented from './Segmented'

const OPTIONS = [['pending', 'Pending'], ['approved', 'Approved'], ['denied', 'Denied']] as const

interface Props {
  value: ReviewStatus
  disabled?: boolean
  onChange: (value: ReviewStatus) => void
}

export default function StatusFilter({ value, disabled, onChange }: Props) {
  return <Segmented label="Filter by status" options={OPTIONS} value={value} disabled={disabled} onChange={onChange} />
}
