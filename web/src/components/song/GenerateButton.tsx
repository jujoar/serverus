import { useState } from 'react'
import type { Song } from '../../api'
import { generate, useGenerator } from '../../hooks/generate'
import { t } from '../../i18n'
import Icon from '../Icon'
import DownchartDialog from './DownchartDialog'

/**
 * For admins: there only while the song lacks difficulties that can be
 * generated. Nothing otherwise, not even a disabled button.
 */
export default function GenerateButton({ song }: { song: Song }) {
  const { running, queued } = useGenerator()
  const [asking, setAsking] = useState(false)
  if (!song.needs_downchart) return null

  const busy = running.has(song.id)
  const waiting = queued.has(song.id)
  const idle = !busy && !waiting
  const label = t(busy ? 'downchart.generating' : waiting ? 'downloads.queued' : 'library.generate')

  return (
    <>
      {/* aria-disabled rather than disabled, which would drop the focus. */}
      <button type="button" className="btn-secondary px-3 text-sm max-sm:flex-1" data-focusable data-generate aria-label={idle ? t('library.generateFor', { title: song.title }) : `${song.title}: ${label}`} aria-disabled={!idle || undefined} aria-busy={busy || undefined} onClick={() => idle && setAsking(true)}>
        {busy && <Icon name="refresh" className="size-4 animate-spin" />}
        {label}
      </button>
      <span role="status" className="sr-only">{busy ? `${song.title}: ${label}` : ''}</span>
      {asking && <DownchartDialog song={song} onClose={() => setAsking(false)} onGenerate={(hash) => void generate(song, hash)} />}
    </>
  )
}
