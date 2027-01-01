import type { SetlistFile, SetlistTarget } from '../../api'
import { t } from '../../i18n'

/** How a setlist stands in one game. */
export default function FileBadge({ file, game }: { file: SetlistFile; game: SetlistTarget }) {
  const tone = file.state === 'synced' ? 'text-success' : file.state === 'pending' ? '' : 'border-warning/50 text-warning'
  return (
    <span className={`badge ${tone}`} data-target={game}>
      {t(game === 'yarg' ? `setlists.yargState.${file.state}` : `setlists.state.${file.state}`)}
    </span>
  )
}
