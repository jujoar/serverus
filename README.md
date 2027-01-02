<p align="center">
  <img src="web/public/icon.svg" alt="Serverus logo" width="128">
</p>

<h1 align="center">Serverus</h1>

<p align="center"><b>Self-hosted Clone Hero library sync, downcharter &amp; living-room hub</b></p>

<p align="center">
  <img src="https://img.shields.io/badge/release-v1.7.0-2dd4bf" alt="Release v1.7.0">
  <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.26+">
  <img src="https://img.shields.io/badge/platform-Windows-0078D4" alt="Platform: Windows">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green" alt="License: MIT"></a>
</p>

## Why Serverus exists

Clone Hero is at its best with a full library and friends around, and keeping that going across machines is tedious:

- **Several PCs and handhelds, one library.** Add a song once and the other machines get it, with no USB drives to juggle.
- **Play from the couch.** Control everything on the TV with an Xbox gamepad, or from your phone.
- **Friends want their songs.** They request from their own phones, and you approve.
- **Not everyone plays on Expert.** Many charts ship with only that difficulty. Serverus generates the missing ones, so everyone can play together.

## Key features

**New in 1.7.0:** manage highways, backgrounds and song videos, download them from community sheets, and choose per device which of them sync. See the [changelog](CHANGELOG.md).

