// Decoration; each theme tunes the five --fret-* tokens.
const FRETS = ['green', 'red', 'yellow', 'blue', 'orange']

export default function Brand({ large }: { large?: boolean }) {
  return (
    <span className={`inline-flex flex-col ${large ? 'gap-2' : 'gap-1'}`}>
      {/* the negative margin drops the tracking after the last letter, so the strip centers */}
      <span className={`-mr-[0.18em] font-extrabold tracking-[0.18em] uppercase ${large ? 'text-3xl' : 'text-lg'}`}>Serverus</span>
      <span aria-hidden className="flex gap-1">
        {FRETS.map((color) => (
          <span key={color} className={`h-1 flex-1 rounded-full ${large ? 'h-1.5' : ''}`} style={{ backgroundColor: `var(--fret-${color})` }} />
        ))}
      </span>
    </span>
  )
}
