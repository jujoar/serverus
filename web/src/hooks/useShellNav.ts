import { useEffect, useRef, useState } from 'react'
import type { AdminSection } from '../views/AdminView'
import type { Section } from '../views/SettingsView'
import { stop } from './player'
import { NAV_TABS, useNavTabs } from './useNavTabs'

const TABS = [...NAV_TABS, 'Admin'] as const
export type Tab = (typeof TABS)[number]

/** Where the app is: the tab, and whether Settings covers it. */
export function useShellNav(isAdmin: boolean, networkPending: number) {
  const [tab, setTab] = useState<Tab>('Library')
  const [adminSection, setAdminSection] = useState<AdminSection>('songs')
  // Settings covers the current tab, which stays mounted to go back to.
  const [settings, setSettings] = useState(false)
  const [section, setSection] = useState<Section>()
  const gear = useRef<HTMLButtonElement>(null)
  const scrolled = useRef(0)
  // What had the focus when Settings opened, to return to.
  const cameFrom = useRef<HTMLElement>(null)

  const [shown] = useNavTabs()
  // A hidden tab a notification led to, listed until it is left.
  const [visit, setVisit] = useState<Tab>()
  const tabs = TABS.filter((name) => (name === 'Admin' ? isAdmin : shown.includes(name) || name === visit))
  const current = tabs.includes(tab) ? tab : tabs[0]
  useEffect(() => {
    if (current !== tab) setTab(current)
  }, [current, tab])

  // Leaving Node or Network, where the library may have been synced or made a
  // mirror, or Clone Hero, with its folders, lists anew.
  const stale = useRef(false)
  const [listing, setListing] = useState(0)
  useEffect(() => {
    if (settings) {
      if (section === 'node' || section === 'network' || section === 'clonehero') stale.current = true
    } else if (stale.current) {
      stale.current = false
      setListing((n) => n + 1)
    }
  }, [settings, section])

  function showTab(name: Tab) {
    // Its controls belong to the view that started it.
    if (name !== current || settings) stop()
    if (name !== visit) setVisit(undefined)
    setTab(name)
    setSettings(false)
  }

  // Opens at to, else at Network while something waits there.
  function openSettings(to: Section | undefined = networkPending > 0 ? 'network' : undefined) {
    if (!settings || to) setSection(to)
    if (!settings) {
      scrolled.current = window.scrollY
      cameFrom.current = document.activeElement instanceof HTMLElement && document.activeElement !== document.body ? document.activeElement : null
      stop()
    }
    setVisit(undefined)
    setSettings(true)
    window.scrollTo(0, 0)
  }

  function closeSettings() {
    setSettings(false)
    // Once the tab is visible again.
    requestAnimationFrame(() => {
      const from = cameFrom.current
      ;(from?.isConnected && from.checkVisibility() ? from : gear.current)?.focus({ preventScroll: true })
      window.scrollTo(0, scrolled.current)
    })
  }

  // linkTab is a tab name, optionally with an Admin sub-tab: "admin:access".
  function openLink(linkTab: string) {
    const [name, sub] = linkTab.split(':')
    if (name === 'network') return openSettings('network')
    const target = TABS.find((t) => t.toLowerCase() === name)
    if (!target || (target === 'Admin' && !isAdmin)) return
    showTab(target)
    setVisit(target)
    if (sub === 'songs' || sub === 'access') setAdminSection(sub)
  }

  return {
    tabs, current, showTab, openLink, listing,
    settings, section, setSection, openSettings, closeSettings, gear,
    adminSection, setAdminSection,
  }
}
