// What each button would do right now, read from the page like the actions themselves.
import { useEffect, useState } from 'react'
import { BUTTON } from '../gamepad/buttons'
import type { Key } from '../i18n'
import { activateTarget, backTarget, layerTarget, quickDeleteTarget } from './gamepadActions'
import { canSwitchTabs, currentTab, menuTarget, tabBarTarget } from './gamepadShell'

export interface Prompt {
  buttons: number[]
  label: Key
  tab?: string // the tab named by the label
}

const BACK_LABELS = { close: 'gamepad.close', back: 'gamepad.back', categories: 'gamepad.categories', collapse: 'gamepad.collapse', closeSettings: 'gamepad.closeSettings' } as const
const SELECT_LABELS = { select: 'gamepad.select', change: 'gamepad.change', expand: 'gamepad.expand', collapse: 'gamepad.collapse', keyboard: 'gamepad.keyboard' } as const
const LAYER_LABELS = { player: 'gamepad.player', panels: 'gamepad.panels', return: 'gamepad.return' } as const

function menuPrompt(): Prompt | null {
  const target = menuTarget()
  if (!target) return null
  const buttons = [BUTTON.menu]
  if (!target.matches('[data-close-settings]')) return { buttons, label: 'header.settings' }
  const tab = currentTab()?.dataset.name
  return tab ? { buttons, label: 'gamepad.backTo', tab } : { buttons, label: 'gamepad.back' }
}

const shown = (prompts: (Prompt | null)[]) => prompts.filter((p) => p !== null)

function read() {
  const view = tabBarTarget()
  const layer = layerTarget()
  const doomed = quickDeleteTarget()
  const select = activateTarget()
  const out = backTarget()
  // On an open card's header both buttons close it: one prompt says so.
  const both = select === 'collapse' && out === 'collapse'
  const system = [menuPrompt()]
  const nav: (Prompt | null)[] = [
    canSwitchTabs() ? { buttons: [BUTTON.lb, BUTTON.rb], label: 'gamepad.tabs' } : null,
    view ? { buttons: [BUTTON.view], label: view === 'return' ? 'gamepad.return' : 'gamepad.tabBar' } : null,
  ]
  const actions: (Prompt | null)[] = [
    layer ? { buttons: [BUTTON.y], label: LAYER_LABELS[layer] } : null,
    doomed && doomed.getAttribute('aria-disabled') !== 'true'
      ? { buttons: [BUTTON.x], label: doomed.dataset.quickDelete === 'remove' ? 'action.remove' : 'gamepad.delete' }
      : null,
    select ? { buttons: both ? [BUTTON.a, BUTTON.b] : [BUTTON.a], label: SELECT_LABELS[select] } : null,
    out && !both ? { buttons: [BUTTON.b], label: BACK_LABELS[out] } : null,
  ]
  return { system: shown(system), nav: shown(nav), actions: shown(actions) }
}

/** The prompts, read again as the focus moves and the page changes. */
export function useControllerPrompts() {
  const [prompts, setPrompts] = useState<ReturnType<typeof read>>({ system: [], nav: [], actions: [] })

  useEffect(() => {
    let timer: number | undefined
    let last = ''
    function update() {
      timer = undefined
      const next = read()
      const json = JSON.stringify(next)
      if (json === last) return
      last = json
      setPrompts(next)
    }
    // Throttled rather than debounced: a progress bar never stops changing the page.
    const soon = () => {
      timer ??= window.setTimeout(update, 30)
    }
    const observer = new MutationObserver(soon)
    observer.observe(document.body, { subtree: true, childList: true, attributes: true, attributeFilter: ['open', 'hidden', 'disabled', 'aria-disabled', 'data-tab', 'data-popup', 'aria-expanded'] })
    document.addEventListener('focusin', soon)
    document.addEventListener('focusout', soon)
    update()
    return () => {
      observer.disconnect()
      window.clearTimeout(timer)
      document.removeEventListener('focusin', soon)
      document.removeEventListener('focusout', soon)
    }
  }, [])

  return prompts
}
