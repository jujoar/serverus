import { useState, type ReactNode } from 'react'
import { t } from '../../i18n'

const STEP = 50

/** A long list, a part at a time: a big library may have hundreds of findings. */
export default function ShowMore<T>({ items, children }: { items: T[]; children: (item: T, index: number) => ReactNode }) {
  const [count, setCount] = useState(STEP)
  return (
    <>
      <ul className="flex flex-col gap-3">{items.slice(0, count).map(children)}</ul>
      {items.length > count && (
        <button type="button" className="btn-secondary self-center" data-focusable onClick={() => setCount(count + STEP)}>{t('search.loadMore')}</button>
      )}
    </>
  )
}
