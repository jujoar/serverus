import { useRef } from 'react'
import { usePadStatus } from '../../hooks/padStatus'
import { useBottomBar } from '../../hooks/useBottomBar'
import { useControllerFamily, usePreviewedIcons } from '../../hooks/useControllerIcons'
import { useControllerPrompts, type Prompt } from '../../hooks/useControllerPrompts'
import { useGamepad } from '../../hooks/useGamepad'
import { fadeIn, useSlideIn } from '../../hooks/motion'
import { t } from '../../i18n'
import ControllerGlyph from './ControllerGlyph'

/**
 * Runs the gamepad, and shows what its buttons do while it is in use, or while
 * Settings previews whose buttons to draw.
 */
export default function ControllerBar() {
  useGamepad()
  const { connected, active } = usePadStatus()
  const previewing = usePreviewedIcons() !== undefined
  return (connected && active) || previewing ? <Bar /> : null
}

// Across the whole bottom edge: Menu alone on the left; on the right, getting
// around, and then what the buttons do to the focus.
function Bar() {
  const ref = useRef<HTMLDivElement>(null)
  useBottomBar(ref)
  useSlideIn(ref)
  const family = useControllerFamily()
  const { system, nav, actions } = useControllerPrompts()

  const list = (group: string, prompts: Prompt[], className: string) => prompts.length > 0 && (
    <ul data-group={group} className={`flex flex-wrap items-center gap-x-3 gap-y-1 sm:gap-x-4 ${className}`}>
      {prompts.map(({ buttons, label, tab }) => (
        <li key={buttons[0]} ref={fadeIn} className="flex items-center gap-1.5 whitespace-nowrap sm:min-h-8">
          <span className="flex gap-0.5">
            {buttons.map((button) => <ControllerGlyph key={button} family={family} button={button} />)}
          </span>
          <span>{t(label, tab ? { tab: t(`tabs.${tab}` as 'tabs.Library') } : undefined)}</span>
        </li>
      ))}
    </ul>
  )

  return (
    <div
      ref={ref} popover="manual" data-controller-bar data-family={family}
      className="pad-bar fixed inset-x-0 top-auto bottom-0 z-30 m-0 flex h-auto min-h-12 w-full max-w-none flex-wrap items-center gap-x-4 gap-y-1 overflow-visible px-[max(0.75rem,env(safe-area-inset-left))] pt-1.5 pb-[max(0.375rem,env(safe-area-inset-bottom))] text-xs font-semibold text-fg sm:flex-nowrap sm:text-sm"
    >
      {list('system', system, 'shrink-0')}
      <div className="ml-auto flex min-w-0 flex-wrap items-center justify-end gap-x-4 gap-y-1">
        {list('nav', nav, 'justify-end')}
        {list('actions', actions, nav.length ? 'justify-end pad-actions' : 'justify-end')}
      </div>
    </div>
  )
}
