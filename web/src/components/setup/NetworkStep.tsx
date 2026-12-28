import type { SetupForm } from '../../hooks/useSetupForm'
import SyncModeCards from '../SyncModeCards'
import LanPicker from './LanPicker'

const CHOICES = [
  { value: 'create', label: 'Create Network' },
  { value: 'join', label: 'Join Network' },
] as const

const METHODS = [
  { value: 'request', label: 'Request to Join (Recommended)', hint: 'An admin approves this device from theirs.' },
  { value: 'code', label: 'Use Join Code (Offline / Direct)', hint: 'Paste the code; works while peers are off.' },
] as const

export default function NetworkStep({ form }: { form: SetupForm }) {
  const { node, choice } = form
  return (
    <>
      <div className="segmented grid-cols-2" role="group" aria-label="Setup type">
        {CHOICES.map((c) => (
          <button key={c.value} type="button" aria-pressed={choice === c.value} data-focusable className="seg" onClick={() => form.setChoice(c.value)}>
            {c.label}
          </button>
        ))}
      </div>
      {choice === 'create' ? (
        <label className="field">
          Network name
          <input className="input" required maxLength={64} value={form.networkName} onChange={(e) => form.setNetworkName(e.target.value)} />
        </label>
      ) : (
        <>
          <div className="grid gap-2" role="group" aria-label="How to join">
            {METHODS.map((m) => (
              <button key={m.value} type="button" data-focusable className="btn-toggle" aria-pressed={form.joinMethod === m.value} onClick={() => form.setJoinMethod(m.value)}>
                <strong className="block">{m.label}</strong>
                <span className="block text-sm font-normal text-muted">{m.hint}</span>
              </button>
            ))}
          </div>
          <LanPicker address={form.address} onPick={form.setAddress} />
          {form.joinMethod === 'code' && <label className="field">
            Join Code
            <input className="input font-mono" required autoComplete="off" spellCheck={false} placeholder="svrs1_…" value={form.joinCode} onChange={(e) => form.setJoinCode(e.target.value)} />
          </label>}
          <label className="field">
            {form.joinMethod === 'code' ? 'Peer address (optional)' : 'Network address'}
            <input className="input" type="url" placeholder="http://my-pc.nord:8080" value={form.address} onChange={(e) => form.setAddress(e.target.value)} />
            <span className="font-normal text-muted">For NordVPN Meshnet or other remote peers.</span>
          </label>
        </>
      )}
      <label className="field">
        Node name
        <input className="input" maxLength={64} placeholder="This computer's name" value={node.nodeName} onChange={(e) => node.setNodeName(e.target.value)} />
      </label>
      <SyncModeCards value={node.syncMode} onChange={node.setSyncMode} />
    </>
  )
}
