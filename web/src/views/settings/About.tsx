import { useState } from 'react'
import type { User } from '../../api'
import type { Launcher as LauncherState } from '../../hooks/useLauncher'
import { useNodeInfo } from '../../hooks/useNodeInfo'
import type { Updates as UpdateState } from '../../hooks/useUpdate'
import { useVersion } from '../../hooks/useVersion'
import { t, tValue } from '../../i18n'
import CreditsModal from './CreditsModal'
import DeleteMode from './DeleteMode'
import Launcher from './Launcher'
import ScoreData from './ScoreData'
import SetlistsFolder from './SetlistsFolder'
import Updates from './Updates'
import Yarg from './Yarg'

export default function About({ user, updates, launcher }: { user: User; updates: UpdateState; launcher: LauncherState }) {
  const node = useNodeInfo()
  const version = useVersion()
  const [credits, setCredits] = useState(false)

  return (
    <>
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
          <dd className="font-mono">{version ? `Serverus v${version}` : '—'}</dd>
        </dl>
        <button type="button" className="btn-secondary min-h-11 self-start" data-focusable aria-haspopup="dialog" onClick={() => setCredits(true)}>
          {t('credits.button')}
        </button>
        {credits && <CreditsModal onClose={() => setCredits(false)} />}
      </div>
      {user.role === 'admin' && (
        <>
          <Updates updates={updates} />
          <Launcher launcher={launcher} />
          <DeleteMode />
          <ScoreData game="clone_hero" />
          <ScoreData game="yarg" />
          <SetlistsFolder />
          <Yarg />
        </>
      )}
    </>
  )
}
