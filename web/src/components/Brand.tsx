// Five fret colors: decoration only, so they stay out of the theme tokens.
const FRETS = ['#4ade80', '#f87171', '#facc15', '#60a5fa', '#fb923c']

export default function Brand({ large }: { large?: boolean }) {
  return (
    <span className={`inline-flex flex-col ${large ? 'gap-2' : 'gap-1'}`}>
      {/* the negative margin drops the tracking after the last letter, so the strip centers */}
      <span className={`-mr-[0.18em] font-extrabold tracking-[0.18em] uppercase ${large ? 'text-3xl' : 'text-lg'}`}>Serverus</span>
      <span aria-hidden className="flex gap-1">
        {FRETS.map((color) => (
          <span key={color} className={`h-1 flex-1 rounded-full ${large ? 'h-1.5' : ''}`} style={{ backgroundColor: color }} />
        ))}
      </span>
    </span>
  )
}
