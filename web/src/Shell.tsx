import { useState } from 'react'
import { api, errorText, type User } from './api'
import RestartBanner from './RestartBanner'
import DownloadsView from './views/DownloadsView'
import LibraryView from './views/LibraryView'
import SearchView from './views/SearchView'

const TABS = ['Library', 'Search', 'Downloads'] as const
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

      <nav className="fixed inset-x-0 bottom-0 z-10 flex gap-1 border-t border-zinc-800 bg-zinc-950 p-2 pb-[max(0.5rem,env(safe-area-inset-bottom))] sm:static sm:border-t-0 sm:border-b sm:px-4">
        {TABS.map((name) => (
          <button
            key={name}
            className={`btn flex-1 ${tab === name ? 'bg-violet-600' : 'text-zinc-400 hover:bg-zinc-900'}`}
            aria-current={tab === name ? 'page' : undefined}
            onClick={() => setTab(name)}
          >
            {name}
          </button>
        ))}
      </nav>

      <main className="flex flex-col gap-3 p-4 pb-28 sm:pb-4">
        {restartRequired && <RestartBanner />}
        {error && <p role="alert" className="text-red-400">{error}</p>}
        {tab === 'Library' && <LibraryView isAdmin={isAdmin} />}
        {/* stays mounted so that results survive a tab switch */}
        <div hidden={tab !== 'Search'}>
          <SearchView isAdmin={isAdmin} />
        </div>
        {tab === 'Downloads' && <DownloadsView />}
      </main>
    </div>
  )
}
