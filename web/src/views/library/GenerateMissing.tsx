import { useState } from 'react'
import { api, errorText } from '../../api'
import { generateAll, useGenerator } from '../../hooks/generate'
import { t } from '../../i18n'
import ConfirmDialog from '../ConfirmDialog'

/** Generates every song the "Missing difficulties" list holds, once confirmed. */
export default function GenerateMissing({ query, count, onError }: { query: string; count: number; onError: (message: string) => void }) {
  const { batch } = useGenerator()
  const [asking, setAsking] = useState(false)
  const [busy, setBusy] = useState(false)
  if (batch && !batch.finished) return null

  async function start() {
    setBusy(true)
    try {
      void generateAll((await api.missingDifficulties(query)).songs)
    } catch (e) {
      onError(errorText(e))
    }
    setBusy(false)
    setAsking(false)
  }

  return (
    <>
      <button type="button" className="btn-primary" data-focusable data-generate-all onClick={() => setAsking(true)}>{t('generate.all')}</button>
      {asking && (
        <ConfirmDialog title={t('generate.allTitle')} message={t('generate.allMessage', { count })} confirmLabel={t('downchart.generate')} tone="primary" busy={busy} onCancel={() => setAsking(false)} onConfirm={() => void start()} />
      )}
    </>
  )
}
