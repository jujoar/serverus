import { useState } from 'react'
import { t, type Key } from '../../i18n'
import { canCopy, canShare, copy, download, share } from '../../scorecard/export'

export default function ExportButtons({ file }: { file?: File }) {
  // A key rather than text, so that it follows a language change.
  const [result, setResult] = useState<Key>()

  // act runs at once, within the click: browsers refuse a later share or copy.
  function run(act: (file: File) => Promise<void> | void, done?: Key) {
    if (!file) return
    setResult(undefined)
    const failed = (e: unknown) => {
      const name = e instanceof Error ? e.name : ''
      // AbortError: the share sheet was closed.
      if (name !== 'AbortError') setResult(name === 'NotAllowedError' ? 'scorecard.needsInput' : 'scorecard.exportFailed')
    }
    try {
      Promise.resolve(act(file)).then(() => setResult(done), failed)
    } catch (e) {
      failed(e)
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap gap-2">
        {/* aria-disabled rather than disabled, which would drop the focus. */}
        <button type="button" className="btn-primary flex-auto whitespace-nowrap" data-focusable data-download aria-disabled={!file || undefined} onClick={() => run(download, 'scorecard.downloaded')}>{t('scorecard.download')}</button>
        {canCopy() && (
          <button type="button" className="btn-secondary flex-auto whitespace-nowrap" data-focusable aria-disabled={!file || undefined} onClick={() => run(copy, 'scorecard.copied')}>{t('scorecard.copy')}</button>
        )}
        {canShare() && (
          <button type="button" className="btn-secondary flex-auto whitespace-nowrap" data-focusable aria-disabled={!file || undefined} onClick={() => run(share)}>{t('scorecard.share')}</button>
        )}
      </div>
      {!canCopy() && <p className="text-sm text-muted">{t('scorecard.copyUnavailable')}</p>}
      <p role="status" className={result ? 'text-sm' : 'sr-only'}>{result && t(result)}</p>
    </div>
  )
}
