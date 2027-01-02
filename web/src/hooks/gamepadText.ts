// A on a text field brings up the on-screen keyboard of the computer Serverus
// runs on, which Windows does not do for a gamepad. Only A does: the D-pad passes
// over fields, and touch brings the keyboard up by itself.
import { api } from '../api'

const TYPES = ['text', 'search', 'password', 'url', 'email', 'number', 'tel']

export type TextField = HTMLInputElement | HTMLTextAreaElement

export const isTextField = (el: Element): el is TextField =>
  (el instanceof HTMLTextAreaElement || (el instanceof HTMLInputElement && TYPES.includes(el.type))) && !el.disabled && !el.readOnly

// A phone has a keyboard of its own, and the server refuses it anyway.
export const onThisComputer = ['localhost', '127.0.0.1', '[::1]'].includes(window.location.hostname)

// The field A opened the keyboard for, until it loses the focus.
let editing: TextField | undefined

/** The field being typed in, which B leaves before anything else in a dialog. */
export const editedField = () => (editing === document.activeElement ? editing : undefined)

export function editText(field: TextField) {
  field.focus()
  // Email and number fields have no selection to set, but writing the value anew
  // leaves the caret after it. A half typed number reads as '' and is let be.
  const { value } = field
  if (value) {
    field.value = ''
    field.value = value
  }
  editing = field
  field.addEventListener('blur', () => (editing = undefined), { once: true })
  // Nothing waits for it, and without it the field is still there to type in.
  if (onThisComputer) api.showTouchKeyboard().catch(() => {})
}
