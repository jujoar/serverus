import { useEffect, useState } from 'react'
import QRCode from 'qrcode'
import type { AccessUrls } from '../api'
import { useAccessUrls } from '../hooks/useAccessUrls'
import { useModal } from '../hooks/useModal'
import { t } from '../i18n'
import CopyButton from './CopyButton'
import ErrorBanner from './ErrorBanner'
import ModalHeader from './ModalHeader'

// One option per URL, the easiest one to use first.
function options(urls: AccessUrls) {
  const named = (label: string, list: (string | undefined)[]) => list.flatMap((url) => (url ? [{ label, url }] : []))
  return [
    ...named('Wi-Fi', [urls.mdns_url]),
    ...named(t('common.thisDevice'), [urls.node_mdns_url]),
    ...named('LAN IP', urls.lan_urls),
    ...named('VPN / Meshnet', urls.vpn_urls),
  ]
}

const HOME_SCREEN = [['iPhone', 'connect.iphoneSteps'], ['Android', 'connect.androidSteps']] as const

function QrCode({ url }: { url: string }) {
  const [src, setSrc] = useState('')
  useEffect(() => {
    let current = true
    // Black on white with a 4-module quiet zone, whatever the theme: cameras need it.
    QRCode.toDataURL(url, { width: 512, margin: 4, color: { dark: '#000000', light: '#ffffff' } }).then(
      (data) => current && setSrc(data),
      () => current && setSrc(''),
    )
    return () => {
      current = false
    }
  }, [url])
  // Sized by the screen height too, and reserved while the image is drawn.
  return (
    <div className="connect-qr mx-auto aspect-square w-[min(15rem,100%,34dvh)] min-w-40 rounded-[10px] bg-white p-1 ring-1 ring-line-strong">
      {src && <img src={src} alt={t('connect.qrAlt', { url })} className="size-full" />}
    </div>
  )
}

export default function ConnectModal({ onClose }: { onClose: () => void }) {
  const ref = useModal()
  const { data, error, refresh } = useAccessUrls()
  const [picked, setPicked] = useState('')

  const list = data ? options(data) : []
  const url = list.find((o) => o.url === picked)?.url ?? list[0]?.url

  return (
    <dialog ref={ref} id="connect-dialog" aria-modal="true" onClose={onClose} aria-labelledby="connect-title" className="modal connect-modal">
      <div className="flex flex-col gap-3">
        <ModalHeader id="connect-title" title={t('connect.title')} onClose={() => ref.current?.close()} />
        <ErrorBanner message={error} onRetry={refresh} />
        {!data && !error && <p className="text-muted">{t('connect.looking')}</p>}
        {data && !url && <p className="text-muted">{t('connect.noAddress')}</p>}
        {url && (
          <div className="connect-body grid gap-3">
            <QrCode url={url} />
            <div className="segmented grid-cols-2" role="group" aria-label={t('connect.address')}>
              {list.map((o) => (
                <button key={o.url} type="button" data-focusable className="seg" aria-pressed={o.url === url} onClick={() => setPicked(o.url)}>
                  <span className="block">{o.label}</span>
                  <span className="block truncate font-mono text-xs font-normal">{new URL(o.url).hostname}</span>
                </button>
              ))}
            </div>
            <div className="flex items-center gap-2">
              <p className="lcd min-w-0 flex-1 text-xs break-all sm:text-sm">{url}</p>
              <CopyButton key={url} text={url} />
            </div>
            <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
              {HOME_SCREEN.map(([phone, steps]) => (
                <div key={phone} className="contents">
                  <dt className="font-semibold">{phone}</dt>
                  <dd className="text-muted">{t(steps)}</dd>
                </div>
              ))}
            </dl>
          </div>
        )}
      </div>
    </dialog>
  )
}
