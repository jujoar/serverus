// A small typed i18n layer. App subscribes with useLocale, which re-renders the
// whole tree on a language change: nothing below it is memoized.
//
// To add a language: its dictionary here, LANGUAGES, Preferences['language'] in
// types.ts and `languages` in internal/server/preferences.go.
import { createElement, Fragment, useSyncExternalStore, type ReactNode } from 'react'
import type { Preferences } from '../types'
import en, { type Dictionary, type Key } from './en'
import es from './es'
import fr from './fr'
import ja from './ja'
import pt from './pt'

export type { Key }

/** Each in its own language, so that it can always be found. */
export const LANGUAGES = [
  ['en', 'English'],
  ['es', 'Español'],
  ['ja', '日本語'],
  ['pt', 'Português'],
  ['fr', 'Français'],
] as const
export type Locale = (typeof LANGUAGES)[number][0]
/** The account preference: '' is Auto, which follows the browser. */
export type Language = Preferences['language']

const DICTIONARIES: Record<Locale, Dictionary> = { en, es, ja, pt, fr }
// The last preference applied, so that the first paint is already translated.
const KEY = 'serverus.language'
const listeners = new Set<() => void>()

const asLocale = (code?: string | null) => LANGUAGES.find(([id]) => id === code)?.[0]
const baseOf = (tag: string) => tag.toLowerCase().split('-')[0]
const browserTags = () => (navigator.languages?.length ? navigator.languages : [navigator.language])

/** The first browser language there is a dictionary for, else English. */
export function browserLocale(): Locale {
  for (const tag of browserTags()) {
    const found = asLocale(baseOf(tag))
    if (found) return found
  }
  return 'en'
}

let preference: Language = ''
let active: Locale = 'en'

function show(language: Language) {
  active = language || browserLocale()
  document.documentElement.lang = active
  listeners.forEach((notify) => notify())
}

function apply() {
  preference = asLocale(localStorage.getItem(KEY)) ?? ''
  show(preference)
}

/** Shows a language without saving it; with none, back to the saved one. */
export const previewLanguage = (next?: Language) => show(next ?? preference)

/** Applies the language, then follows other tabs and the browser's setting. */
export function initLocale() {
  apply()
  window.addEventListener('languagechange', apply)
  window.addEventListener('storage', apply)
}

export function setLanguage(next: Language) {
  if (next) localStorage.setItem(KEY, next)
  else localStorage.removeItem(KEY)
  apply()
}

function subscribe(notify: () => void) {
  listeners.add(notify)
  return () => void listeners.delete(notify)
}

export const useLocale = () => useSyncExternalStore(subscribe, () => active)
export const useLanguage = () => useSyncExternalStore(subscribe, () => preference)

type Params = Record<string, string | number>

function template(key: Key, count?: string | number): string {
  const one = `${key}_one`
  if (typeof count === 'number' && one in en && new Intl.PluralRules(active).select(count) === 'one') key = one as Key
  return DICTIONARIES[active][key] ?? en[key] ?? key
}

/** The text for key, with each {name} replaced by params.name. */
export function t(key: Key, params?: Params): string {
  return template(key, params?.count).replace(/\{(\w+)\}/g, (match, name: string) => String(params?.[name] ?? match))
}

/** Like t, for a {name} that is replaced by markup. */
export function tNode(key: Key, params: Record<string, ReactNode>): ReactNode[] {
  // Splitting on a capture group puts the names at the odd positions.
  return template(key).split(/\{(\w+)\}/).map((part, i) => (i % 2 ? createElement(Fragment, { key: i }, params[part]) : part))
}

/** Translates a value sent by the backend; one without a key shows as it is. */
export function tValue(prefix: 'status' | 'role' | 'phase' | 'instrument' | 'difficulty' | 'code', value: string): string {
  const key = `${prefix}.${value}`
  return key in en ? t(key as Key) : value
}

export const formatNumber = (value: number, options?: Intl.NumberFormatOptions) => new Intl.NumberFormat(active, options).format(value)

// Decimal units, largest first: size, unit and fraction digits.
const UNITS = [[1e9, 'gigabyte', 1], [1e6, 'megabyte', 1], [1e3, 'kilobyte', 0], [1, 'byte', 0]] as const

function formatSize(bytes: number, per: '' | '-per-second') {
  const [size, unit, digits] = UNITS.find(([size]) => bytes >= size) ?? UNITS[UNITS.length - 1]
  return formatNumber(bytes / size, { style: 'unit', unit: unit + per, minimumFractionDigits: digits, maximumFractionDigits: digits })
}

export const formatBytes = (bytes: number) => formatSize(bytes, '')
export const formatSpeed = (bytesPerSecond: number) => formatSize(bytesPerSecond, '-per-second')
export const formatMillis = (ms: number) =>
  (ms < 1 ? '<' : '') + formatNumber(Math.max(ms, 1), { style: 'unit', unit: 'millisecond' })

/** A date and time, keeping the browser's region when it shares the language. */
export function formatDate(time: string) {
  return new Date(time).toLocaleString(browserTags().find((tag) => baseOf(tag) === active) ?? active)
}

export function formatDay(time: string) {
  return new Date(time).toLocaleDateString(browserTags().find((tag) => baseOf(tag) === active) ?? active, { dateStyle: 'medium' })
}

export const formatRelative = (value: number, unit: Intl.RelativeTimeFormatUnit) =>
  new Intl.RelativeTimeFormat(active, { numeric: 'auto' }).format(value, unit)
