import { useEffect, useRef, useState } from 'react'
import { api, errorText, type Song, type User } from './api'
import AccountMenu from './components/AccountMenu'
import Brand from './components/Brand'
import BulkDeleteBanner from './components/BulkDeleteBanner'
import ConnectModal from './components/ConnectModal'
import ErrorBanner from './components/ErrorBanner'
import Icon from './components/Icon'
import LaunchControl from './components/LaunchControl'
import DropTarget from './components/imports/DropTarget'
import ImportToasts from './components/imports/ImportToasts'
import PlayerBar from './components/PlayerBar'
import NotificationBell from './components/NotificationBell'
import { AddToSetlist } from './hooks/addToSetlist'
import { resetGenerator } from './hooks/generate'
import { resetImports } from './hooks/imports'
import { stop } from './hooks/player'
import { useFullscreen } from './hooks/useFullscreen'
import { launchable, useLauncher } from './hooks/useLauncher'
import { useMeshStatus } from './hooks/useMeshStatus'
import { useNotifications } from './hooks/useNotifications'
import { useUpdate } from './hooks/useUpdate'
import { t } from './i18n'
import RestartBanner from './RestartBanner'
import AdminView, { type AdminSection } from './views/AdminView'
import DownloadsView from './views/DownloadsView'
import LibraryView from './views/LibraryView'
import NetworkView from './views/NetworkView'
import RecentView from './views/RecentView'
import SearchView from './views/SearchView'
import AddToSetlistDialog from './views/setlists/AddToSetlistDialog'
import SettingsView from './views/SettingsView'
import SetlistsView from './views/SetlistsView'