| | |
|---|---|
| **P2P mesh sync** | Every PC is an equal peer: no master server, no cloud. Songs, users, requests, setlists and play history sync, and song files are verified with SHA-256. A `read_only` mirror receives changes and never publishes its own; only what is played on it shows on the other PCs. |
| **Two-phase incremental scanner** | Songs are listed as soon as their metadata is read; only new and changed songs are then hashed. |
| **Search and download** | Find songs on [enchor.us](https://www.enchor.us) and download them in the background, with live size and speed, and cancel any time. |
| **Batch downloads** | Admins pick several results, or all of them, and queue them at once. |
| **More hosts** | Charts from direct `.sng` and `.zip` links, Google Drive and Dropbox files are downloaded for you; **Direct downloads only** hides the rest. |
| **Import** | Admins drop `.zip` or `.sng` files on Library or Downloads, or pick them with **Import files**. |
| **RhythmVerse (optional)** | A second, live search source, off until an admin turns it on. Search it alone or together with enchor.us. |
| **Spotify playlists (optional)** | Admins paste a public playlist link and queue the charts found for its songs (about 100 songs at most). Hidden until turned on in **Settings → UI**. |
| **Advanced search** | Filter by title, artist, album, genre, charter, instrument, difficulty, drum type, intensity, length, year and chart features. |
| **Compact song cards** | Album art, `E`/`M`/`H`/`X` difficulty pills and 6-dot intensity meters for guitar, bass, drums, keys and vocals. Open a card for its details and actions; in search results, the artist and album there are clickable. |
| **Owned songs** | Results you already have are marked, and **Hide owned** leaves only new ones. |
| **Result details** | Expand a result for duration and offset, average and maximum NPS, note counts and chart feature flags. |
| **Audio preview** | Listen before downloading (30 seconds), or play songs in your library, including `.sng` files, from a floating player. |
| **Library** | Cover art and numbered pages of 10, 20 or 25 songs, with **Recently played**, **Scored** and **Missing difficulties** filters. |
| **Visuals and song videos** | Browse, preview and add Clone Hero highways and backgrounds, give songs a video, and merge Performance Mode `.zip` packs into your library. |
| **Community catalog** | Lists built-in community sheets with their credits; admins download from Google Drive, MEGA and, with `yt-dlp`, YouTube. |
| **Video sync (opt-in)** | Each device chooses whether to copy image visuals, video visuals and song videos from the others. All off by default. |
| **Setlists** | Admins build setlists with a speed per song; they sync between PCs and are written as Clone Hero `.setlist` files and YARG playlists, with backups. |
| **YARG** | Finds Stable and Nightly, writes their playlists and shows their scores. |
| **Score cards** | On a phone, turn a Clone Hero or YARG score from **Recent** into a 9:16 (Instagram Stories), 1:1 or 16:9 PNG. `scoredata.bin` and `scores.db` are only read, and a score can also be typed or left out. |
| **Recent plays** | What was played on every device, over the last 24 hours or all history, with each song's actions. |
| **Library Doctor** | Admins find duplicate and broken songs (`notes.chart`, `notes.mid`, `notes.midi` and `notes.txt` charts), edit `song.ini`, and rename or move song folders. |
| **5-fret downcharter** | A clean-room generator that adds missing Hard, Medium and Easy difficulties. |
| **Living-room friendly** | TV and gamepad navigation (`Y` jumps to the player, the right stick scrolls, and `A` on a text field opens the Windows on-screen keyboard on the Serverus PC), Serverus's own app window or fullscreen, saved per PC or set with `--app` and `--kiosk`, a mobile web app you open with a QR code, and `serverus.local` (mDNS) access. |
| **Game launcher (optional)** | Admins start Clone Hero or YARG on the Serverus PC, and a global hotkey brings up Serverus's window. Off by default, per PC. |
| **Themes and languages** | Five themes, including Light and High Contrast. Web app and installer in English, Español, 日本語, Português and Français. |
| **Accessibility** | Keyboard and Xbox gamepad navigation by rows, visible focus, screen reader labels and reduced motion support. |
| **Network diagnostics** | Admins see the round-trip time to each peer. |
| **Roles and notifications** | Users request songs, admins approve them, and in-app notifications keep both informed. |
| **Safe deletions** | Deleted songs go to the Recycle Bin by default, and a restored one syncs back. If 5 or more songs disappear at once, the deletion waits for an admin to confirm it or restore them from peers. |
| **Auto-update** | Admins install new releases from **Settings → About**, verified against the release's SHA-256 checksums. The automatic check of GitHub can be turned off. |
| **Silent tray app** | Runs in the Windows system tray, with no terminal window. |
| **Single binary** | One executable with the web app built in. Go standard library plus pure-Go SQLite, with no CGO. |
| **Checked releases** | GitHub Actions tests every release branch and builds each tagged release, with SHA-256 checksums, published automatically once every file is uploaded. |

## Installation (Windows)

Windows 10 or 11, 64-bit.

| File | Use it for |
|---|---|
| `Serverus-Setup-1.7.0.exe` | **Installer (recommended).** Adds shortcuts and the firewall rule. |
| `Serverus.exe` | **Portable.** Put it in its own folder and run it. |
| `SHA256SUMS.txt` | Checksums of both. |

The installer asks for administrator rights. It installs to `Program Files\Serverus`, adds a Start Menu shortcut and a Windows Firewall rule for **Private** and **Public** networks (so Windows does not ask, with a dialog a gamepad cannot answer; on a public Wi-Fi, others there can reach the sign-in page), and offers two optional tasks:

- **Create a desktop shortcut.**
- **Start Serverus in the background when Windows starts:** only the tray icon appears, with no browser and no window.

The installer follows your Windows display language. To choose another, run it with `/LANG=english`, `spanish`, `japanese`, `portuguese` or `french`.

A newer installer upgrades in place. From 1.3.0 on, an admin can also update from **Settings → About**; copies of 1.2.0 or older need one manual install. Uninstalling keeps your settings and database unless you choose to delete them, and never touches your songs folder.

## Verifying downloads

Run this in the folder holding the download (use `Serverus.exe` for the portable version):

```powershell
(Get-FileHash .\Serverus-Setup-1.7.0.exe -Algorithm SHA256).Hash.ToLower()
```

The result must match that file's line in `SHA256SUMS.txt`.

**Why does Windows say "Unknown publisher"?** Serverus is not signed with a commercial Authenticode certificate, so the UAC prompt and SmartScreen cannot name a publisher. Verify the checksum before running it, or [build it from source](#building-from-source-and-packaging).

## First-time setup

1. Install Clone Hero and launch it once, so Serverus can find your songs folder.
2. Start Serverus. Your browser opens <http://localhost:8080>.
3. In the setup wizard, choose **Create Network** (your first PC) or **Join Network** (every other PC), then pick your songs folder and sync mode:
   - **Read and write** (default): publishes and receives changes.
   - **Read only (mirror)**: receives changes and never publishes its own; only what is played on it shows on the other PCs.

With the portable version, allow Serverus when Windows asks: on **Private networks**, and also on **Public** ones if Windows calls your network that (it often does for new Wi-Fi and for NordVPN Meshnet). Without this, phones and other PCs cannot connect.

## The tray icon

Serverus keeps running in the system tray after you close the browser. Windows may put the icon behind the **^** arrow on the taskbar.

- **Click** the icon to open Serverus.
- **Right-click** it for **Open Serverus**, **Open Log File** and **Quit Serverus**.

Launching Serverus again while it is running just reopens the web app.

## Using Serverus

### Pair another PC

- **Request to Join (recommended).** On the new PC, pick the network found on your LAN, or enter its address. Then, on the admin's device, open **Settings → Network** and approve the request only if the pairing codes match.
- **Join Code.** Paste the code shown under **Settings → Network**. This also works while the other peers are off; the new PC syncs when it can reach one. Treat the code like a password.
- **Remote peers.** Over a VPN such as NordVPN Meshnet, add the peer by address under **Settings → Network → Peers**, for example `http://my-pc.nord:8080`.

### Open on a phone or TV

Select **Phone / QR** (in the ☰ menu on narrow screens) and scan the code from a device on the same Wi-Fi. To install it like an app:

- **iPhone:** Share → Add to Home Screen
- **Android:** ⋮ → Add to Home screen

### Settings

Open **Settings** from the gear button or the ☰ menu. Theme and language are saved to your account on that PC, so they follow you to any browser or phone that connects to it; they do not sync between PCs. UI scale is saved in each browser. Admins can also choose how Serverus opens on its own PC (**Browser tab**, **App window** or **Fullscreen**; **Apply** restarts Serverus there in that mode), and set its setlists folder, YARG channel and folders, score files, game launcher and hotkey, its `Custom` folder, video tools and extra catalog sheets, and what it syncs. Each browser can also choose which views are pinned to the top bar (every view stays in the ☰ menu) and pick its controller icons; themes and icons preview as you move through the list. Some messages from the server are still in English.

### TV and handheld

`--kiosk` opens Serverus fullscreen and `--app` in a window of its own, without tabs or address bar. Both use the Microsoft Edge WebView2 Runtime that Windows 11 and up-to-date Windows 10 already have; without it, Serverus opens Edge, Chrome or Brave instead. For a couch or handheld shortcut, point it at:

```text
"C:\Program Files\Serverus\Serverus.exe" --kiosk
```

With the portable version, use the path to your `Serverus.exe`. Sign in once in that window; it remembers you. **F11** switches between fullscreen and a window. Closing the window leaves Serverus in the tray, and starting it again brings the window back. To skip the shortcut, choose **App window** or **Fullscreen** under **Settings** instead; command-line options take precedence.

While a gamepad is in use, a bar at the bottom shows what each button does. **Menu** opens the ☰ menu with every view and Settings, **View** jumps to the current tab, and **Y** jumps to the audio player and back. In Settings, **B** returns from a panel to the categories.

### Setlists

On the **Setlists** tab, admins create setlists, order their songs and set each speed, and add songs with **Add to setlist** in the Library or Recent. A read-only mirror receives setlists but cannot edit them.

Each PC writes them for the games it has: Clone Hero `.setlist` files in `Documents\Clone Hero\Setlists`, and YARG playlists (without speeds) in its `playlists` folder. Serverus keeps the previous file in `.serverus-backup` and never overwrites one it did not write or import. **Import** brings in those made in the games; YARG's `favorites.json` is never changed. If a running game does not show a change, restart it.

### Visuals and song videos

The **Visuals** view shows the highways and backgrounds in Clone Hero's `Custom` folder; admins add and delete them there. Open a song's card to see its video; admins can add or remove it and set its start offset (song folders only, not `.sng`).

**Visuals → Catalog** lists community sheets with their own credits and notes. Admins download from it: Google Drive and MEGA by themselves, YouTube with `yt-dlp`, which Serverus fetches only after you confirm. Some packs are many gigabytes. Where a download cannot be automated, **Copy link** gives you the address.

To copy them between devices, turn on what each one should receive under **Settings → Network**. Sync only adds files. Update every device to 1.7.0 before adding song videos: 1.6.x replaces the whole song folder when a chart updates.

### Launching games

Admins switch the launcher on per PC under **Settings → Node**. A button in the header then starts Clone Hero or YARG on that PC, even when clicked from a phone. Serverus runs only a local `Clone Hero.exe` or `YARG.exe` from outside the songs folders and the Recycle Bin. It looks for them on its own, remembers a portable copy once it has seen it running, and has **Re-scan** and a path field under **Settings → Clone Hero** and **YARG**. The same tab can set a global hotkey that shows or minimizes Serverus's window, which needs the WebView2 Runtime.

### Downcharter

- **Generate missing difficulties** (in Settings and in Search): **Ask**, **Always** or **Off** for new downloads.
- **Generate difficulties** appears only on songs that lack them, in the Library and in Recent, and shows what will be created first. The Library's **Missing difficulties** filter lists those songs and can generate them all.

Generating changes the chart file, so existing high scores for that song may not carry over. Setlists and playlists follow the new chart. Rescan songs in the game afterwards.

## Files, logs and troubleshooting

| Version | Where `config.json`, the database and the logs live |
|---|---|
| Installed | `%LOCALAPPDATA%\Serverus`, separately for each Windows account |
| Portable | The folder it is started from (`%LOCALAPPDATA%\Serverus` if that is read-only) |

- `serverus.log` is the log. It rotates to `serverus.log.1` at 5 MiB.
- `serverus.log.crash` receives the trace if Serverus crashes; it is normally empty.
- Video tools, if you install them, are kept in a `tools` folder there.
- To move from the portable version to the installed one, quit Serverus and copy `config.json` and `serverus.db` to `%LOCALAPPDATA%\Serverus`.

Command-line options:

| Option | Effect |
|---|---|
| `--app` | Open Serverus in its own window, without tabs or address bar. |
| `--kiosk` | Open that window fullscreen. Wins over `--app`. |
| `--no-browser` | Do not open the browser on startup. Wins over `--app` and `--kiosk`. |
| `--log-stderr` | Also print the log to the terminal (for development). |
| `--config <path>`, `--db <path>` | Use another config file or database. |

### Forgot a password

Quit Serverus from the tray, then run this. A window opens to ask for the new password.

```powershell
# Installed
& "$env:ProgramFiles\Serverus\Serverus.exe" -reset-password -user <name>

# Portable, from its folder
.\Serverus.exe -reset-password -user <name>
```

## Building from source and packaging

Requires Windows (x64), [Go](https://go.dev/dl/) 1.26+ and [Node.js](https://nodejs.org/) with npm.

```powershell
.\scripts\build.ps1              # dist\Serverus.exe
.\scripts\build.ps1 -Installer   # also dist\Serverus-Setup-1.7.0.exe
```

Both write `dist\SHA256SUMS.txt`. The installer needs [Inno Setup](https://jrsoftware.org/isdl.php) 6.3 or newer. If PowerShell blocks the script, run `powershell -ExecutionPolicy Bypass -File .\scripts\build.ps1`.

```powershell
go test ./...
```

The icons, installer images, social preview and Windows version info are committed. To regenerate them, run `go run ./scripts/genassets` from the repository root. After changing the banner's wording, run `scripts\genassets\textmask.ps1` first.

## Credits & Acknowledgments

Serverus shows the same list, as plain text, under **Settings → About → Credits**.

### Core Open-Source Stack & Dependencies

| Project | License | Used for |
|---|---|---|
| [Go](https://go.dev) | BSD-3-Clause | The server, tray app and Windows integration |
| [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) | BSD-3-Clause | SQLite in pure Go, the only direct Go dependency |
| [SQLite](https://sqlite.org) | Public domain | The database engine behind that driver |
| [React and React DOM](https://react.dev) | MIT | The web app's interface |
| [Vite](https://vite.dev) and `@vitejs/plugin-react` | MIT | Building the web app |
| [Tailwind CSS](https://tailwindcss.com) and `@tailwindcss/vite` | MIT | Styling |
| [TypeScript](https://www.typescriptlang.org) | Apache-2.0 | Type checking |
| [qrcode](https://github.com/soldair/node-qrcode) | MIT | The QR code for phones |
| [Kenney Input Prompts](https://kenney.nl/assets/input-prompts) | CC0-1.0 | The controller button glyphs |
| [DefinitelyTyped](https://github.com/DefinitelyTyped/DefinitelyTyped) (`@types`) | MIT | Type definitions for React and qrcode |

Their own dependencies are listed in [go.mod](go.mod) and [web/package-lock.json](web/package-lock.json). The full license texts of everything that ships in `Serverus.exe` are in [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt), which the installer puts beside it and **Credits** shows under **Full license texts**.

### Community Inspirations & Format References (No Code, Logos, or Binaries Copied)

- **[enchor.us](https://www.enchor.us) / Chorus Encore** (online service): community chart search and metadata.
- **[RhythmVerse](https://rhythmverse.co)** (online service): optional live community chart source, off by default. Serverus queries it only when you search and never crawls or copies its catalog.
- **[Clone Hero Chart Manager](https://github.com/xlzipx/clone-hero-chart-manager)** (MIT, Copyright ZIPEEK): UX inspiration for compact song rows, search filtering flows and library management ideas, which Serverus reimplements from scratch. It also documents the Clone Hero `.setlist` layout, which its authors checked against a file made by the game.
- **[clonehero-setlist-tool](https://github.com/larsjuhw/clonehero-setlist-tool)** and **[Clone Hero Companion](https://github.com/Cr4zySh4rk/clone-hero-companion)** (GPL-3.0): read only to cross-check the `.setlist` layout.
- **[scan-chart](https://github.com/Geomitron/scan-chart)** (MIT): consulted on which chart file is hashed when a song folder has several.
- **[EMHX-downcharter-generator](https://github.com/IagoHale/EMHX-downcharter-generator)** by IagoHale (no license stated): the conceptual basis for Serverus's own downcharter, a clean-room Go implementation.
- **Public `scoredata.bin` parsers**, consulted for the layout of Clone Hero's score file: [story-hero](https://github.com/jphastings/story-hero) (no license stated), [DMBot](https://github.com/jpetersen5/DMBot) (Apache-2.0), [d-level-tracker](https://github.com/Staycation44/d-level-tracker) (GPL-3.0), [clonehero-score-exporter](https://github.com/Staycation44/clonehero-score-exporter) (GPL-3.0) and [CH_HiScore](https://github.com/Dr-Goofenthol/CH_HiScore) (no license stated).
- **[webview/webview](https://github.com/webview/webview)** (MIT, Copyright Serge Zaitsev and Steffen André Langnes): consulted for how the WebView2 Runtime is started without Microsoft's loader DLL. The [Microsoft Edge WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) Runtime is used as installed on the PC and is not bundled.
- **[YARG](https://github.com/YARC-Official/YARG)** and **[YARG.Core](https://github.com/YARC-Official/YARG.Core)** (LGPL-3.0), and the **[YARC Launcher](https://github.com/YARC-Official/YARC-Launcher)** (YARG License 1.0): public format references only, for playlists, scores, chart hashes and launcher settings. No code, logos, assets or binaries of theirs are copied or bundled.
- **Community spreadsheets**, built into the catalog: *Performance Mode Videos for Clone Hero* by thardwardy, *Wasting Disk Space Since 2021* by sage2001 and moocartoons' *Music Video Time Codes*, plus any public sheet an admin adds. Serverus reads their links and shows each entry with the sheet's own credits and notes. No sheet, video or file of theirs is bundled: downloads come from the Google Drive, MEGA and YouTube addresses the sheets give.

### Optional Tools (Downloaded Only on Request, Never Bundled)

- **[yt-dlp](https://github.com/yt-dlp/yt-dlp)** (Unlicense): downloads the video of a catalog entry from YouTube.
- **[Deno](https://github.com/denoland/deno)** (MIT): the JavaScript runtime yt-dlp needs for YouTube, installed only where no compatible runtime is found.

An admin confirms before either is downloaded from its official GitHub release, and each is checked against its SHA-256 checksum.

Thanks to the Clone Hero and YARG communities: the chart authors, spreadsheet curators and custom highway and venue creators whose work this is all about.

### Independence & License Note

Serverus is an independent project by JuJoAr Labs, released under the [MIT License](LICENSE). It is not affiliated with or endorsed by Clone Hero, YARG, YARC, enchor.us or RhythmVerse.

Serverus is **credit-first**: song results name the charter, and the community catalog shows each sheet's own credits and notes.
