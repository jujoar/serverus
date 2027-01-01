import { codeText } from '../../api'
import CopyButton from '../../components/CopyButton'
import ErrorBanner from '../../components/ErrorBanner'
import ReleaseNotes from '../../components/ReleaseNotes'
import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import type { Updates as UpdateState } from '../../hooks/useUpdate'
import { formatDate, formatDay, formatNumber, t } from '../../i18n'

const percent = (value: number) => formatNumber(value / 100, { style: 'percent' })
const failure = (code: string) => codeText(code) ?? t('code.update_failed')

/** Checking for and installing new releases; admins only. */
export default function Updates({ updates }: { updates: UpdateState }) {
  const { status, applying, busy, error, loadError, notInstalled } = updates
  if (!status) return <ErrorBanner message={loadError} />
  const { latest, available, state, progress } = status
  const idle = !busy && !applying

  return (
    <div className="card flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('update.title')}</h3>
        <span className="badge">{t(status.installed ? 'update.installedCopy' : 'update.portableCopy')}</span>
      </div>

      <p role="status" className={`font-semibold ${available ? 'text-accent' : ''}`}>
        {available && latest
          ? t('update.available', { version: latest.version })
          : status.checked_at
            ? t('update.upToDate')
            : t('update.notChecked')}
      </p>
      {status.checked_at && <p className="text-xs text-muted">{t('update.lastChecked', { time: formatDate(status.checked_at) })}</p>}
      {status.check_error && <p role="alert" className="notice text-sm">{failure(status.check_error)}</p>}

      {/* aria-disabled rather than disabled, which would drop the focus. */}
      <button type="button" className="btn-secondary self-start" data-focusable aria-disabled={!idle || undefined} onClick={() => idle && updates.check()}>
        {t('update.check')}
      </button>

      <div className="flex flex-col gap-1.5">
        <p className="text-sm font-semibold">{t('update.auto')}</p>
        <div onKeyDown={arrowKeys}>
          <Segmented label={t('update.auto')} options={[['on', t('update.on')], ['off', t('update.off')]]} value={status.auto_check ? 'on' : 'off'} onChange={(v) => updates.setAutoCheck(v === 'on')} />
        </div>
        <p className="text-sm text-muted">{t('update.autoHint')}</p>
      </div>

      {available && latest && (
        <section className="flex min-w-0 flex-col gap-3 border-t border-line pt-3" aria-labelledby="whats-new">
          {status.supported ? (
            <>
              <p className="text-sm text-muted">{t(status.installed ? 'update.installHintInstalled' : 'update.installHintPortable')}</p>
              <button type="button" className="btn-primary self-start" data-focusable aria-disabled={!idle || undefined} onClick={() => idle && updates.install()}>
                {t('update.install')}
              </button>
            </>
          ) : (
            <p className="notice text-sm">{t('code.update_unsupported')}</p>
          )}
          {applying && (
            <div className="flex flex-col gap-1.5">
              <p role="status" className="text-sm font-semibold">{t(`update.state.${state as 'downloading' | 'installing' | 'restarting'}`)}</p>
              <progress className="meter" aria-label={t('update.progress')} max={100} value={state === 'downloading' ? progress : undefined} />
              {state === 'downloading' && <p className="font-mono text-xs text-muted">{percent(progress)}</p>}
            </div>
          )}
          {state === 'failed' && status.error && <p role="alert" className="notice text-sm">{failure(status.error)}</p>}
          {notInstalled && <p role="alert" className="notice text-sm">{t('code.update_installer')}</p>}
          <h4 id="whats-new" className="eyebrow">{t('update.whatsNew')}</h4>
          {latest.published_at && <p className="text-xs text-muted">{t('update.published', { date: formatDay(latest.published_at) })}</p>}
          <ReleaseNotes notes={latest.notes} />
          {latest.url && (
            <div className="flex flex-wrap items-center gap-2">
              <p className="basis-full text-sm font-semibold">{t('update.viewRelease')}</p>
              <p className="min-w-0 flex-1 basis-56 font-mono text-xs break-all text-muted select-all">{latest.url}</p>
              <CopyButton key={latest.url} text={latest.url} label="link.copy" name={t('link.copyRelease')} address />
            </div>
          )}
        </section>
      )}
      <ErrorBanner message={error} onDismiss={updates.dismiss} />
    </div>
  )
}
