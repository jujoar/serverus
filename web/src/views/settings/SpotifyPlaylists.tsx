import Switch from '../../components/Switch'
import { useSpotifyPlaylists } from '../../hooks/useStoredFlag'
import { t } from '../../i18n'

/** Whether this device's Search offers the Spotify playlist importer; admins only, as it is. */
export default function SpotifyPlaylists() {
  const [shown, show] = useSpotifyPlaylists()

  return (
    <div className="card flex flex-col gap-2" data-spotify-playlists>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('tabs.Search')}</h3>
        <span className="badge">{t('common.thisDevice')}</span>
      </div>
      <div className="-mx-2">
        <Switch checked={shown} hint={t('spotify.toggleHint')} onChange={show}>{t('spotify.toggle')}</Switch>
      </div>
    </div>
  )
}
