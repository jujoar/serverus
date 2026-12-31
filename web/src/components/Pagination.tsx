import { useEffect, useRef } from 'react'
import { formatNumber, t } from '../i18n'
import Icon from './Icon'

/** 1 … 4 5 6 … 20: the ends, the current page and its neighbors. */
function numbers(page: number, pages: number) {
  const shown = [...new Set([1, page - 1, page, page + 1, pages])].filter((n) => n >= 1 && n <= pages).sort((a, b) => a - b)
  return shown.flatMap((n, i) => {
    const gap = n - (shown[i - 1] ?? 0)
    // A gap of one page shows that page instead of dots.
    return gap === 2 ? [n - 1, n] : gap > 2 ? [-n, n] : [n]
  })
}

export default function Pagination({ page, pages, onPage }: { page: number; pages: number; onPage: (page: number) => void }) {
  const nav = useRef<HTMLElement>(null)
  const pressed = useRef(false)

  // A button that the new page no longer has must not drop the focus.
  useEffect(() => {
    if (!pressed.current) return
    pressed.current = false
    if (!nav.current?.contains(document.activeElement)) nav.current?.querySelector<HTMLElement>('[aria-current]')?.focus()
  }, [page])

  function go(next: number) {
    if (next < 1 || next > pages || next === page) return
    pressed.current = true
    onPage(next)
  }

  const step = (to: number, icon: 'back' | 'next', label: string) => (
    // aria-disabled rather than disabled, which would drop the focus.
    <button type="button" className="btn-secondary size-11 min-h-11 px-0" data-focusable aria-label={label} aria-disabled={to < 1 || to > pages || undefined} onClick={() => go(to)}>
      <Icon name={icon} />
    </button>
  )

  return (
    <nav ref={nav} aria-label={t('library.pages')}>
      <ul className="flex flex-wrap items-center justify-center gap-1">
        <li>{step(page - 1, 'back', t('library.prevPage'))}</li>
        {numbers(page, pages).map((n) =>
          n < 0 ? (
            <li key={n} aria-hidden className="px-1 text-muted">…</li>
          ) : (
            <li key={n}>
              <button type="button" className="btn-secondary h-11 min-h-11 min-w-11 px-2 font-mono tabular-nums aria-[current=page]:border-accent aria-[current=page]:bg-accent aria-[current=page]:text-accent-ink" data-focusable
                aria-label={t('library.pageNumber', { page: n })} aria-current={n === page ? 'page' : undefined} onClick={() => go(n)}>
                {formatNumber(n)}
              </button>
            </li>
          ),
        )}
        <li>{step(page + 1, 'next', t('library.nextPage'))}</li>
      </ul>
    </nav>
  )
}
