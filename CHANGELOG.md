# Changelog

Notable changes to Serverus. A version's section becomes its GitHub release notes, which the app also shows as plain text (first 60 lines) under Settings → About: keep each bullet on one line, without tables or code blocks.

## [1.7.0] - 2027-01-02

Custom visuals and song videos, a community download catalog, and video sync between devices that you control.

**Updating:** from 1.3.0 or newer, use **Settings → About**; 1.2.0 and older need one manual install.

**Upgrade note:** update every device in your network to 1.7.0 before adding song videos: 1.6.x replaces the whole song folder when a chart updates.

### Custom Visuals & Song Videos
- New **Visuals** view for Clone Hero's `Custom` folder: highways, video highways, video backgrounds and image backgrounds, with streamed previews.
- Admins upload files there and delete them to the Recycle Bin, unless this PC is set to delete permanently.
- Expanded song cards show a song's video; admins add or remove `video.*` and set `video_start_time` on song folders (not `.sng`).
- **Smart ZIP Merger** adds the videos of a Performance Mode `.zip` to the matching songs, in the background and without touching charts.

### Community Catalog & Downloads
- **Visuals → Catalog** comes with community Google Sheets: Performance Mode packs, highways and venues, and moocartoons' music video timecodes.
- Admins download Google Drive and MEGA files and folders; from Singles folders, only videos for songs you have that lack one.
- YouTube entries use `yt-dlp` and, if needed, a JavaScript runtime, downloaded only after an admin confirms and checked by SHA-256.
- A sheet's timecode is written to `video_start_time` with its video. MediaFire, Dropbox folders and web pages stay manual (**Copy link**).

### Navigation Menu
- The **≡** menu (gamepad **Menu**) now lists every view; turning one off under **Settings → UI** only unpins it from the top bar.

### Video Sync Between Devices
- Adding or removing a song's `video.*` no longer counts as a chart change, so it never re-downloads the song.
- Three switches under **Settings → Network**, per device and all off by default: image visuals (light), video visuals and song videos (large).
- Sync only adds files: none is replaced or deleted, one you delete is not copied back, and progress is shown in bytes.

## [1.6.3] - 2027-01-02

A quieter Search page and new controller button images.

**Updating:** from 1.3.0 or newer, use **Settings → About**; 1.2.0 and older need one manual install.

### Spotify Playlists Toggle
- New **Spotify playlists** switch under **Settings → UI**, for admins: off by default and saved in each browser.
- While it is off, Search hides **Import Spotify playlist** and its window. No saved data is removed, and the server is unchanged.

### Controller Glyphs
- All Xbox, PlayStation and Nintendo button images are new, from Kenney's CC0 1.0 **Input Prompts 1.5**, and stay sharp at every size.
- On the **Light** theme they adapt for contrast.
- Kenney is credited under **Settings → About → Credits**, in the README and in `THIRD_PARTY_NOTICES.txt`.

## [1.6.2] - 2027-01-01

Compact song cards, tidier Settings, and an on-screen keyboard and right-stick scrolling for gamepads.

**Updating:** from 1.3.0 or newer, use **Settings → About**; 1.2.0 and older need one manual install. Update every PC in your network.

### Settings
- **Language** on the **UI** tab is now a list that previews as you move, with **Auto** to follow your browser.
- On the **Node** tab, **Key combination** shows only while **Global shortcut** is on, and is now a list.
- **Global shortcut**, **Game launcher** and **Automatic checks** are now compact switches.

### Song Cards
- Songs in Library, Setlists, Search, Downloads and Recent are compact cards: cover, title, artist, charter, difficulties and instruments.
- Each song is one D-pad step. Open it (**A**) for the other details and the buttons, preview included; **B** or **Escape** closes it.
- The **X** quick delete now works on open cards only.

### Gamepad
- On the Serverus PC, **A** on a text field opens the Windows on-screen keyboard, and leaves one already open as it is.
- The **right stick** scrolls lists, Settings and dialogs.

## [1.6.1] - 2027-01-01

A Windows Firewall fix, new controller button images, easier Settings and better game detection.

**Updating:** from 1.3.0 or newer, use **Settings → About**; 1.2.0 and older need one manual install. Update every PC in your network.

### Windows Firewall
- The installer now removes old and blocking rules for `Serverus.exe` and allows **Private** and **Public** networks, so Windows no longer asks with a dialog a gamepad cannot answer.
- On a public Wi-Fi, others there can reach the sign-in page. Portable copies get no rule.

### Controller
- The bottom bar keeps **Menu** on the left and groups navigation and actions on the right.
- Buttons are shown as Xbox, PlayStation or Nintendo images that adapt to dark and light themes.

### Settings
- **Theme** and **Controller icons** are compact lists that preview as you move; **Escape** or **B** puts the old choice back.
- The D-pad stays in the open panel; **B**, or **Left** at its left edge, returns to the categories, and **Menu** closes Settings.
- Short animations on tabs, lists and dialogs, off if your system asks for reduced motion.

### Game Detection
- `Clone Hero.exe` and `YARG.exe` are also found through the registry, shortcuts, launcher folders and folders beside your songs.
- A portable copy is remembered once Serverus has seen it running.
- Admins have a **Re-scan** button on the **Clone Hero** and **YARG** tabs.

## [1.6.0] - 2027-01-01

A controller bar, a reorganized Settings screen, tabs you choose and a phone Score Card Studio.

**Updating:** from 1.3.0 or newer, use **Settings → About**; 1.2.0 and older need one manual install. Update every PC in your network.

