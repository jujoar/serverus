import { useEffect, useRef, useState } from 'react'
import type { User } from '../api'
import Icon from '../components/Icon'
import Segmented from '../components/Segmented'
import { arrowKeys } from '../hooks/arrowKeys'
import { useEscape } from '../hooks/useEscape'
import type { Launcher } from '../hooks/useLauncher'
import { t } from '../i18n'
import type { Updates } from '../hooks/useUpdate'
import About from './settings/About'
import Account from './settings/Account'
import Appearance from './settings/Appearance'
import Difficulties from './settings/Difficulties'
import Sources from './settings/Sources'

const SECTIONS = ['appearance', 'account', 'difficulties', 'sources', 'about'] as const
type Section = (typeof SECTIONS)[number]

interface Props {
  user: User
  updates: Updates
  launcher: Launcher
  onBack: () => void
  onSignOut: () => void
}

export default function SettingsView({ user, updates, launcher, onBack, onSignOut }: Props) {
  const [section, setSection] = useState<Section>('appearance')
  const nav = useRef<HTMLDivElement>(null)
  // Only admins queue downloads and choose sources.
  const sections = SECTIONS.filter((id) => user.role === 'admin' || (id !== 'difficulties' && id !== 'sources')).map((id) => [id, t(`settings.${id}`)] as const)
  useEscape(onBack)

  // Keyboard and gamepad start at the section list.
  useEffect(() => nav.current?.querySelector<HTMLElement>('[aria-pressed="true"]')?.focus({ preventScroll: true }), [])

  return (
    <section className="flex flex-col gap-3" aria-labelledby="settings-title">
      <div className="flex items-center gap-3">
        {/* data-back is what the gamepad's B button clicks */}
        <button type="button" className="btn-secondary min-h-11 gap-1 pr-4 pl-2" data-focusable data-back onClick={onBack}>
          <Icon name="back" /> {t('action.back')}
        </button>
        <h2 id="settings-title" className="text-xl font-bold">{t('settings.title')}</h2>
      </div>
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start">
        <div ref={nav} className="sm:w-44 sm:shrink-0" onKeyDown={arrowKeys}>
          <Segmented label={t('settings.sections')} options={sections} value={section} onChange={setSection} className="grid-cols-2 sm:grid-cols-1" alerts={{ about: updates.status?.available ? 1 : 0 }} />
        </div>
        <div className="flex min-w-0 flex-1 flex-col gap-3">
          {section === 'appearance' && <Appearance isAdmin={user.role === 'admin'} />}
          {section === 'account' && <Account user={user} onSignOut={onSignOut} />}
          {section === 'difficulties' && <Difficulties />}
          {section === 'sources' && <Sources />}
          {section === 'about' && <About user={user} updates={updates} launcher={launcher} />}
        </div>
      </div>
    </section>
  )
}
