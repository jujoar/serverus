import { useEffect, useRef, useState } from 'react'
import QRCode from 'qrcode'
import type { AccessUrls } from '../api'
import { useAccessUrls } from '../hooks/useAccessUrls'
import CopyButton from './CopyButton'
import ErrorBanner from './ErrorBanner'

// One pill per URL, the easiest one to use first.
function options(urls: AccessUrls) {
  const named = (label: string, url?: string) => (url ? [{ label, url }] : [])
  const listed = (label: string, list: string[]) =>
    list.map((url) => ({ label: list.length > 1 ? `${label} ${new URL(url).hostname}` : label, url }))
  return [
    ...named('Wi-Fi (serverus.local)', urls.mdns_url),
    ...named('This device (.local)', urls.node_mdns_url),
    ...listed('LAN IP', urls.lan_urls),
    ...listed('VPN / Meshnet', urls.vpn_urls),
  ]
}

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
  if (!src) return null
  return <img src={src} alt={`QR code for ${url}`} className="mx-auto w-full max-w-64 rounded-lg bg-white" />
}

export default function ConnectModal({ onClose }: { onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null)
  const { data, error, refresh } = useAccessUrls()
  const [picked, setPicked] = useState('')
  // showModal gives the focus trap, Escape and backdrop natively.
  useEffect(() => ref.current?.showModal(), [])

  const list = data ? options(data) : []
  const url = list.find((o) => o.url === picked)?.url ?? list[0]?.url

  return (
    <dialog ref={ref} onClose={onClose} aria-labelledby="connect-title" className="card m-auto max-h-[90dvh] w-[min(24rem,94vw)] overflow-y-auto text-fg backdrop:bg-page/80">
      <div className="flex flex-col gap-3">
        <h2 id="connect-title" className="text-lg font-semibold">Open on your phone</h2>
        <ErrorBanner message={error} onRetry={refresh} />
        {!data && !error && <p className="text-muted">Looking for addresses…</p>}
        {data && !url && <p className="text-muted">No network address found. Connect this device to Wi-Fi or a VPN and try again.</p>}
        {url && (
          <>
            <div className="flex flex-wrap gap-2">
              {list.map((o) => (
                <button key={o.url} type="button" data-focusable className="btn-toggle py-1 text-sm" aria-pressed={o.url === url} onClick={() => setPicked(o.url)}>
                  {o.label}
                </button>
              ))}
            </div>
            <QrCode url={url} />
            <p className="text-center break-all">{url}</p>
            <CopyButton key={url} text={url} label="Copy URL" />
            <p className="text-sm text-muted">To add it to your home screen: iPhone, Share → Add to Home Screen; Android, ⋮ → Add to Home screen.</p>
          </>
        )}
        <button type="button" data-focusable className="btn-secondary" autoFocus onClick={() => ref.current?.close()}>Close</button>
      </div>
    </dialog>
  )
}
