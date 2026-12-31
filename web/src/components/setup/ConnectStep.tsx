import type { SetupForm } from '../../hooks/useSetupForm'
import { t, tNode } from '../../i18n'
import AdminFields from './AdminFields'

export default function ConnectStep({ form }: { form: SetupForm }) {
  if (form.result) {
    return form.result.peerReached ? (
      <p>{t('joined.done')}</p>
    ) : (
      <>
        <h3 className="font-semibold">{t('joined.savedTitle')}</h3>
        <p className="text-muted">{t('joined.savedBody')}</p>
      </>
    )
  }
  const address = form.address.trim()
  return (
    <>
      <p className="notice break-all">
        {address ? tNode('connectStep.connecting', { address: <strong>{address}</strong> }) : t('connectStep.noAddress')}
      </p>
      <p className="text-sm text-muted">
        {t(form.adminRequired ? 'connectStep.adminRequired' : 'connectStep.adminOptional')}{' '}
        {t('connectStep.linkNote')}
      </p>
      <AdminFields form={form} required={form.adminRequired || form.username !== '' || form.password !== ''} />
    </>
  )
}
