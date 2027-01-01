import { useId, useState, type ReactNode } from 'react'
import Icon from '../../components/Icon'
import { useNotices, type Block, type Notice } from '../../hooks/useNotices'
import { t } from '../../i18n'

// A button that shows and hides what is under it.
function Disclosure({ className, label, children }: { className: string; label: ReactNode; children: ReactNode }) {
  const [open, setOpen] = useState(false)
  const id = useId()
  return (
    <>
      <button type="button" className={`${className} min-h-11 justify-between gap-2 text-left`} data-focusable aria-expanded={open} aria-controls={open ? id : undefined} onClick={() => setOpen(!open)}>
        <span className="min-w-0 break-words">{label}</span>
        <Icon name="chevron" className={`size-4 shrink-0 transition-transform ${open ? 'rotate-180' : ''}`} />
      </button>
      {open && <div id={id}>{children}</div>}
    </>
  )
}

// Rows take focus so that the D-pad can walk, and so scroll, the text.
function Text({ blocks }: { blocks: Block[] }) {
  return (
    <div lang="en" className="font-mono text-xs">
      {blocks.map((block, i) => (
        <p key={i} data-row tabIndex={-1} className={`rounded-sm px-1 whitespace-pre-wrap [overflow-wrap:anywhere] ${block.start && i ? 'mt-3' : ''}`}>
          {block.text}
        </p>
      ))}
    </div>
  )
}

function Notices() {
  const { data, error, retry } = useNotices()
  if (error) {
    return (
      <div className="notice flex flex-wrap items-center gap-2 text-sm">
        <p role="alert" className="mr-auto">{t('credits.fullFailed')}</p>
        <button type="button" className="btn-secondary" data-focusable onClick={retry}>{t('action.retry')}</button>
      </div>
    )
  }
  if (!data) return <p role="status" className="text-sm text-muted">{t('common.loading')}</p>
  return (
    <div className="flex flex-col gap-2">
      <div className="rounded-md border border-line bg-page p-2">
        <Text blocks={data.intro} />
      </div>
      <ul className="flex flex-col gap-2">
        {data.notices.map((notice: Notice) => (
          <li key={notice.title} className="flex flex-col gap-2 rounded-md border border-line bg-page p-2">
            <Disclosure className="btn-ghost w-full px-2" label={<span lang="en">{notice.title}</span>}>
              <Text blocks={notice.blocks} />
            </Disclosure>
          </li>
        ))}
      </ul>
    </div>
  )
}

/** The license texts of the software built into Serverus, read when opened. */
export default function LicenseTexts() {
  return (
    <section className="flex flex-col gap-2">
      <p className="text-sm text-muted">{t('credits.fullIntro')}</p>
      <Disclosure className="btn-secondary w-full" label={t('credits.full')}>
        <Notices />
      </Disclosure>
    </section>
  )
}
