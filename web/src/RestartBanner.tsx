import { t } from './i18n'

export default function RestartBanner() {
  return (
    <div role="status" className="rounded-lg border border-warning bg-surface p-3 text-warning">
      <strong>{t('app.restartTitle')}</strong> {t('app.restartBody')}
    </div>
  )
}
