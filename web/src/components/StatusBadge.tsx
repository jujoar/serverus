import { tValue } from '../i18n'

const TONES: Record<string, string> = {
  pending: 'border-warning/50 text-warning',
  downloading: 'border-info/50 text-info',
  syncing: 'border-info/50 text-info',
  completed: 'border-success/50 text-success',
  approved: 'border-success/50 text-success',
  online: 'border-success/50 text-success',
  offline: 'border-warning/50 text-warning',
  failed: 'border-danger/50 text-danger',
  denied: 'border-danger/50 text-danger',
  error: 'border-danger/50 text-danger',
}

/** A state spelled out, and colored to match. */
export default function StatusBadge({ status }: { status: string }) {
  return <span className={`badge shrink-0 ${TONES[status] ?? ''}`}>{tValue('status', status)}</span>
}
