// What a score card shows, and its formats.
import type { SongScore } from '../types'

export const ASPECTS = ['9:16', '1:1', '16:9'] as const
export type Aspect = (typeof ASPECTS)[number]

export const SIZES: Record<Aspect, { width: number; height: number }> = {
  '9:16': { width: 1080, height: 1920 },
  '1:1': { width: 1080, height: 1080 },
  '16:9': { width: 1920, height: 1080 },
}

/** The card's own styles: the colors of these themes. */
export const CARD_STYLES = ['studio-teal', 'midnight-stage', 'obsidian-amber', 'light'] as const
export type CardStyle = (typeof CARD_STYLES)[number]

export type StarTier = SongScore['star_tier']

/** One run; whatever is not to be shown is left out. */
export interface Stats {
  instrument: string // an instrument.* key, "other" or "" to leave it out
  difficulty: string
  score?: number
  percent?: number
  stars?: number
  starTier?: StarTier
  speed?: number
  fullCombo: boolean
  notesHit?: number // with notesMissed, or neither
  notesMissed?: number
}

export interface Player extends Stats {
  name: string // "" leaves it out
}

export interface Band {
  score?: number
  stars?: number
  starTier?: StarTier
}

export interface CardData {
  title: string
  artist: string
  album: string // "" leaves it out
  charter: string // "" leaves it out
  cover: boolean
  /** One is drawn large, several as a stack of smaller cards. */
  players: Player[]
  band?: Band // of several players together
  game?: SongScore['source_game'] // of a recorded run; absent for a typed one
  showcase: boolean // there is no result: the card shows the song
  branding: boolean // the game and Serverus at the foot
}

/** Whether there is anything to boast of. */
export const hasResult = (d: Stats) => d.score !== undefined || d.percent !== undefined || d.stars !== undefined || d.fullCombo

// Characters Windows, macOS or Android refuse in a file name.
const unsafe = /[\\/:*?"<>|\u0000-\u001f\u007f]+/g
const part = (text: string) => [...text.replace(unsafe, ' ').replace(/\s+/g, ' ')].slice(0, 60).join('').replace(/^[. ]+|[. ]+$/g, '')

export function fileName(artist: string, title: string, aspect: Aspect) {
  return [part(artist), part(title), aspect.replace(':', 'x')].filter(Boolean).join('-') + '.png'
}
