import type { User } from '../api'
import Segmented from '../components/Segmented'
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
      <Segmented label="Admin section" options={SECTIONS} value={section} alerts={pending} onChange={onSection} />
      {section === 'songs' && <SongRequests pending={adminSongsPending} onReviewed={refreshInbox} />}
      {section === 'access' && <AccessRequests pending={adminAccessPending} onReviewed={refreshInbox} />}
      {section === 'users' && <Users selfId={user.id} />}
    </section>
  )
}
