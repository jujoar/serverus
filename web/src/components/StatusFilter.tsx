import type { ReviewStatus } from '../api'
import { t } from '../i18n'
import Segmented from './Segmented'

const OPTIONS = ['pending', 'approved', 'denied'] as const

interface Props {
  value: ReviewStatus
  disabled?: boolean
  onChange: (value: ReviewStatus) => void
}

export default function StatusFilter({ value, disabled, onChange }: Props) {
  const options = OPTIONS.map((id) => [id, t(`filter.${id}`)] as const)
  return <Segmented label={t('filter.label')} options={options} value={value} disabled={disabled} onChange={onChange} />
}