### Controller
- While you use a gamepad, a bar along the bottom shows what each button does where the focus is.
- Button icons follow your Xbox, PlayStation or Nintendo controller; **Settings → UI** can override them.
- **Menu** opens and closes Settings from any tab, and **View** jumps to the current tab and back.
- The D-pad now reaches rows that hold a single control.

### Settings & Navigation
- Settings has new tabs: **Clone Hero**, **YARG**, **UI**, **Node**, **Network**, **Account & Sources** and **About**.
- **Network** moved from the main bar into Settings; a dot on the gear marks join requests and paused deletions.
- **Quick-access tabs** lets each browser hide Library, Setlists, Search, Downloads or Recent from the main bar.
- Admins use **Apply** to save how Serverus opens on its PC and restart it in that mode.
- **Downloads** now shows each song with the same details as the other song lists.
- The header's fullscreen button is gone; **F11** still works in Serverus's own window.

### Score Cards
- **Score card** is now only on **Recent** rows and only on phones, no longer on Library rows, desktops, TVs or Windows handhelds.
- Songs with no play on **Recent** have no score card.
- Switches choose what the card shows, and the 9:16 format is laid out for Instagram Stories.
- YARG games with several players show each one on the card, with the band score and stars; **Recent** names them.

## [1.5.0] - 2027-01-01

Synced setlists, YARG support and an optional game launcher.

**Updating:** from 1.3.0 or 1.4.0, use **Settings → About**; 1.2.0 and older need one manual install. Update every PC in your network.

### Synced Setlists (Clone Hero & YARG)
- A new **Setlists** tab lists each setlist's songs with their details; admins create, rename, reorder and delete.
- Admins use **Add to setlist** on Library and Recent rows, and set each song's speed from 5% to 5000%.
- Setlists sync between your PCs; read-only mirrors receive them but cannot edit them.
- They are written as Clone Hero `.setlist` files (`EA EC 33 01`) and YARG `playlists\*.json`, which have no speed.
- Files are backed up first; Serverus never overwrites one it did not write or import.
- Admins can import setlists and playlists made in the games; `favorites.json` is only copied, never changed.
- **Generate difficulties** now updates the song's MD5 and SHA-1 hashes in setlists and playlists.

### YARG Support
- YARG Stable and Nightly are detected automatically; **Settings** can choose the channel and folders.
- YARG scores show on **Recent** across devices and under **Scored** and **Recently played** in the Library.
- Score cards take YARG runs, with **Beginner**, **Expert+** and Gold, Silver or Brutal stars.
- Only a temporary copy of `scores.db` is read, never while `scores.db-journal` exists; the live file is not locked.
- **Library Doctor** now recognizes `notes.midi` and `notes.txt` charts.

### Game Launcher & Global Hotkey
- Optional, off by default, for admins and set per PC: start Clone Hero or YARG on the Serverus PC from the header.
- Games are detected, or choose a local `Clone Hero.exe` or `YARG.exe`; ones in songs folders or the Recycle Bin are refused.
- A running game is not started twice, and YARG gets `-download-location` from the YARC Launcher's settings.
- A global hotkey, changeable without a restart, shows or minimizes Serverus's own window.

### Links & Licenses
- The app no longer opens other sites: manual downloads and release notes have a **Copy link** button instead, which also works with a gamepad in Serverus's own window.
- **Credits** shows the full license texts of the software built into Serverus; the installer adds them as `THIRD_PARTY_NOTICES.txt`.

## [1.4.0] - 2026-12-31

A native app window, shareable score cards, play history across your devices and richer song details.

**Updating:** from 1.3.0, use **Settings → About**; 1.2.0 and older need one manual install. Update every PC in your network.

### Native App Window
- **App window** and **Fullscreen** now open in Serverus's own window (Microsoft Edge WebView2), for TVs and handhelds such as the ROG Ally.
- Switch fullscreen with the header button, also from a gamepad, or with **F11**.
- Closing the window leaves Serverus in the tray, and starting it again brings the window back.
- Without the WebView2 Runtime, Serverus opens Edge, Chrome or Brave instead.
- If you used these modes before, sign in once in the new window.

### Score Cards
- **Score card** on any library song makes a picture in 9:16, 1:1 or 16:9, in four styles.
- Scores come from Clone Hero's `scoredata.bin` on the Serverus PC, which is never changed.
- You can also type a score, or leave it out for a showcase card.
- Download the PNG; **Copy** and **Share** need Serverus opened on its own PC or over HTTPS, and a browser that supports them.
- New **Recently played** and **Scored** filters in the Library.

### Recent Plays Across Devices
- Songs appear on **Recent** from Clone Hero's score file or `currentsong.txt`, so Export Current Song is optional.
- Plays sync between your PCs, including a read-only mirror's own; pick one device or all of them.
- See the **Last 24 hours** or **All history**: the last day is always kept, plus the newest 500 older plays per device.
- Recent rows offer **Score card**, and for admins **Generate difficulties**, **Edit** and **Delete**.

### Song Details & Missing Difficulties
- Search, Library and Recent show instrument intensity, `E`/`M`/`H`/`X` difficulties and duration alike.
- Clone Hero color tags no longer show in song names, and covers line up across cards.
- **Generate difficulties** (admins) appears only on songs missing Hard, Medium or Easy on 5-fret Guitar or Bass.
- The **Missing difficulties** filter lists those songs, and **Generate all missing** fills them in.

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
