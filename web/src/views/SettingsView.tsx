import { useEffect, useRef, useState } from 'react'
import type { User } from '../api'
import Icon from '../components/Icon'
import Segmented from '../components/Segmented'
import { arrowKeys } from '../hooks/arrowKeys'
import { useEscape } from '../hooks/useEscape'
import About from './settings/About'
import Account from './settings/Account'
import Appearance from './settings/Appearance'
import Difficulties from './settings/Difficulties'

const SECTIONS = [['appearance', 'Appearance'], ['account', 'Account & Security'], ['difficulties', 'Difficulties'], ['about', 'Node & About']] as const
type Section = (typeof SECTIONS)[number][0]

interface Props {
  user: User
  onBack: () => void
  onSignOut: () => void
}

export default function SettingsView({ user, onBack, onSignOut }: Props) {
  const [section, setSection] = useState<Section>('appearance')
  const nav = useRef<HTMLDivElement>(null)
  // Only admins queue downloads, so only they have something to set there.
  const sections = SECTIONS.filter(([id]) => user.role === 'admin' || id !== 'difficulties')
  useEscape(onBack)

  // Keyboard and gamepad start at the section list.
  useEffect(() => nav.current?.querySelector<HTMLElement>('[aria-pressed="true"]')?.focus({ preventScroll: true }), [])

  return (
    <section className="flex flex-col gap-3" aria-labelledby="settings-title">
      <div className="flex items-center gap-3">
        {/* data-back is what the gamepad's B button clicks */}
        <button type="button" className="btn-secondary min-h-11 gap-1 pr-4 pl-2" data-focusable data-back onClick={onBack}>
          <Icon name="back" /> Back
        </button>
        <h2 id="settings-title" className="text-xl font-bold">Settings</h2>
      </div>
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start">
        <div ref={nav} className="sm:w-44 sm:shrink-0" onKeyDown={arrowKeys}>
          <Segmented label="Settings sections" options={sections} value={section} onChange={setSection} className="grid-cols-2 sm:grid-cols-1" />
        </div>
        <div className="flex min-w-0 flex-1 flex-col gap-3">
          {section === 'appearance' && <Appearance />}
          {section === 'account' && <Account user={user} onSignOut={onSignOut} />}
          {section === 'difficulties' && <Difficulties />}
          {section === 'about' && <About user={user} />}
        </div>
      </div>
    </section>
  )
}
