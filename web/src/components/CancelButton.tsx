import { useHandOff } from '../hooks/useHandOff'
import { t } from '../i18n'
import Icon from './Icon'

interface Props {
  name: string // of the song
  busy: boolean
  onCancel: () => void
  onLost: () => void // moves focus on when the button goes away
}

export default function CancelButton({ name, busy, onCancel, onLost }: Props) {
  const ref = useHandOff(onLost)
  return (
    // aria-disabled rather than disabled, which would drop the focus.
    <button ref={ref} type="button" className="btn-secondary shrink-0 text-sm text-danger" data-focusable aria-label={t('downloads.cancelNamed', { name })} aria-disabled={busy || undefined} onClick={() => !busy && onCancel()}>
      <Icon name="close" className="size-4" />
      {t(busy ? 'downloads.cancelling' : 'action.cancel')}
    </button>
  )
}
