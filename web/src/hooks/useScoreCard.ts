import { useEffect, useState } from 'react'
import { api, errorText, songArt, type Song, type SongScore, type SongScores } from '../api'
import { t } from '../i18n'
import { CARD_STYLES, ASPECTS, hasResult, type Aspect, type Band, type CardData, type CardStyle, type Player, type Stats } from '../scorecard/card'

/** What a player types for a card of their own; "" leaves a field out. */
export interface Custom {
  instrument: string
  difficulty: string
  score: string
  percent: string
  stars: string
  speed: string
  fullCombo: boolean
}

/** What the card may show, each of which can be turned off. */
export const FIELDS = ['showPlayer', 'showScore', 'showPercent', 'showNotes', 'showStars', 'showInstrument', 'showSpeed', 'showDetails', 'showBranding'] as const
export type Field = (typeof FIELDS)[number]

export type CardPrefs = Record<Field | 'showBand', boolean> & {
  aspect: Aspect
  style: CardStyle
  player: string
}

const EMPTY: Custom = { instrument: '', difficulty: '', score: '', percent: '', stars: '', speed: '', fullCombo: false }
const KEY = 'serverus.scoreCard'

// The card starts in the app's theme, where there is a style like it.
function storedPrefs(): CardPrefs {
  let saved: Partial<CardPrefs> & { showWatermark?: boolean } = {}
  try {
    saved = JSON.parse(localStorage.getItem(KEY) ?? '{}') ?? {}
  } catch {
    // Damaged: start afresh.
  }
  const theme = document.documentElement.dataset.theme
  const on = Object.fromEntries([...FIELDS, 'showBand' as const].map((field) => [field, saved[field] !== false])) as Record<Field | 'showBand', boolean>
  return {
    ...on,
    showBranding: (saved.showBranding ?? saved.showWatermark) !== false, // its name before v1.6
    aspect: ASPECTS.find((a) => a === saved.aspect) ?? '9:16',
    style: CARD_STYLES.find((s) => s === saved.style) ?? CARD_STYLES.find((s) => s === theme) ?? 'studio-teal',
    player: typeof saved.player === 'string' ? saved.player.slice(0, 32) : '',
  }
}

/** A typed number within 0 to max, or nothing. */
function number(text: string, max: number) {
  const value = Number(text)
  return text.trim() && Number.isFinite(value) && value >= 0 ? Math.min(Math.round(value), max) : undefined
}

function fromCustom(c: Custom): Stats {
  return {
    instrument: c.instrument,
    difficulty: c.difficulty,
    score: number(c.score, 999_999_999),
    percent: number(c.percent, 100),
    stars: number(c.stars, 7),
    speed: number(c.speed, 9999),
    fullCombo: c.fullCombo,
  }
}

// Clone Hero's file, and plays published before v1.6, count no notes.
const hasNotes = (s: SongScore) => (s.notes_hit ?? 0) + (s.notes_missed ?? 0) > 0

const fromGame = (s: SongScore): Stats => ({
  instrument: s.instrument,
  difficulty: s.difficulty,
  score: s.score,
  percent: s.percent,
  stars: s.stars,
  speed: s.speed,
  fullCombo: s.full_combo,
  starTier: s.star_tier,
  ...(hasNotes(s) && { notesHit: s.notes_hit ?? 0, notesMissed: s.notes_missed ?? 0 }),
})

/** The player as chosen to be shown. */
const shown = (s: Stats, name: string, p: CardPrefs): Player => ({
  name: p.showPlayer ? name : '',
  instrument: p.showInstrument ? s.instrument : '',
  difficulty: p.showInstrument ? s.difficulty : '',
  score: p.showScore ? s.score : undefined,
  percent: p.showPercent ? s.percent : undefined,
  stars: p.showStars ? s.stars : undefined,
  starTier: p.showStars ? s.starTier : undefined,
  fullCombo: p.showStars && s.fullCombo,
  speed: p.showSpeed ? s.speed : undefined,
  notesHit: p.showNotes ? s.notesHit : undefined,
  notesMissed: p.showNotes ? s.notesMissed : undefined,
})

