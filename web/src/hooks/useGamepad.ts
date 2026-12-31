import { useEffect, useState } from 'react'
import { activate, back, move, quickDelete, switchTab, visitLayers } from './gamepadActions'

const REPEAT_DELAY = 400
const REPEAT_EVERY = 150

// Standard mapping button indexes. Only directions repeat while held.
const BUTTONS: Record<number, () => void> = {
  0: activate, 1: back, 2: quickDelete, 3: visitLayers, 4: () => switchTab(-1), 5: () => switchTab(1),
}
const DIRECTIONS = [
  { button: 12, axis: 1, sign: -1, x: 0, y: -1 },
  { button: 13, axis: 1, sign: 1, x: 0, y: 1 },
  { button: 14, axis: 0, sign: -1, x: -1, y: 0 },
  { button: 15, axis: 0, sign: 1, x: 1, y: 0 },
]

const connectedPads = () => (navigator.getGamepads?.() ?? []).filter((p) => p !== null)

/** Drives the UI with a gamepad; returns whether one is connected. */
export function useGamepad() {
  const [connected, setConnected] = useState(false)

  useEffect(() => {
    const update = () => setConnected(connectedPads().length > 0)
    const mouse = () => delete document.documentElement.dataset.gamepad
    update()
    window.addEventListener('gamepadconnected', update)
    window.addEventListener('gamepaddisconnected', update)
    window.addEventListener('pointerdown', mouse)
    return () => {
      window.removeEventListener('gamepadconnected', update)
      window.removeEventListener('gamepaddisconnected', update)
      window.removeEventListener('pointerdown', mouse)
    }
  }, [])

  useEffect(() => {
    if (!connected) return
    const held = new Map<number, number>() // button -> time of the next repeat
    let first = true // the press that woke the gamepad must not act
    let frame = 0

    function press(id: number, down: boolean, now: number, repeats: boolean, action: () => void) {
      if (!down) return void held.delete(id)
      const next = held.get(id)
      if (next !== undefined && now < next) return
      held.set(id, repeats ? now + (next === undefined ? REPEAT_DELAY : REPEAT_EVERY) : Infinity)
      if (first) return
      document.documentElement.dataset.gamepad = ''
      action()
    }

    function poll(now: number) {
      const pads = connectedPads()
      // Ignored in the background, so that playing the game does not click here.
      if (!document.hasFocus()) {
        first = true
        held.clear()
      } else {
        for (const [index, action] of Object.entries(BUTTONS)) {
          press(Number(index), pads.some((p) => p.buttons[Number(index)]?.pressed), now, false, action)
        }
        for (const d of DIRECTIONS) {
          const down = pads.some((p) => p.buttons[d.button]?.pressed || (p.axes[d.axis] ?? 0) * d.sign > 0.5)
          press(d.button, down, now, true, () => move(d.x, d.y))
        }
        first = false
      }
      frame = requestAnimationFrame(poll)
    }

    frame = requestAnimationFrame(poll)
    return () => cancelAnimationFrame(frame)
  }, [connected])

  return connected
}
