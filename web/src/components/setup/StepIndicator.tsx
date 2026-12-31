import { t } from '../../i18n'

/** The wizard's progress as a row of segments; the heading names the current one. */
export default function StepIndicator({ titles, index }: { titles: string[]; index: number }) {
  return (
    <div aria-hidden>
      <p className="eyebrow mb-2">{t('setup.stepOf', { step: index + 1, total: titles.length })}</p>
      <ol className="flex gap-2">
        {titles.map((title, i) => (
          <li key={title} className="min-w-0 flex-1">
            <div className={`h-1.5 rounded-full ${i <= index ? 'bg-accent' : 'bg-surface-hover'}`} />
            <p className={`mt-1 hidden truncate text-xs sm:block ${i === index ? 'font-semibold' : 'text-muted'}`}>{title}</p>
          </li>
        ))}
      </ol>
    </div>
  )
}
