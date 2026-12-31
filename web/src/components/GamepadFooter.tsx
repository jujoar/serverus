import { useImports } from '../hooks/imports'
import { usePlayer } from '../hooks/player'
import { useSelecting } from '../hooks/useBatch'
import { useGamepad } from '../hooks/useGamepad'
import { t } from '../i18n'

const HINTS = [['A', 'gamepad.select'], ['B', 'gamepad.back'], ['LB/RB', 'gamepad.tabs'], ['X', 'gamepad.delete']] as const

export default function GamepadFooter() {
  const playing = !!usePlayer().item
  const imports = useImports()
  const selecting = useSelecting()
  if (!useGamepad()) return null
  const panels = selecting || imports.items.length > 0 || imports.noPicker
  const hints = panels || playing ? [...HINTS, ['Y', panels ? 'gamepad.panels' : 'gamepad.player'] as const] : HINTS
  return (
    <>
      <div className="h-16 sm:h-10" />
      <footer data-gamepad-footer className="pointer-events-none fixed inset-x-0 bottom-20 z-20 flex flex-wrap justify-center gap-2 px-2 text-xs sm:gap-3 sm:text-sm text-muted sm:bottom-2">
        {hints.map(([button, label]) => (
          <span key={button} className="rounded-md border border-line-strong bg-surface px-2 py-1 whitespace-nowrap">
            <kbd className="font-mono font-bold text-accent">{button}</kbd> {t(label)}
          </span>
        ))}
      </footer>
    </>
  )
}
