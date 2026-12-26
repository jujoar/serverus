import { useGamepad } from '../hooks/useGamepad'

const HINTS = [['A', 'Select'], ['B', 'Back'], ['LB/RB', 'Tabs'], ['X', 'Delete']]

export default function GamepadFooter() {
  if (!useGamepad()) return null
  return (
    <>
      <div className="h-10" />
      <footer className="pointer-events-none fixed inset-x-0 bottom-20 z-20 flex justify-center gap-4 text-sm text-muted sm:bottom-2">
        {HINTS.map(([button, label]) => (
          <span key={button} className="rounded-full bg-surface px-2 py-1">
            <strong className="text-fg">[{button}]</strong> {label}
          </span>
        ))}
      </footer>
    </>
  )
}
