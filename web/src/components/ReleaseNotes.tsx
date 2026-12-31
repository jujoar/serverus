import type { ReactNode } from 'react'

// Long notes would bury the buttons; the release page has the rest.
const MAX_LINES = 60

/** Markdown reduced to text: nothing in it can become markup or a link. */
const plain = (line: string) => line.replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1').replace(/\*\*|__|`/g, '').replace(/<!--.*?-->/g, '')

/** Release notes, shown as headings, lists and paragraphs. */
export default function ReleaseNotes({ notes }: { notes: string }) {
  const lines = notes.split(/\r?\n/)
  const blocks: ReactNode[] = []
  let items: ReactNode[] = []
  const endList = () => {
    if (items.length) blocks.push(<ul key={`list-${blocks.length}`} className="list-disc pl-5">{items}</ul>)
    items = []
  }
  lines.slice(0, MAX_LINES).forEach((line, i) => {
    const item = line.match(/^\s*[-*+]\s+(.*)/)
    if (item) return items.push(<li key={i}>{plain(item[1])}</li>)
    endList()
    const heading = line.match(/^\s*#{1,6}\s+(.*)/)
    const text = plain(heading ? heading[1] : line).trim()
    if (text) blocks.push(<p key={i} className={heading ? 'font-semibold' : undefined}>{text}</p>)
  })
  endList()

  return (
    // As GitHub has them, usually in English.
    <div lang="en" className="flex min-w-0 flex-col gap-2 text-sm break-words">
      {blocks}
      {lines.length > MAX_LINES && <p aria-hidden>…</p>}
    </div>
  )
}
