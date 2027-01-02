import { useEffect, useRef, type ReactNode } from 'react'
import type { User } from '../api'
import Icon from '../components/Icon'
import Segmented from '../components/Segmented'
import { arrowKeys } from '../hooks/arrowKeys'
import { useEscape } from '../hooks/useEscape'
import type { Launcher as LauncherState } from '../hooks/useLauncher'
import { t } from '../i18n'
import type { Updates } from '../hooks/useUpdate'
import About from './settings/About'
import CatalogSheets from './settings/CatalogSheets'
import CustomFolder from './settings/CustomFolder'
import Account from './settings/Account'
import Appearance from './settings/Appearance'
import DeleteMode from './settings/DeleteMode'
import Difficulties from './settings/Difficulties'
import GameProgram from './settings/GameProgram'
import LaunchMode from './settings/LaunchMode'
import Launcher from './settings/Launcher'
import NodeIdentity from './settings/NodeIdentity'
import ScoreData from './settings/ScoreData'
import SetlistsFolder from './settings/SetlistsFolder'
import Sources from './settings/Sources'
import VideoTools from './settings/VideoTools'
import Yarg from './settings/Yarg'

const SECTIONS = ['clonehero', 'yarg', 'ui', 'node', 'network', 'account', 'about'] as const
export type Section = (typeof SECTIONS)[number]
// About this PC's games and settings, which only admins may read or change.
const ADMIN_ONLY: readonly Section[] = ['clonehero', 'yarg', 'node']

interface Props {
  user: User
  updates: Updates
  launcher: LauncherState
  section?: Section // the first one if not set
  onSection: (section: Section) => void
  network: ReactNode
  networkPending: number // what waits for a decision there
  onBack: () => void
  onSignOut: () => void
}

export default function SettingsView({ user, updates, launcher, section, onSection, network, networkPending, onBack, onSignOut }: Props) {
  const nav = useRef<HTMLDivElement>(null)
  const isAdmin = user.role === 'admin'
  const sections = SECTIONS.filter((id) => isAdmin || !ADMIN_ONLY.includes(id))
  const current = section && sections.includes(section) ? section : sections[0]
  const labels: Record<Section, string> = {
    clonehero: t('game.clone_hero'),
    yarg: t('game.yarg'),
    ui: t('settings.ui'),
    node: t('settings.node'),
    network: t('settings.network'),
    // Only admins queue downloads and choose sources.
    account: t(isAdmin ? 'settings.accountSources' : 'settings.account'),
    about: t('settings.about'),
  }
  useEscape(onBack)

  // Keyboard and gamepad start at the section list.
  useEffect(() => nav.current?.querySelector<HTMLElement>('[aria-pressed="true"]')?.focus({ preventScroll: true }), [])

  return (
    <section className="view-enter flex flex-col gap-3" aria-labelledby="settings-title">
      <div className="flex items-center gap-3">
        {/* data-back is what the gamepad's B button clicks; data-close-settings names it */}
        <button type="button" className="btn-secondary min-h-11 gap-1 pr-4 pl-2" data-focusable data-back data-close-settings onClick={onBack}>
          <Icon name="back" /> {t('action.back')}
        </button>
        <h2 id="settings-title" className="text-xl font-bold">{t('settings.title')}</h2>
      </div>
      {/* The two panes of a gamepad: up and down stay in one (hooks/gamepadPanes.ts). */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start">
        <div ref={nav} className="sm:w-44 sm:shrink-0" onKeyDown={arrowKeys} data-sections data-pane="rail">
          <Segmented label={t('settings.sections')} options={sections.map((id) => [id, labels[id]] as const)} value={current} onChange={onSection} className="grid-cols-2 break-words sm:grid-cols-1" alerts={{ network: networkPending, about: updates.status?.available ? 1 : 0 }} />
        </div>
        <div key={current} className="view-enter flex min-w-0 flex-1 flex-col gap-3" data-section={current} data-pane="panel">
          {current === 'clonehero' && (
            <>
              <SetlistsFolder />
              <CustomFolder />
              <VideoTools />
              <CatalogSheets />
              <ScoreData game="clone_hero" />
              <GameProgram game="clone_hero" launcher={launcher} />
            </>
          )}
          {current === 'yarg' && (
            <>
              <Yarg />
              <ScoreData game="yarg" />
              <GameProgram game="yarg" launcher={launcher} />
            </>
          )}
          {current === 'ui' && <Appearance isAdmin={isAdmin} />}
          {current === 'node' && (
            <>
              <NodeIdentity />
              <LaunchMode />
              <Launcher launcher={launcher} />
              <DeleteMode />
            </>
          )}
          {current === 'network' && network}
          {current === 'account' && (
            <>
              <Account user={user} onSignOut={onSignOut} />
              {isAdmin && (
                <>
                  <Difficulties />
                  <Sources />
                </>
              )}
            </>
          )}
          {current === 'about' && <About user={user} updates={updates} />}
        </div>
      </div>
    </section>
  )
}
