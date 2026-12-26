import { useState } from 'react'
import { api, errorText, type User } from './api'
import ErrorBanner from './components/ErrorBanner'
import RestartBanner from './RestartBanner'
import AdminView from './views/AdminView'
import DownloadsView from './views/DownloadsView'
import LibraryView from './views/LibraryView'
import RecentView from './views/RecentView'
import SearchView from './views/SearchView'

const TABS = ['Library', 'Search', 'Downloads', 'Recent', 'Admin'] as const
type Tab = (typeof TABS)[number]

interface Props {
  user: User
  restartRequired?: boolean
  onLogout: () => void
}

export default function Shell({ user, restartRequired, onLogout }: Props) {
  const [tab, setTab] = useState<Tab>('Library')
  const [error, setError] = useState('')
  const isAdmin = user.role === 'admin'

  const tabs = TABS.filter((name) => isAdmin || name !== 'Admin')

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
        <span className="truncate">{user.username}</span>
        <span className="badge">{user.role}</span>
        <button className="btn-secondary" onClick={() => void logout()}>Log out</button>
      </header>

      <nav className="fixed inset-x-0 bottom-0 z-10 flex gap-1 border-t border-line bg-page p-2 pb-[max(0.5rem,env(safe-area-inset-bottom))] sm:static sm:border-t-0 sm:border-b sm:px-4">
        {tabs.map((name) => (
          <button
            key={name}
            className={`btn min-w-0 flex-1 px-1 text-sm sm:text-base ${tab === name ? 'bg-accent text-white' : 'text-muted hover:bg-surface hover:text-fg'}`}
            data-tab
            aria-current={tab === name ? 'page' : undefined}
            onClick={() => setTab(name)}
          >
            {name}
          </button>
        ))}
      </nav>

      <main className="flex flex-col gap-3 p-4 pb-28 sm:pb-4">
        {restartRequired && <RestartBanner />}
        <ErrorBanner message={error} onDismiss={() => setError('')} />
        {tab === 'Library' && <LibraryView isAdmin={isAdmin} />}
        {/* stays mounted so that results survive a tab switch */}
        <div hidden={tab !== 'Search'}>
          <SearchView isAdmin={isAdmin} />
        </div>
        {tab === 'Downloads' && <DownloadsView />}
        {tab === 'Recent' && <RecentView isAdmin={isAdmin} />}
        {tab === 'Admin' && isAdmin && <AdminView user={user} />}
      </main>
    </div>
  )
}
