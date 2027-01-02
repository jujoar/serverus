import Switch from '../../components/Switch'
import { useMediaSync } from '../../hooks/useMediaSync'
import { t } from '../../i18n'

const OPTIONS = [
  ['sync_visuals_images', 'images'],
  ['sync_visuals_videos', 'videos'],
  ['sync_song_videos', 'songVideos'],
] as const

/** What this node copies from its peers beyond charts; admins only. */
export default function MediaSyncCard() {
  const { settings, choose, error, saved } = useMediaSync()

  return (
    <div className="card flex flex-col gap-3" data-media-sync>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('mediaSync.title')}</h3>
        <span className="badge">{t('common.thisNode')}</span>
      </div>
      <p className="text-sm text-muted">{t('mediaSync.intro')}</p>
      {settings && (
        <div className="-mx-2 flex flex-col gap-1">
          {OPTIONS.map(([field, name]) => (
            <Switch key={field} checked={settings[field]} hint={t(`mediaSync.${name}Hint`)} onChange={(on) => void choose({ [field]: on })}>
              {t(`mediaSync.${name}`)}
            </Switch>
          ))}
        </div>
      )}
      {error && <p role="alert" className="notice text-sm">{error}</p>}
      <p role="status" className="sr-only">{saved && t('mediaSync.saved')}</p>
    </div>
  )
}
