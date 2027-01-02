// Who Serverus builds on and learned from. README.md has the same list, with
// links: change both together (AGENTS.md, Rule 9).
import type { Key } from '../../i18n'

export interface Credit {
  name: string
  /** An SPDX identifier or a license's own name, or a key to translate. */
  license: string | Key
  /** A domain or repository, shown as plain text: the app links nowhere. */
  source: string
  note: Key
}

const credit = (name: string, license: string, source: string, note: Key): Credit => ({ name, license, source, note })

export const STACK: Credit[] = [
  credit('Go', 'BSD-3-Clause', 'go.dev', 'credits.go'),
  credit('modernc.org/sqlite', 'BSD-3-Clause', 'modernc.org/sqlite', 'credits.sqliteDriver'),
  credit('SQLite', 'credits.publicDomain', 'sqlite.org', 'credits.sqlite'),
  credit('React, React DOM', 'MIT', 'react.dev', 'credits.react'),
  credit('Vite, @vitejs/plugin-react', 'MIT', 'vite.dev', 'credits.vite'),
  credit('Tailwind CSS, @tailwindcss/vite', 'MIT', 'tailwindcss.com', 'credits.tailwind'),
  credit('TypeScript', 'Apache-2.0', 'typescriptlang.org', 'credits.typescript'),
  credit('qrcode (node-qrcode)', 'MIT', 'github.com/soldair/node-qrcode', 'credits.qrcode'),
  credit('Kenney Input Prompts', 'CC0-1.0', 'kenney.nl/assets/input-prompts', 'credits.kenney'),
  credit('DefinitelyTyped (@types)', 'MIT', 'github.com/DefinitelyTyped/DefinitelyTyped', 'credits.types'),
]

// Downloaded only when an admin asks, never bundled.
export const TOOLS: Credit[] = [
  credit('yt-dlp', 'Unlicense', 'github.com/yt-dlp/yt-dlp', 'credits.ytdlp'),
  credit('Deno', 'MIT', 'github.com/denoland/deno', 'credits.deno'),
]

export const REFERENCES: Credit[] = [
  credit('enchor.us / Chorus Encore', 'credits.service', 'enchor.us', 'credits.enchor'),
  credit('RhythmVerse', 'credits.service', 'rhythmverse.co', 'credits.rhythmverse'),
  credit('Clone Hero Chart Manager (ZIPEEK)', 'MIT', 'github.com/xlzipx/clone-hero-chart-manager', 'credits.chartManager'),
  credit('clonehero-setlist-tool', 'GPL-3.0', 'github.com/larsjuhw/clonehero-setlist-tool', 'credits.setlistCheck'),
  credit('Clone Hero Companion', 'GPL-3.0', 'github.com/Cr4zySh4rk/clone-hero-companion', 'credits.setlistCheck'),
  credit('scan-chart', 'MIT', 'github.com/Geomitron/scan-chart', 'credits.scanChart'),
  credit('EMHX-downcharter-generator (IagoHale)', 'credits.noLicense', 'github.com/IagoHale/EMHX-downcharter-generator', 'credits.emhx'),
  credit('story-hero', 'credits.noLicense', 'github.com/jphastings/story-hero', 'credits.scoredata'),
  credit('DMBot', 'Apache-2.0', 'github.com/jpetersen5/DMBot', 'credits.scoredata'),
  credit('d-level-tracker', 'GPL-3.0', 'github.com/Staycation44/d-level-tracker', 'credits.scoredata'),
  credit('clonehero-score-exporter', 'GPL-3.0', 'github.com/Staycation44/clonehero-score-exporter', 'credits.scoredata'),
  credit('CH_HiScore', 'credits.noLicense', 'github.com/Dr-Goofenthol/CH_HiScore', 'credits.scoredata'),
  credit('webview/webview (Serge Zaitsev, Steffen André Langnes)', 'MIT', 'github.com/webview/webview', 'credits.webview'),
  credit('YARG, YARG.Core', 'LGPL-3.0', 'github.com/YARC-Official/YARG', 'credits.yarg'),
  credit('YARC Launcher', 'YARG License 1.0', 'github.com/YARC-Official/YARC-Launcher', 'credits.yarcLauncher'),
  credit('Performance Mode Videos (thardwardy)', 'credits.noLicense', 'docs.google.com', 'credits.performanceSheet'),
  credit('Wasting Disk Space Since 2021 (sage2001)', 'credits.noLicense', 'docs.google.com', 'credits.packSheet'),
  credit('Music Video Time Codes (moocartoons)', 'credits.noLicense', 'docs.google.com', 'credits.timecodeSheet'),
]
