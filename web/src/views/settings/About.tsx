import type { User } from '../../api'
import { useNodeInfo } from '../../hooks/useNodeInfo'
import { t, tValue } from '../../i18n'

export default function About({ user }: { user: User }) {
  const node = useNodeInfo()

  return (
    <div className="card flex flex-col gap-3">
      <h3 className="eyebrow">{t('common.thisNode')}</h3>
      <dl className="grid grid-cols-[auto_1fr] items-center gap-x-4 gap-y-3 text-sm [&_dd]:min-w-0 [&_dd]:break-all [&_dt]:text-muted">
        <dt>{t('about.nodeName')}</dt>
        <dd className="font-mono">{node ? node.name || t('common.thisNode') : '—'}</dd>
        <dt>{t('about.nodeMode')}</dt>
        <dd>{node ? <span className={`badge ${node.readOnly ? 'text-warning' : 'text-success'}`}>{t(node.readOnly ? 'common.readOnly' : 'common.writable')}</span> : '—'}</dd>
        <dt>{t('about.user')}</dt>
        <dd className="font-semibold">{user.username}</dd>
        <dt>{t('about.role')}</dt>
        <dd><span className={`badge ${user.role === 'admin' ? 'border-accent/50 text-accent' : ''}`}>{tValue('role', user.role)}</span></dd>
        <dt>{t('about.version')}</dt>
        <dd className="font-mono">Serverus v1.2.0</dd>
      </dl>
    </div>
  )
}
