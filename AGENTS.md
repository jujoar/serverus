# AGENTS.md — Serverus

## Project Vision
**Serverus** is a self-hosted platform (*source of truth*) to manage, request, and synchronize rhythm game song libraries across multiple devices.
- **Initial game (MVP):** Clone Hero.
- **Planned extensibility:** Beat Saber (and other rhythm games) via per-game libraries and external providers scoped by `game_id`.

### Core Components
1. **Server (`server/`):** Single source of truth. Manages a configurable songs directory per game (e.g., `CLONE_HERO_SONGS_DIR`), indexes the catalog in SQLite with SHA-256 hashes, integrates external song sources via adapters, processes downloads through an async queue, and serves the mobile web app.
2. **Mobile Web App (`web/`):** Mobile-first PWA served by the Fastify server. Handles user authentication and roles, song search across connected providers, song requests, and live download queue status.
3. **Sync Client (`client/`):** Runs on secondary PCs/devices (not needed on the server machine itself when `CLONE_HERO_SONGS_DIR` points directly to the game's songs folder). Reads the server manifest and syncs only diffs.

---

## Tech Stack
- **Monorepo:** npm workspaces (`server/`, `web/`, `client/`, `shared/`).
- **Backend (`server/`):** Node.js 20+, TypeScript, Fastify, SQLite (`better-sqlite3`), Zod for runtime and environment validation.
- **Mobile Frontend (`web/`):** React + Vite + TypeScript + Tailwind CSS (served as static assets by Fastify in production).
- **Sync Client (`client/`):** TypeScript (Node.js CLI) consuming the manifest and file download endpoints.
- **Shared Types (`shared/`):** Shared TypeScript contracts across server, web, and client.
- **Testing:** Vitest.

---

## Architecture & Agent Rules
1. **Language Convention:**
   - All code, identifiers, comments, error messages, documentation, and Git commit messages must be written in **English**.
2. **Multi-game ready without over-engineering:**
   - Every catalog, download, and manifest entity includes `game_id` (initial value: `"clone-hero"`).
   - Core endpoints are scoped by game: `GET /api/games/:gameId/manifest`, `GET /api/games/:gameId/songs`.
   - Do not implement Beat Saber logic yet; only keep the schema and routing ready for future games.
3. **Provider Adapter Pattern (`SongProvider`):**
   - External song sources live in `server/src/providers/` and implement a shared interface (`gameId`, `providerId`, `search()`, `download()`).
   - First provider (Phase 2): `enchor.us` for `clone-hero`.
4. **Asynchronous Downloads:**
   - Never block an HTTP request with file downloads. Use a SQLite-backed queue with states: `pending`, `downloading`, `completed`, `failed`.
5. **Versioned Migrations:**
   - Store SQLite schema migrations in `server/src/db/migrations/` (`001_init.sql`, `002_...sql`) and apply them automatically on server startup.
6. **Small, Focused Modules:**
   - Keep files concise (ideally < 200 lines) with clear single responsibilities to stay friendly to local model context limits.
7. **Strict Scope & Verification:**
   - Work strictly on the active phase. Do not scaffold files for future phases unless explicitly asked.
   - Write unit tests with Vitest for every new service/route and run `npm test` before marking a task complete.
   - Never hardcode secrets or machine-specific paths; use `.env` and keep `.env.example` up to date.
   - Update the Roadmap section in this file whenever a phase is completed.

---

## Roadmap
- [ ] **Phase 1 (Active — Server Core):** npm workspaces + TypeScript + Vitest setup, Fastify server, SQLite with `001_init.sql` (`songs` and `downloads` tables with `game_id`), `clone-hero` directory scanner (supporting `.sng` files and song folders with SHA-256 hashing), and `GET /api/health` + `GET /api/games/:gameId/manifest` endpoints with tests.
- [ ] **Phase 2 (Providers & Downloads):** `SongProvider` interface, `EnchorProvider` (`enchor.us`), search API, and async download queue with status tracking.
- [ ] **Phase 3 (Users & Mobile Web App):** Authentication, roles (`admin` / `user`), song request workflow, and mobile-first web UI served by Fastify.
- [ ] **Phase 4 (Sync Client):** CLI tool comparing local folder against `GET /api/games/:gameId/manifest`, downloading diffs, and verifying SHA-256 checksums.
- [ ] **Phase 5+ (Expansion):** `beat-saber` provider (BeatSaver) and secure remote access (Tailscale / Cloudflare Tunnel).
