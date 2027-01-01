import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { api, type SetlistItem } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import Icon from '../../components/Icon'
import GeneratorStatus from '../../components/song/GeneratorStatus'
import { useEscape } from '../../hooks/useEscape'
import { useSetlist } from '../../hooks/useSetlists'
import { t } from '../../i18n'
import ConfirmDialog from '../ConfirmDialog'
import FileNotice from './FileNotice'
import GameNotice from './GameNotice'
import NameDialog from './NameDialog'
import SetlistSongRow, { itemTitle } from './SetlistSongRow'

// A song may be in a setlist twice, so its place among the same ones counts too.
function keys(items: SetlistItem[]) {
  const seen = new Map<string, number>()
  return items.map((item) => {
    const hash = item.song_md5 || item.song_sha1 || ''
    const nth = seen.get(hash) ?? 0
    seen.set(hash, nth + 1)
    return `${hash}-${nth}`
  })
}

interface Props {
  id: string
  onBack: () => void
  /** The setlist is to be deleted; the list does it. */
  onDelete: (name: string) => void
}

export default function SetlistPage({ id, onBack, onDelete }: Props) {
  const { data, error, busy, change, dismiss } = useSetlist(id)
  const [renaming, setRenaming] = useState(false)
  const [removing, setRemoving] = useState<number>()
  const [moved, setMoved] = useState<{ text: () => string }>()
  // The button to keep the focus on once its row has moved.
  const follow = useRef<{ item: string; action: string }>(undefined)
  const root = useRef<HTMLElement>(null)
  const back = useRef<HTMLButtonElement>(null)
  // Not while Settings covers this.
  useEscape(() => root.current?.checkVisibility() && onBack())
  useEffect(() => back.current?.focus({ preventScroll: true }), [])

  const ids = data ? keys(data.items) : []

  useLayoutEffect(() => {
    const target = follow.current
    if (!target) return
    follow.current = undefined
    const button = root.current?.querySelector<HTMLElement>(`[data-item="${target.item}"] [data-action="${target.action}"]`)
    button?.focus()
    button?.scrollIntoView({ block: 'nearest' })
  }, [data])

  const save = (items: SetlistItem[]) => change(() => api.setSetlistItems(id, data!.updated_at, items))

  function move(at: number, by: -1 | 1) {
    const items = [...data!.items]
    const [item] = items.splice(at, 1)
    items.splice(at + by, 0, item)
    follow.current = { item: keys(items)[at + by], action: by < 0 ? 'up' : 'down' }
    const total = items.length
    setMoved({ text: () => t('setlists.moved', { title: itemTitle(item), position: at + by + 1, count: total }) })
    void save(items)
  }

  const speed = (at: number, speed_pct: number) => void save(data!.items.map((item, i) => (i === at ? { ...item, speed_pct } : item)))

  return (
    <section ref={root} className="flex flex-col gap-3" aria-labelledby="setlist-title">
      <div className="flex flex-wrap items-center gap-2">
        {/* data-back is what the gamepad's B button clicks */}
        <button ref={back} type="button" className="btn-secondary min-h-11 gap-1 pr-4 pl-2" data-focusable data-back onClick={onBack}>
          <Icon name="back" /> {t('action.back')}
        </button>
        <h2 id="setlist-title" className="min-w-0 flex-1 basis-40 text-xl font-bold break-words">{data?.name}</h2>
        {data?.writable && (
          <div className="ml-auto flex gap-2">
            <button type="button" className="btn-secondary min-h-11 px-3 text-sm" data-focusable aria-label={t('setlists.renameNamed', { name: data.name })} onClick={() => setRenaming(true)}>{t('setlists.rename')}</button>
            <button type="button" className="btn-secondary min-h-11 px-3 text-sm text-danger" data-focusable aria-label={t('action.deleteNamed', { name: data.name })} onClick={() => onDelete(data.name)}>{t('action.delete')}</button>
          </div>
        )}
      </div>
      <ErrorBanner message={error} onDismiss={dismiss} />
      {data?.game_running && <GameNotice />}
      {data?.yarg_running && <GameNotice game="yarg" />}
      {data && (['clone-hero', 'yarg'] as const).map((game) => (
        <FileNotice key={game} setlist={data} game={game} busy={busy} onResolve={(action) => void change(() => api.resolveSetlistFile(id, action, game))} />
      ))}
      <GeneratorStatus />
      {!data && !error && <p>{t('common.loading')}</p>}
      {data && <p className="eyebrow">{t('setlists.count', { count: data.items.length })}</p>}
      {/* Always there: a live region that appears with its text may go unread. */}
      <p role="status" className="sr-only">{moved?.text()}</p>
      <p role="status" className={data?.pending ? 'text-sm text-muted' : 'sr-only'}>
        {data?.pending ? t('setlists.pending', { count: data.pending }) : ''}
      </p>
      {data?.items.length === 0 && <p className="card text-muted">{t(data.writable ? 'setlists.noSongsHint' : 'setlists.noSongs')}</p>}
      {data && data.items.length > 0 && (
        <ol className="flex flex-col gap-2" aria-label={t('setlists.songs', { name: data.name })}>
          {data.items.map((item, i) => (
            <SetlistSongRow
              key={ids[i]} id={ids[i]} item={item} position={i + 1} count={data.items.length} matching={data.pending > 0} busy={busy}
              edit={data.writable ? { onMove: (by) => move(i, by), onSpeed: (value) => speed(i, value), onRemove: () => setRemoving(i) } : undefined}
            />
          ))}
        </ol>
      )}
      {renaming && data && (
        <NameDialog
          title={t('setlists.renameTitle')} initial={data.name} confirmLabel={t('action.save')} onClose={() => setRenaming(false)}
          onSave={async (name) => {
            const next = await api.renameSetlist(id, name)
            await change(async () => next)
          }}
        />
      )}
      {removing !== undefined && data?.items[removing] && (
        <ConfirmDialog
          title={t('setlists.removeTitle')} message={t('setlists.removeMessage', { title: itemTitle(data.items[removing]), name: data.name })}
          confirmLabel={t('action.remove')} busy={busy} onCancel={() => setRemoving(undefined)}
          onConfirm={() => { void save(data.items.filter((_, i) => i !== removing)); setRemoving(undefined) }}
        />
      )}
    </section>
  )
}
