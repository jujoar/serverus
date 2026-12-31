import type { User } from '../api'
import Segmented from '../components/Segmented'
import { t } from '../i18n'
import AccessRequests from './admin/AccessRequests'
import SongRequests from './admin/SongRequests'
import Users from './admin/Users'
import DoctorView from './doctor/DoctorView'

const SECTIONS = [['songs', 'admin.songRequests'], ['access', 'admin.accessRequests'], ['users', 'admin.users'], ['doctor', 'admin.doctor']] as const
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
      <Segmented className="grid-cols-2 sm:grid-cols-4" label={t('admin.section')} options={SECTIONS.map(([id, key]) => [id, t(key)] as const)} value={section} alerts={pending} onChange={onSection} />
      {section === 'songs' && <SongRequests pending={adminSongsPending} onReviewed={refreshInbox} />}
      {section === 'access' && <AccessRequests pending={adminAccessPending} onReviewed={refreshInbox} />}
      {section === 'users' && <Users selfId={user.id} />}
      {section === 'doctor' && <DoctorView />}
    </section>
  )
}
