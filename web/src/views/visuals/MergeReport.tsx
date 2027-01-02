import type { MergePreview } from '../../api'
import Switch from '../../components/Switch'
import { formatBytes, formatNumber, t } from '../../i18n'

interface Props {
  preview: MergePreview
  overwrite: boolean
  onOverwrite: (next: boolean) => void
}

/** What a merge would do: the counts, and which songs get a video. */
export default function MergeReport({ preview, overwrite, onOverwrite }: Props) {
  const counts = [
    [t('merge.matched'), formatNumber(preview.matched)],
    [t('merge.withVideo'), formatNumber(preview.with_video)],
    [t('merge.unmatched'), formatNumber(preview.unmatched)],
    [t('merge.size'), formatBytes(overwrite ? preview.bytes_all : preview.bytes)],
  ]
  const more = preview.matched - preview.matches.length

  return (
    <div className="flex flex-col gap-2" data-merge-report>
      <p className="font-semibold break-all">{preview.name}</p>
      <dl className="grid grid-cols-[minmax(0,1fr)_auto] gap-x-3 gap-y-1 text-sm">
        {counts.map(([label, value]) => (
          <div key={label} className="contents">
            <dt className="text-muted">{label}</dt>
            <dd className="text-right font-mono tabular-nums">{value}</dd>
          </div>
        ))}
      </dl>
      {preview.with_video > 0 && <Switch checked={overwrite} onChange={onOverwrite} hint={t('merge.overwriteHint')}>{t('merge.overwrite')}</Switch>}
      {!preview.matched && <p className="notice text-sm">{t('merge.none')}</p>}
      {preview.matches.length > 0 && (
        <>
          <h3 className="eyebrow">{t('merge.matches')}</h3>
          <ul className="flex flex-col gap-1">
            {preview.matches.map((m) => (
              // A stop for the D-pad, to scroll to a song further down.
              <li key={m.song_id} data-row tabIndex={-1} className="flex items-center gap-2 rounded-md border border-line bg-page px-2 py-1 text-sm">
                <span className="min-w-0 flex-1 break-words">
                  <span className="font-semibold">{m.title}</span> <span className="text-muted">{m.artist}</span>
                </span>
                {m.has_video && <span className="badge shrink-0">{t('merge.hasVideo')}</span>}
              </li>
            ))}
          </ul>
          {more > 0 && <p className="text-sm text-muted">{t('merge.more', { count: more })}</p>}
        </>
      )}
      {preview.unmatched_folders.length > 0 && (
        <>
          <h3 className="eyebrow">{t('merge.unmatched')}</h3>
          <ul className="flex flex-col gap-1">
            {preview.unmatched_folders.map((folder, i) => (
              <li key={i} data-row tabIndex={-1} className="rounded-md px-2 text-sm break-all text-muted">{folder}</li>
            ))}
          </ul>
          {preview.unmatched > preview.unmatched_folders.length && (
            <p className="text-sm text-muted">{t('merge.more', { count: preview.unmatched - preview.unmatched_folders.length })}</p>
          )}
        </>
      )}
    </div>
  )
}
