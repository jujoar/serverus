import type { User } from '../api'
import AccessRequests from './admin/AccessRequests'
import SongRequests from './admin/SongRequests'
import Users from './admin/Users'

const SECTIONS = [['songs', 'Song Requests'], ['access', 'Access Requests'], ['users', 'Users']] as const
export type AdminSection = (typeof SECTIONS)[number][0]

interface Props {
  user: User
  section: AdminSection
  onSection: (section: AdminSection) => void
  adminSongsPending: number
  adminAccessPending: number
  refreshInbox: () => void
}

export default function AdminView({ user, section, onSection, adminSongsPending, adminAccessPending, refreshInbox }: Props) {
  const pending: Partial<Record<AdminSection, number>> = { songs: adminSongsPending, access: adminAccessPending }
  return (
    <section className="flex flex-col gap-3">
      <div className="flex gap-1" role="group" aria-label="Admin section">
        {SECTIONS.map(([id, label]) => (
          <button key={id} className={`relative flex-1 text-sm ${section === id ? 'btn-primary' : 'btn-secondary'}`} data-focusable aria-pressed={section === id} onClick={() => onSection(id)}>
            {label}
            {(pending[id] ?? 0) > 0 && (
              <>
                <span className="alert-dot" aria-hidden />
                <span className="sr-only"> (action needed)</span>
              </>
            )}
          </button>
        ))}
      </div>
      {section === 'songs' && <SongRequests pending={adminSongsPending} onReviewed={refreshInbox} />}
      {section === 'access' && <AccessRequests pending={adminAccessPending} onReviewed={refreshInbox} />}
      {section === 'users' && <Users selfId={user.id} />}
    </section>
  )
}
