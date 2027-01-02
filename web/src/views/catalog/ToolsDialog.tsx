import { useEffect, useRef, useState } from 'react'
import { codeText } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import ModalHeader from '../../components/ModalHeader'
import { useModal } from '../../hooks/useModal'
import { useTools } from '../../hooks/useTools'
import { formatBytes, t } from '../../i18n'

interface Props {
  title?: string // the video that is queued once the tools are there
  onReady: () => void
  onClose: () => void
}

/**
 * Asks before any tool is downloaded, says what and from where, and follows the
 * install. Cancel holds the initial focus.
 */
export default function ToolsDialog({ title, onReady, onClose }: Props) {
  const cancel = useRef<HTMLButtonElement>(null)
  const ref = useModal(cancel)
  const tools = useTools()
  const [started, setStarted] = useState(false)
  const { status, running } = tools
  const job = status?.job
  const finished = started && !running && !!status?.ready && job?.state === 'done'
  // What an earlier install said is not about this one.
  const failed = started && !running && job?.state === 'failed'

  useEffect(() => {
    if (finished) onReady()
  }, [finished])

  async function install() {
    if (running || tools.busy || !status?.supported) return
    if (await tools.install()) setStarted(true)
  }

  return (
    <dialog ref={ref} aria-modal="true" onClose={onClose} aria-labelledby="tools-title" className="modal editor-modal">
      <div className="flex flex-col gap-3" data-tools-dialog>
        <ModalHeader id="tools-title" title={t('tools.dialogTitle')} onClose={() => ref.current?.close()} />
        <ErrorBanner message={tools.error} onDismiss={tools.dismiss} />
        {!status && !tools.error && <p>{t('common.loading')}</p>}
        {status && !status.supported && <p className="notice">{t('tools.unsupported')}</p>}
        {status?.supported && (
          <>
            <p>{t('tools.dialogIntro')}</p>
            <ul className="flex list-disc flex-col gap-1 pl-5 text-sm">
              {!status.ytdlp.installed && <li>{t('tools.itemYtdlp')}</li>}
              {!status.runtime.installed && <li>{t('tools.itemDeno')}</li>}
            </ul>
            <p className="text-sm text-muted">{t('tools.where')}</p>
            {title && <p className="text-sm break-words">{t('tools.then', { title })}</p>}
          </>
        )}
        {failed && <p role="alert" className="notice text-sm">{codeText(job?.code ?? '') ?? t('code.tools_failed')}</p>}
        <p role="status" className={running ? 'text-sm' : 'sr-only'}>{running && t('tools.installing', { name: job?.step || 'yt-dlp' })}</p>
        {running && (
          <div className="flex flex-col gap-1">
            <progress className="meter" max={100} value={job?.total ? (job.bytes / job.total) * 100 : undefined} aria-label={t('tools.progress')} />
            {!!job?.bytes && <p className="font-mono text-xs text-muted tabular-nums">{formatBytes(job.bytes)}{job.total > 0 && ` / ${formatBytes(job.total)}`}</p>}
            <p className="text-xs text-muted">{t(title ? 'tools.closeHint' : 'tools.closeHintPlain')}</p>
          </div>
        )}
        <div className="flex gap-2">
          <button ref={cancel} type="button" className="btn-secondary flex-1" data-focusable onClick={() => ref.current?.close()}>{t(running ? 'action.close' : 'action.cancel')}</button>
          {status?.supported && (
            <button type="button" className="btn-primary flex-1" data-focusable data-install aria-disabled={running || tools.busy || undefined} onClick={() => void install()}>{t('tools.confirm')}</button>
          )}
        </div>
      </div>
    </dialog>
  )
}
