import { formatNumber, t, tValue } from '../../i18n'
import type { ChartInstrument } from '../../types'

export const FEATURES = ['solo_sections', 'lyrics', 'forced_notes', 'tap_notes', 'open_notes', 'video_background'] as const

export function instrumentName({ name, drums }: ChartInstrument) {
  const text = drums ? t(drums === 'pro' ? 'instrument.drumsPro' : 'instrument.drumsFive') : tValue('instrument', name)
  // The dictionaries are lowercase, to read well inside a sentence.
  return text.charAt(0).toLocaleUpperCase() + text.slice(1)
}

export const difficultyName = (difficulty: string) => tValue('difficulty', difficulty)

export function formatDuration(ms: number) {
  const seconds = Math.round(ms / 1000)
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`
}

/** A signed number of seconds, e.g. "+2.4s". */
export const formatOffset = (ms: number) =>
  formatNumber(ms / 1000, { style: 'unit', unit: 'second', unitDisplay: 'narrow', signDisplay: 'exceptZero', maximumFractionDigits: 2 })

export const formatNps = (nps: number) => formatNumber(nps, { minimumFractionDigits: 1, maximumFractionDigits: 2 })
