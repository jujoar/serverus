import noticesUrl from '../../../THIRD_PARTY_NOTICES.txt?url'
import { textFile } from '../api'
import { useResource } from './useResource'

export interface Block {
  text: string
  start: boolean // of a paragraph
}
export interface Notice {
  title: string
  blocks: Block[]
}

// The line around each title (web/scripts/notices.mjs).
const RULE = `${'='.repeat(78)}\n`
// Small enough that a focused block fits on the screen, or the D-pad would jump
// past the middle of it.
const MAX_LINES = 6
const MAX_CHARS = 420

function blocks(body: string): Block[] {
  return body.replace(/^\n+|\n+$/g, '').split(/\n{2,}/).flatMap((paragraph) => {
    const chunks: string[][] = [[]]
    let size = 0
    for (const line of paragraph.split('\n')) {
      const last = chunks[chunks.length - 1]
      if (last.length && (last.length === MAX_LINES || size + line.length > MAX_CHARS)) {
        chunks.push([line])
        size = line.length
      } else {
        last.push(line)
        size += line.length
      }
    }
    return chunks.map((lines, i) => ({ text: lines.join('\n'), start: i === 0 }))
  })
}

async function load() {
  // A Windows checkout may give the file CRLF line endings.
  const [intro, ...parts] = (await textFile(noticesUrl)).replace(/\r\n/g, '\n').split(RULE)
  const notices: Notice[] = []
  for (let i = 0; i + 1 < parts.length; i += 2) notices.push({ title: parts[i].trim(), blocks: blocks(parts[i + 1]) })
  return { intro: blocks(intro), notices }
}

/** The license texts built into the app, read when first asked for. */
export const useNotices = () => useResource(load)
