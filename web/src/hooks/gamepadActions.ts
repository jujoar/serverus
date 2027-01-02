// DOM actions behind the gamepad buttons.
import { focus, openDialog, openPopup, stops } from './focus'
import { collapseCard, moveFromHeader, openCard } from './gamepadCards'
import { LAYERS, nearest } from './gamepadNearest'
import { category, enterPanel, inPanel, inRail, movePane } from './gamepadPanes'
import { editedField, editText, isTextField, onThisComputer } from './gamepadText'
import { dismiss, press } from './motion'

const focused = () => (document.activeElement instanceof HTMLElement ? document.activeElement : null)

// The text field B left, so that the D-pad goes on from there.
let left: HTMLElement | undefined

// What has the focus, or had it before B let go of a text field.
const standing = () => (focused() === document.body && left?.isConnected ? left : focused())

// Up and down an open list, which the D-pad does not leave.
function moveInPopup(popup: HTMLElement, dy: number) {
  const options = [...popup.querySelectorAll<HTMLElement>('[role="option"]')]
  const at = options.indexOf(focused()!)
  if (dy) focus(options[Math.max(0, Math.min(options.length - 1, at + dy))])
}

/** Moves focus to the closest element in the direction (dx, dy). */
export function move(dx: number, dy: number) {
  const popup = openPopup()
  if (popup) return moveInPopup(popup, dy)
  const slider = focused()
  if (dx && slider instanceof HTMLInputElement && slider.type === 'range') {
    if (dx > 0) slider.stepUp()
    else slider.stepDown()
    slider.dispatchEvent(new Event('input', { bubbles: true }))
    return
  }
  const dialog = openDialog()
  const items = stops(dialog ?? document)
  const current = standing()
  // From nowhere, or behind a dialog, start at the top.
  if (!current || current === document.body || (dialog && !dialog.contains(current))) return focus(items[0])
  // The page's content as a whole, after the skip link: enter it at its top.
  if (current.tagName === 'MAIN') return focus(items.find((el) => current.contains(el)))
  if (!dialog && (movePane(current, dx, dy) || moveFromHeader(current, dx, dy))) return
  focus(nearest(current, items, dx, dy))
}

export function activate() {
  const el = focused()
  if (el instanceof HTMLSelectElement) {
    // A native dropdown cannot be opened by script, so cycle its options.
    el.selectedIndex = (el.selectedIndex + 1) % el.options.length
    el.dispatchEvent(new Event('change', { bubbles: true }))
    return
  }
  if (!el || el === document.body) return
  press(el)
  if (isTextField(el)) return editText(el)
  el.click()
  // A category chosen in Settings is gone into.
  if (inRail(el) && el.matches('[aria-pressed]')) enterPanel()
}

const backButton = () => document.querySelector<HTMLButtonElement>('[data-back]')

// Dismisses an on-screen keyboard.
function leaveField(field: HTMLElement) {
  left = field
  field.blur()
}

export function back() {
  // An open list first: its Escape goes back to the saved choice.
  const popup = openPopup()
  if (popup) return void popup.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
  const dialog = openDialog()
  if (dialog) {
    // A field being typed in is left first, so that B does not close its dialog with it.
    const typing = editedField()
    return typing ? leaveField(typing) : dismiss(dialog)
  }
  // From the panel of Settings to its categories, also out of a text field.
  const at = standing()
  if (at && inPanel(at)) {
    left = undefined
    return focus(category())
  }
  const el = focused()
  if (el?.matches('input, textarea')) return leaveField(el)
  // An opened song card closes before the view does.
  const card = openCard(standing())
  left = undefined
  if (card) return collapseCard(card)
  // A view opened over the tabs, such as Settings.
  backButton()?.click()
}

// The *Target functions say what a button would do now, for the controller bar.

export function activateTarget() {
  const el = focused()
  if (!el || el.matches(':disabled, [aria-disabled="true"]')) return null
  if (el instanceof HTMLSelectElement) return 'change'
  if (el.matches('[data-song-toggle]')) return el.getAttribute('aria-expanded') === 'true' ? 'collapse' : 'expand'
  if (isTextField(el)) return onThisComputer ? 'keyboard' : null
  // A row or a slider takes no click.
  return el.matches('button, a[href], input[type="checkbox"], input[type="radio"], input[type="file"], [role="option"]') ? 'select' : null
}

export function backTarget() {
  if (openPopup()) return 'close'
  if (openDialog()) return editedField() ? 'back' : 'close'
  const at = standing()
  if (at && inPanel(at)) return 'categories'
  if (focused()?.matches('input, textarea')) return 'back'
  if (openCard(standing())) return 'collapse'
  const button = backButton()
  if (!button?.checkVisibility()) return null
  return button.matches('[data-close-settings]') ? 'closeSettings' : 'back'
}

/** The delete or remove button of the focused card. */
export function quickDeleteTarget() {
  if (openPopup() || openDialog()) return null
  return focused()?.closest('li')?.querySelector<HTMLButtonElement>('[data-quick-delete]:not(:disabled)') ?? null
}

/** Clicks it; it always asks for confirmation. */
export function quickDelete() {
  quickDeleteTarget()?.click()
}

// Where Y came from, to go back there.
let beforeLayer: HTMLElement | null = null

/** Before a layer closes under the focus: back to where Y came from. */
export function leaveLayer() {
  if (focused()?.closest(LAYERS) && beforeLayer?.isConnected) focus(beforeLayer)
  beforeLayer = null
}

// The floating layer Y goes to next, if any, and whether it is the first one.
function layerStep() {
  if (openPopup() || openDialog()) return null
  const layers = [...document.querySelectorAll(LAYERS)].filter((layer) => stops(layer).length)
  const at = layers.findIndex((layer) => layer.contains(focused()))
  if (at < 0 && !layers.length) return null
  return { next: layers[at + 1], entering: at < 0 }
}

export function layerTarget() {
  const step = layerStep()
  if (!step) return null
  if (!step.next) return 'return'
  return step.next.matches('[data-player]') ? 'player' : 'panels'
}

/** Goes through the floating layers' controls, and then back. */
export function visitLayers() {
  const step = layerStep()
  if (!step) return
  if (step.entering) beforeLayer = focused()
  focus(step.next ? stops(step.next)[0] : beforeLayer?.isConnected ? beforeLayer : stops(document)[0])
}
