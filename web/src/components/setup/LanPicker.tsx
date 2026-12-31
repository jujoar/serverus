import { useLanNodes } from '../../hooks/useNodeSetup'
import { t } from '../../i18n'

export default function LanPicker({ address, onPick }: { address: string; onPick: (url: string) => void }) {
  const { nodes: found, refresh } = useLanNodes()
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center gap-2">
        <p className="mr-auto">{t('lan.title')}</p>
        <button type="button" className="btn-secondary" data-focusable onClick={refresh}>{t('action.refresh')}</button>
      </div>
      {!found?.length && <p className="text-sm text-muted">{t('lan.searching')}</p>}
      {found?.map((n) => (
        <button key={n.node_id} type="button" data-focusable className="btn-toggle" aria-pressed={address === n.url} onClick={() => onPick(n.url)}>
          <strong className="block">{n.network_name}</strong>
          <span className="block text-sm font-normal break-all text-muted">{n.node_name} · {n.url}</span>
        </button>
      ))}
    </div>
  )
}
