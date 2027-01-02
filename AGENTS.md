# AGENTS.md — Serverus

## Status
**v1.7.0 complete** (v1.0: Phases 1–4 plus the downcharter from Phase 5; v1.1 to v1.7: see the Future Roadmap). On real hardware, only the Auto-Update from 1.3.0 to 1.5.0 on a ROG Ally has been verified so far; the real-game and other real-hardware checks are still open: see the **v1.5.0 validation checklist** below. Also pending: a manual pass with a real screen reader and a physical Xbox pad, and the "Still to check" items under v1.4.0. The v1.6.0 to v1.7.0 checks are the "Still to check" items under those versions. Planned work is in the Future Roadmap below. Releases follow the Release Checklist below, with notes taken from `CHANGELOG.md`. Build them with `scripts/build.ps1` (which also writes `dist/SHA256SUMS.txt`); icons, installer images, the social preview and Windows metadata come from `scripts/genassets`.

## Project Vision
**Serverus** is a self-hosted, single-binary platform (*source of truth*) to manage, request, and synchronize rhythm game song libraries across multiple devices.
- **Initial game (MVP):** Clone Hero (`game_id = "clone-hero"`).
- **Planned extensibility:** Beat Saber (and other rhythm games) via per-game directories and external providers scoped by `game_id`.

### Deployment & First-Run Experience
- **Single Executable (`serverus.exe`):** One binary runs every node, with the React UI embedded via `//go:embed`. There is no separate server or client role: all nodes in a network are equal peers.
- **Prerequisite Recommendation:** Recommend installing and launching Clone Hero at least once before running Serverus so the game generates its configuration (`settings.ini`) and data directories for automatic detection.
- **Zero-config Setup Wizard:** Configuration is stored in `config.json` (with optional `.env`/env overrides for development).
  - If `config.json` is missing (`mode: "unconfigured"`), launching Serverus starts a local HTTP server and opens it in the default browser (`--no-browser` to skip), letting the user **Create Network** (new network, first admin, Join Code) or **Join Network** (paste a Join Code), then pick from auto-detected Clone Hero song folders (reading `settings.ini`, Windows Registry, `PlayerData\Songs`, and standard `Documents` paths) or browse via the modern native OS Explorer folder picker (`IFileOpenDialog` / `FOS_PICKFOLDERS` on Windows).
  - Each node chooses its own `sync_mode`: `read_write` (default; publishes and receives changes) or `read_only` (mirror; receives changes and never publishes its own, apart from the play history of that PC).
  - Peers are found by LAN auto-discovery or added manually by address (VPN / NordVPN Meshnet). Joining works online, or offline by pre-linking so the node syncs when a peer becomes reachable.
  - Once configured, subsequent launches start directly in the saved mode.
