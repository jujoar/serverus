import type { SetupForm } from '../../hooks/useSetupForm'
import FolderField from '../../views/FolderField'

export default function FolderStep({ form: { node } }: { form: SetupForm }) {
  return <FolderField label="Clone Hero songs folder" value={node.songsDir} onChange={node.setSongsDir} defaults={node.defaults} />
}
