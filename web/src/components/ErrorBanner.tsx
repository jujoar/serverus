interface Props {
  title?: string
  message: string
  onDismiss?: () => void
  onRetry?: () => void
}

/** Renders nothing while message is empty. */
export default function ErrorBanner({ title, message, onDismiss, onRetry }: Props) {
  if (!message) return null
  return (
    <div role="alert" className="flex w-full flex-wrap items-center gap-2 rounded-lg border border-danger bg-danger-bg p-3 text-left text-danger">
      <div className="mr-auto min-w-0 break-words">
        {title && <strong className="block">{title}</strong>}
        {message}
      </div>
      {onRetry && <button type="button" className="btn-secondary text-fg" onClick={onRetry}>Retry</button>}
      {onDismiss && <button type="button" className="btn-secondary text-fg" onClick={onDismiss}>Dismiss</button>}
    </div>
  )
}
