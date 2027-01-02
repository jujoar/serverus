import { GLYPHS } from '../../gamepad/buttons'
import type { Family } from '../../gamepad/family'

// By path, so that a file dropped into a family's folder is picked up by a build.
const IMAGES = import.meta.glob<string>('../../assets/glyphs/*/*.png', { eager: true, query: '?url', import: 'default' })

/** A button of the pad, as its family draws it. Its size comes from --glyph. */
export default function ControllerGlyph({ family, button }: { family: Family; button: number }) {
  const { name, file, tone } = GLYPHS[family][button]
  const src = IMAGES[`../../assets/glyphs/${family}/${file}.png`]
  const props = { 'data-glyph': name, 'data-button': button, 'data-tone': tone }

  // Without a picture the name still says which button.
  if (!src) return <span {...props} className="badge shrink-0">{name}</span>
  return <img {...props} src={src} alt={name} draggable={false} className="pad-glyph shrink-0" />
}
