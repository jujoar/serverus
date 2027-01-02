import { BUTTON, GLYPHS, type Symbol } from '../../gamepad/buttons'
import type { Family } from '../../gamepad/family'

// Strokes on a 24×24 button.
const SYMBOLS: Record<Symbol, string> = {
  cross: 'M8 8l8 8M16 8l-8 8',
  circle: 'M12 7a5 5 0 1 1 0 10a5 5 0 1 1 0-10z',
  square: 'M7.5 7.5h9v9h-9z',
  triangle: 'M12 6.5l5.5 9.5h-11z',
  menu: 'M7.5 8.5h9M7.5 12h9M7.5 15.5h9',
  view: 'M7 7h7v7H7zM10 14v3h7v-7h-3',
  share: 'M12 14V6.5M9 9.5l3-3 3 3M8.5 12H7v6h10v-6h-1.5',
  plus: 'M12 7v10M7 12h10',
  minus: 'M7 12h10',
}

// The left-hand keycap of a shoulder button, with a sweeping outer corner; the
// right-hand one is its mirror image.
function keycap(width: number, trigger: boolean) {
  const end = width - 5
  return trigger
    ? { body: `M1 12C1 5.5 6 2 13 2H${end}a4 4 0 0 1 4 4v12a4 4 0 0 1-4 4H5a4 4 0 0 1-4-4Z`, light: `M3.5 10.5C4.5 6 8 3.75 13 3.75H${end}` }
    : { body: `M1 14C1 7.5 6 4 13 4H${end}a4 4 0 0 1 4 4v8a4 4 0 0 1-4 4H5a4 4 0 0 1-4-4Z`, light: `M3.5 12C4.5 8 8 5.75 13 5.75H${end}` }
}

const TEXT = { textAnchor: 'middle', dominantBaseline: 'central', fontWeight: 800 } as const
const EDGE = { fill: 'none', strokeWidth: 1.5, strokeLinecap: 'round' } as const

/** A button of the pad, as its family draws it. Size and colors come from controller.css. */
export default function ControllerGlyph({ family, button }: { family: Family; button: number }) {
  const glyph = GLYPHS[family][button]
  const props = { role: 'img', 'aria-label': glyph.name, 'data-glyph': glyph.name, 'data-button': button } as const

  if (glyph.shape === 'shoulder') {
    const width = Math.max(32, glyph.name.length * 8 + 18)
    const { body, light } = keycap(width, button === BUTTON.lt || button === BUTTON.rt)
    const right = button === BUTTON.rb || button === BUTTON.rt
    return (
      <svg {...props} viewBox={`0 0 ${width} 24`} className="pad-glyph pad-shoulder shrink-0" style={{ width: `calc(var(--glyph, 1.5rem) * ${width / 24})` }}>
        <g transform={right ? `matrix(-1 0 0 1 ${width} 0)` : undefined}>
          <path className="pad-body" d={body} />
          <path {...EDGE} className="pad-light" d={light} />
        </g>
        <text {...TEXT} x={width / 2} y="12.5" fontSize="11" className="pad-ink">{glyph.name}</text>
      </svg>
    )
  }

  return (
    <svg {...props} viewBox="0 0 24 24" className={`pad-glyph pad-${glyph.color} shrink-0`}>
      <circle className="pad-body" cx="12" cy="12" r="11.25" />
      {/* A lit upper edge and a shaded lower one: depth without an outer ring. */}
      <path {...EDGE} className="pad-light" d="M4.5 8.5a8.5 8.5 0 0 1 15 0" />
      <path {...EDGE} className="pad-shade" d="M3.75 16a9.25 9.25 0 0 0 16.5 0" />
      {glyph.letter
        ? <text {...TEXT} x="12" y="12.5" fontSize="13.5" className="pad-ink">{glyph.letter}</text>
        : <path d={SYMBOLS[glyph.symbol!]} className="pad-line" strokeWidth="2.25" strokeLinecap="round" strokeLinejoin="round" fill="none" />}
    </svg>
  )
}
