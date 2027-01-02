// The face of each button, by its index in the Gamepad API's standard mapping.
// The index is the position on the pad, so a glyph cannot disagree with the
// action bound to it: Nintendo prints B where Xbox prints A.
//
// Each picture is assets/glyphs/<family>/<file>.png, from Kenney's Input Prompts
// (CC0, assets/glyphs/LICENSE.txt): replace a file to restyle a button.
// controller.css adapts the tones to the light theme.
import type { Family } from './family'

export const BUTTON = { a: 0, b: 1, x: 2, y: 3, lb: 4, rb: 5, lt: 6, rt: 7, view: 8, menu: 9 } as const

/** color: a colored disc. neutral: white. Both have their symbol cut out. */
export type Tone = 'color' | 'neutral'

export interface Glyph {
  name: string
  file?: string // none for the triggers, which nothing is bound to
  tone: Tone
}

const glyphs = (tone: Tone, ...list: [name: string, file?: string][]): Glyph[] => list.map(([name, file]) => ({ name, file, tone }))

// Indexes 0 to 9, in order.
export const GLYPHS: Record<Family, readonly Glyph[]> = {
  xbox: [
    ...glyphs('color', ['A', 'a'], ['B', 'b'], ['X', 'x'], ['Y', 'y']),
    ...glyphs('neutral', ['LB', 'lb'], ['RB', 'rb'], ['LT'], ['RT'], ['View', 'view'], ['Menu', 'menu']),
  ],
  playstation: [
    ...glyphs('color', ['✕', 'cross'], ['○', 'circle'], ['□', 'square'], ['△', 'triangle']),
    ...glyphs('neutral', ['L1', 'l1'], ['R1', 'r1'], ['L2'], ['R2'], ['Share', 'share'], ['Options', 'options']),
  ],
  nintendo: glyphs('neutral', ['B', 'b'], ['A', 'a'], ['Y', 'y'], ['X', 'x'], ['L', 'l'], ['R', 'r'], ['ZL'], ['ZR'], ['-', 'minus'], ['+', 'plus']),
}
