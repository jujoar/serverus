import { useGamepad } from '../hooks/useGamepad'

const HINTS = [['A', 'Select'], ['B', 'Back'], ['LB/RB', 'Tabs'], ['X', 'Delete']]

export default function GamepadFooter() {
  if (!useGamepad()) return null
  return (
    <>
      <div className="h-10" />
      <footer className="pointer-events-none fixed inset-x-0 bottom-20 z-20 flex justify-center gap-2 text-xs sm:gap-3 sm:text-sm text-muted sm:bottom-2">
        {HINTS.map(([button, label]) => (
          <span key={button} className="rounded-md border border-line-strong bg-surface px-2 py-1 whitespace-nowrap">
            <kbd className="font-mono font-bold text-accent">{button}</kbd> {label}
          </span>
        ))}
      </footer>
    </>
  )
}
