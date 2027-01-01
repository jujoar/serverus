// The face of each button, by its index in the Gamepad API's standard mapping.
// The index is the position on the pad, so a glyph cannot disagree with the
// action bound to it: Nintendo prints B where Xbox prints A.
import type { Family } from './family'

export const BUTTON = { a: 0, b: 1, x: 2, y: 3, lb: 4, rb: 5, lt: 6, rt: 7, view: 8, menu: 9 } as const

export type Symbol = 'cross' | 'circle' | 'square' | 'triangle' | 'menu' | 'view' | 'plus' | 'minus'

export type Glyph =
  // A round button: a letter or a symbol, on a color of controller.css.
  | { shape: 'round'; name: string; color: 'green' | 'red' | 'blue' | 'yellow' | 'pink' | 'neutral'; letter?: string; symbol?: Symbol }
  // A shoulder, trigger or labeled button.
  | { shape: 'pill'; name: string }

const face = (letter: string, color: 'green' | 'red' | 'blue' | 'yellow' | 'neutral'): Glyph => ({ shape: 'round', name: letter, letter, color })
const shape = (name: string, symbol: Symbol, color: 'blue' | 'red' | 'pink' | 'green' | 'neutral'): Glyph => ({ shape: 'round', name, symbol, color })
const pill = (name: string): Glyph => ({ shape: 'pill', name })

// Indexes 0 to 9, in order.
export const GLYPHS: Record<Family, readonly Glyph[]> = {
  xbox: [
    face('A', 'green'), face('B', 'red'), face('X', 'blue'), face('Y', 'yellow'),
    pill('LB'), pill('RB'), pill('LT'), pill('RT'),
    shape('View', 'view', 'neutral'), shape('Menu', 'menu', 'neutral'),
  ],
  playstation: [
    shape('✕', 'cross', 'blue'), shape('○', 'circle', 'red'), shape('□', 'square', 'pink'), shape('△', 'triangle', 'green'),
    pill('L1'), pill('R1'), pill('L2'), pill('R2'),
    pill('Share'), shape('Options', 'menu', 'neutral'),
  ],
  nintendo: [
    face('B', 'neutral'), face('A', 'neutral'), face('Y', 'neutral'), face('X', 'neutral'),
    pill('L'), pill('R'), pill('ZL'), pill('ZR'),
    shape('-', 'minus', 'neutral'), shape('+', 'plus', 'neutral'),
  ],
}
