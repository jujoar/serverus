# Changelog

Notable changes to Serverus. A version's section becomes its GitHub release notes, which the app also shows as plain text (first 60 lines) under Settings → About: keep each bullet on one line, without tables or code blocks.

## [1.3.0] - 2026-12-31

Auto-update, safer deletions, more ways to get songs and tools to keep the library clean.

**Updating from 1.2.0 or older:** install 1.3.0 by hand this one time; later versions can be installed from inside Serverus. Update every PC in your network.

### Auto-Update
- Serverus checks GitHub for new releases, and an admin installs them from **Settings → About**, on installed and portable copies.
- Each download is verified against the release's SHA-256 checksums, and nothing installs while songs are downloading or syncing.
- The automatic check can be turned off on each PC.

### Recycle Bin
- Deleted songs now go to the Windows **Recycle Bin** by default; each PC can choose **Delete permanently** instead.
- A song restored from the bin returns to the library and syncs back to your other PCs.
- Where Windows cannot keep a song in the bin, such as on network or USB drives, nothing is deleted.

### Downloads & Import
- **Batch downloads** (admins): tick results, or select all, and queue up to 200 at once.
- **Multi-host links:** `.sng` and `.zip` files from direct links, Google Drive, Dropbox and link shorteners; MEGA, MediaFire and folders link to their page instead.
- **Direct downloads only** hides the results that have to be fetched by hand.
- **Drag & drop import** (admins): drop `.zip` or `.sng` files on Library or Downloads; they are checked before they are added.

### Song Sources
- **RhythmVerse** (optional, off by default): search it live, alone or together with enchor.us, with duplicate charts merged.
- **Spotify playlist import** (optional, admins): paste a public playlist link, pick from the charts found and queue them.

### Library Doctor
- **Duplicates:** compare the copies of a song, see which one to keep and delete the rest.
- **Broken songs:** find missing notes, audio or metadata and damaged `.sng` files.
- **`song.ini` editor** that keeps unknown keys and comments.
- **Rename and move** song folders; your other PCs follow without downloading them again.

## [1.2.0] - 2026-12-31

- Advanced enchor.us search filters, compact song rows and audio previews.
- Cover art and pages in the library, fullscreen and a saved launch mode for each PC.
- GitHub Actions CI and draft releases.
