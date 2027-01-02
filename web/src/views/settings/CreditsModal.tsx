import ModalHeader from '../../components/ModalHeader'
import { useModal } from '../../hooks/useModal'
import { t, type Key } from '../../i18n'
import { REFERENCES, STACK, TOOLS, type Credit } from './credits'
import LicenseTexts from './LicenseTexts'

// A license is shown as it is written, unless it is a phrase to translate.
const license = (value: string) => (value.startsWith('credits.') ? t(value as Key) : value)

// Rows take focus so that the D-pad can walk, and so scroll, a list with no
// controls in it. Nothing here is a link: the app never sends anyone away.
function Section({ id, title, intro, items }: { id: string; title: Key; intro?: Key; items: Credit[] }) {
  return (
    <section className="flex flex-col gap-2" aria-labelledby={id}>
      <h3 id={id} className="eyebrow">{t(title)}</h3>
      {intro && <p className="text-sm text-muted">{t(intro)}</p>}
      <ul className="flex flex-col gap-2" aria-labelledby={id}>
        {items.map((item) => (
          <li key={item.name} data-row tabIndex={-1} className="rounded-md border border-line bg-page p-3 break-words">
            <p className="flex flex-wrap items-center gap-2">
              <span className="min-w-0 font-semibold">{item.name}</span>
              <span className="badge">
                <span className="sr-only">{t('credits.license')} </span>
                {license(item.license)}
              </span>
            </p>
            <p className="mt-1 text-sm">{t(item.note)}</p>
            <p className="mt-1 font-mono text-xs break-all text-muted">{item.source}</p>
          </li>
        ))}
      </ul>
    </section>
  )
}

export default function CreditsModal({ onClose }: { onClose: () => void }) {
  const ref = useModal()

  return (
    <dialog ref={ref} aria-modal="true" aria-labelledby="credits-title" onClose={onClose} className="modal credits-modal">
      <div className="flex flex-col gap-4">
        {/* Stays in reach however far the list is scrolled, except with a gamepad. */}
        <div className="credits-head sticky -top-4 z-10 -mx-4 -mt-4 -mb-2 border-b border-line bg-surface px-4 pt-4 pb-2">
          <ModalHeader id="credits-title" title={t('credits.title')} onClose={() => ref.current?.close()} />
        </div>
        <Section id="credits-stack" title="credits.stack" items={STACK} />
        <Section id="credits-tools" title="credits.tools" intro="credits.toolsIntro" items={TOOLS} />
        <Section id="credits-references" title="credits.references" intro="credits.referencesIntro" items={REFERENCES} />
        <section className="flex flex-col gap-2" aria-labelledby="credits-independence">
          <h3 id="credits-independence" className="eyebrow">{t('credits.independence')}</h3>
          <div data-row tabIndex={-1} className="flex flex-col gap-2 rounded-md border border-line bg-page p-3 text-sm">
            <p>{t('credits.independent')}</p>
            <p>{t('credits.notAffiliated')}</p>
            <p className="text-muted">{t('credits.community')}</p>
          </div>
        </section>
        <LicenseTexts />
      </div>
    </dialog>
  )
}
