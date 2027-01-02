import { useEffect, useState } from 'react'
import { BUTTON } from '../gamepad/buttons'
import { familyOf } from '../gamepad/family'
import { activate, back, move, quickDelete, visitLayers } from './gamepadActions'
import { createScroller } from './gamepadScroll'
import { switchTab, toggleSettings, toggleTabBar } from './gamepadShell'
import { publishPad } from './padStatus'

const REPEAT_DELAY = 400
const REPEAT_EVERY = 150
// A tap's click may follow its pointerup a moment later.
const POINTER_SETTLE = 100

// Standard mapping button indexes. Only directions repeat while held.
const BUTTONS: Record<number, () => void> = {
  [BUTTON.a]: activate,
  [BUTTON.b]: back,
  [BUTTON.x]: quickDelete,
  [BUTTON.y]: visitLayers,
  [BUTTON.lb]: () => switchTab(-1),
  [BUTTON.rb]: () => switchTab(1),
  [BUTTON.view]: toggleTabBar,
  [BUTTON.menu]: toggleSettings,
}
const DIRECTIONS = [
  { button: 12, axis: 1, sign: -1, x: 0, y: -1 },
  { button: 13, axis: 1, sign: 1, x: 0, y: 1 },
  { button: 14, axis: 0, sign: -1, x: -1, y: 0 },
  { button: 15, axis: 0, sign: 1, x: 1, y: 0 },
]

const connectedPads = () => (navigator.getGamepads?.() ?? []).filter((p) => p !== null)

/** Drives the UI with a gamepad. Call it once. */
export function useGamepad() {
  const [connected, setConnected] = useState(false)

  useEffect(() => {
    let settling: number | undefined
    function update(e?: Event) {
      const pads = connectedPads()
      const added = e?.type === 'gamepaddisconnected' ? undefined : ((e as GamepadEvent | undefined)?.gamepad ?? pads[0])
      const pad = added ?? pads[0]
      setConnected(pads.length > 0)
      publishPad({ connected: pads.length > 0, ...(pad && { detected: familyOf(pad.id) }), ...(added && { active: true }) })
    }
    // A touch or the mouse takes over: no focus ring, and no bar in the way.
    const down = () => {
      window.clearTimeout(settling)
      delete document.documentElement.dataset.gamepad
    }
    // After the click, so that nothing moves under the pointer before it lands.
    const up = () => {
      settling = window.setTimeout(() => publishPad({ active: false }), POINTER_SETTLE)
    }
    update()
    window.addEventListener('gamepadconnected', update)
    window.addEventListener('gamepaddisconnected', update)
    window.addEventListener('pointerdown', down)
    window.addEventListener('pointerup', up)
    window.addEventListener('pointercancel', up)
    return () => {
      window.clearTimeout(settling)
      window.removeEventListener('gamepadconnected', update)
      window.removeEventListener('gamepaddisconnected', update)
      window.removeEventListener('pointerdown', down)
      window.removeEventListener('pointerup', up)
      window.removeEventListener('pointercancel', up)
    }
  }, [])

  useEffect(() => {
    if (!connected) return
    const held = new Map<number, number>() // button -> time of the next repeat
    let first = true // the press that woke the gamepad must not act
    let frame = 0
    const scroll = createScroller()

    function press(id: number, pad: Gamepad | undefined, now: number, repeats: boolean, action: () => void) {
      if (!pad) return void held.delete(id)
      const next = held.get(id)
      if (next !== undefined && now < next) return
      held.set(id, repeats ? now + (next === undefined ? REPEAT_DELAY : REPEAT_EVERY) : Infinity)
      publishPad({ active: true, detected: familyOf(pad.id) })
      if (first) return
      document.documentElement.dataset.gamepad = ''
      action()
    }

    function poll(now: number) {
      const pads = connectedPads()
      // Ignored in the background, so that playing the game does not click here.
      if (document.hidden || !document.hasFocus()) {
        first = true
        held.clear()
        scroll([], now)
      } else {
        for (const [index, action] of Object.entries(BUTTONS)) {
          press(Number(index), pads.find((p) => p.buttons[Number(index)]?.pressed), now, false, action)
        }
        for (const d of DIRECTIONS) {
          const pad = pads.find((p) => p.buttons[d.button]?.pressed || (p.axes[d.axis] ?? 0) * d.sign > 0.5)
          press(d.button, pad, now, true, () => move(d.x, d.y))
        }
        const stick = scroll(pads, now)
        if (stick) {
          publishPad({ active: true, detected: familyOf(stick.id) })
          document.documentElement.dataset.gamepad = ''
        }
        first = false
      }
      frame = requestAnimationFrame(poll)
    }

    frame = requestAnimationFrame(poll)
    return () => cancelAnimationFrame(frame)
  }, [connected])
}
