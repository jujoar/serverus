import type { DoctorSong } from '../../api'
import Check from '../../components/Check'
import type { Doctor } from '../../hooks/useDoctor'
import { formatBytes, t } from '../../i18n'
import SelectionBar from './SelectionBar'
import ShowMore from './ShowMore'
import { Reasons } from './SongInfo'

interface Props {
  doctor: Doctor
  songs: DoctorSong[]
  onEdit: (song: DoctorSong) => void
}

export default function Broken({ doctor, songs, onEdit }: Props) {
  const { picked, pick, busy } = doctor
  if (!songs.length) return <p className="text-success">{t('doctor.noBroken')}</p>
  const all = songs.filter((s) => !s.protected).map((s) => s.path)
  const state = !picked.size ? false : all.every((path) => picked.has(path)) ? true : 'mixed'

  return (
    <>
      <SelectionBar count={picked.size} busy={busy} onClear={doctor.clear} onDelete={() => void doctor.askDelete([...picked])}>
        <Check className="min-h-12 px-2 text-sm font-semibold" selectAll checked={state} disabled={!all.length} label={t('doctor.selectAll')} onClick={() => pick(all, state !== true)}>
          {t('doctor.selectAll')}
        </Check>
      </SelectionBar>
      <ShowMore items={songs}>
        {(song) => {
          const on = picked.has(song.path)
          return (
            <li key={song.path} data-row tabIndex={-1} className={`card flex flex-wrap items-center gap-2 p-3 sm:flex-nowrap ${on ? 'border-danger' : ''}`}>
              <Check className="size-12" checked={on} disabled={song.protected} label={t('doctor.selectNamed', { name: song.path })} onClick={() => pick([song.path], !on)} />
              <div className="flex min-w-0 flex-1 flex-col items-start gap-1">
                <p className="max-w-full font-semibold break-words">{song.title}</p>
                <p className="max-w-full font-mono text-xs break-all text-muted">{song.path}</p>
                <div className="flex flex-wrap items-center gap-1">
                  <Reasons reasons={song.reasons} />
                  <span className="badge normal-case">{formatBytes(song.size)}</span>
                </div>
                {song.protected && <p className="text-sm text-warning">{t('doctor.protected')}</p>}
              </div>
              <div className="flex basis-full justify-end gap-2 sm:basis-auto">
                {song.song_id && song.format === 'folder' && song.reasons.includes('missing_metadata') && (
                  <button type="button" className="btn-secondary px-3 text-sm" data-focusable aria-label={t('edit.editNamed', { title: song.path })} onClick={() => onEdit(song)}>{t('edit.edit')}</button>
                )}
                {!song.protected && (
                  <button type="button" className="btn-secondary px-3 text-sm text-danger" data-focusable data-quick-delete aria-label={t('action.deleteNamed', { name: song.path })} disabled={busy} onClick={() => void doctor.askDelete([song.path])}>{t('action.delete')}</button>
                )}
              </div>
            </li>
          )
        }}
      </ShowMore>
    </>
  )
}
