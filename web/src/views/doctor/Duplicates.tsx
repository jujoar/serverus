import type { DoctorSong, DuplicateGroup } from '../../api'
import Check from '../../components/Check'
import type { Doctor } from '../../hooks/useDoctor'
import { t } from '../../i18n'
import SelectionBar from './SelectionBar'
import ShowMore from './ShowMore'
import SongInfo, { Reasons } from './SongInfo'

interface Props {
  doctor: Doctor
  groups: DuplicateGroup[]
  onEdit: (song: DoctorSong) => void
}

export default function Duplicates({ doctor, groups, onEdit }: Props) {
  const { picked, pick, busy } = doctor
  if (!groups.length) return <p className="text-success">{t('doctor.noDuplicates')}</p>
  const extras = groups.flatMap((g) => g.copies.filter((c) => !c.recommended && !c.protected).map((c) => c.path))

  return (
    <>
      <SelectionBar count={picked.size} busy={busy} onClear={doctor.clear} onDelete={() => void doctor.askDelete([...picked])}>
        <button type="button" className="btn-secondary px-3 text-sm" data-focusable onClick={() => { doctor.clear(); pick(extras, true) }}>{t('doctor.selectExtras')}</button>
      </SelectionBar>
      <ShowMore items={groups}>
        {(group, i) => {
          const same = (c: DoctorSong) => !!c.notes_id && group.copies.filter((o) => o.notes_id === c.notes_id).length > 1
          return (
            <li key={group.copies[0].path} className="flex flex-col gap-2 border-t border-line pt-3">
              <div className="flex flex-wrap items-center gap-2">
                <h3 id={`group-${i}`} className="mr-auto min-w-0 font-bold break-words">
                  {group.copies[0].title}
                  {group.copies[0].artist && <span className="font-normal text-muted"> — {group.copies[0].artist}</span>}
                </h3>
                {group.reasons.map((r) => <span key={r} className="badge border-info/60 text-info normal-case">{t(`doctor.${r}`)}</span>)}
              </div>
              {!group.reasons.includes('same_notes') && <p className="text-sm text-muted">{t('doctor.sameNameHint')}</p>}
              {group.copies.every((c) => picked.has(c.path)) && <p className="notice text-sm text-warning">{t('doctor.allPicked')}</p>}
              <ul aria-labelledby={`group-${i}`} className="grid gap-2 sm:grid-cols-2">
                {group.copies.map((copy) => (
                  <Copy key={copy.path} doctor={doctor} copy={copy} identical={same(copy)} onEdit={onEdit} />
                ))}
              </ul>
            </li>
          )
        }}
      </ShowMore>
    </>
  )
}

function Copy({ doctor, copy, identical, onEdit }: { doctor: Doctor; copy: DoctorSong; identical: boolean; onEdit: (song: DoctorSong) => void }) {
  const on = doctor.picked.has(copy.path)
  return (
    <li data-row tabIndex={-1} className={`card flex min-w-0 flex-col gap-2 p-3 ${on ? 'border-danger' : copy.recommended ? 'border-success/60' : ''}`}>
      <div className="flex flex-wrap gap-1">
        {copy.recommended && <span className="badge border-success/60 text-success normal-case">{t('doctor.recommended')}</span>}
        {identical && <span className="badge border-info/60 text-info normal-case">{t('doctor.same_notes')}</span>}
        <span className="badge">{copy.format === 'folder' ? t('song.folder') : '.sng'}</span>
        <Reasons reasons={copy.reasons} />
      </div>
      <p className="font-mono text-xs break-all">{copy.path}</p>
      <SongInfo song={copy} />
      {copy.protected && <p className="text-sm text-warning">{t('doctor.protected')}</p>}
      <div className="mt-auto flex flex-wrap items-center gap-2">
        <Check className="mr-auto min-h-12 pr-2 text-sm font-semibold" checked={on} disabled={copy.protected} label={t('doctor.selectNamed', { name: copy.path })} onClick={() => doctor.pick([copy.path], !on)}>
          {t('doctor.select')}
        </Check>
        {copy.song_id && copy.format === 'folder' && (
          <button type="button" className="btn-secondary px-3 text-sm" data-focusable aria-label={t('edit.editNamed', { title: copy.path })} onClick={() => onEdit(copy)}>{t('edit.edit')}</button>
        )}
        {!copy.protected && (
          <button type="button" className="btn-secondary px-3 text-sm text-danger" data-focusable data-quick-delete aria-label={t('action.deleteNamed', { name: copy.path })} disabled={doctor.busy} onClick={() => void doctor.askDelete([copy.path])}>{t('action.delete')}</button>
        )}
      </div>
    </li>
  )
}
