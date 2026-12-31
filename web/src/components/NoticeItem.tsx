import type { Notice } from '../api'
import type { Inbox } from '../hooks/useNotifications'
import { formatRelative, t, tValue } from '../i18n'

const UNITS: [Intl.RelativeTimeFormatUnit, number][] = [['day', 86400], ['hour', 3600], ['minute', 60]]

function ago(time: string) {
  const seconds = (Date.now() - Date.parse(time)) / 1000
  const unit = UNITS.find(([, size]) => seconds >= size)
  return unit ? formatRelative(-Math.floor(seconds / unit[1]), unit[0]) : t('bell.justNow')
}

// Also covers notifications stored before their link_tab named a sub-tab.
export const KIND_LINKS: Record<string, string> = { access_request: 'admin:access', song_request: 'admin:songs' }

function Decision({ notice, busy, onReview }: { notice: Notice; busy: boolean; onReview: Inbox['review'] }) {
  if (notice.action_status === 'approved' || notice.action_status === 'denied') {
    const tone = notice.action_status === 'approved' ? 'border-success/50 text-success' : 'border-danger/50 text-danger'
    return <span className={`badge self-end ${tone}`}>{tValue('status', notice.action_status)}</span>
  }
  if (notice.action_status !== 'pending') return null
  return (
    <div className="grid grid-cols-2 gap-2">
      {(['deny', 'approve'] as const).map((verdict) => (
        <button
          key={verdict}
          className={`min-h-11 text-sm ${verdict === 'approve' ? 'btn-primary' : 'btn-secondary'}`}
          data-focusable
          aria-label={`${t(`action.${verdict}`)}: ${notice.title}: ${notice.body}`}
          disabled={busy}
          onClick={(e) => {
            e.stopPropagation()
            onReview(notice, verdict)
          }}
        >
          {t(`action.${verdict}`)}
        </button>
      ))}
    </div>
  )
}

interface Props {
  notice: Notice
  busy: boolean
  onSelect: (notice: Notice) => void
  onReview: Inbox['review']
}

export default function NoticeItem({ notice: n, busy, onSelect, onReview }: Props) {
  // This one the UI can say itself; the others come from the backend in English.
  const local = n.kind === 'recycle_unavailable'
  return (
    <div className={`flex flex-col gap-2 rounded-md border p-1.5 ${n.read ? 'border-line' : 'border-line-strong bg-surface-hover/50'}`}>
      <button className="flex min-h-12 cursor-pointer flex-col gap-1 rounded p-1.5 text-left hover:bg-surface-hover" data-focusable onClick={() => onSelect(n)}>
        <span className="flex items-center gap-2">
          {!n.read && (
            <>
              <span className="size-2 shrink-0 rounded-full bg-accent" aria-hidden />
              <span className="sr-only">{t('bell.new')} </span>
            </>
          )}
          <strong className="min-w-0 text-sm break-words">{local ? t('bell.keptTitle') : n.title}</strong>
        </span>
        <span className="text-sm break-words text-muted">{local ? t('bell.keptBody') : n.body}</span>
        <span className="font-mono text-xs text-muted">{ago(n.created_at)}</span>
      </button>
      {/* join_request has no ref_id: its code must be checked under Network. */}
      {n.ref_id && n.kind in KIND_LINKS && <Decision notice={n} busy={busy} onReview={onReview} />}
    </div>
  )
}
