// Five fret colors: decoration only, so they stay out of the theme tokens.
const FRETS = ['#4ade80', '#f87171', '#facc15', '#60a5fa', '#fb923c']

export default function Brand({ large }: { large?: boolean }) {
  return (
    <span className={`inline-flex flex-col gap-1 ${large ? 'items-center' : ''}`}>
      <span className={`font-extrabold tracking-[0.18em] uppercase ${large ? 'text-3xl' : 'text-base sm:text-lg'}`}>Serverus</span>
      <span aria-hidden className="flex gap-1">
        {FRETS.map((color) => (
          <span key={color} className={`h-1 rounded-full ${large ? 'w-7' : 'w-3'}`} style={{ backgroundColor: color }} />
        ))}
      </span>
    </span>
  )
}
