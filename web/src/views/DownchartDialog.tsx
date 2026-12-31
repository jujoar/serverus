import { useEffect, useState } from 'react'
import { api, errorText, type DownchartReport, type DownchartResult, type InstrumentReport, type Song } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import Icon from '../components/Icon'
import ModalHeader from '../components/ModalHeader'
import { useModal } from '../hooks/useModal'

const list = (levels: string[]) => levels.join(', ') || 'none'
const unique = (values: string[]) => [...new Set(values)]

function summary(result: DownchartResult) {
  if (result.generated.length === 0) return 'Already full difficulty; nothing was changed.'
  const added = unique(result.generated.map((g) => g.instrument)).map(
    (instrument) => `${instrument} ${unique(result.generated.filter((g) => g.instrument === instrument).map((g) => g.level)).join(', ')}`,
  )
  return `Added ${added.join('; ')}. Rescan songs in Clone Hero to see them.`
}

function Instrument({ report }: { report: InstrumentReport }) {
  return (
    <li className="rounded-md border border-line bg-page px-3 py-2">
      <strong className="capitalize">{report.instrument}</strong>
      {report.authored.length === 0 ? (
        <span className="text-muted">: not charted</span>
      ) : (
        <>
          <span className="block text-sm text-muted">Exists: {list(report.authored)}</span>
          <span className="block text-sm">Will be created: {list(report.missing)}</span>
        </>
      )}
    </li>
  )
}

export default function DownchartDialog({ song, onClose, onChanged }: { song: Song; onClose: () => void; onChanged: () => void }) {
  const ref = useModal()
  const [report, setReport] = useState<DownchartReport>()
  const [done, setDone] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    api.inspectDownchart(song.id).then(setReport, (e) => setError(errorText(e)))
  }, [song.id])

  async function generate(fileHash: string) {
    setBusy(true)
    setError('')
    try {
      setDone(summary(await api.generateDownchart(song.id, fileHash)))
      onChanged()
    } catch (e) {
      setError(errorText(e))
    } finally {
      setBusy(false)
    }
  }

  const missing = report?.files.some((f) => f.instruments.some((i) => i.missing.length > 0))

  return (
    <dialog ref={ref} aria-modal="true" onClose={onClose} aria-labelledby="downchart-title" className="modal downchart-modal">
      <div className="flex flex-col gap-2">
        <ModalHeader id="downchart-title" title="Generate difficulties" onClose={() => ref.current?.close()} />
        <p className="-mt-1 break-words text-muted">{song.title}</p>
        <ErrorBanner message={error} />
        {!report && !error && <p className="text-muted">Reading the chart…</p>}
        {report && !report.supported && <p className="text-warning">This chart is not supported: {report.reason}</p>}
        {report?.files.map((file) => (
          <div key={file.name}>
            <p className="eyebrow mb-1 break-all normal-case">{file.name}</p>
            <ul className="grid grid-cols-[repeat(auto-fit,minmax(10rem,1fr))] gap-2">
              {file.instruments.map((i) => <Instrument key={i.instrument} report={i} />)}
            </ul>
            {file.warnings?.map((w) => <p key={w} className="text-sm text-warning">{w}</p>)}
          </div>
        ))}
        {done && <p role="status" className="text-success">{done}</p>}
        {!done && report?.supported && !missing && <p className="text-success">Already full difficulty. There is nothing to generate.</p>}
        {!done && report?.read_only && <p className="text-warning">This node is read-only and cannot change songs.</p>}
        {!done && missing && !report?.read_only && (
          <div className="notice flex gap-3 py-2">
            <Icon name="warning" className="size-5 text-warning" />
            <p className="text-sm">
              <strong className="block text-warning">High scores may reset</strong>
              This changes the chart file, so existing high scores for this song in Clone Hero may not carry over.
            </p>
          </div>
        )}
        <div className="flex gap-2">
          <button type="button" data-focusable className="btn-secondary flex-1" onClick={() => ref.current?.close()}>Close</button>
          {!done && missing && !report?.read_only && (
            <button type="button" data-focusable className="btn-primary flex-1" disabled={busy} onClick={() => void generate(report!.file_hash)}>
              {busy ? 'Generating…' : 'Generate'}
            </button>
          )}
        </div>
      </div>
    </dialog>
  )
}
