import { useRef, useState } from 'react'
import type { DeleteMode, DoctorReport, DoctorSong } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import Icon from '../../components/Icon'
import Segmented from '../../components/Segmented'
import { useDoctor } from '../../hooks/useDoctor'
import { t } from '../../i18n'
import ConfirmDialog from '../ConfirmDialog'
import SongEditor from '../SongEditor'
import Broken from './Broken'
import Duplicates from './Duplicates'

// The server pauses this many deletions on the other devices.
const BULK = 5

/** What is about to happen, and what of it cannot be seen in the list. */
function warning(report: DoctorReport, paths: string[], mode: DeleteMode) {
  const gone = new Set(paths)
  const lost = report.duplicates.filter((g) => g.copies.every((c) => gone.has(c.path))).length
  return [
    t(mode === 'recycle' ? 'doctor.confirmRecycle' : 'doctor.confirmPermanent', { count: paths.length }),
    lost > 0 && t('doctor.confirmLost', { count: lost }),
    report.in_network && report.read_only && t('doctor.confirmReadOnly'),
    report.in_network && !report.read_only && paths.length >= BULK && t('doctor.confirmPeers'),
  ].filter(Boolean).join(' ')
}

export default function DoctorView() {
  const doctor = useDoctor()
  const { report, scanning, doomed, tab } = doctor
  const [editing, setEditing] = useState<DoctorSong>()
  // Scanned again once the editor is closed, not under it.
  const edited = useRef(false)

  return (
    <div className="flex flex-col gap-3">
      <p className="text-muted">{t('doctor.intro')}</p>
      <ErrorBanner message={doctor.error} onDismiss={doctor.dismissError} />
      {/* aria-disabled rather than disabled, which would drop the focus. */}
      <button type="button" className="btn-primary self-start" data-focusable aria-disabled={scanning || undefined} onClick={() => !scanning && void doctor.scan()}>
        <Icon name={report ? 'refresh' : 'Search'} />
        {t(scanning ? 'doctor.scanning' : report ? 'doctor.rescan' : 'doctor.scan')}
      </button>
      {scanning && <progress className="meter" aria-label={t('doctor.scanning')} />}
      {/* Always there: live regions that appear with their text may go unread. */}
      <p role="status" className={report ? 'eyebrow' : 'sr-only'}>{report && !scanning && t('doctor.checked', { count: report.checked })}</p>
      <p role="status" className={doctor.notice ? 'break-words text-success' : 'sr-only'}>{doctor.notice}</p>
      {report && (
        <>
          <Segmented label={t('doctor.results')} value={tab} onChange={doctor.chooseTab} options={[
            ['duplicates', t('doctor.duplicates', { groups: report.duplicates.length })],
            ['broken', t('doctor.broken', { songs: report.broken.length })],
          ] as const} />
          {tab === 'duplicates'
            ? <Duplicates doctor={doctor} groups={report.duplicates} onEdit={setEditing} />
            : <Broken doctor={doctor} songs={report.broken} onEdit={setEditing} />}
        </>
      )}
      {editing?.song_id && (
        <SongEditor songId={editing.song_id} title={editing.path} onSaved={() => (edited.current = true)}
          onClose={() => {
            setEditing(undefined)
            if (edited.current) void doctor.scan()
            edited.current = false
          }} />
      )}
      {doomed && report && (
        <ConfirmDialog title={t('doctor.confirmTitle', { count: doomed.paths.length })} message={warning(report, doomed.paths, doomed.mode)}
          busy={doctor.busy} onCancel={doctor.cancelDelete} onConfirm={() => void doctor.remove()} />
      )}
    </div>
  )
}
