import { GLYPHS, type Symbol } from '../../gamepad/buttons'
import type { Family } from '../../gamepad/family'

// Strokes on a 24×24 button.
const SYMBOLS: Record<Symbol, string> = {
  cross: 'M8 8l8 8M16 8l-8 8',
  circle: 'M12 7a5 5 0 1 1 0 10a5 5 0 1 1 0-10z',
  square: 'M7.5 7.5h9v9h-9z',
  triangle: 'M12 6.5l5.5 9.5h-11z',
  menu: 'M7.5 8.5h9M7.5 12h9M7.5 15.5h9',
  view: 'M7 7h7v7H7zM10 14v3h7v-7h-3',
  plus: 'M12 7v10M7 12h10',
  minus: 'M7 12h10',
}

const TEXT = { textAnchor: 'middle', dominantBaseline: 'central', fontWeight: 800 } as const

/** A button of the pad, as its family draws it. Colors come from controller.css. */
export default function ControllerGlyph({ family, button }: { family: Family; button: number }) {
  const glyph = GLYPHS[family][button]
  const props = { role: 'img', 'aria-label': glyph.name, 'data-glyph': glyph.name, 'data-button': button } as const

  if (glyph.shape === 'pill') {
    const width = Math.max(30, glyph.name.length * 8 + 14)
    return (
      <svg {...props} viewBox={`0 0 ${width} 24`} className="pad-glyph pad-pill shrink-0" style={{ width: `${width / 16}rem` }}>
        <rect className="pad-body" x="1" y="3" width={width - 2} height="18" rx="7" />
        <text {...TEXT} x={width / 2} y="12.5" fontSize="11" className="pad-ink">{glyph.name}</text>
      </svg>
    )
  }

  return (
    <svg {...props} viewBox="0 0 24 24" className={`pad-glyph pad-${glyph.color} shrink-0`}>
      <circle className="pad-body" cx="12" cy="12" r="11" />
      {/* A lit upper edge, so that it reads as a button rather than a dot. */}
      <path d="M4.5 8.5a8.5 8.5 0 0 1 15 0" fill="none" stroke="#fff" strokeOpacity="0.35" strokeWidth="1.5" strokeLinecap="round" />
      {glyph.letter
        ? <text {...TEXT} x="12" y="12.5" fontSize="13" className="pad-ink">{glyph.letter}</text>
        : <path d={SYMBOLS[glyph.symbol!]} className="pad-line" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" fill="none" />}
    </svg>
  )
}