- **Background App (Windows):** Release builds use the GUI subsystem, so no terminal window ever opens; a system tray icon opens the app, opens the log or quits. Child processes must be started without a console (`noConsole` in `internal/server`). Logs go to a rotating `serverus.log` (`--log-stderr` also prints them).
- **Launch Modes (Windows):** Browser tab (default), App window or Fullscreen. App window (`--app`) and Fullscreen (`--kiosk`) are Serverus's own native window. `--kiosk` wins over `--app`, and `--no-browser` wins over both at startup (nothing is opened until the tray or a second launch asks). The mode can also be saved per PC in Settings (see v1.2); `--app`, `--kiosk` and `--no-browser` take precedence over it. The tray's "Open Serverus" uses its own process's flags, else the saved mode; a second launch hands over to the running instance, which opens its window in the mode the second launch named, else its own.
  - **Native window** (`internal/window`): Microsoft Edge WebView2 through plain Win32 and COM calls from Go, with no cgo, no dependency and no `WebView2Loader.dll`: the installed runtime is found in the registry and started through `CreateWebViewEnvironmentWithOptionsInternal` of its own `EmbeddedBrowserWebView.dll`, which is not a documented API. It loads `http://127.0.0.1:<port>` from its own profile, `%LOCALAPPDATA%\Serverus\webview2` (login, UI scale and `window.json`, the window's position), and allows audio without a click. It has no address bar: other sites open in the default browser, and other navigations are refused.
  - **Fullscreen** is borderless Win32 fullscreen, switched with F11 (the header button was removed in v1.6). Copy buttons ask the window over `window.chrome.webview` (`web/src/webview.ts`, `internal/window/clipboard*.go`), since WebView2 never answers the page's own clipboard write after one. A browser allows neither, so there a gamepad shows the address to copy by hand.
  - **Lifecycle:** closing the window ends WebView2 and leaves Serverus in the tray; quitting and updating wait for the browser process to end. Page focus, which the gamepad needs, is only taken while the window is in the foreground. An update that closes the window reopens it (`-reopen-window`).
  - **Fallback:** without the WebView2 Runtime, or if the window cannot be made, both modes open in Edge, Chrome or Brave (`--app=<url>`, plus `--start-fullscreen`; the first found in `ProgramFiles`, `ProgramFiles(x86)`, `LOCALAPPDATA`, then `PATH`), else in the default browser, with a warning in the log. That uses `%LOCALAPPDATA%\Serverus\browser-profile` and the autoplay switch; there, close the window before switching between the two modes. A second launch that cannot reach the running instance opens this way too.
  - `--kiosk` is not Chromium's `--kiosk`, which leaves no way out without Alt+F4 and is documented as InPrivate in Edge.
- **Data Directory (Windows):** An installed copy (marked by `installed.ini`) or one in a read-only folder uses `%LOCALAPPDATA%\Serverus`, per user; a portable copy uses the folder it is started from.
- **Same-Machine Optimization:** A node running on the PC used to play points its `clone-hero` songs directory directly at the game's `Songs` folder, so no second copy of the library is needed.

---

## Tech Stack
- **Backend & Sync Client (Go 1.26+):**
  - Standard library first: `net/http` (using Go 1.22+ method/path routing), `crypto/sha256`, `encoding/json`, `embed`, `log/slog`, `testing`.
  - Database: SQLite via pure-Go driver `modernc.org/sqlite` (no CGO/C++ compiler required on Windows).
  - Windows integration (tray, Recycle Bin, the WebView2 window) is hand-written on `syscall`: no cgo and no wrapper libraries.
- **Frontend (`web/`):** React + Vite + TypeScript + Tailwind CSS (mobile-first PWA + keyboard/Xbox gamepad navigation via browser Gamepad API for handheld PCs, plus local `/setup` and client status views), built into static files and embedded into the Go binary for release builds.

---

## Architecture & Agent Rules
1. **Language Convention:**
   - All code, identifiers, comments, logs, documentation, and Git commit messages must be written in **English**.
2. **Minimalism & Anti-Bloat (YAGNI):**
   - Prefer the Go standard library and simple, explicit code over third-party frameworks or abstractions.
   - Keep files small and focused (ideally < 200 lines) to stay friendly to local LLM context windows.
   - Never add a Go dependency if stdlib covers the requirement cleanly.
3. **Multi-Game Ready Without Over-Engineering:**
   - Every catalog, download, and manifest record includes `game_id` (initial value: `"clone-hero"`).
   - Game-scoped routes: `GET /api/games/{gameId}/manifest`, `GET /api/games/{gameId}/songs`.
   - Do not implement Beat Saber logic yet; only keep schema and interfaces ready.
4. **Provider Adapter Pattern:**
   - External song sources live in `internal/providers/` implementing a `SongProvider` interface (`GameID()`, `ProviderID()`, `Search(...)`, `Download(...)`).
   - First provider (Phase 2): `enchor.us` for `clone-hero`.
5. **Asynchronous Downloads:**
   - Downloads never block HTTP handlers. Process via a SQLite-backed queue (`pending`, `downloading`, `completed`, `failed`) using Go goroutines.
6. **Versioned Migrations:**
   - Store SQL migrations in `internal/db/migrations/` (`001_init.sql`, etc.), embedded via `//go:embed` and applied automatically on startup.
7. **Decoupled, Swappable UI (API-First & No Hardcoding):**
   - Treat the Go backend as a strict JSON REST API so `web/` can be redesigned or replaced independently at any time.
   - Inside `web/`, keep HTTP calls in `src/api.ts` and stateful logic in custom hooks, leaving view components purely presentational.
   - Centralize visual styling (colors, surfaces, borders, accents) in CSS custom property design tokens so themes or UI overhauls require minimal edits.
   - Never hardcode machine paths, game lists, or host capabilities in the frontend—always fetch them from backend endpoints.
8. **Strict Scope & Verification:**
   - Work strictly on the active phase. Do not scaffold files for future phases unless explicitly requested.
   - Write unit tests with Go's standard `testing` package (`*_test.go`) for every new package/handler and run `go test ./...` before marking any step complete.
   - Never hardcode secrets or machine-specific paths.
   - Update the Roadmap section in this file whenever a phase is completed.
9. **Credits Maintenance:**
   - Whenever a new community source, spreadsheet catalog or MIT reference project is integrated, update the **Credits & Acknowledgments** section of `README.md` and the in-app list (`web/src/views/settings/credits.ts`) in the same release, plus `NOTICE`/`LICENSE` if its license requires it.
   - After adding or upgrading a dependency or the Go toolchain, run `npm run notices` (in `web/`) to regenerate `THIRD_PARTY_NOTICES.txt`, which ships in the installer and inside the binary.
10. **Canonical Song Cards:**
   - All song-list views (Library, Setlists, Search, Downloads, Recent, and future ones) MUST use the canonical collapsible card (`web/src/components/song/SongCard.tsx`, which shows `SongDetail.tsx`), with Clone Hero rich text stripped from names. Do not build a second variant.
   - Closed, it shows only the cover, title, artist, charter, `E/M/H/X` difficulties, instruments and what cannot wait (a download's progress or status, "In library", a play's time and score). It holds **no action buttons**: those, and the other details (`SongFacts.tsx`, duration included), are for the open card. Closed, it is one D-pad stop.
   - "Generate difficulties" (`GenerateButton`) is rendered only for an admin and only when the server says `needs_downchart`; never a disabled placeholder. The browser never decides eligibility itself.

11. **No External Links In The App:**
   - The web UI has no external links or external browser launches anywhere (no external `<a href>`, `target="_blank"` or `window.open`), so that users are never pulled out of the app or the native WebView2 window.
   - Show a reference as static text. Where the user needs the address, add a **Copy link** button (`CopyButton` with `address`, which shows the address to select by hand if the clipboard is refused).

12. **Score Card Is Phone-Only:**
   - The score card button is on **Recent** rows only, and only on a phone (`web/src/hooks/usePhone.ts`).
   - Never in the Serverus WebView2 window, nor with the **TV** UI scale. Else a phone by its browser (`userAgentData.mobile`, or an Android Mobile, iPhone or iPod User-Agent, also on its side) or a viewport narrower than 640px.
   - So desktops and Windows handhelds (854×480 and up) do not offer it. Do not add another entry point.

---

## Roadmap
- [x] **Phase 1 (Server Core & Config):** Go module setup (`go.mod`), `config.json` loader/state (`unconfigured` / `server` / `client`), SQLite setup (`modernc.org/sqlite`) with embedded `001_init.sql` (`songs` and `downloads` tables with `game_id`), `clone-hero` directory scanner (supporting `.sng` files and song folders with SHA-256 hashing), and `net/http` endpoints `GET /api/health`, `GET /api/config/status`, and `GET /api/games/{gameId}/manifest` with `go test ./...`.
- [x] **Phase 2 (Providers & Download Queue):** `SongProvider` interface, `EnchorProvider` (`enchor.us`), search endpoint, async goroutine download worker with SQLite queue and progress reporting, song file download endpoint for clients, plus structured logging (`log/slog`) with rotating file output and HTTP/worker panic recovery.
- [x] **Phase 3 (Users, Mobile Web App & Setup Wizard):** Migration `002` for `users` (`admin` / `user`), `song_requests` (`pending` / `approved` / `denied`), and `play_history` (`game_id`, `song_id`, `device_name`, `played_at`). First `admin` created in `/setup` with Clone Hero auto-detection (`settings.ini`, Windows Registry, `PlayerData\Songs`, `Documents` paths, recommending installing/running the game first) and modern native Windows Explorer folder picker (`IFileOpenDialog` / `FOS_PICKFOLDERS`). `user` can browse, search, view recently played, and submit song requests; `admin` can approve/deny requests (enqueuing downloads), download directly, delete songs (disk + DB, including from recently played), trigger rescans, and manage users. Visitors can self-register an account request, which an `admin` approves (optionally overriding the requested role) or denies. Add `POST/GET /api/games/{gameId}/plays` and local `currentsong.txt` watcher for Server + Local Play mode. Decoupled, theme-tokenized React + Vite + Tailwind UI (`web/`) covering `/setup`, mobile song browser/requests, recently played by device, admin moderation, download queue status, and Xbox gamepad navigation (`navigator.getGamepads()`: D-pad/stick focus, `A` confirm, `B` back, `LB`/`RB` tabs, `X` quick delete with confirmation, contextual button-hint footer when a gamepad is active).
- [x] **Phase 4 (Decentralized Mesh P2P, Reliability & Single-Binary Build):**
  - **Equal peer nodes:** no master server. Each node has its own `sync_mode`, `read_write` (default) or `read_only` (mirror: receives changes, never publishes its own, apart from the play history of that PC since v1.4), clearly explained in the UI. Nodes join with a shared **Join Code** (`network_id` + `network_key`); all peer-to-peer requests are HMAC-signed.
  - **Discovery:** LAN UDP auto-discovery plus manual peer addresses for VPN/internet (NordVPN Meshnet), supporting both online join and offline pre-linking.
  - **Full cluster sync:** UUID `sync_id` + `updated_at` + `tombstones` for songs, users, requests, play history, and internal in-app notifications. Song files are transferred with SHA-256 verification; matching songs are not downloaded again.
  - **Deletion propagation** (including manual folder/file deletes in OS Explorer) with a **bulk-delete safety brake:** if >= 5 songs disappear in a single scan/batch, pause propagation and prompt the admin in the UI to confirm or to restore from peers.
  - **Reliability:** `internal/diskspace` (256 MiB safety margin, `507` / disk-full cleanup, pause sync while a drive is full), login and registration rate limiting, `--reset-password` CLI recovery, and an in-app notification center (admin and user alerts).
  - **Packaging:** optional `device_name` and `currentsong.txt` watcher on any node, and `scripts/build.ps1` embedding `web/dist` via `//go:embed` into a standalone `dist/Serverus.exe` with icon and version info. On Windows, startup opens the browser (`--no-browser` to skip) and a second launch reopens the running instance. Runs in the system tray without a console, ships with an English Inno Setup installer (`scripts/installer.iss`) and SHA-256 checksums. (`--app` / `--kiosk` did not ship in v1.0; see the Future Roadmap.)
- [ ] **Phase 5+ (Expansion):** see the Future Roadmap. Its local EMHX downcharter (`internal/downcharter`, a clean-room Go implementation crediting `IagoHale/EMHX-downcharter-generator`) shipped in v1.0.

---

## Future Roadmap

### v1.1 (complete, version 1.1.0)
- **Rich `enchor.us` Result Cards (done, v1.1 Phase 3):** Collapsible cards with album art, metadata and instrument/difficulty/intensity badges; the details panel shows duration and offset, average NPS, maximum NPS and note count per instrument and difficulty, and chart feature chips. Metadata is parsed in `internal/providers/enchor_metadata.go`; enchor.us sends no average NPS, so it is derived as on their site (notes / first-to-last-note time). The card's action row holds the download status, speed and Cancel.
- **UI Themes (done, v1.1 Phase 1):** Five themes (Studio Teal default, Light, Midnight Stage, Obsidian Amber, High Contrast), picked in Settings. Tokens live in `web/src/themes.css`; a new theme also needs its id in `web/src/hooks/useTheme.ts`, in the inline script of `web/index.html` and in `internal/server/preferences.go`.
- **Settings View & Preference Sync (done, v1.1 Phase 1.5):** A full-width Settings view (header gear button or Account Menu) holds theme, UI scale, the difficulty preference, password change and node info. Theme and language are stored per user (`GET`/`PATCH /api/me/preferences`, also in `/api/auth/me` and login), writable on read-only nodes and not replicated between mesh nodes. UI scale stays in each browser.
- **Multi-language Support (i18n) (done, v1.1 Phases 2 and 6):** English, Spanish, Japanese, Portuguese and French, selectable in Settings and saved in the `language` preference (empty follows the browser locale). The typed module is `web/src/i18n/`: all UI copy goes through `t()`, with a key in `en/` and in every other dictionary; `npm run check:i18n` (in `web/`) verifies keys, placeholders and empty text. A new language also needs `Preferences['language']` in `web/src/types.ts` and `internal/server/preferences.go`. The Windows installer is localized too (below). Still open: server-generated text (API errors, notifications, download notes, downchart warnings, sync errors), which is still English.
- **Accessibility & Gamepad (done, v1.1 Phases 1 and 5):** High-contrast theme, `prefers-reduced-motion`, a shared focus ring, ARIA on dialogs and live regions, a skip link, and row-aware D-pad navigation. Still open: a pass with a real screen reader and a physical Xbox pad.
  - `web/src/hooks/useFocusKeeper.ts` keeps focus off `<body>` when a control is removed or briefly disabled. Long-running or idle buttons use `aria-disabled` instead of `disabled`, with a guard in the handler.
  - A list row that may hold no control takes `data-row` and `tabIndex={-1}`, so that the D-pad can reach it.
- **Downloads (done, v1.1 Phase 4):** Cancellation (`POST /api/games/{gameId}/downloads/{id}/cancel`) and live bytes and speed on the Downloads view and result cards. Admins cancel any download; a `user` only one queued for their own approved request. A cancelled job is stored as `failed` with the message `cancelled` and reported as `cancelled`; once the song is saved and being indexed it can no longer be cancelled.
- **Network Diagnostics (done, v1.1 Phase 4):** Admins see each peer's round trip in the Network view, timed on the signed `/api/mesh/ping` in the background (every sync interval, after each cycle and on `POST /api/mesh/latency`). Measurements are kept in memory only.
- **Launcher Modes (done, v1.1 Phase 5):** `--app` and `--kiosk` browser modes for dedicated living-room and handheld setups (such as Scarlett), with Serverus still running in the background. See Launch Modes above; code in `cmd/serverus/launchmode.go` and `browser*.go`.
- **Packaging (done, v1.1 Phase 6):** `scripts/installer.iss` installs and uninstalls in the five UI languages (`/LANG=english|spanish|japanese|portuguese|french`; Portuguese is Brazilian). It must stay UTF-8 with BOM; new installer text needs a `[CustomMessages]` key in every language. Choosing to delete data on uninstall also removes `browser-profile`, closing an open `--app`/`--kiosk` window first. Version bumps: see the Release Checklist.

### v1.2 (complete, version 1.2.0)
- **GitHub Actions CI/CD (done, v1.2 Phase 1):**
  - `.github/workflows/ci.yml` runs on Windows for pushes to `main` and `release/**` and pull requests to `main`: type check, `check:i18n`, web build, `go vet`, `go test` and a smoke build.
  - `.github/workflows/release.yml` runs on `v*.*.*` tags: the same checks, a tag/version match, the installer build and checksum verification, then a GitHub Release (notes from `scripts/release-notes.ps1`) that stays a draft until all three files are uploaded and is then published as Latest. A run that fails deletes its draft. A manual run is a dry run by default (files uploaded as an Actions artifact, no release); with it off, a run from a branch leaves a draft. The optional `RELEASE_WEBHOOK_URL` secret sends an alert with the release's link.
  - Not included: build attestations.
- **`enchor.us` Advanced Search (done, v1.2 Phase 2):** A collapsible "Filters" panel beside the search box, with removable chips for the active filters and "Load more" paging (25 per page). Filters work with an empty search box.
  - **Filters:** title, artist, album, genre and charter (each with Exact); instrument, difficulty and drum type; intensity, length (minutes) and year ranges; sort order; and the features Solo Sections, Lyrics, Forced Notes, Tap Notes, Open Notes, Video Background and Vocals.
  - **Contract** (verified live; [API reference](https://docs.enchor.us/share/t5o47xcvg9/p/chorus-encore-api-mw9yIWymT0)): keyword, instrument, difficulty, drums and sort use `POST /v1/search`; text fields, features and ranges use `POST /v1/search/advanced`. Requests send `source: "api"`. Code in `internal/providers/search.go` and `enchor_search.go`, `internal/server/search.go`, `web/src/components/search/` and `web/src/hooks/useSearch.ts`.
  - **Keyword with filters:** the advanced endpoint has no keyword. The search box then matches titles only, or is ignored if Title is filled in, and the UI says so.
  - **Upstream rules:** vocals is a feature, not an instrument; drum searches send `drumsReviewed: false`, since the default hides most drum charts; intensity with no instrument matches any instrument; advanced searches are limited upstream (one at a time server-wide), reported as 429 or 504.
  - **Supported upstream, not exposed:** the Exclude flag, average and maximum NPS, Modified After, hash and track hash, Roll Lanes, 2x Kick, Chart Issues, Modchart, "without this feature" toggles and a reviewed-drums switch.
- **Song Rows, Audio Preview & Library (done, v1.2 Phase 3):** Inspired by CHM and written from scratch; none of its code, icons, logos or GPL/LGPL binaries are used.
  - **Search rows:** compact cards with a cover that plays a preview, artist and album links that filter the search, `E/M/H/X` pills, five intensity meters, an owned badge, `Hide owned` and `Sort by`; NPS, note counts, feature chips and downchart options stay under Details.
  - **Owned:** the server marks each result `exact` (a completed download of that chart, still in the library), `song` (same normalized artist and title; `2x bass` versions stay distinct) or empty (`internal/server/owned.go`). Hiding is done in the browser.
  - **Audio preview:** play/pause, stop and volume in a floating bar, one song at a time; no timeline scrubber. A gamepad reaches the bar with `Y`. enchor.us charts are read with HTTP Range and unmasked on the fly, never downloaded whole, start at `preview_start_time` and stop after 30 s (`internal/providers/enchor_preview.go`). Library songs play from folders or `.sng` files (`internal/server/media.go`, `internal/media`, `internal/sng`). Stems stay on separate `<audio>` elements; only the first three stream and the rest are fetched whole, one at a time, because a browser opens only six connections per server (`web/src/hooks/player.ts`).
  - **Windows file locks:** library media is opened anew for every read, and deleting a song waits for reads in progress (`media.Exclusive`), so playback never blocks a delete.
  - **Library:** cover art (`GET /api/games/{gameId}/songs/{songId}/art`) and server-side paging on the manifest (`q`, `page`, `page_size` of 10, 20 or 25; without them the manifest is unpaged).
  - **Fullscreen:** a header button where the Fullscreen API exists (removed in v1.6), a `fullscreen` PWA manifest with a `standalone` fallback, and safe-area insets. Below 26rem, `Phone / QR` moves into the account menu to make room.
  - **Launch Mode:** admins pick Browser tab, App window or Fullscreen for this PC (`GET`/`PATCH /api/node/launch-mode`, `launch_mode` in `config.json`, not synced).

### v1.3 (complete, version 1.3.0): Sources, Library Tools & Auto-Update
- **Auto-Update & Safe Deletion (done, v1.3 Phase 1):** With the Go standard library only. Copies of 1.2.0 and older have no updater, so the step to 1.3.0 is manual.
  - **Checking:** `internal/updater` asks the GitHub Releases API (`jujoar/serverus/releases/latest`) with `If-None-Match`, 15 s after startup and every 24 hours while this node is in a network. Admins also have "Check for updates" and a per-node opt-out (`disable_update_check`) in Settings → About (`GET`/`PATCH /api/node/update`, `POST .../check`, `POST .../install`). Release notes are shown as text only.
  - **Verification and safety:** only an admin installs, never while a download or a sync transfer is running (checked again after the download). The file must match its line in the release's `SHA256SUMS.txt` before it is used. The sums come from the same release, so this protects against a damaged download, not against a compromised release.
  - **Installed mode** (`unins000.exe` or `installed.ini` beside the executable): runs the new `Serverus-Setup-<ver>.exe /SP- /SILENT /SUPPRESSMSGBOXES /NORESTART /CLOSEAPPLICATIONS` with `/DIR`, `/LOG` and one `/SERVERUSARG=` per startup flag. Windows asks for elevation on that PC, and Serverus keeps running until the installer closes it. `RestartApplications=no` stays: the relaunch is a `[Run]` entry in `scripts/installer.iss` with `runasoriginaluser`, run only when `/SERVERUSARG=` is present, with `DeinitializeSetup` (in `scripts/installer-code.iss`) as a fallback if setup fails after closing Serverus, so that it is not left stopped (it starts whichever version is then on disk: Inno Setup does not put back a file it has already replaced). The relaunch is done by the new installer, so it works for updates to 1.3.0 or later.
  - **Portable mode:** the running `Serverus.exe` is renamed to `Serverus.exe.old`, the new one takes its place and is started with the same flags once the old server has stopped; `.old` is deleted at the next startup.
  - A relaunched process gets `-after-update`, so that it opens no second browser window.
  - **Recycle Bin:** deleting a song, by hand or from a peer, moves it to the Recycle Bin (`SHFileOperationW`), or deletes it for good if this PC is set so (`delete_mode`, `GET`/`PATCH /api/node/delete-mode`, not synced). Where Windows would destroy the files instead (network, removable and no-bin drives, a disabled bin, long paths, folders larger than the bin), nothing is deleted: a manual delete returns `recycle_unavailable`, and a synced one keeps the song and notifies the admins once. Code in `internal/recycle`; Windows on amd64 and arm64 only.
  - **Restore:** a song restored into `Songs/` clears its tombstone and gets a newer `modified_at`, so peers take it back instead of deleting it again. A node in a network notices it at its next sync; otherwise a rescan or restart does.
  - Tests never use the real bin: packages that delete songs replace `recycle.Trash` in `TestMain`.
- **Batch Downloads, Link Resolver & Import (done, v1.3 Phase 2A):** With the Go standard library only.
  - **Link resolver** (`internal/downloader/resolve`, shared by any provider and the v2.0 spreadsheets): `Classify` compares parsed hostnames (exact or subdomain), never substrings. Direct: `.sng`/`.zip` links, `files.enchor.us`, Google Drive files, Dropbox file links (`dl=1`) and link shorteners. Manual: MEGA, MediaFire, Drive and Dropbox folders, anything else. `Client.Open` follows at most 8 redirects, judging each, answers Drive's virus-scan form once and refuses a web page where a file should be.
  - **SSRF guard:** every connection is checked against the address dialled, after DNS: no private, loopback, link-local, CGNAT (`100.64/10`, which NordVPN Meshnet uses) or other special ranges, and no proxy.
  - **Chart files** (`internal/downloader/archive`): a `.zip` or `.sng` is checked and unpacked in a `.serverus-import-*` folder, which scans and peers ignore, then renamed into `Songs/` without replacing anything. Paths that leave the folder, links and repeated names reject the whole archive; 2 GiB a file, 4 GiB unpacked and 5000 entries are the limits. It needs `song.ini` with `notes.chart`/`notes.mid`, or an `.sng` with notes. `.7z`, `.rar` and `.rb3con` are refused; no external tool is run. `FromURL` (resolve, then unpack) has no caller until Phase 2B, as enchor.us serves `.sng` itself.
  - **Search results** carry `direct_download` and `download_host`. The UI has a `Direct downloads only` toggle, and a manual result cannot be picked or downloaded.
  - **Batch downloads** (admins): `POST /api/games/{gameId}/batch-downloads`, 1–200 songs, each reported `queued`, `skipped` (`duplicate`, `already_queued`, `in_library` for that very chart) or `failed`. A checkbox per result, `All`, and a bar that sticks to the top. The default download list keeps every queued or running job, however old.
  - **Import** (admins): `POST /api/games/{gameId}/library/import`, multipart, up to 20 files, with the `X-Serverus-Upload` header so that another site cannot post it. Charts the library already has (same hash) are not added again; the rest are scanned at once and sync like any song. An update waits for a running import. UI: drop files on Library or Downloads, or `Import files`. A browser opens no file dialog for a gamepad press, so the app says to use touch, mouse or keyboard.
  - **Gamepad:** `Y` goes through what floats over the page: player, import notices, stuck batch bar.
- **Sources (done, v1.3 Phase 2B):** With the Go standard library only.
  - **RhythmVerse** (`internal/providers/rhythmverse*.go`): optional, live and off by default; `enchor.us` stays primary and always available. Admins switch it on per node in Settings → Account & Sources (`GET`/`PATCH /api/node/sources`, `rhythmverse_search` in `config.json`, not synced). A disabled source is refused for search, download, batch and request approval.
    - **Endpoint:** unofficial, `POST https://rhythmverse.co/api/all/songfiles/search/live` (form fields; 25 per page; text of at least 3 characters). There is no public contract, and the site's `robots.txt` disallows automated crawling: query it only when a user searches, one page at a time, at least 500 ms apart, with a 10 s timeout. **Never crawl it, cache its catalog or ship a snapshot of it.**
    - **Filters:** the text, difficulty, intensity (its rating minus 1), length and year filters are applied to each page after it arrives. Drum type and chart features other than Vocals are not supported: it is then left out with a warning.
    - **Downloads:** `direct_download` needs a host the Phase 2A resolver can fetch, a Clone Hero or Phase Shift chart and a `.zip` or `.sng` file. Anything else (MEGA, MediaFire, folders, `.rb3con`, `.rar`, `.7z`, Rock Band formats) is manual: the card copies the page's address, batch downloads skip it, and it cannot be downloaded or requested. No third-party audio preview: a row plays only the library's own copy.
    - **Song IDs** are signed and self-contained (key derived from the network key), so no URL sent by a client is ever fetched and no table is needed.
  - **Both sources** (`provider=all`, `internal/server/search_all.go`): searched at the same time. A failure of RhythmVerse becomes a warning beside the `enchor.us` results. Duplicates share `match_key` (normalized artist, title, charter, each instrument's levels and intensity, and expert-only), and the `enchor.us` chart wins; a chart with any of these unknown is never merged (`internal/providers/match.go`, `merge.go`). The source selector (`enchor.us` / `RhythmVerse` / `Both`) is kept in each browser and defaults to `Both`.
  - **Spotify playlist import** (admins): public playlists only, read from `open.spotify.com/embed/playlist/{id}` (`__NEXT_DATA__`, about 100 tracks; `internal/spotify`), with no OAuth, secrets or third-party relay (never CHM's Cloudflare Worker). Only that host is accepted, redirects are not followed and the page is capped at 4 MiB. `POST /api/games/{gameId}/spotify/playlist` lists the tracks, and `.../spotify/match` looks up one: one at a time server-wide, 750 ms apart. The browser waits and retries on 429, stops after 3 failures in a row, and queues the picked charts through `batch-downloads`. Since v1.6.3 the UI is hidden until turned on (below).
  - Spotify may change its embed page at any time, which shows as `spotify_format`.
  - The provider layer stays open to future optional external tools installed by the user (such as Onyx). GPL/LGPL binaries are never bundled.
- **Library Doctor (done, v1.3 Phase 3):** With the Go standard library only. Admins only: Admin → Library Doctor, and `Edit` on Library rows.
  - **Scan** (`GET /api/games/{gameId}/doctor`, `internal/doctor`): on demand, reads the disk rather than the catalog and changes nothing. A folder with a `song.ini` is one song; a folder that only holds other songs is a pack and is never listed.
  - **Duplicates:** grouped by identical `notes.chart`/`notes.mid` and by normalized artist and title (`2x bass` versions stay distinct). The copy to keep is, in order: not broken, more instruments, more difficulties, more extras (art, video, lyrics, stems), no copy marks in the name, a shallower and shorter path. `Select all extra copies` only selects.
  - **Broken:** `missing_ini`, `unreadable_ini`, `missing_metadata` (name or artist), `missing_notes`, `missing_audio`, `ini_only`, `empty_folder`, `corrupt_sng`, `nested_songs`, `unreadable`. An `.sng` layout that Serverus cannot read is not called broken.
  - **Deletion** (`POST .../doctor/delete`, up to 100 paths a request): through the same Recycle Bin helper as any song. It refuses a pack or a folder that hides other songs, and, if the node now deletes permanently, a request confirmed for the bin.
  - **`song.ini` editor** (`GET`/`PATCH .../songs/{songId}/ini`, `internal/songini`): only the fields that changed are rewritten, so unknown keys, comments and line endings stay; written to a temporary file and renamed. An `.sng` and a read-only node are shown, not edited.
  - **Rename and move** (`POST .../songs/{songId}/move`, `internal/songpath`): folders only, inside `Songs/`. Characters Windows refuses are replaced; traversal, an existing target and moving into another song are refused.
  - **Sync:** a move leaves a tombstone for the old path only. A peer that sees the same hash at a new path renames its copy (`internal/syncer/moves.go`), with no download, bin or bulk-delete pause; an older peer deletes and downloads it again. Peers still pause 5 or more deletions for an admin.

### Versioning (SemVer 2.0.0)
Versions are `MAJOR.MINOR.PATCH`, tagged `vX.Y.Z`:
- **MAJOR:** breaking changes.
- **MINOR:** new features that stay backwards compatible, developed on a `release/vX.Y` branch.
- **PATCH:** hotfixes only, branched from `main` and merged back into it, with no new features.

A published tag is never moved or reused: a bad release is fixed by a newer version.

### Release Checklist
1. **Changelog:** add a `## [x.y.z] - date` section to `CHANGELOG.md`. It becomes the GitHub release notes and the in-app "What's New", which shows plain text and only the first 60 lines: one line per bullet, no tables or code blocks.
2. **Version:** bump `scripts/genassets/main.go` (both forms, then `go run ./scripts/genassets`), `scripts/build.ps1`, `scripts/installer.iss`, `web/package.json` (and its lock file), `internal/version/version.go` (the version the app reports and compares; its test checks that the others agree) and `README.md`.
3. **Credits** (Rule 9) in `README.md` and in the app, and `npm run notices` if a dependency or the toolchain changed.
4. **Verify:** `check:i18n`, type check, web build, `go vet`, `go test` and `scripts/build.ps1 -Installer`. Preview the notes with `scripts/release-notes.ps1 -Version x.y.z -OutFile <file>`.
5. **Release:** merge to `main`, and push the `vx.y.z` tag. That publishes the release with no further review, and installed copies are offered it.

`scripts/release-notes.ps1` takes the section matching the version, or else groups the commit subjects since the previous release tag (`feat`, `fix`, others; merges left out), then adds the download list and one `Full Changelog` link. It needs the full history and the tags (`fetch-depth: 0`).

### v1.4.0 — Score Cards & Native Window (complete, version 1.4.0)
- [x] **Phase 1: Shareable Score Cards (done):** With the Go standard library and browser Canvas 2D only.
  - **Score reader** (`internal/scores`): Clone Hero v1 `scoredata.bin`, version `20211009`; any other version is reported, not guessed. Read-only and never locked against the game: opened with read, write and delete sharing, only after a `stat`, and cached until the file changes. Bytes after the declared records are stale and ignored. Default path `%USERPROFILE%\AppData\LocalLow\srylain Inc_\Clone Hero\scoredata.bin`; admins can set another per node (`GET`/`PATCH /api/node/score-data`, `score_data_path` in `config.json`, not synced): a full, local path to a file of that name.
  - **Matching:** a record's key is the MD5 of `notes.chart`/`notes.mid`, also inside `.sng`. It is computed only for the songs asked for and cached in SQLite (`012_chart_hashes.sql`), so scans are unchanged.
  - **Endpoints** (any signed-in user): `GET /api/games/{gameId}/songs/{songId}/scores` and `GET .../scores?ids=` (1–25, for the Library's badges). Scores belong to the node and do not sync.
  - **Score Card Studio** (`web/src/scorecard/`, `web/src/views/scorecard/`): `Score card` on every Library row. A recorded or a typed score, or no score at all (showcase); 9:16, 1:1 and 16:9; four styles taken from the theme tokens; download, copy (localhost or HTTPS only) and share.
  - **Still to check:** against a real `scoredata.bin` and the game's own hashes, above all the instrument codes past guitar, bass and rhythm, and the hash of an `.sng`.
- [x] **Phase 1B: Recently played and handheld fixes (done):**
  - **Tracking** (`internal/scorewatch`): `scoredata.bin` has no dates, so it is compared with a snapshot in SQLite (`013_recent_plays.sql`) every 7 s and when the list is opened, opening the file only when its size or time changes. A higher play count, a new chart or a better run is a play, dated by the file's time. The first look at a file, and at another path, only takes the snapshot.
  - **Library filters:** `All songs`, `Recently played` (`GET /api/games/{gameId}/scores/recent`, newest 50) and `Scored` (`manifest?scored=1`), which also finds songs played before tracking. Songs are hashed as needed, about 1.5 s per request; `pending` counts the rest.
  - **Recent tab** (`GET /api/games/{gameId}/plays`): the play history, so a play shows without Export Current Song. How score-file plays get there, and what is kept, is in Phase 2C.
  - **Names** (`internal/richtext`): Clone Hero markup is stripped where the API sends library songs, search results and plays. The catalog and `song.ini` keep it, and the `song.ini` editor shows it.
- [x] **Phase 2: Native Windows app window (done):** App window and Fullscreen launch modes in Serverus's own WebView2 window, with the external browser as the fallback. See Launch Modes above; code in `internal/window` and `cmd/serverus/` (`appwindow.go`, `handover*.go`).
  - **Still to check:** by hand, with a physical Xbox pad on a handheld (focus on open and on return from a game), F11 on a real keyboard, bringing the window forward from Steam or Armoury Crate, and an update from a published release in both installed and portable mode.
- [x] **Phase 2B: Rich song details everywhere and missing difficulties (done):** With the Go standard library only.
  - **Details:** scans read `song_length` and the `diff_*` ratings from `song.ini` and `.sng` metadata (`014_song_charts.sql`). Which difficulties are charted is read from `notes.chart`/`notes.mid` only for the songs a response lists, about 1.5 s per request (`charts_pending` counts the rest), and cached in `chart_surveys` by the song's size, time and `downcharter.SurveyVersion`. Library, Recent and `GET .../plays` return `duration_ms`, `instruments` and `needs_downchart`.
  - **Eligibility:** `downcharter.Survey` runs the generator itself without writing, so `needs_downchart` and generation cannot disagree: 5-fret Guitar and Bass, in folders and in `.sng` files the downcharter can rewrite safely. It is always false on a read-only node.
  - **Generate** (admins): `GET`/`POST /api/games/{gameId}/songs/{songId}/downchart` previews and generates (they replace `/api/songs/{id}/downchart`). It answers `downchart_complete` when there is nothing to add, refuses a read-only node, and re-indexes at once, so peers take the new chart at their next sync.
  - **UI:** a `Missing difficulties` Library filter (`manifest?missing=1`, admins on a read/write node) with `Generate all missing`, which the browser runs one song at a time.
- [x] **Phase 2C: Multi-device Recent (done):** With the Go standard library only.
  - **Sync** (`internal/server/publish_plays.go`, `internal/db/publish_plays.go`): each score-file play is written into `play_history`, which already syncs, with `device_id` (the node ID), the run as JSON and `new_best` (`015_play_devices.sql`). The score watcher does it in the background. A `currentsong.txt` report from the same device up to 15 minutes before (or 1 minute after) takes the score instead of a second row (`merge_plays.go`); another device's report is never taken, also if both have one name. v1.3 peers ignore the new fields; merging only fills blanks, so a relay through one loses nothing. From a `read_only` peer only the plays with its own `device_id` are merged (`internal/syncer/peers.go`): never its songs' changes, deletions or other records. Its plays from before v1.4 have no ID, so they stay on it.
  - **Retention:** every play of the last 24 hours stays; of the older ones, the newest 500 per device (`play_history`, also after a merge) and 500 in the `recent_plays` log.
  - **API:** `?device=` (a key from `devices`, or a name), `?hours=` and `?limit=` (default 50); `total` counts what the filters leave.
  - **UI:** device selector, *Last 24 hours* (default) or *All history*, and rows with the Library's actions (`SongActions.tsx`): Score card (with that play's run), Generate difficulties, Edit and Delete.
  - **Still to check:** two real PCs with real score files, and a physical Xbox pad.
- **Score card ideas not in Phase 1 (unscheduled):** player names from `profiles.ini`; party sessions of 1–4 players; cross-node leaderboards; a mod-ready `POST /api/scores/ingest` for per-match telemetry (notes hit and missed, streak, multiplier, overstrums); more art templates (*Arcade Neon Leaderboard*, *Stage Telemetry*, *Serverus Signature*, *Gig Ticket / Rock Poster*).

### v1.5.0 — Setlists, YARG & Launcher (complete and published, version 1.5.0)
Developed on `release/v1.5`. Research (2026-12-31, from upstream sources): neither game was installed, so the Clone Hero and YARG facts behind these phases come from those sources and from tests against made-up files.

**v1.5.0 validation checklist (still open, except the items ticked):**
- [x] **Auto-Update on real hardware:** from 1.3.0 to the published 1.5.0 on a ROG Ally.
- [ ] **Clone Hero setlists:** whether it hashes `notes.mid` or `notes.chart` when a folder has both (Serverus writes `notes.mid`'s), whether it reloads setlists without a restart, and portable installs.
- [ ] **YARG playlists** (stable and nightly): that it loads them, that the hashes match its own (also for `.sng`), and what it does with a playlist changed while it runs.
- [ ] **YARG scores** (stable and nightly): the column names and types (above all `Players.Id` and `Percent`), the instrument codes (above all 14 and 23) and the star values.
- [ ] **Launcher:** a real Clone Hero and a real YARC Launcher install (the settings field names and profile IDs above all), and bringing a running game forward.
- [ ] **Global hotkey:** pressed on a real keyboard over a game in exclusive fullscreen.
- [ ] **Multi-device:** two real PCs with real score files and setlists.
- [ ] **Gamepad:** a physical Xbox pad on the Setlists tab, YARG settings and the launcher.

- [x] **Phase 2A: Synced setlists and native Clone Hero `.setlist` files (done):** With the Go standard library only; written from the format alone.
  - **Format** (`internal/setlists`): `EA EC 33 01` (little-endian 20180202), `uint32` count, then per song `0x20`, 32 upper-case hex MD5 of the chart file and a `uint16` speed percent (5–5000). No trailer. Anything else is refused with a typed error.
  - **Store** (`016_setlists.sql`): `setlists` (UUID, `name`, `updated_at`, `updated_by`, `deleted_at` tombstone) and `setlist_items` (`position`, `song_md5`, `song_sha1` reserved for YARG, `speed_pct`, `title` and `artist` for a song not installed here). `setlist_files` is per node and never synced.
  - **Sync:** a whole setlist travels in `Cluster.setlists`; the newest `updated_at` wins, ties by `updated_by`. v1.4 peers ignore the field and do not relay it. A `read_only` mirror takes setlists and never gives its own.
  - **Files:** `Documents\Clone Hero\Setlists` (or the OneDrive one, if Clone Hero's folder is there), or a per-node `setlists_dir` (a local folder named `Setlists`). Written atomically, with the previous file kept in `.serverus-backup\`; deleting a setlist moves its file there. A file with another header, or one Serverus neither wrote nor imported, is never overwritten. One changed in Clone Hero is left alone until an admin imports it or overwrites it (a mirror replaces it when the setlist next changes). A managed file deleted by hand is written again.
  - **UI:** Setlists tab with the canonical `SongDetail`, speed, move up and down, and remove; `Add to setlist` on Library and Recent rows; a notice while `Clone Hero.exe` runs on the Serverus PC.
- [x] **Phase 2B: YARG playlists and chart changes (done):** With the Go standard library only; written from facts about YARG's files, with no YARG or YARG.Core code or assets.
  - **Hashes** (`internal/scores/notes.go`): MD5 (Clone Hero) and SHA-1 (YARG, 40 upper-case hex) come from one read of the chart, of the unmasked bytes inside `.sng`, in the order `notes.mid`, `notes.midi`, `notes.chart`. Cached in `chart_hashes` (`017_yarg.sql`; older rows are read again when asked for). `setlist_items` carry `song_md5`, `song_sha1` or both; a blank one is filled in once the song is known, without a new revision.
  - **After Generate difficulties** (`internal/server/downchart_setlists.go`): the hashes are read before and after the rewrite, setlist entries are moved to the new ones with a newer `updated_at`, local files are rewritten and peers take the change. `chart_swaps` (per node, not synced) does the same for an old hash that arrives later.
  - **Detection** (`internal/yarg`): `%USERPROFILE%\AppData\LocalLow\YARC\YARG\release` and `nightly`. `settings.json` is only read, to show its song folders. Admins can pick the channel (else release, then nightly) or an existing local folder named `playlists` (`GET`/`PATCH /api/node/yarg`, `yarg_channel` and `yarg_playlists_dir` in `config.json`, not synced).
  - **Playlists:** `{Name, Author, Id, SongHashes}`, with the setlist's ID and YARG's own file naming. Written by read/write and mirror nodes, atomically and with a backup, under the same rules as `.setlist` files. Entries without a SHA-1 are left out of the playlist, and kept when its changes are imported.
  - **`favorites.json`:** Serverus never writes, renames or removes it, whether YARG runs or not. An admin may opt in to importing a copy of it.
  - **UI:** per-game status badges and file notices on Setlists, `Import from YARG`, a notice while `YARG.exe` runs, and a YARG section in Settings.
  - **Library Doctor:** `notes.midi` and `notes.txt` (UltraStar, with a `#BPM:` line) count as charts. Upstream YARG reads `notes.txt` only in a folder **without** `song.ini`, so a folder that has both passes the Doctor but may not load in YARG.
- [x] **Phase 2C: YARG scores (done):** With the Go standard library and the existing SQLite driver only; written from facts about YARG's database, with no YARG or YARG.Core code or assets.
  - **Reader** (`internal/yarg/scoresdb.go`, `scorequery.go`): `scores\scores.db` of the active channel, or a per-node `yarg_scores_path` (`GET`/`PATCH /api/node/yarg-scores`, admin, not synced): a full, local path to a file of that name. **YARG's own file is never opened by SQLite:** YARG waits only 0.1 s on a lock, so it is copied to a temporary file (with sharing that never blocks the game), and the copy is opened immutable and deleted at once. Nothing is read while `scores.db-journal` exists, and a copy whose source changed meanwhile is discarded (`busy`: the last good read stays). Read when its size or time changes, every 7 s and when scores or Recent are opened. A journal left by a crashed YARG pauses reads until YARG opens the database again.
  - **Data:** columns are read by name, optional ones have fallbacks, and a `GameRecords` row without `PlayerScores` is picked up later. Replays are skipped. Songs are matched by `song_sha1`; an unmatched one keeps YARG's title, artist and charter. `Date` is .NET ticks in local time.
  - **Sync:** `play_history.source_game` (`018_source_game.sql`, default `clone_hero`). A play's `sync_id` is `yarg-` plus a hash of its record and player, so it is published once, and it still identifies the game after a relay through a v1.4 node, which drops `source_game`. v1.4 nodes show these plays without a game label. The Phase 2C retention and `read_only` rules of v1.4 apply.
  - **Scores:** the scores endpoints and Library filters return both games, each run tagged `source_game`. `stars` stays 0–5, with `star_tier` (`gold`, `silver`, `brutal`) beside it; difficulties add `beginner` and `expert_plus`.
  - **UI:** a game badge on Recent rows and in the Score Card Studio run picker, the game on the card itself, and a YARG scores card in Settings → About.
- [x] **Phase 3: Game launcher and global hotkey (opt-in, done):** With the Go standard library only; written from facts about the YARC Launcher's settings, with no YARC code or assets. Both are per node (`launcher_enabled`, `clone_hero_exe`, `yarg_exe`, `hotkey_enabled`, `hotkey` in `config.json`, not synced), off by default and admin-only.
  - **API** (admins): `GET /api/launcher/status`, `PATCH /api/launcher/settings` and `POST /api/launcher/launch`. A launch takes only `{"game": "clone_hero" | "yarg"}`, as JSON; unknown fields are refused, and it answers `403` while the launcher is off.
  - **What runs** (`internal/launcher`): the admin's path or else the detected one, started directly, with no shell and no request arguments, detached so that quitting or updating Serverus leaves the game running. It must be an existing local file named `Clone Hero.exe` or `YARG.exe`, and **never one inside a songs folder or the Recycle Bin**: downloads, imports and sync write there, so a chart could otherwise plant a program that a remote admin then runs.
  - **Detection:** Clone Hero from the uninstall registry entries, `Program Files` and `LOCALAPPDATA`. YARG from `%APPDATA%\in.yarg.launcher\settings.json` (read-only), following `yarg_channel` (else Stable, then Nightly); `-download-location` is passed whenever that folder is known.
  - **One instance:** a running game is not started again; its window is brought forward if Windows allows it (`internal/process`). Detection was widened in v1.6.1.
  - **Hotkey** (`internal/window/hotkey*.go`): `RegisterHotKey` on the window's thread, which works without a window or WebView2. One of five two-modifier shortcuts, applied without a restart; a taken one is reported as `hotkey_conflict`. A press shows the native window (fullscreen in that launch mode; also after `--no-browser`), or, when it is in front, minimizes it and goes back to the window it came from. Without WebView2 it only opens the browser fallback. Released by `Host.Close`.
  - **UI:** a header button with a running dot, shown only with the launcher on and a game found; below 384px it is in the account menu. `Phone / QR` moves there below 416px while the button is shown, and below 368px otherwise (v1.6). Settings → Node holds both switches, and the Clone Hero and YARG tabs the program paths (v1.6).

### v1.6.0 — Console & UX Polish (complete, version 1.6.0)
Developed on `release/v1.6`.

#### Phase 1: Window mode apply, header and row cleanup, Downloads detail (done)
1. Remove the fullscreen button from the app header. `F11` keeps working in the native WebView2 window.
2. An **Apply** button on the *Open Serverus on its PC as* card, disabled until the selection differs from the saved mode: it saves the mode and restarts Serverus into it.
3. **Score Card** in **Recent** only: removed from **Library** rows, which keep the *Scored* and *Recently played* filters and badges. Consequence: songs with no play in Recent have no score card, including showcase and typed-score cards, and songs that are only under *Scored* (played before tracking).
4. The canonical **`SongDetail`** on the songs listed in **Downloads**.

How it works:
- **Apply** (`POST /api/node/launch-mode/apply`, admin, JSON only): saves the mode, answers `202`, and quits a second later; once `run` has returned, so that the port and the single-instance lock are free, `cmd/serverus/restart.go` starts the executable again with the same flags minus `--app`, `--kiosk` and `--no-browser`. Running games are left alone. It is refused while a download, transfer, import or update is running (`restart_busy`, `restart_in_progress`). The page waits until the launch-mode view reports another `instance`. The restart is injected (`server.WithRestart`), so tests never restart anything.
- **Downloads** (`019_download_detail.sql`): `downloads.file_path` is where the chart landed and `downloads.meta` what the search told of it. A row shows the library song (found by path, else by name and charter), else the search's data; `gone` marks a song that has since left the library.
- **Gamepad:** for up and down moves, a control that is alone in its `data-row` counts as wide as the row (`span` in `web/src/hooks/gamepadActions.ts`).
- **Still to check:** Apply in the real WebView2 window, installed and portable, and a physical Xbox pad.

#### Phase 2: Settings, navigation and Score Card Studio (done)
1. **Settings tabs**, in this order (admin only: Clone Hero, YARG, Node):
   - **Clone Hero:** `Setlists` folder, `scoredata.bin`, `Clone Hero.exe` path and status.
   - **YARG:** channel and playlists folder, `scores.db`, `YARG.exe` path and status.
   - **UI:** language, theme, scale, **Controller icons** (Phase 3) and **Quick-access tabs**.
   - **Node:** node name and `read_only`, launch mode with Apply, launcher switch, global hotkey, delete mode.
   - **Network:** the former main tab, for everyone, with its admin parts still admin-only.
   - **Account & Sources** (`Account` for a `user`): password and sign out; for admins also Difficulties and Search sources.
   - **About:** node summary and version, Credits and license texts; for admins also updates.
2. **Main bar:** Network left it. Each browser hides any of Library, Setlists, Search, Downloads and Recent (`serverus.hiddenTabs`, not synced), never all of them; `LB`/`RB` cycle only what is listed. Settings and Admin cannot be hidden. A notification that leads to a hidden tab lists it until it is left. While join requests or paused deletions wait, the gear has an alert dot and opens at Network (`web/src/hooks/useNavTabs.ts`).
3. **Score Card Studio:** the button is on **Recent**, on phones only (Rule 12). Switches choose player names, score, percentage, notes hit and missed, stars and FC, instrument and difficulty, speed, cover with album and charter, and the footer. The 9:16 format is the Instagram Stories layout (1080×1920), with content between y=250 and y=1670; 1:1 and 16:9 remain. Layouts are blocks that shrink to fit (`web/src/scorecard/`).
   - **Several players:** each YARG run carries `notes_hit`, `notes_missed`, `band_score`, `band_stars` and `match` (one per `GameRecordId`) inside the `score` JSON of `play_history`. `GET .../plays` returns `players` where a game had several, grouped by device and `match`. Recent still has one row per player, which then names them. On the card, several players are a small card each, two to a line.
   - **Sync:** no new field or migration. v1.4 and v1.5 nodes keep and relay the run as text and ignore the new keys. Rows a v1.5 node published get them when a v1.6 node reads that `scores.db` again; a run with `match` replaces one without, never the reverse.
   - Clone Hero's `scoredata.bin` counts no notes, so that switch is off for its runs.
- **Still to check:** a real phone (Instagram upload, iOS and Android downloads), a real multi-player `scores.db`, and a physical Xbox pad.

#### Phase 3: Console-style controller UI (done)
With no new dependency. The glyphs were original inline SVG until v1.6.1, which used PNG cutouts; since v1.6.3 they are Kenney's Input Prompts (below).
1. **Controller bar** (`web/src/components/controller/`): across the whole bottom edge while a pad is in use. A touch or the mouse hides it, and the next pad press brings it back. Left: only `Menu`; right: `LB`/`RB` and `View`, a hairline, then `Y`, `X`, `A`, `B` (v1.6.1). It lists only what works where the focus is.
2. **Controller family** (`web/src/gamepad/family.ts`): Xbox, PlayStation or Nintendo from `Gamepad.id` of the pad last used, else Xbox. XInput and Xbox names win over vendor IDs, and "Wireless Controller" means PlayStation only at the start of the name. Settings → UI overrides it per browser (`serverus.controllerIcons`, not synced).
3. **`Menu` (button 9):** opens Settings from any tab, and closes it again, back to the control that had the focus. Nothing under a dialog.
4. **`View` (button 8):** up to the current tab, and back to where the focus came from.

How it works:
- **Glyphs** (`web/src/gamepad/buttons.ts`) are looked up by standard button index, which is a position: on a Nintendo pad the bottom button, which selects, reads `B`. No binding differs between families.
- **Prompts and actions share their lookups** (the `*Target` functions in `gamepadActions.ts` and `gamepadShell.ts`), so a new button or a new condition belongs there.
- **The bar is a manual popover**, shown again over each new modal dialog, which would otherwise cover it. Its measured height is `--controller-bar`, which the page, the dialogs, the player and the phone tabs stay clear of (`web/src/controller.css`).
- **Still to check:** physical Xbox, PlayStation and Nintendo pads (above all that each reports the standard mapping), a ROG Ally through Armoury Crate, and the real WebView2 window.

### v1.6.1 — Console polish & firewall hotfix (complete, version 1.6.1)
Developed on `release/v1.6.1`.
- **Glyphs and bar:** filled keycaps with one palette for every theme (bright, with black symbols, in High contrast), a frosted bar that is solid in High contrast, and `Settings → UI → Controller icons` as cards with each family's face buttons.
- **Firewall:** the installer allows `Serverus.exe` inbound on **private and public** profiles; Windows calls new Wi-Fi networks and NordVPN Meshnet's adapter Public, where the private-only rule of 1.0.0 to 1.6.0 left the Windows Security prompt. It first deletes every inbound rule of that exe, including the Block rules of a dismissed prompt, which would win. Uninstalling removes them. Portable copies get no rule: that needs elevation.
- **Updater:** unchanged. Both modes keep the executable's path, which is what a rule is tied to.
- **Glyph images:** `web/src/assets/glyphs/{xbox,playstation,nintendo}/<name>.png`. A file replaced under the same name is picked up at the next build; one that is missing shows as text. `web/src/gamepad/buttons.ts` maps button indices to names and tones, and `web/src/controller.css` adapts the tones per theme. Their art is from v1.6.3 (below).
- **Dropdowns:** Theme and Controller icons share `web/src/components/Dropdown.tsx` (a listbox, not a native select). Hover or focus previews without saving; Escape, B, a click outside or unmounting reverts and closes only the list.
- **Settings panes** (`web/src/hooks/gamepadPanes.ts`): the D-pad stays in the category rail or in the panel. A or Right enters the panel; B, or Left at the left edge of a row, returns to the category; B on the rail and Menu close Settings.
- **Game detection** (`internal/launcher`): registry uninstall entries, Start menu and desktop shortcuts, launcher folders, a few fixed folders (no drive is ever walked), beside the songs folders, and the path of a running game, looked for every 15 s and kept as `clone_hero_seen`/`yarg_seen` in `config.json` (per node). **Re-scan** is `POST /api/launcher/scan` (admin).
- **Animations** (`web/src/motion.css`, `web/src/hooks/motion.ts`): 200 ms at most, and none under `prefers-reduced-motion`. Only Escape, B, a backdrop click and × fade a dialog out; a close made by code is immediate.
- **Still to check:** an elevated install and update on the ROG Ally (`netsh advfirewall firewall show rule name=Serverus verbose`), game detection with real installs, the real WebView2 window, and physical Xbox, PlayStation and Nintendo pads.

### v1.6.2 — Compact song cards, Settings polish & gamepad keyboard (complete, version 1.6.2)
Developed on `release/v1.6.2`.
- **Song cards** (Rule 10): collapsible everywhere. A opens and closes a card, Right or Down from its header goes in, B or Escape closes it from anywhere inside; `X` (quick delete) works on open cards only (`web/src/hooks/gamepadCards.ts`). Search's batch checkbox is in the open card, and on every card once one song is picked.
- **Language:** a `Dropdown` with live preview (`previewLanguage`); the button is held in place while the text around it changes length. Auto is still the `''` preference.
- **Settings:** `Switch` for the game launcher, global shortcut and automatic update checks; the key combination is a `Dropdown`, there only while the shortcut is on.
- **Still to check:** against a real node rather than a mock API, in the WebView2 window, and with a physical pad and screen reader.
- **On-screen keyboard** (`internal/osk`, `web/src/hooks/gamepadText.ts`): gamepad `A` on an editable text field, never the D-pad, a click or a tap, puts the caret at the end and posts `/api/ui/touch-keyboard`. The endpoint needs no session (the login screen has fields too) and answers only a loopback address, a loopback `Host` and a JSON body; it returns `204` at once and drops calls within 400 ms. It asks `IFrameworkInputPane` whether the keyboard is up (`Toggle` would close it), else calls `ITipInvocation::Toggle`; with no host running it starts `TabTip.exe` through the shell and retries every 100 ms for 1.5 s (about 300 ms was measured). `B` leaves the field before it closes a dialog.
- **Right stick** (`web/src/hooks/gamepadScroll.ts`, axis 3, standard mapping only): deadzone 0.2, curve 1.6, 1500 px/s at a 16px root and scaled with it. It scrolls the open list or dialog and never the page under one, else the nearest scroller around the focus, else the page. The focus stays, so the next D-pad press goes on from it.
- **Still to check:** on the ROG Ally, whether the pad also drives Serverus while the Windows keyboard is open (reported of Windows, not verified), whether a second `A` keeps a floating or controller-layout keyboard open (only the docked one was verified), and a physical right stick.

### v1.6.3 — Spotify opt-in & Kenney glyphs (complete, version 1.6.3)
Developed on `release/v1.6.3`.
- **Spotify playlists:** the importer is hidden until an admin turns on Settings → UI → Spotify playlists (per browser, `serverus.spotifyPlaylists`, off by default). Only the UI is gated: the `spotify` endpoints and the imported songs are untouched.
- **Glyph provenance:** the 24 controller glyphs are from **Kenney's Input Prompts 1.5** (CC0 1.0, `web/src/assets/glyphs/LICENSE.txt`), rasterized from its vectors at 128×128 with the viewBox `7 7 50 50`, which trims Kenney's margin. Share and Options are the PlayStation 4 capsules without their labels (viewBox `14 22 36 36`), so the two look the same. `npm run notices` writes their section.
- **Tones:** the symbols are cut out. `neutral` glyphs are white, and charcoal on Light; `color` discs are backed in charcoal on Light, behind the symbol only.
- **Still to check:** the real WebView2 window, and the new glyphs and the switch with physical Xbox, PlayStation and Nintendo pads.

### v1.7.0 — Custom Visuals (complete, version 1.7.0)
Developed on `release/v1.7.0` in three phases: local visuals and song videos, the community sheet catalog, and P2P media sync, with chart sync kept apart from an optional `video.*` sync, so that a handheld never pulls multi-GB packs unasked.

#### Phase 1: Local visuals, song videos and Smart Merge (done)
With the Go standard library only.
- **Custom folder** (`internal/visuals/dirs.go`): the per-node `custom_dir` (a local, existing folder named `Custom`; `GET`/`PATCH /api/node/custom-folder`, Settings → Clone Hero), else a `Custom` folder beside the songs folder, else `Documents\Clone Hero\Custom` (or the OneDrive one).
- **Categories:** `Highways`, `Video Backgrounds`, `Image Backgrounds`, created on import. Video backgrounds are `.mp4`, `.webm`, `.ogv`, `.avi` or `.mpeg`, as the Clone Hero wiki lists. Clone Hero reads **video** highways from `Video Highways\<Name>\highway.webm`, so they are listed under Highways and imported there; other video highways are marked `ignored_by_game`.
- **API:** `GET /api/visuals` and `GET /api/visuals/file/{category}/{name}` (signed in, with Range), `POST`/`DELETE` per category (admin). Uploads stream to disk and never overwrite; deletes follow the node's `delete_mode`.
- **Song videos** (`video.mp4`, `.webm`, `.ogv`, `.avi`; `video_start_time` in `song.ini`): `video` on listed songs, and admin `POST`/`DELETE /api/songs/{id}/video` and `PATCH .../video-offset` on folder songs. An `.sng` is refused (`video_sng`), as is a read-only node.
- **Smart Merge** (`.../visuals/merge-zip`: `preview`, `apply`, `status`): a `.zip` by local path or upload. A folder matches by name (case-insensitive), else by normalized artist and title; ambiguous ones are left unmatched. Only `video.*` is extracted, into folders that exist; `video_start_time` is applied alone. Apply runs in the background.
- **UI:** a Visuals tab (hideable), video details and a Video button in expanded song cards, and one video preview at a time.
- **Still to check:** a real Clone Hero install (which video formats and highway folders it plays, and the offset's direction), a real multi-GB pack, and a physical Xbox pad.

#### Phase 2: Community sheet catalog and managed yt-dlp (done)
With the Go standard library only.
- **Built-in sheets** (`internal/server/catalog_sources.go`): sage2001's, thardwardy's original and moocartoons' timecodes, in that order: a link two list is shown once, from the first. Admins read them with `POST /api/visuals/catalog/refresh` (partial success: `failed` names what kept its old entries); the UI does it once by itself while one was never read. `GET` never fetches, and entries stay in SQLite. Other public sheets are added under Settings → Clone Hero (`POST`/`DELETE .../catalog/sheets`); built-in ones cannot be removed. There is no upload.
- **Sheet reader** (`internal/visuals/sheets`): the `.xlsx` export, by `archive/zip` and `encoding/xml`. Where the owner turned downloading off (thardwardy's sheet, HTTP 401), the public web view is read instead (`htmlview.go`, one table per tab), which Google may change at any time. Redirects stay within Google. Caps: 64 MiB, 64 tabs, 100,000 rows, 64 columns, 20,000 entries, 50 sheets.
- **Layouts**, found by their headers: Performance Mode (`Source | Entire Set | Singles | Credit | Notes`), the older `<game> | Credits | Notes` (`packs.go`) and Music Video Time Codes (`Artist | Song | Charter | Source | Offset | Video Source | Sync Credit`; merged cells are filled down); anything else lists its links, without social and channel pages. Timecodes match the library by normalized artist and title, preferring the sheet's charter.
- **Catalog** (`020_visual_catalog.sql`, per node, not synced): `GET /api/visuals/catalog` (signed in) and admin `POST .../items/{itemId}/download`.
- **Hosts:** direct files, archive.org items, single Google Drive files (with the virus-scan form), **Drive folders** and **MEGA** files and folders download; YouTube uses yt-dlp, and only for song videos and backgrounds; MediaFire, Dropbox folders and pages are manual.
- **MEGA** (`internal/visuals/mega`): the public API without an account, written from the protocol with no MEGA or megatools code. The link's key decrypts names (AES-CBC), node keys (AES-ECB) and content (AES-CTR), streamed to disk; downloads only go to `*.mega.co.nz`/`*.mega.nz` over HTTPS. HTTP 509 and API `-17`, `-18` and `-4` are `mega_quota`. The size is checked; MEGA's own meta-MAC is not.
- **Drive folders** (`internal/visuals/drive`): listed from `embeddedfolderview`, an undocumented page Google may change, without an account or API key, 150 ms apart.
- **Shared folders** (`internal/visuals/remote`, `server/catalog_folder*.go`): for packs, only the videos of folder songs that have none are downloaded: `video.*` by its folder's name, other videos by their own, matched by folder name, "Artist - Title" or a title only one artist has (`visuals.Names`), with the `video_start_time` of a `song.ini` beside them. A Drive level of song folders is not listed folder by folder. A folder holding `.zip` files downloads each whole (many GB) and merges it. Highways and backgrounds take every allowed file Custom lacks. Such a job stays cancellable, keeping the files already placed, and stops after 3 failures in a row or at the MEGA quota.
- **Jobs:** `provider_id` `catalog` in the Downloads queue, with cancel and retry. A pack `.zip` is streamed to a temporary file in the songs folder and handed to Smart Merge, which never replaces a video there. A song video goes into a folder song as `video.*` (an `.sng` is refused) and the sheet's offset into `video_start_time`.
- **Tools** (`internal/visuals/ytdlp`, `tools/` in the data folder; `GET .../tools/status`, `POST .../install` and `.../update` with `{"confirm": true}`, `DELETE .../tools`, all admin): downloaded only on that confirmation, from the official GitHub releases, and used only if the SHA-256 matches the release's checksum file (and GitHub's digest, if given). Only what is missing is installed: yt-dlp, else the one in `PATH`; and a JavaScript runtime, Deno, only if no Deno 2.3+, Node 22+ or QuickJS is found. Windows amd64 and arm64.
- **Running yt-dlp:** an argument list, never a shell, with no user config, plugins or remote components; only YouTube video addresses, rebuilt from their ID. The format asks for video-only H.264 MP4 up to 1080p; its fallbacks can yield another codec where a video has no H.264.
- **UI:** Visuals → Files and Catalog (status line and Refresh catalog; no addresses on the cards, Copy link only where something is fetched by hand), a confirmation dialog before any tool download, and Video tools and Extra catalog sheets under Settings → Clone Hero.
- **Still to check:** the real sheets were read and one real Drive folder of song videos was downloaded into a scratch library; no real Drive pack `.zip` (up to 20 GB) or highway folder was downloaded; MEGA only against a made-up server (the sheets hold no MEGA link today), apart from one real API error; yt-dlp, Deno, YouTube and Clone Hero not at all; nor a physical Xbox pad.

#### Phase 3: P2P visuals and video sync (done)
With the Go standard library only.
- **Chart hash:** a folder song's `file_hash`, `file_size` and fingerprint leave out its top-level `video.{mp4,webm,ogv,avi}` (`internal/scanner/video.go`), and mesh song zips leave it out too. `.sng` files are unchanged. Songs with a video are re-indexed once after upgrading **without** moving `modified_at`: a stored hash that equals the all-files hash of what is on disk is the old algorithm, not a change.
- **Toggles** (`sync_visuals_images`, `sync_visuals_videos`, `sync_song_videos` in `config.json`; `GET`/`PATCH /api/node/media-sync`, admin, JSON only; not synced): all **off** by default. Each node decides only what it pulls. UI: Settings → Network.
- **Protocol** (`internal/mediasync`): the state names `media_v1` in `features`; only then is `GET /api/mesh/media?images=1&videos=1&song_videos=1` asked for, sealed like the state, with `video_filename`, `video_sha256`, `video_size` and `video_mtime` per song video. Files come from `GET /api/mesh/media/file` (signed request; like songs, the bytes are checked by SHA-256 rather than encrypted).
- **Hashes:** cached per node by path, size and mtime (`021_media_hashes.sql`). A request hashes for up to 20 s and counts the rest as `pending`, for the next cycle.
- **Add-only:** a peer never replaces or deletes a visual or video. A file whose content this node has or once had in that folder is not copied, so deletions are local and stay. Song videos go only into folder songs that are here and have no video; `.sng` and unknown songs are skipped.
- **Safety:** IDs are validated by `visuals.Target` (images in Highways and Image Backgrounds; videos in Video Backgrounds; `highway.webm` of a video highway), streamed to a `.serverus-sync-*` temporary file (song videos beside the songs folders, not inside the song, which would lock it on Windows), verified, then renamed without replacing.
- **Chart updates** keep the videos already in the song folder (`internal/syncer/carry.go`).
- **v1.6.x peers** are never asked for media. From one, a song's all-files hash is accepted and its bundled video is downloaded, then dropped unless song videos are on: it cannot send less. To one, songs are charts only, so **a v1.6.x device with its own video in a song loses that video when that song's chart is updated from v1.7.0**. For songs with videos, a rename on either side is a delete and download between v1.6.x and v1.7.0.
- **Still to check:** two real PCs, a real multi-GB library, the upgrade of a real library with videos, a real v1.6.3 peer (so far a mock one), and a physical Xbox pad.

#### Navigation (with Phase 2, changes v1.6)
- The **≡ menu** (`AccountMenu.tsx`) lists every view, Admin included for admins, besides Phone / QR, games, Settings and Sign out. **Quick-access tabs** now only pin views to the top bar: an unpinned one opens from the menu, or a notification, without appearing there.
- The gamepad **Menu** button opens and closes that menu (it opened Settings until v1.6.3); **B** still leaves Settings. From an unpinned view, RB goes to the first pinned tab and LB to the last.

### v2.0 — Community Catalog & Clone Hero Customization Studio
v1.7.0 shipped part of this early: the sheet catalog and its downloads, the Custom folder, song videos, Smart Merge and selective media sync. The list below is the original plan; check v1.7.0 before building from it.
- **Spreadsheet-Backed Community Catalog (Zero Go Bloat):** Parse public community spreadsheets covering setlists, performance/music video packs, custom highways (static and animated), venues and fret color profiles. Extract real cell hyperlinks, pack names, notes and credits with pure Go `.xlsx`/HTML parsing, never plain CSV, which strips URLs.
  - **Credit-First UI (mandatory):** Every catalog card, install confirmation and download item prominently shows the exact pack/asset name, its category and notes (DLC coverage, offset notes, SD/HD), the developer/creator credit taken directly from the source, and the original community sheet's address as a static, copyable reference (never a link).
- **One-Click Download & Setup (role-aware, with fallback):**
  - Admins get one-click **Download & Install**; users browse with full credits and submit pack/custom requests through the existing approval workflow.
  - Download and extract, then merge by type: setlists and song packs into `Songs/`; video backgrounds into the matching song folders (setting `video_start_time` in `song.ini` when applicable); highways, venues and color profiles into Clone Hero's `Custom/` folders.
  - Cross-reference the library, showing "Matches X songs in your library".
  - For quota-limited or captcha hosts (Google Drive, Mega): show the credited source's address with Copy link, for the user to open in their own browser, and offer a drop zone, where dragging the downloaded `.zip` runs the same install and folder merge.
- **Visual 5-Fret Highway Preview (Browser Canvas 2D):** An interactive, audio-synced highway renderer in the browser, to inspect downcharted and local charts (Expert against Easy, Medium and Hard) and to live-preview Custom Highways and 5-fret color profiles without launching Clone Hero.
- **Clone Hero Customization Studio:**
  - Per-song background manager (`video.mp4`/`webm`, `background.png` and `video_start_time` calibration).
  - Visual gallery with live perspective preview for Custom Highways and global Venues/Backgrounds, plus a native 5-fret color profile (`.ini`) editor.
  - Selective P2P mesh sync of `Songs/` and `Custom/` content: each node chooses what it replicates, so highways and profiles can travel while multi-GB video packs do not fill low-storage peers.

### Desired / Future (Unscheduled / Unassigned)
- **Clone Hero Companion Auto-Scan & Telemetry Mod (BepInEx):** An optional, decoupled mod that starts a Clone Hero song scan whenever Serverus finishes a download, downchart or mesh sync, and can report per-match telemetry to Serverus. Deferred for its C#/Unity/BepInEx scope: the Serverus core stays Go and React.
  - Inspired by [LucasBouet/chorus-mod](https://github.com/LucasBouet/chorus-mod). Before implementing, verify its license and compatibility with Clone Hero's runtime (Mono or IL2CPP).
  - Scans only in safe menu states, never mid-song; a pending scan waits until the player is back in the menus.
  - Serverus core gains no dependency: only a lightweight opt-in trigger/revision hook, and a toggle with a status indicator in Settings.
- **AI Chart Generator from YouTube URLs (optional local GPU sidecar):** Deferred, so that the core binary stays lightweight. A separate local worker would:
  - Fetch audio and a synced `video.mp4` with `yt-dlp` and `ffmpeg`.
  - Separate stems and chart 5-fret Guitar and Bass, extensible later to 6-fret GHL and Drums.
  - Leave Easy, Medium and Hard to Serverus's deterministic downcharter.
  - Add synced `PART VOCALS` karaoke, combining an online lyrics lookup (synced LRC and lyrics databases) with forced alignment or ASR.
- Remote access guide (NordVPN Meshnet / Cloudflare Tunnel).
- `beat-saber` provider (BeatSaver).
- Custom backgrounds from a direct URL or any YouTube address (v1.7.0 has uploads, catalog downloads and `Custom` sync).
- Optional external webhook alerts (Discord / ntfy.sh).
- Optional Discord bot, letting members of a Discord server request songs without a Serverus account.
- Optional OAuth/SMTP, if ever needed.
- Optional external tools installed by the user (Onyx, 7-Zip), never bundled.
