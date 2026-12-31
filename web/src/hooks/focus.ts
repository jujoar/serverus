// Where focus can go; shared by the gamepad and the focus keeper.
const CONTROLS = '[data-focusable]:not(:disabled), button:not(:disabled), input:not(:disabled), select:not(:disabled), a[href]:not([data-skip])'
// A list row is a stop too, so that rows without buttons can still be walked.
const STOPS = `${CONTROLS}, [data-row]`

/** What focus may move to under root, root included, in page order. */
export function stops(root: Element | Document): HTMLElement[] {
  const found = [...root.querySelectorAll<HTMLElement>(STOPS)]
  if (root instanceof HTMLElement && root.matches(STOPS)) found.unshift(root)
  // A row stands for itself only while it holds nothing else to stop at.
  return found.filter((el) => el.checkVisibility() && !(el.matches('[data-row]') && el.querySelector(CONTROLS)))
}

// The last one is on top when a dialog opens over another.
export const openDialog = () => {
  const open = document.querySelectorAll<HTMLDialogElement>('dialog[open]')
  return open[open.length - 1]
}

export function focus(el: HTMLElement | undefined) {
  el?.focus()
  el?.scrollIntoView({ block: 'nearest' })
}
