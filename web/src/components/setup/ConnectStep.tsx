import type { SetupForm } from '../../hooks/useSetupForm'
import AdminFields from './AdminFields'

export default function ConnectStep({ form }: { form: SetupForm }) {
  if (form.result) {
    return form.result.peerReached ? (
      <p>Joined the network.</p>
    ) : (
      <>
        <h3 className="font-semibold">Saved — no peer reached yet</h3>
        <p className="text-muted">This device links with the network on its first sync. From then on, the network's accounts and passwords replace the temporary ones.</p>
      </>
    )
  }
  const address = form.address.trim()
  return (
    <>
      <p className="notice break-all">
        {address ? <>Connecting to <strong>{address}</strong></> : 'No peer address entered. Serverus looks for the network on this Wi-Fi.'}
      </p>
      <p className="text-sm text-muted">
        {form.adminRequired
          ? 'No peer sent an admin account, so a temporary one is needed to sign in.'
          : 'Admin account (optional): only needed if no peer is online right now.'}{' '}
        It links with the network on first sync, where the network's password wins.
      </p>
      <AdminFields form={form} required={form.adminRequired || form.username !== '' || form.password !== ''} />
    </>
  )
}
