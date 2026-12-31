import { useRef, useState } from 'react'
import { useModal } from '../hooks/useModal'
import { t } from '../i18n'
import ModalHeader from './ModalHeader'

export default function DownchartPrompt({ onAnswer }: { onAnswer: (choice: boolean | null, remember?: boolean) => void }) {
  const primary = useRef<HTMLButtonElement>(null)
  const [remember, setRemember] = useState(false)
  const ref = useModal(primary)

  return (
    <dialog ref={ref} aria-modal="true" onClose={() => onAnswer(null)} aria-labelledby="prompt-title" className="modal">
      <div className="flex flex-col gap-3">
        <ModalHeader id="prompt-title" title={t('downchart.missing')} onClose={() => ref.current?.close()} />
        <p>{t('downchart.question')}</p>
        <p className="text-sm text-muted">{t('downchart.scope')}</p>
        <label className="flex min-h-12 items-center gap-3 rounded-md border border-line px-3 text-sm">
          <input type="checkbox" data-focusable className="size-5 accent-accent" checked={remember} onChange={(e) => setRemember(e.target.checked)} />
          {t('downchart.remember')}
        </label>
        <button ref={primary} type="button" data-focusable className="btn-primary" onClick={() => onAnswer(true, remember)}>{t('downchart.downloadGenerate')}</button>
        <button type="button" data-focusable className="btn-secondary" onClick={() => onAnswer(false, remember)}>{t('downchart.downloadOnly')}</button>
        <button type="button" data-focusable className="btn-ghost" onClick={() => ref.current?.close()}>{t('action.cancel')}</button>
      </div>
    </dialog>
  )
}
