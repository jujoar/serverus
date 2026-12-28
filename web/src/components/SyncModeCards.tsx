import type { SyncMode } from '../api'

const MODES: { value: SyncMode; title: string; description: string }[] = [
  {
    value: 'read_write',
    title: 'Read & Write (Full Node)',
    description: 'Syncs both ways: songs you download or delete here are replicated across your network.',
  },
  {
    value: 'read_only',
    title: 'Read-Only (Mirror)',
    description: 'Receives songs and updates from the network. Protects the network from accidental local deletions or changes — ideal for handhelds, guest PCs, or backup mirrors.',
  },
]

interface Props {
  value: SyncMode
  disabled?: boolean
  onChange: (value: SyncMode) => void
}

export default function SyncModeCards({ value, disabled, onChange }: Props) {
  return (
    <div role="group" aria-label="Sync mode" className="flex flex-col gap-2">
      <p className="text-sm font-semibold">Sync mode</p>
      {MODES.map((m) => (
        <button key={m.value} type="button" className="btn-toggle" aria-pressed={value === m.value} disabled={disabled} onClick={() => onChange(m.value)}>
          <strong className="block">{m.title}</strong>
          <span className="block text-sm font-normal text-muted">{m.description}</span>
        </button>
      ))}
    </div>
  )
}
