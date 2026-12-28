import { useState } from 'react'
import { api, errorText, type User } from './api'
import Brand from './components/Brand'
import BulkDeleteBanner from './components/BulkDeleteBanner'
import ConnectModal from './components/ConnectModal'
import ErrorBanner from './components/ErrorBanner'
import Icon from './components/Icon'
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
      <header className="flex items-center gap-2 border-b border-line p-3 sm:px-4">
        <div className="mr-auto min-w-0">
          <h1><Brand /></h1>
          <p className="flex min-w-0 items-center gap-2 text-sm text-muted">
            <span className="truncate">{user.username}</span>
            <span className="badge">{user.role}</span>
          </p>
        </div>
        <button className="btn-secondary size-11 min-h-11 shrink-0 px-0 text-sm sm:w-auto sm:px-3" data-focusable aria-label="Phone / QR" aria-haspopup="dialog" onClick={() => setConnecting(true)}>
          <Icon name="phone" />
          <span className="hidden sm:inline">Phone / QR</span>
        </button>
        <NotificationBell inbox={inbox} onNavigate={openLink} />
        <button className="icon-btn" data-focusable aria-label="Log out" title="Log out" onClick={() => void logout()}>
          <Icon name="logout" />
        </button>
      </header>
      {connecting && <ConnectModal onClose={() => setConnecting(false)} />}

      <nav className="fixed inset-x-0 bottom-0 z-10 flex gap-0.5 border-t border-line bg-page px-1 pt-1 pb-[max(0.25rem,env(safe-area-inset-bottom))] sm:static sm:gap-1 sm:border-t-0 sm:border-b sm:px-4 sm:py-2">
        {tabs.map((name) => (
          <button
            key={name}
            className="relative flex min-h-14 min-w-0 flex-1 cursor-pointer flex-col items-center justify-center gap-1 rounded-md text-[0.625rem] font-semibold text-muted [--cutout:var(--bg)] hover:bg-surface hover:text-fg aria-[current=page]:bg-surface-hover aria-[current=page]:text-fg aria-[current=page]:shadow-[inset_0_-3px_0_var(--accent)] aria-[current=page]:[--cutout:var(--surface-hover)] sm:min-h-12 sm:text-sm"
            data-focusable
            data-tab
            aria-current={tab === name ? 'page' : undefined}
            onClick={() => setTab(name)}
          >
            <Icon name={name} className={`size-5 ${tab === name ? 'text-accent' : ''}`} />
            {name}
            {(pending[name] ?? 0) > 0 && (
              <>
                <span className="alert-dot right-[calc(50%-1rem)]" aria-hidden />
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
