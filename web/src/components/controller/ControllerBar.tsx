import { useRef } from 'react'
import { usePadStatus } from '../../hooks/padStatus'
import { useBottomBar } from '../../hooks/useBottomBar'
import { useControllerFamily } from '../../hooks/useControllerIcons'
import { useControllerPrompts, type Prompt } from '../../hooks/useControllerPrompts'
import { useGamepad } from '../../hooks/useGamepad'
import { t } from '../../i18n'
import ControllerGlyph from './ControllerGlyph'

/** Runs the gamepad, and shows what its buttons do while it is in use. */
export default function ControllerBar() {
  useGamepad()
  const { connected, active } = usePadStatus()
  return connected && active ? <Bar /> : null
}

// Across the whole bottom edge: getting around on the left, the focus on the right.
function Bar() {
  const ref = useRef<HTMLDivElement>(null)
  useBottomBar(ref)
  const family = useControllerFamily()
  const { left, right } = useControllerPrompts()

  const list = (prompts: Prompt[], className: string) => (
    <ul className={`flex flex-wrap items-center gap-x-3 gap-y-1 sm:gap-x-5 ${className}`}>
      {prompts.map(({ buttons, label, tab }) => (
        <li key={buttons[0]} className="flex items-center gap-1 whitespace-nowrap">
          {buttons.map((button) => <ControllerGlyph key={button} family={family} button={button} />)}
          <span>{t(label, tab ? { tab: t(`tabs.${tab}` as 'tabs.Library') } : undefined)}</span>
        </li>
      ))}
    </ul>
  )

  return (
    <div
      ref={ref} popover="manual" data-controller-bar data-family={family}
      className="fixed inset-x-0 top-auto bottom-0 z-30 m-0 flex h-auto min-h-12 w-full max-w-none flex-wrap items-center justify-between gap-x-6 gap-y-1 overflow-visible border-0 border-t border-line-strong bg-surface px-[max(0.75rem,env(safe-area-inset-left))] pt-1.5 pb-[max(0.375rem,env(safe-area-inset-bottom))] text-xs font-semibold text-fg sm:text-sm"
    >
      {list(left, '')}
      {list(right, 'ml-auto justify-end')}
    </div>
  )
}
