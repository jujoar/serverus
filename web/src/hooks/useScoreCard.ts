import { useEffect, useState } from 'react'
import { api, errorText, songArt, type Song, type SongScore, type SongScores } from '../api'
import { CARD_STYLES, ASPECTS, type Aspect, type CardData, type CardStyle, type Stats } from '../scorecard/card'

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

export interface CardPrefs {
  aspect: Aspect
  style: CardStyle
  player: string
  showPlayer: boolean
  showCharter: boolean
  showWatermark: boolean
}

const EMPTY: Custom = { instrument: '', difficulty: '', score: '', percent: '', stars: '', speed: '', fullCombo: false }
const KEY = 'serverus.scoreCard'

// The card starts in the app's theme, where there is a style like it.
function storedPrefs(): CardPrefs {
  let saved: Partial<CardPrefs> = {}
  try {
    saved = JSON.parse(localStorage.getItem(KEY) ?? '{}') ?? {}
  } catch {
    // Damaged: start afresh.
  }
  const theme = document.documentElement.dataset.theme
  return {
    aspect: ASPECTS.find((a) => a === saved.aspect) ?? '9:16',
    style: CARD_STYLES.find((s) => s === saved.style) ?? CARD_STYLES.find((s) => s === theme) ?? 'studio-teal',
    player: typeof saved.player === 'string' ? saved.player.slice(0, 32) : '',
    showPlayer: saved.showPlayer !== false,
    showCharter: saved.showCharter !== false,
    showWatermark: saved.showWatermark !== false,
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

const fromGame = (s: SongScore): Stats => ({
  instrument: s.instrument,
  difficulty: s.difficulty,
  score: s.score,
  percent: s.percent,
  stars: s.stars,
  speed: s.speed,
  fullCombo: s.full_combo,
  game: s.source_game ?? 'clone_hero',
  starTier: s.star_tier,
})

// Both games number their instruments, so a run is told apart by its game too.
const sameRun = (a: SongScore, b: SongScore) =>
  (a.source_game ?? 'clone_hero') === (b.source_game ?? 'clone_hero') && a.instrument_id === b.instrument_id &&
  a.difficulty === b.difficulty && a.score === b.score && (a.player ?? '') === (b.player ?? '')

/** Everything on the score card of a song, as chosen; initial is the run to start with. */
export function useScoreCard(song: Song, initial?: SongScore) {
  const [found, setFound] = useState<SongScores>()
  const [error, setError] = useState('')
  const [wantCustom, setWantCustom] = useState(false)
  const [choice, setPicked] = useState<number>()
  const [custom, setCustom] = useState<Custom>(EMPTY)
  const [prefs, setPrefs] = useState(storedPrefs)
  const [art, setArt] = useState<ImageBitmap | null>()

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

  // A run of another device, or one since beaten, is not in this computer's files.
  const recorded = found?.scores ?? []
  const asked = (s: SongScore) => !!initial && sameRun(s, initial)
  const scores = found && initial && !recorded.some(asked) ? [initial, ...recorded] : recorded
  const picked = choice ?? Math.max(scores.findIndex(asked), 0)
  const fromFile = !wantCustom && scores.length > 0
  const run = fromFile ? (scores[picked] ?? scores[0]) : undefined
  const data: CardData = {
    ...(run ? fromGame(run) : fromCustom(custom)),
    title: song.title,
    artist: song.artist,
    album: song.album,
    charter: prefs.showCharter ? song.charter : '',
    // The typed name, else the one YARG has for the run.
    player: prefs.showPlayer ? prefs.player.trim() || run?.player || '' : '',
    watermark: prefs.showWatermark,
  }

  return { found, scores, error, fromFile, setWantCustom, picked, setPicked, custom, setCustom, prefs, change, data, art }
}

export type ScoreCard = ReturnType<typeof useScoreCard>
