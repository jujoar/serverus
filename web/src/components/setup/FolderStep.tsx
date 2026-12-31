import type { SetupForm } from '../../hooks/useSetupForm'
import { t } from '../../i18n'
import FolderField from '../../views/FolderField'

export default function FolderStep({ form: { node } }: { form: SetupForm }) {
  return <FolderField label={t('folder.label')} value={node.songsDir} onChange={node.setSongsDir} defaults={node.defaults} />
}