function bandOf(s: SongScore, p: CardPrefs): Band | undefined {
  if (!p.showBand || !s.band_score) return undefined
  const band = {
    score: p.showScore ? s.band_score : undefined,
    stars: p.showStars ? (s.band_stars ?? 0) : undefined,
    starTier: p.showStars ? s.band_star_tier : undefined,
  }
  return band.score === undefined && band.stars === undefined ? undefined : band
}

// Both games number their instruments, so a run is told apart by its game too.
const sameRun = (a: SongScore, b: SongScore) =>
  (a.source_game ?? 'clone_hero') === (b.source_game ?? 'clone_hero') && a.instrument_id === b.instrument_id &&
  a.difficulty === b.difficulty && a.score === b.score && (a.player ?? '') === (b.player ?? '')

/**
 * Everything on the score card of a song, as chosen. initial is the run to start
 * with, and players those who played it with it, if several did.
 */
export function useScoreCard(song: Song, initial?: SongScore, players?: SongScore[]) {
  const [found, setFound] = useState<SongScores>()
  const [error, setError] = useState('')
  const [wantCustom, setWantCustom] = useState(false)
  const [picked, setPicked] = useState(0)
  const [custom, setCustom] = useState<Custom>(EMPTY)
  const [prefs, setPrefs] = useState(storedPrefs)
  const [art, setArt] = useState<ImageBitmap | null>()
  const [absent, setAbsent] = useState<number[]>([]) // players left off the card

  useEffect(() => {
    api.songScores(song.id).then(setFound, (e) => {
      setError(errorText(e))
      setFound({ status: 'unreadable', yarg_status: 'missing', plays: 0, scores: [] })
    })
    let gone = false
    // Decoded from the fetched file, so the canvas is never tainted.
    songArt(song.id, song.file_hash)
      .then((blob) => (blob ? createImageBitmap(blob) : null))
      .catch(() => null)
      .then((image) => !gone && setArt(image))
    return () => {
      gone = true
    }
  }, [song.id, song.file_hash])

  function change(next: Partial<CardPrefs>) {
    const merged = { ...prefs, ...next }
    localStorage.setItem(KEY, JSON.stringify(merged))
    setPrefs(merged)
  }

  const togglePlayer = (i: number) => setAbsent(absent.includes(i) ? absent.filter((x) => x !== i) : [...absent, i])

  // The run asked for comes first, as the history has it: it may be of another
  // device, or since beaten, and not in this computer's files.
  const recorded = found?.scores ?? []
  const scores = initial ? [initial, ...recorded.filter((s) => !sameRun(s, initial))] : recorded
  const fromFile = !wantCustom && scores.length > 0
  const run = fromFile ? (scores[picked] ?? scores[0]) : undefined
  // Everyone of that game, while it is the run asked for that is picked.
  const lineup = run && run === initial && players && players.length > 1 ? players : undefined
  const present = (i: number) => !absent.includes(i)
  const stats = run ? fromGame(run) : fromCustom(custom)

  const data: CardData = {
    title: song.title,
    artist: song.artist,
    album: prefs.showDetails ? song.album : '',
    charter: prefs.showDetails ? song.charter : '',
    cover: prefs.showDetails,
    players: lineup
      ? lineup.flatMap((s, i) => (present(i) ? [shown(fromGame(s), s.player || t('scorecard.playerN', { number: i + 1 }), prefs)] : []))
      : // The typed name, else the one YARG has for the run.
        [shown(stats, prefs.player.trim() || run?.player || '', prefs)],
    band: lineup && bandOf(lineup[0], prefs),
    game: run && (run.source_game ?? 'clone_hero'),
    showcase: !lineup && !hasResult(stats),
    branding: prefs.showBranding,
  }
  const notes = (lineup ?? (run ? [run] : [])).some(hasNotes)

  return { found, scores, error, fromFile, setWantCustom, picked, setPicked, custom, setCustom, prefs, change, data, art, lineup, present, togglePlayer, notes }
}

export type ScoreCard = ReturnType<typeof useScoreCard>
