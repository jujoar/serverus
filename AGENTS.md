# AGENTS.md — Serverus

## Project Vision
**Serverus** is a self-hosted, single-binary platform (*source of truth*) to manage, request, and synchronize rhythm game song libraries across multiple devices.
- **Initial game (MVP):** Clone Hero (`game_id = "clone-hero"`).
- **Planned extensibility:** Beat Saber (and other rhythm games) via per-game directories and external providers scoped by `game_id`.

### Deployment & First-Run Experience
- **Single Executable (`serverus.exe`):** One binary handles both Server and Client roles, with the React UI embedded via `//go:embed`.
- **Zero-config Setup Wizard:** Configuration is stored in `config.json` (with optional `.env`/env overrides for development).
  - If `config.json` is missing (`mode: "unconfigured"`), launching Serverus starts a local HTTP server and opens the browser to `/setup`, letting the user choose **Server** (or Server + Local Play) or **Client**, pick/auto-detect the songs folder, or enter a server URL.
  - Once configured, subsequent launches start directly in the saved mode.
- **Same-Machine Optimization:** When Serverus runs on the same PC used to play, pointing the server's `clone-hero` songs directory directly to the game's `Songs` folder eliminates the need to run a separate sync client on that machine.

---

## Tech Stack
- **Backend & Sync Client (Go 1.23+):**
  - Standard library first: `net/http` (using Go 1.22+ method/path routing), `crypto/sha256`, `encoding/json`, `embed`, `testing`.
  - Database: SQLite via pure-Go driver `modernc.org/sqlite` (no CGO/C++ compiler required on Windows).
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
7. **Strict Scope & Verification:**
   - Work strictly on the active phase. Do not scaffold files for future phases unless explicitly requested.
   - Write unit tests with Go's standard `testing` package (`*_test.go`) for every new package/handler and run `go test ./...` before marking any step complete.
   - Never hardcode secrets or machine-specific paths.
   - Update the Roadmap section in this file whenever a phase is completed.

---

## Roadmap
- [x] **Phase 1 (Server Core & Config):** Go module setup (`go.mod`), `config.json` loader/state (`unconfigured` / `server` / `client`), SQLite setup (`modernc.org/sqlite`) with embedded `001_init.sql` (`songs` and `downloads` tables with `game_id`), `clone-hero` directory scanner (supporting `.sng` files and song folders with SHA-256 hashing), and `net/http` endpoints `GET /api/health`, `GET /api/config/status`, and `GET /api/games/{gameId}/manifest` with `go test ./...`.
- [x] **Phase 2 (Providers & Download Queue):** `SongProvider` interface, `EnchorProvider` (`enchor.us`), search endpoint, async goroutine download worker with SQLite queue and progress reporting, and song file download endpoint for clients.
- [ ] **Phase 3 (Active — Users, Mobile Web App & Setup Wizard):** Migration `002` for `users` (`admin` / `user`), `song_requests` (`pending` / `approved` / `denied`), and `play_history` (`game_id`, `song_id`, `device_name`, `played_at`). First `admin` created in `/setup`. `user` can browse, search, view recently played, and submit song requests; `admin` can approve/deny requests (enqueuing downloads), download directly, delete songs (disk + DB, including from recently played), trigger rescans, and manage users. Add `POST/GET /api/games/{gameId}/plays` and local `currentsong.txt` watcher for Server + Local Play mode. React + Vite + Tailwind UI (`web/`) covering `/setup`, mobile song browser/requests, recently played by device, admin moderation, download queue status, and Xbox gamepad navigation (`navigator.getGamepads()`: D-pad/stick focus, `A` confirm, `B` back, `LB`/`RB` tabs, `X` quick delete with confirmation, contextual button-hint footer when a gamepad is active).
- [ ] **Phase 4 (Sync Client & Single-Binary Build):** Client sync engine comparing local folder against `/api/games/{gameId}/manifest`, downloading diffs with SHA-256 verification, and pruning local songs deleted on the server. Optional `device_name` and `currentsong.txt` watcher on clients to report plays to the server. Seamless server-to-client role handover (`GET /api/admin/snapshot` via SQLite `VACUUM INTO`, guided "Promote to Server" / "Switch to Client" flow in UI preserving users/requests/play history without re-downloading matching SHA-256 songs, and a pruning safety threshold preventing accidental bulk deletion if a server manifest is empty or diverges sharply). Single-instance detection, auto-opening browser on startup, a `--app` / `--kiosk` frameless launcher flag (working identically in either `server` or `client` mode for handheld launchers like Scarlett while keeping Serverus running in the background), login rate limiting, and build script embedding `web/dist` via `//go:embed` into a standalone `serverus.exe`.
- [ ] **Phase 5+ (Expansion):** `beat-saber` provider (BeatSaver), remote access guide (NordVPN Meshnet / Cloudflare Tunnel), and optional local EMHX downcharter (`internal/downcharter`) to detect missing difficulties on download and generate Easy/Medium/Hard charts (verifying upstream license compatibility or using a clean-room Go implementation, crediting `IagoHale/EMHX-downcharter-generator`).
