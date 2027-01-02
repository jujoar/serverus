import { useEffect, useState } from 'react'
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
import { EditVideo } from './hooks/songVideo'
import { resetVisualUploads } from './hooks/useVisuals'
import { stop } from './hooks/player'
import { launchable, useLauncher } from './hooks/useLauncher'
import { useMeshStatus } from './hooks/useMeshStatus'
import { useNotifications } from './hooks/useNotifications'
import { useShellNav, type Tab } from './hooks/useShellNav'
import { useUpdate } from './hooks/useUpdate'
import { t } from './i18n'
import RestartBanner from './RestartBanner'
import AdminView from './views/AdminView'
import DownloadsView from './views/DownloadsView'
import LibraryView from './views/LibraryView'
import NetworkView from './views/NetworkView'
import RecentView from './views/RecentView'
import SearchView from './views/SearchView'
import AddToSetlistDialog from './views/setlists/AddToSetlistDialog'
import SettingsView from './views/SettingsView'
import SetlistsView from './views/SetlistsView'
import VideoDialog from './views/VideoDialog'
import VisualsView from './views/VisualsView'

interface Props {
  user: User
  restartRequired?: boolean
  onLogout: () => void
}

export default function Shell({ user, restartRequired, onLogout }: Props) {
  const [error, setError] = useState('')
  const [connecting, setConnecting] = useState(false)
  const isAdmin = user.role === 'admin'
  // Admins add songs to setlists wherever songs are listed, except on a mirror.
  const [writable, setWritable] = useState(false)
  const [adding, setAdding] = useState<Song>()
  const [filming, setFilming] = useState<Song>() // whose video is being changed
  const inbox = useNotifications()
  const pending: Partial<Record<Tab, number>> = { Admin: inbox.pendingTabs.admin }
  // Network has no tab of its own: the gear and its section say what waits there.
  const networkPending = inbox.pendingTabs.network

  const {
    views, tabs, current, showTab, openLink, listing,
    settings, section, setSection, openSettings, closeSettings, gear,
    adminSection, setAdminSection,
  } = useShellNav(isAdmin, networkPending)
  useEffect(() => {
    if (isAdmin) api.configStatus().then((s) => setWritable(!s.read_only), () => {})
  }, [isAdmin, current, settings])

  // Admins need it on every tab, for the bulk delete brake.
  const mesh = useMeshStatus(isAdmin || (settings && section === 'network'))
  const updates = useUpdate(isAdmin)
  const launcher = useLauncher(isAdmin)
  const [launching, setLaunching] = useState(false)
  const games = launchable(launcher.data)
  const updateReady = !!updates.status?.available
  const settingsName = t(updateReady ? 'header.settingsUpdate' : 'header.settings')
  const settingsLabel = networkPending > 0 ? `${settingsName}. ${t('common.actionNeeded')}` : settingsName

  // Nothing plays or uploads on after signing out, however that happened.
  useEffect(() => stop, [])
  useEffect(() => resetImports, [])
  useEffect(() => resetGenerator, [])
  useEffect(() => resetVisualUploads, [])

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
        <button className={`btn-secondary size-11 min-h-11 shrink-0 px-0 text-sm sm:w-auto sm:px-3 ${games.length ? 'max-[26rem]:hidden' : 'max-[23rem]:hidden'}`} data-focusable aria-label={t('header.phone')} aria-haspopup="dialog" aria-expanded={connecting} aria-controls={connecting ? 'connect-dialog' : undefined} onClick={() => setConnecting(true)}>
          <Icon name="phone" />
          <span className="hidden sm:inline">{t('header.phone')}</span>
        </button>
        <NotificationBell inbox={inbox} onNavigate={openLink} />
        <LaunchControl launcher={launcher} open={launching} onOpen={() => setLaunching(true)} onClose={() => setLaunching(false)} />
        <button ref={gear} type="button" className="icon-btn aria-[current=page]:border-accent aria-[current=page]:text-accent aria-[current=page]:shadow-[inset_0_-3px_0_var(--accent-primary)]" data-focusable aria-label={settingsLabel} title={settingsLabel} aria-current={settings ? 'page' : undefined} onClick={() => openSettings()}>
          <Icon name="settings" />
          {networkPending > 0 ? (
            <span data-network-dot className="alert-dot" aria-hidden />
          ) : (
            updateReady && <span data-update-dot className="absolute top-1.5 right-1.5 size-2 rounded-full bg-accent" aria-hidden />
          )}
        </button>
        <AccountMenu user={user} views={views} current={settings ? undefined : current} pending={pending} onShow={showTab} onPhone={() => setConnecting(true)} onGames={games.length ? () => setLaunching(true) : undefined} gameRunning={games.some((g) => g.running)} onSettings={() => openSettings()} onSignOut={() => void logout()} />
      </header>
      {connecting && <ConnectModal onClose={() => setConnecting(false)} />}

      <nav aria-label={t('nav.main')} data-main-nav className="fixed inset-x-0 bottom-0 z-10 flex gap-0.5 border-t border-line bg-page pr-[max(0.25rem,env(safe-area-inset-right))] pl-[max(0.25rem,env(safe-area-inset-left))] pt-1 pb-[max(0.25rem,env(safe-area-inset-bottom))] sm:static sm:gap-1 sm:border-t-0 sm:border-b sm:px-4 sm:py-2">
        {tabs.map((name) => (
          <button
            key={name}
            className="relative flex min-h-14 min-w-0 flex-auto cursor-pointer flex-col items-center justify-center gap-1 rounded-md text-[0.625rem] font-semibold text-secondary [--cutout:var(--bg-canvas)] hover:bg-surface hover:text-fg aria-[current=page]:bg-surface-hover aria-[current=page]:text-fg aria-[current=page]:shadow-[inset_0_-3px_0_var(--accent-primary)] aria-[current=page]:[--cutout:var(--bg-elevated)] sm:min-h-12 sm:flex-1 sm:text-sm"
            data-focusable
            // Marked apart from aria-current, so that LB/RB also work from Settings.
            data-tab={current === name ? 'current' : ''}
            data-name={name}
            aria-current={!settings && current === name ? 'page' : undefined}
            onClick={() => showTab(name)}
          >
            <Icon name={name} className={`size-5 ${!settings && current === name ? 'text-accent' : ''}`} />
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
      <DropTarget active={isAdmin && !settings && (current === 'Library' || current === 'Downloads')} />

      <AddToSetlist.Provider value={isAdmin && writable ? setAdding : null}>
      <EditVideo.Provider value={isAdmin && writable ? setFilming : null}>
      <main id="content" tabIndex={-1} className="flex flex-col gap-3 p-4 pb-28 sm:pb-4">
        {restartRequired && <RestartBanner />}
        <ErrorBanner message={error} onDismiss={() => setError('')} />
        {isAdmin && <BulkDeleteBanner batches={mesh.data?.pending_bulk_deletes ?? []} refresh={mesh.refresh} />}
        {settings && (
          <SettingsView
            user={user} updates={updates} launcher={launcher} section={section} onSection={setSection} networkPending={networkPending}
            network={<NetworkView isAdmin={isAdmin} status={mesh.data} statusError={mesh.error} refreshStatus={mesh.refresh} pendingJoins={networkPending} refreshInbox={inbox.refresh} />}
            onBack={closeSettings} onSignOut={() => void logout()}
          />
        )}
        <div hidden={settings} className="flex flex-col gap-3">
          {/* stays mounted so that results survive a tab switch */}
          <div hidden={current !== 'Search'} className="view-enter">
            <SearchView isAdmin={isAdmin} visible={current === 'Search' && !settings} />
          </div>
          {/* keyed, so that each tab comes in anew */}
          <div key={current} hidden={current === 'Search'} className="view-enter flex flex-col gap-3">
            {current === 'Library' && <LibraryView key={listing} isAdmin={isAdmin} />}
            {current === 'Setlists' && <SetlistsView key={listing} />}
            {current === 'Downloads' && <DownloadsView isAdmin={isAdmin} />}
            {current === 'Recent' && <RecentView isAdmin={isAdmin} />}
            {current === 'Visuals' && <VisualsView key={listing} isAdmin={isAdmin} writable={writable} />}
            {current === 'Admin' && isAdmin && (
              <AdminView user={user} section={adminSection} onSection={setAdminSection} adminSongsPending={inbox.pendingTabs.admin_songs} adminAccessPending={inbox.pendingTabs.admin_access} refreshInbox={inbox.refresh} />
            )}
          </div>
        </div>
      </main>
      </EditVideo.Provider>
      </AddToSetlist.Provider>
      {adding && <AddToSetlistDialog song={adding} onClose={() => setAdding(undefined)} />}
      {filming && <VideoDialog song={filming} onClose={() => setFilming(undefined)} />}
    </div>
  )
}
