import { useState } from 'react'
import { api, errorText, type User } from './api'
import BulkDeleteBanner from './components/BulkDeleteBanner'
import ConnectModal from './components/ConnectModal'
import ErrorBanner from './components/ErrorBanner'
import NotificationBell from './components/NotificationBell'
import { useMeshStatus } from './hooks/useMeshStatus'
import { useNotifications } from './hooks/useNotifications'
import RestartBanner from './RestartBanner'
import AdminView, { type AdminSection } from './views/AdminView'
import DownloadsView from './views/DownloadsView'
import LibraryView from './views/LibraryView'
import NetworkView from './views/NetworkView'
import RecentView from './views/RecentView'
import SearchView from './views/SearchView'

const TABS = ['Library', 'Search', 'Downloads', 'Recent', 'Network', 'Admin'] as const
type Tab = (typeof TABS)[number]

interface Props {
  user: User
  restartRequired?: boolean
  onLogout: () => void
}

export default function Shell({ user, restartRequired, onLogout }: Props) {
  const [tab, setTab] = useState<Tab>('Library')
  const [adminSection, setAdminSection] = useState<AdminSection>('songs')
  const [error, setError] = useState('')
  const [connecting, setConnecting] = useState(false)
  const isAdmin = user.role === 'admin'
  const inbox = useNotifications()
  const pending: Partial<Record<Tab, number>> = { Network: inbox.pendingTabs.network, Admin: inbox.pendingTabs.admin }

  const tabs = TABS.filter((name) => isAdmin || name !== 'Admin')
  // Admins need it on every tab, for the bulk delete brake.
  const mesh = useMeshStatus(isAdmin || tab === 'Network')

  // linkTab is a tab name, optionally with an Admin sub-tab: "admin:access".
  function openLink(linkTab: string) {
    const [name, section] = linkTab.split(':')
    const target = tabs.find((t) => t.toLowerCase() === name)
    if (!target) return
    setTab(target)
    if (section === 'songs' || section === 'access') setAdminSection(section)
  }

  async function logout() {
    try {
      await api.logout()
      onLogout()
    } catch (e) {
      setError(errorText(e))
    }
  }

  return (
    <div className="mx-auto flex min-h-dvh max-w-3xl flex-col">
      <header className="flex items-center gap-3 p-4">
        <h1 className="mr-auto text-xl font-bold">Serverus</h1>
        <button className="btn-secondary shrink-0 px-3 text-sm" data-focusable aria-haspopup="dialog" onClick={() => setConnecting(true)}>
          Phone / QR
        </button>
        <NotificationBell inbox={inbox} onNavigate={openLink} />
        <span className="min-w-0 truncate">{user.username}</span>
        <span className="badge">{user.role}</span>
        <button className="btn-secondary" onClick={() => void logout()}>Log out</button>
      </header>
      {connecting && <ConnectModal onClose={() => setConnecting(false)} />}

      <nav className="fixed inset-x-0 bottom-0 z-10 flex gap-1 border-t border-line bg-page p-2 pb-[max(0.5rem,env(safe-area-inset-bottom))] sm:static sm:border-t-0 sm:border-b sm:px-4">
        {tabs.map((name) => (
          <button
            key={name}
            className={`btn relative min-w-0 flex-1 px-0 text-xs sm:text-base ${tab === name ? 'bg-accent text-white' : 'text-muted hover:bg-surface hover:text-fg'}`}
            data-tab
            aria-current={tab === name ? 'page' : undefined}
            onClick={() => setTab(name)}
          >
            {name}
            {(pending[name] ?? 0) > 0 && (
              <>
                <span className="alert-dot" aria-hidden />
                <span className="sr-only"> (action needed)</span>
              </>
            )}
          </button>
        ))}
      </nav>

      <main className="flex flex-col gap-3 p-4 pb-28 sm:pb-4">
        {restartRequired && <RestartBanner />}
        <ErrorBanner message={error} onDismiss={() => setError('')} />
        {isAdmin && <BulkDeleteBanner batches={mesh.data?.pending_bulk_deletes ?? []} refresh={mesh.refresh} />}
        {tab === 'Library' && <LibraryView isAdmin={isAdmin} />}
        {/* stays mounted so that results survive a tab switch */}
        <div hidden={tab !== 'Search'}>
          <SearchView isAdmin={isAdmin} />
        </div>
        {tab === 'Downloads' && <DownloadsView />}
        {tab === 'Recent' && <RecentView isAdmin={isAdmin} />}
        {tab === 'Network' && <NetworkView isAdmin={isAdmin} status={mesh.data} statusError={mesh.error} refreshStatus={mesh.refresh} pendingJoins={inbox.pendingTabs.network} refreshInbox={inbox.refresh} />}
        {tab === 'Admin' && isAdmin && (
          <AdminView user={user} section={adminSection} onSection={setAdminSection} adminSongsPending={inbox.pendingTabs.admin_songs} adminAccessPending={inbox.pendingTabs.admin_access} refreshInbox={inbox.refresh} />
        )}
      </main>
    </div>
  )
}
