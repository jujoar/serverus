import type { SetupForm } from '../../hooks/useSetupForm'
import SyncModeCards from '../SyncModeCards'
import LanPicker from './LanPicker'

const CHOICES = [
  { value: 'create', label: 'Create Network' },
  { value: 'join', label: 'Join Network' },
] as const

export default function NetworkStep({ form }: { form: SetupForm }) {
  const { node, choice } = form
  return (
    <>
      <div className="grid grid-cols-2 gap-2" role="group" aria-label="Setup type">
        {CHOICES.map((c) => (
          <button key={c.value} type="button" aria-pressed={choice === c.value} className={choice === c.value ? 'btn-primary' : 'btn-secondary'} onClick={() => form.setChoice(c.value)}>
            {c.label}
          </button>
        ))}
      </div>
      {choice === 'create' ? (
        <label>
          Network name
          <input className="input" required maxLength={64} value={form.networkName} onChange={(e) => form.setNetworkName(e.target.value)} />
        </label>
      ) : (
        <>
          <LanPicker address={form.address} onPick={form.setAddress} />
          <label>
            Join Code
            <input className="input font-mono" required autoComplete="off" spellCheck={false} placeholder="svrs1_…" value={form.joinCode} onChange={(e) => form.setJoinCode(e.target.value)} />
          </label>
          <label>
            Peer address (optional)
            <input className="input" type="url" placeholder="http://my-pc.nord:8080" value={form.address} onChange={(e) => form.setAddress(e.target.value)} />
            <span className="text-sm text-muted">For NordVPN Meshnet or other remote peers.</span>
          </label>
        </>
      )}
      <label>
        Node name
        <input className="input" maxLength={64} placeholder="This computer's name" value={node.nodeName} onChange={(e) => node.setNodeName(e.target.value)} />
      </label>
      <SyncModeCards value={node.syncMode} onChange={node.setSyncMode} />
    </>
  )
}
