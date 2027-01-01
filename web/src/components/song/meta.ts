import type { Song } from '../../api'
import { t } from '../../i18n'

/** A library song's line of details. The API sends the names without markup. */
export const songMeta = (song: Pick<Song, 'album' | 'year' | 'charter'>) =>
  [song.album, song.year, song.charter && t('song.chartedBy', { charter: song.charter })].filter(Boolean).join(' · ')
