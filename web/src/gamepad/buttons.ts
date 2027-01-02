// The face of each button, by its index in the Gamepad API's standard mapping.
// The index is the position on the pad, so a glyph cannot disagree with the
// action bound to it: Nintendo prints B where Xbox prints A.
import type { Family } from './family'

export const BUTTON = { a: 0, b: 1, x: 2, y: 3, lb: 4, rb: 5, lt: 6, rt: 7, view: 8, menu: 9 } as const

export type Symbol = 'cross' | 'circle' | 'square' | 'triangle' | 'menu' | 'view' | 'share' | 'plus' | 'minus'
type Color = 'green' | 'red' | 'blue' | 'yellow' | 'pink' | 'neutral'

export type Glyph =
  // A round button: a letter or a symbol, on a color of controller.css.
  | { shape: 'round'; name: string; color: Color; letter?: string; symbol?: Symbol }
  // A bumper or a trigger, labeled.
  | { shape: 'shoulder'; name: string }

const face = (letter: string, color: Color): Glyph => ({ shape: 'round', name: letter, letter, color })
const shape = (name: string, symbol: Symbol, color: Color = 'neutral'): Glyph => ({ shape: 'round', name, symbol, color })
const shoulder = (name: string): Glyph => ({ shape: 'shoulder', name })

// Indexes 0 to 9, in order.
export const GLYPHS: Record<Family, readonly Glyph[]> = {
  xbox: [
    face('A', 'green'), face('B', 'red'), face('X', 'blue'), face('Y', 'yellow'),
    shoulder('LB'), shoulder('RB'), shoulder('LT'), shoulder('RT'),
    shape('View', 'view'), shape('Menu', 'menu'),
  ],
  playstation: [
    shape('✕', 'cross', 'blue'), shape('○', 'circle', 'red'), shape('□', 'square', 'pink'), shape('△', 'triangle', 'green'),
    shoulder('L1'), shoulder('R1'), shoulder('L2'), shoulder('R2'),
    shape('Share', 'share'), shape('Options', 'menu'),
  ],
  nintendo: [
    face('B', 'neutral'), face('A', 'neutral'), face('Y', 'neutral'), face('X', 'neutral'),
    shoulder('L'), shoulder('R'), shoulder('ZL'), shoulder('ZR'),
    shape('-', 'minus'), shape('+', 'plus'),
  ],
}
