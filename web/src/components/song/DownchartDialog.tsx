import { useEffect, useState } from 'react'
import { api, errorText, type DownchartReport, type InstrumentReport, type Song } from '../../api'
import { useModal } from '../../hooks/useModal'
import { t, tValue } from '../../i18n'
import ErrorBanner from '../ErrorBanner'
import Icon from '../Icon'
import ModalHeader from '../ModalHeader'

const list = (levels: string[]) => levels.join(', ') || t('downchart.none')

function Instrument({ report }: { report: InstrumentReport }) {
  return (
    <li className="rounded-md border border-line bg-page px-3 py-2">
      <strong className="capitalize">{tValue('instrument', report.instrument)}</strong>
      {report.authored.length === 0 ? (
        <span className="text-muted">{t('downchart.notCharted')}</span>
      ) : (
        <>
          <span className="block text-sm text-muted">{t('downchart.exists', { levels: list(report.authored) })}</span>
          <span className="block text-sm">{t('downchart.willCreate', { levels: list(report.missing) })}</span>
        </>
      )}
    </li>
  )
}

interface Props {
  song: Song
  onClose: () => void
  onGenerate: (fileHash: string) => void
}

/** What generating would add to a song, to confirm before its chart changes. */
export default function DownchartDialog({ song, onClose, onGenerate }: Props) {
  const ref = useModal()
  const [report, setReport] = useState<DownchartReport>()
  const [error, setError] = useState('')

  useEffect(() => {
    api.inspectDownchart(song.id).then(setReport, (e) => setError(errorText(e)))
  }, [song.id])

  const missing = report?.files.some((f) => f.instruments.some((i) => i.missing.length > 0))
  const offered = missing && !report?.read_only

  return (
    <dialog ref={ref} aria-modal="true" onClose={onClose} aria-labelledby="downchart-title" className="modal downchart-modal">
      <div className="flex flex-col gap-2">
        <ModalHeader id="downchart-title" title={t('downchart.title')} onClose={() => ref.current?.close()} />
        <p className="-mt-1 break-words text-muted">{song.title}</p>
        <ErrorBanner message={error} />
        {!report && !error && <p className="text-muted">{t('downchart.reading')}</p>}
        {report && !report.supported && <p className="text-warning">{t('downchart.unsupported', { reason: report.reason ?? '' })}</p>}
        {report?.files.map((file) => (
          <div key={file.name}>
            <p className="eyebrow mb-1 break-all normal-case">{file.name}</p>
            <ul className="grid grid-cols-[repeat(auto-fit,minmax(10rem,1fr))] gap-2">
              {file.instruments.map((i) => <Instrument key={i.instrument} report={i} />)}
            </ul>
            {file.warnings?.map((w) => <p key={w} className="text-sm text-warning">{w}</p>)}
          </div>
        ))}
        {report?.supported && !missing && <p className="text-success">{t('downchart.full')}</p>}
        {report?.read_only && <p className="text-warning">{t('downchart.readOnly')}</p>}
        {offered && (
          <div className="notice flex gap-3 py-2">
            <Icon name="warning" className="size-5 text-warning" />
            <p className="text-sm">
              <strong className="block text-warning">{t('downchart.scoresTitle')}</strong>
              {t('downchart.scoresBody')}
            </p>
          </div>
        )}
        <div className="flex gap-2">
          <button type="button" data-focusable className="btn-secondary flex-1" onClick={() => ref.current?.close()}>{t('action.close')}</button>
          {offered && (
            <button type="button" data-focusable className="btn-primary flex-1" onClick={() => { onGenerate(report!.file_hash); ref.current?.close() }}>
              {t('downchart.generate')}
            </button>
          )}
        </div>
      </div>
    </dialog>
  )
}
