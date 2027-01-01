import { useState } from 'react'
import type { Setlist, SetlistTarget } from '../../api'
import { t } from '../../i18n'
import ConfirmDialog from '../ConfirmDialog'

interface Props {
  setlist: Setlist
  game: SetlistTarget
  busy: boolean
  onResolve: (action: 'import' | 'overwrite') => void
}

/** Why a setlist's file does not match it, and what can be done about it. */
export default function FileNotice({ setlist, game, busy, onResolve }: Props) {
  const [asking, setAsking] = useState<'import' | 'overwrite'>()
  const yarg = game === 'yarg'
  const file = yarg ? setlist.yarg_file : setlist.file
  if (!file || (file.state !== 'changed' && file.state !== 'unreadable' && file.state !== 'error')) return null
  const { state } = file

  return (
    <div className="notice flex flex-col gap-2" data-file-notice={game}>
      <p className="font-semibold text-warning">{t(yarg ? `setlists.yargState.${state}` : `setlists.state.${state}`)}</p>
      <p className="text-sm break-words">{t(yarg && state === 'unreadable' ? 'setlists.hint.unreadablePlaylist' : `setlists.hint.${state}`, { file: file.name })}</p>
      {state === 'changed' && setlist.writable && (
        <div className="flex flex-wrap gap-2">
          <button type="button" className="btn-secondary flex-1 px-3 text-sm" data-focusable aria-disabled={busy || undefined} onClick={() => !busy && setAsking('import')}>{t('setlists.importChanges')}</button>
          <button type="button" className="btn-secondary flex-1 px-3 text-sm" data-focusable aria-disabled={busy || undefined} onClick={() => !busy && setAsking('overwrite')}>{t('setlists.overwrite')}</button>
        </div>
      )}
      {asking && (
        <ConfirmDialog
          title={t(asking === 'import' ? 'setlists.importTitle' : 'setlists.overwriteTitle')}
          message={t(asking === 'import' ? 'setlists.importMessage' : yarg ? 'setlists.yargOverwriteMessage' : 'setlists.overwriteMessage', { name: setlist.name })}
          confirmLabel={t(asking === 'import' ? 'setlists.importChanges' : 'setlists.overwrite')}
          tone="primary" busy={busy}
          onCancel={() => setAsking(undefined)}
          onConfirm={() => { onResolve(asking); setAsking(undefined) }}
        />
      )}
    </div>
  )
}
