import { useEffect, useRef, useState } from 'react'
import { api, errorText, type DownchartReport, type DownchartResult, type InstrumentReport, type Song } from '../api'
import ErrorBanner from '../components/ErrorBanner'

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
    <li>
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
  const ref = useRef<HTMLDialogElement>(null)
  const [report, setReport] = useState<DownchartReport>()
  const [done, setDone] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    ref.current?.showModal()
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
    <dialog ref={ref} onClose={onClose} aria-labelledby="downchart-title" className="card m-auto max-h-[90dvh] w-[min(26rem,94vw)] overflow-y-auto text-fg backdrop:bg-page/80">
      <div className="flex flex-col gap-3">
        <h2 id="downchart-title" className="text-lg font-semibold break-words">Generate difficulties: {song.title}</h2>
        <ErrorBanner message={error} />
        {!report && !error && <p className="text-muted">Reading the chart…</p>}
        {report && !report.supported && <p className="text-warning">This chart is not supported: {report.reason}</p>}
        {report?.files.map((file) => (
          <div key={file.name}>
            <p className="text-sm text-muted">{file.name}</p>
            <ul className="flex flex-col gap-1">
              {file.instruments.map((i) => <Instrument key={i.instrument} report={i} />)}
            </ul>
            {file.warnings?.map((w) => <p key={w} className="text-sm text-warning">{w}</p>)}
          </div>
        ))}
        {done && <p role="status" className="text-success">{done}</p>}
        {!done && report?.supported && !missing && <p className="text-success">Already full difficulty. There is nothing to generate.</p>}
        {!done && report?.read_only && <p className="text-warning">This node is read-only and cannot change songs.</p>}
        {!done && missing && !report?.read_only && (
          <>
            <p className="notice text-sm">This changes the chart file, so existing high scores for this song in Clone Hero may not carry over.</p>
            <button type="button" data-focusable className="btn-primary" disabled={busy} onClick={() => void generate(report!.file_hash)}>
              {busy ? 'Generating…' : 'Generate'}
            </button>
          </>
        )}
        <button type="button" data-focusable autoFocus className="btn-secondary" onClick={() => ref.current?.close()}>Close</button>
      </div>
    </dialog>
  )
}
