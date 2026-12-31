import { useRef, useState, type FormEvent } from 'react'
import { codeText } from '../../api'
import { describeOutcome } from '../../hooks/useBatch'
import { useModal } from '../../hooks/useModal'
import { downloadable, picked, useSpotifyImport } from '../../hooks/useSpotifyImport'
import { t } from '../../i18n'
import DownchartPrompt from '../DownchartPrompt'
import ErrorBanner from '../ErrorBanner'
import Icon from '../Icon'
import ModalHeader from '../ModalHeader'
import TrackRow from './TrackRow'

/** Looks up the songs of a public Spotify playlist and queues their charts. */
export default function SpotifyImport({ onClose, refresh }: { onClose: () => void; refresh: () => void }) {
  const input = useRef<HTMLInputElement>(null)
  const ref = useModal(input)
  const [url, setUrl] = useState('')
  const spotify = useSpotifyImport(refresh)
  const { rows, matching, loading } = spotify

  const total = rows.length
  const left = rows.filter((r) => r.status === 'waiting' || r.status === 'searching' || r.status === 'failed').length
  const searched = rows.filter((r) => r.status !== 'waiting' && r.status !== 'searching')
  const found = rows.filter((r) => r.candidates.length > 0).length
  const unmatched = rows.filter((r) => r.status === 'done' && !r.candidates.length).length
  const manual = rows.filter((r) => r.status === 'done' && r.candidates.length > 0 && !downloadable(r).length).length
  const selected = rows.filter((r) => r.checked && picked(r)).length
  const lookedUp = total - rows.filter((r) => r.status === 'library' && !r.candidates.length).length
  const finished = total > 0 && !matching && !left ? t('spotify.finished', { found, total: lookedUp }) : ''

  function submit(e: FormEvent) {
    e.preventDefault()
    if (url.trim() && !loading) void spotify.load(url)
  }

  return (
    <>
      <dialog ref={ref} aria-modal="true" onClose={onClose} aria-labelledby="spotify-title" className="modal spotify-modal">
        <div className="flex flex-col gap-3">
          <ModalHeader id="spotify-title" title={t('spotify.title')} onClose={() => ref.current?.close()} />
          <form onSubmit={submit} className="flex flex-col gap-2">
            <label className="field">
              {t('spotify.url')}
              <input ref={input} className="input" type="url" data-focusable placeholder="https://open.spotify.com/playlist/…" autoComplete="off" value={url} onChange={(e) => setUrl(e.target.value)} />
            </label>
            {/* aria-disabled rather than disabled, which would drop the focus. */}
            <button className="btn-secondary self-start" data-focusable aria-disabled={loading || !url.trim() || undefined}>
              {t(loading ? 'spotify.loading' : 'spotify.load')}
            </button>
          </form>
          <p className="text-sm text-muted">{t('spotify.limit')}</p>
          <ErrorBanner message={spotify.error} onDismiss={spotify.dismiss} />
          {spotify.title !== undefined && (
            <>
              <h3 className="font-bold break-words">{spotify.title} <span className="text-sm font-normal text-muted">· {t('library.count', { count: total })}</span></h3>
              {matching && (
                <div className="flex flex-col gap-1">
                  <progress className="meter" aria-label={t('spotify.progress')} max={total} value={searched.length} />
                  <p className="text-sm text-muted tabular-nums">{t('spotify.matching', { done: searched.length, total })}</p>
                </div>
              )}
              {/* Says when the search starts and ends, not every step. */}
              <p role="status" className={finished ? 'text-sm font-semibold' : 'sr-only'}>{matching ? t('spotify.searching') : finished}</p>
              {!matching && unmatched > 0 && <p className="text-sm text-muted">{t('spotify.unmatchedCount', { count: unmatched })}</p>}
              {manual > 0 && <p className="text-sm text-muted">{t('spotify.manualSkipped', { count: manual })}</p>}
              {!matching && left > 0 && (
                <div className="notice flex flex-wrap items-center gap-2">
                  <p className="min-w-0 flex-1 basis-40 text-sm">{t('spotify.stopped')}</p>
                  <button type="button" className="btn-secondary" data-focusable onClick={spotify.resume}>{t('action.retry')}</button>
                </div>
              )}
              {spotify.warnings.map((code) => <p key={code} className="notice text-sm">{codeText(code) ?? code}</p>)}
              <ul className="flex flex-col gap-2" aria-label={t('spotify.tracks')}>
                {rows.map((row, i) => (
                  <TrackRow key={i} row={row} onCheck={() => spotify.check(i)} onChoose={(key) => spotify.choose(i, key)} onFind={() => spotify.find(i)} />
                ))}
              </ul>
              <div className="sticky -bottom-4 -mx-4 -mb-4 flex flex-col gap-1.5 border-t border-line bg-surface p-4">
                <p role="status" className="text-sm font-semibold">{spotify.outcome && describeOutcome(spotify.outcome)}</p>
                <div className="flex flex-wrap items-center gap-2">
                  <p className="mr-auto text-sm font-semibold">{t('batch.selected', { count: selected })}</p>
                  <button type="button" className="btn-primary grow sm:grow-0" data-focusable aria-disabled={!selected || spotify.queueing || undefined} onClick={() => selected && void spotify.queue()}>
                    <Icon name="Downloads" />
                    {t(spotify.queueing ? 'batch.queueing' : 'spotify.queue')}
                  </button>
                </div>
              </div>
            </>
          )}
        </div>
      </dialog>
      {/* Beside the dialog: inside, its closing would close this one as well. */}
      {spotify.downchart.pending && <DownchartPrompt onAnswer={spotify.downchart.answer} />}
    </>
  )
}