const TABS = ['Library', 'Setlists', 'Search', 'Downloads', 'Recent', 'Network', 'Admin'] as const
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
  // Settings covers the current tab, which stays mounted to go back to.
  const [settings, setSettings] = useState(false)
  const gear = useRef<HTMLButtonElement>(null)
  const scrolled = useRef(0)
  const fullscreen = useFullscreen()
  const isAdmin = user.role === 'admin'
  // Admins add songs to setlists wherever songs are listed, except on a mirror.
  const [writable, setWritable] = useState(false)
  const [adding, setAdding] = useState<Song>()
  useEffect(() => {
    if (isAdmin) api.configStatus().then((s) => setWritable(!s.read_only), () => {})
  }, [isAdmin, tab])
  const inbox = useNotifications()
  const pending: Partial<Record<Tab, number>> = { Network: inbox.pendingTabs.network, Admin: inbox.pendingTabs.admin }

  const tabs = TABS.filter((name) => isAdmin || name !== 'Admin')
  // Admins need it on every tab, for the bulk delete brake.
  const mesh = useMeshStatus(isAdmin || tab === 'Network')
  const updates = useUpdate(isAdmin)
  const launcher = useLauncher(isAdmin)
  const [launching, setLaunching] = useState(false)
  const games = launchable(launcher.data)
  const updateReady = !!updates.status?.available
  const settingsLabel = t(updateReady ? 'header.settingsUpdate' : 'header.settings')

  // Nothing plays or uploads on after signing out, however that happened.
  useEffect(() => stop, [])
  useEffect(() => resetImports, [])
  useEffect(() => resetGenerator, [])

  function showTab(name: Tab) {
    // Its controls belong to the view that started it.
    if (name !== tab || settings) stop()
    setTab(name)
    setSettings(false)
  }

  function openSettings() {
    if (!settings) {
      scrolled.current = window.scrollY
      stop()
    }
    setSettings(true)
    window.scrollTo(0, 0)
  }

  function closeSettings() {
    setSettings(false)
    // Once the tab is visible again.
    requestAnimationFrame(() => {
      gear.current?.focus({ preventScroll: true })
      window.scrollTo(0, scrolled.current)
    })
  }

  // linkTab is a tab name, optionally with an Admin sub-tab: "admin:access".
  function openLink(linkTab: string) {
    const [name, section] = linkTab.split(':')
    const target = tabs.find((t) => t.toLowerCase() === name)
    if (!target) return
    showTab(target)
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
      {/* Off screen until Tab reaches it, first on the page. LB/RB serve a gamepad. */}
      <a href="#content" data-skip className="btn-primary fixed top-2 left-2 z-30 -translate-y-[200%] focus:translate-y-0">{t('nav.skip')}</a>
      <header className="flex items-center gap-1 border-b border-line p-3 pt-[max(0.75rem,env(safe-area-inset-top))] min-[22.5rem]:gap-2 sm:px-4">
        <h1 className="mr-auto"><Brand /></h1>
        <button className={`btn-secondary size-11 min-h-11 shrink-0 px-0 text-sm sm:w-auto sm:px-3 ${games.length ? 'max-[28rem]:hidden' : 'max-[26rem]:hidden'}`} data-focusable aria-label={t('header.phone')} aria-haspopup="dialog" aria-expanded={connecting} aria-controls={connecting ? 'connect-dialog' : undefined} onClick={() => setConnecting(true)}>
          <Icon name="phone" />
          <span className="hidden sm:inline">{t('header.phone')}</span>
        </button>
        <NotificationBell inbox={inbox} onNavigate={openLink} />
        <LaunchControl launcher={launcher} open={launching} onOpen={() => setLaunching(true)} onClose={() => setLaunching(false)} />
        {fullscreen.supported && (
          <button type="button" className="icon-btn" data-focusable aria-label={t(fullscreen.active ? 'header.exitFullscreen' : 'header.fullscreen')} title={t(fullscreen.active ? 'header.exitFullscreen' : 'header.fullscreen')}
            onClick={() => { setError(''); fullscreen.toggle().catch(() => setError(t('header.fullscreenBlocked'))) }}>
            <Icon name={fullscreen.active ? 'compress' : 'expand'} />
          </button>
        )}
        <button ref={gear} type="button" className="icon-btn aria-[current=page]:border-accent aria-[current=page]:text-accent aria-[current=page]:shadow-[inset_0_-3px_0_var(--accent-primary)]" data-focusable aria-label={settingsLabel} title={settingsLabel} aria-current={settings ? 'page' : undefined} onClick={openSettings}>
          <Icon name="settings" />
          {updateReady && <span data-update-dot className="absolute top-1.5 right-1.5 size-2 rounded-full bg-accent" aria-hidden />}
        </button>
        <AccountMenu user={user} onPhone={() => setConnecting(true)} onGames={games.length ? () => setLaunching(true) : undefined} gameRunning={games.some((g) => g.running)} onSettings={openSettings} onSignOut={() => void logout()} />
      </header>
      {connecting && <ConnectModal onClose={() => setConnecting(false)} />}

      <nav aria-label={t('nav.main')} className="fixed inset-x-0 bottom-0 z-10 flex gap-0.5 border-t border-line bg-page pr-[max(0.25rem,env(safe-area-inset-right))] pl-[max(0.25rem,env(safe-area-inset-left))] pt-1 pb-[max(0.25rem,env(safe-area-inset-bottom))] sm:static sm:gap-1 sm:border-t-0 sm:border-b sm:px-4 sm:py-2">
        {tabs.map((name) => (
          <button
            key={name}
            className="relative flex min-h-14 min-w-0 flex-auto cursor-pointer flex-col items-center justify-center gap-1 rounded-md text-[0.625rem] font-semibold text-secondary [--cutout:var(--bg-canvas)] hover:bg-surface hover:text-fg aria-[current=page]:bg-surface-hover aria-[current=page]:text-fg aria-[current=page]:shadow-[inset_0_-3px_0_var(--accent-primary)] aria-[current=page]:[--cutout:var(--bg-elevated)] sm:min-h-12 sm:flex-1 sm:text-sm"
            data-focusable
            // Marked apart from aria-current, so that LB/RB also work from Settings.
            data-tab={tab === name ? 'current' : ''}
            aria-current={!settings && tab === name ? 'page' : undefined}
            onClick={() => showTab(name)}
          >
            <Icon name={name} className={`size-5 ${!settings && tab === name ? 'text-accent' : ''}`} />
            {/* breaks anywhere rather than spilling over its neighbor */}
            <span className="max-w-full text-center leading-tight break-words">{t(`tabs.${name}`)}</span>
            {(pending[name] ?? 0) > 0 && (
              <>
                <span className="alert-dot right-[calc(50%-1rem)]" aria-hidden />
                <span className="sr-only"> {t('common.actionNeeded')}</span>
              </>
            )}
          </button>
        ))}
      </nav>

      {/* Before the content, so that Tab reaches it without crossing the page. */}
      <PlayerBar />
      {isAdmin && <ImportToasts />}
      <DropTarget active={isAdmin && !settings && (tab === 'Library' || tab === 'Downloads')} />

      <AddToSetlist.Provider value={isAdmin && writable ? setAdding : null}>
      <main id="content" tabIndex={-1} className="flex flex-col gap-3 p-4 pb-28 sm:pb-4">
        {restartRequired && <RestartBanner />}
        <ErrorBanner message={error} onDismiss={() => setError('')} />
        {isAdmin && <BulkDeleteBanner batches={mesh.data?.pending_bulk_deletes ?? []} refresh={mesh.refresh} />}
        {settings && <SettingsView user={user} updates={updates} launcher={launcher} onBack={closeSettings} onSignOut={() => void logout()} />}
        <div hidden={settings} className="flex flex-col gap-3">
          {tab === 'Library' && <LibraryView isAdmin={isAdmin} />}
          {tab === 'Setlists' && <SetlistsView />}
          {/* stays mounted so that results survive a tab switch */}
          <div hidden={tab !== 'Search'}>
            <SearchView isAdmin={isAdmin} visible={tab === 'Search' && !settings} />
          </div>
          {tab === 'Downloads' && <DownloadsView isAdmin={isAdmin} />}
          {tab === 'Recent' && <RecentView isAdmin={isAdmin} />}
          {tab === 'Network' && <NetworkView isAdmin={isAdmin} status={mesh.data} statusError={mesh.error} refreshStatus={mesh.refresh} pendingJoins={inbox.pendingTabs.network} refreshInbox={inbox.refresh} />}
          {tab === 'Admin' && isAdmin && (
            <AdminView user={user} section={adminSection} onSection={setAdminSection} adminSongsPending={inbox.pendingTabs.admin_songs} adminAccessPending={inbox.pendingTabs.admin_access} refreshInbox={inbox.refresh} />
          )}
        </div>
      </main>
      </AddToSetlist.Provider>
      {adding && <AddToSetlistDialog song={adding} onClose={() => setAdding(undefined)} />}
    </div>
  )
}
