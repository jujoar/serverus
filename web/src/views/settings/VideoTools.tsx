import { useState } from 'react'
import { codeText, type VideoTool } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import { useTools } from '../../hooks/useTools'
import { t } from '../../i18n'
import ToolsDialog from '../catalog/ToolsDialog'
import ConfirmDialog from '../ConfirmDialog'

function Row({ label, tool }: { label: string; tool: VideoTool }) {
  return (
    <div className="flex flex-wrap items-baseline gap-x-2" data-tool={tool.name}>
      <dt className="text-muted">{label}</dt>
      <dd className="min-w-0 break-words">
        {tool.installed ? (
          <>
            <span className="font-mono">{tool.name} {tool.version}</span> · {t(tool.managed ? 'tools.managed' : 'tools.system')}
          </>
        ) : (
          <span className="text-warning">{t('tools.missing')}</span>
        )}
      </dd>
    </div>
  )
}

/** yt-dlp and its JavaScript runtime, on the Serverus PC; admins only. */
export default function VideoTools() {
  const tools = useTools()
  const [installing, setInstalling] = useState(false)
  const [asking, setAsking] = useState<'update' | 'remove'>()
  const [removed, setRemoved] = useState(false)
  const { status, running, busy } = tools
  const held = busy || running

  async function confirmed() {
    const what = asking
    setAsking(undefined)
    setRemoved(false)
    if (what === 'update') await tools.update()
    else setRemoved(await tools.remove())
  }

  // The dialog follows the install; the card reads what came of it.
  const close = () => {
    setInstalling(false)
    void tools.reload()
  }

  return (
    <div className="card flex flex-col gap-3" data-video-tools>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('tools.title')}</h3>
        <span className="badge">{t('common.thisNode')}</span>
      </div>
      <p className="text-sm text-muted">{t('tools.hint')}</p>
      <ErrorBanner message={tools.error} onDismiss={tools.dismiss} />
      {!status && !tools.error && <p className="text-sm">{t('common.loading')}</p>}
      {status && (
        <>
          <dl className="flex flex-col gap-1 text-sm">
            <Row label={t('tools.ytdlp')} tool={status.ytdlp} />
            <Row label={t('tools.runtime')} tool={status.runtime} />
          </dl>
          {status.ready && <p className="text-sm font-semibold text-success">{t('tools.done')}</p>}
          {!status.supported && !status.ready && <p className="notice text-sm">{t('tools.unsupported')}</p>}
          {status.job.state === 'failed' && <p role="alert" className="notice text-sm">{codeText(status.job.code ?? '') ?? t('code.tools_failed')}</p>}
          <p role="status" className={running ? 'text-sm' : 'sr-only'}>{running && t('tools.installing', { name: status.job.step || 'yt-dlp' })}</p>
          {running && <progress className="meter" max={100} value={status.job.total ? (status.job.bytes / status.job.total) * 100 : undefined} aria-label={t('tools.progress')} />}
          <div className="flex flex-wrap gap-2">
            {status.supported && !status.ready && (
              <button type="button" className="btn-primary flex-1" data-focusable data-tools-install aria-haspopup="dialog" aria-disabled={held || undefined} onClick={() => !held && setInstalling(true)}>{t('tools.install')}</button>
            )}
            {status.supported && status.ytdlp.managed && (
              <button type="button" className="btn-secondary flex-1" data-focusable data-tools-update aria-haspopup="dialog" aria-disabled={held || undefined} onClick={() => !held && setAsking('update')}>{t('tools.update')}</button>
            )}
            {status.managed && (
              <button type="button" className="btn-secondary flex-1 text-danger" data-focusable data-tools-remove aria-haspopup="dialog" aria-disabled={held || undefined} onClick={() => !held && setAsking('remove')}>{t('action.remove')}</button>
            )}
          </div>
        </>
      )}
      <p role="status" className="sr-only">{removed && t('tools.removed')}</p>
      {installing && <ToolsDialog onClose={close} onReady={close} />}
      {asking && (
        <ConfirmDialog
          title={t(asking === 'update' ? 'tools.updateTitle' : 'tools.removeTitle')}
          message={t(asking === 'update' ? 'tools.updateMessage' : 'tools.removeMessage')}
          confirmLabel={t(asking === 'update' ? 'tools.update' : 'action.remove')} tone={asking === 'update' ? 'primary' : 'destroy'}
          busy={busy} onCancel={() => setAsking(undefined)} onConfirm={() => void confirmed()}
        />
      )}
    </div>
  )
}
