# Serverus Downcharter — Specification v1.0

Generates missing Hard / Medium / Easy 5-fret charts. Pure Go, stdlib only, integer arithmetic.
Clean-room: written without reading any third-party downcharter. `AGENTS.md` asks to acknowledge
`IagoHale/EMHX-downcharter-generator`; do so in the credits (no code or design comes from it).

## 1. Scope and safety invariants

| Instrument | `.chart` sections | `.mid` track |
|---|---|---|
| Guitar | `[{Expert,Hard,Medium,Easy}Single]` | `PART GUITAR` |
| Bass | `[{Expert,Hard,Medium,Easy}DoubleBass]` | `PART BASS` |

Everything else (drums, keys, vocals, rhythm, co-op, 6-fret GHL, legacy `T1 GEMS`) is untouched.

- **Authored:** a difficulty with at least one playable note. Markers alone do not count.
- **Source** (per instrument): Expert if authored, else Hard. Neither: nothing to do.
- **Missing:** a level below the source with no playable note. Only missing levels are written.

Invariants:
1. An authored difficulty is never changed.
2. Tempo, time signatures, `[SyncTrack]`, `[Events]`, lyrics, metadata, Star Power and solo
   phrases are never changed. `song.ini` is never written.
3. No note is moved or invented: generated onsets are a subset of source onsets.
4. Output is a pure function of the input bytes and the algorithm version (needed for P2P, 6.5).
5. Any parse error, unsupported feature or failed check leaves every file as it was.

## 2. Pipeline

An **event** is all source notes at one onset: `tick`, fret mask (G=0 R=1 Y=2 B=3 O=4, or open),
sustain, force/tap flags. `.chart` groups by equal tick; `.mid` groups note starts within
`tol = R/48` ticks of the first (`R` = resolution/PPQ).

`parse → time map → weights → select H → select M → select E → shapes → sustains → flags →
write → re-parse and check → commit`

Selection cascades: H selects from the source, M from the computed H, E from the computed M.
The cascade ignores authored lower charts, so a generated level does not depend on which others
exist. With a Hard source, M selects directly from it.

## 3. Timing and rhythmic importance

### 3.1 Time map (microseconds, `int64`)

- `.chart`: `R` = `[Song] Resolution` (default 192). `[SyncTrack]`: `B` = BPM×1000 (`mbpm`),
  `TS n [e]` = n/2^e (e defaults to 2). `A` anchors are ignored (and preserved).
  `t(x) = T_k + (x − x_k) · 60_000_000_000 / (mbpm_k · R)`; default 120 BPM, 4/4.
- `.mid`: tempo `FF 51` (µs per quarter, default 500000), time signature `FF 58` (den = 2^dd).
  `t(x) = T_k + (x − x_k) · uspq_k / R`. SMPTE division is unsupported.
- Reject `R ≤ 0`, tempo ≤ 0, numerator ≤ 0, any tick > 2^26 (overflow guard).

### 3.2 Grid class

A time signature starts a new measure. Beat `L = 4R/den`. Compound meter (`den = 8`,
`num ∈ {6,9,12}`): pulse `P = 3L`, else `P = L`. Measure `M = num·L`, `n = M/P` pulses.
`m` = offset in the measure, `i = m / P`, `b = m % P`. All matches allow ±`tol`.

A pulse is **ternary** if the meter is compound, or the source has an onset near `P/3` or `2P/3`
in it and none near `P/4`, `P/2`, `3P/4`. First matching row wins:

| Class | Condition | Base `W` |
|---|---|---|
| downbeat | `m ≈ 0` or `m ≈ M` | 1000 |
| strong | `b ≈ 0`, `i = (n+1)/2` (integer division), and `n = 2` or `n ≥ 4` | 800 |
| beat | `b ≈ 0` or `b ≈ P` | 650 |
| eighth | simple: `P/2`; ternary: `2P/3`; compound: also `P/3` | 450 |
| sixteenth | simple: `P/4`, `3P/4`; compound: `P/6`, `P/2`, `5P/6` | 300 |
| triplet | `P/3`, `2P/3` | 200 |
| sub | anything else | 100 |

### 3.3 Weight `W(tick)` and phrases

A **phrase break** lies between consecutive source events when `Δtick ≥ 2R` and `Δt ≥ 800 ms`.

`W` = class base + 250 if first of a phrase + 150 if last of a phrase + 120 if first or last
event of a Star Power phrase + 80 if sustain ≥ `R` + 40 if the shape differs from the previous.

### 3.4 Limits per level

| | Hard | Medium | Easy |
|---|---|---|---|
| Frets | G R Y B O | G R Y B | G R Y |
| Min onset gap `g` | 150 ms | 280 ms | 480 ms |
| Density budget | 5.5 notes/s | 3.0 notes/s | 1.6 notes/s |
| Largest chord | 2 | 2, at most 2 lanes apart | 1 |
| Sustain gap | `R/8` | `R/4` | `R/4` |
| Minimum sustain | `R/2` | `R/2` | `R/2` |

### 3.5 Selection

```
forced = first source event inside each Star Power phrase
A = {}
for e in candidates ordered by (forced first, W descending, tick ascending):
    add e to A if |t(e) − t(a)| ≥ g for its neighbours a in A
thin A to the density budget
```

- **Trill guard (Hard):** in a run of ≥ 6 source events alternating two shapes `ABAB…` with
  every `Δt < 200 ms`, the gap between two events of the run is `2g`.
- **Budget:** cut the song into segments of whole measures lasting ≥ 2 s.
  `B = ceil(budget · segment_duration)`. Protected: downbeats, phrase starts, forced events.
  While a segment holds more than `B`, visit classes `sub, triplet, sixteenth, eighth, beat,
  strong`; in each, first drop every second unprotected event (2nd, 4th…) as one batch, and only if
  the segment still exceeds `B`, the rest of it. A final run shorter than 2 s joins the previous segment.

Fast songs thin out by the millisecond gap; slow songs keep their subdivisions. Steady
`G R Y B` streams, 4/4, notes per second:

| Source | X | H | M | E |
|---|---|---|---|---|
| 16ths, 60 BPM | 4.00 | 4.00 | 2.00 | 1.50 |
| 16ths, 120 BPM | 8.00 | 4.00 | 2.00 | 2.00 |
| 16ths, 200 BPM | 13.33 | 5.00 | 3.33 | 1.67 |
| 8ths, 120 BPM | 4.00 | 4.00 | 2.00 | 2.00 |
| 8ths, 160 BPM | 5.33 | 5.33 | 2.67 | 1.33 |

Figures slightly above a budget are the per-segment `ceil`.

## 4. Chords, open notes, modifiers, sustains

Shapes are decided after selection, so chords never influence which onsets survive.
"Neighbour" means the previous and next retained event of the same level.

### 4.1 Hard chord reduction

One note: unchanged. Two notes: unchanged, except `G+O → G+B`. Three or more (lowest `lo`,
highest `hi`): among pairs `a < b` of the chord's own frets, minimise in order
`S(b−a) + |a+b − (lo+hi)|`, then `S(b−a)`, then `a`, with `S = {1:1, 2:0, 3:3, 4:9}`.

Examples: `GRY→GY`, `RYB→RB`, `YBO→YO`, `GYO→GY`, `GBO→BO`, `GRYBO→RB`.

A two-note chord collapses to its lower note if a neighbour with a **different** shape is less
than 180 ms away (steady strumming of one chord survives).

### 4.2 Medium and Easy chords

- **Medium:** stays a chord only if its class is downbeat or strong, or it starts a phrase,
  **and** both neighbours are ≥ 400 ms away. Width = `min(hi−lo of the Hard reduction, 2)`
  (so `GR, RY, YB, GY, RB`). Section 5 picks the frets.
- **Easy:** single notes only. Section 5 picks the fret.

### 4.3 Open notes

Open + fret chords drop the open part at every level. For a lone open:
- **Hard:** keep, unless a neighbour under 200 ms away uses B or O; then it becomes G.
- **Medium:** keep only if both neighbours are ≥ 400 ms away; else remap (section 5).
- **Easy:** always remap. Remapping treats open as lower than G.

### 4.4 Strum, HOPO, tap

Natural HOPO: a single note within the HOPO threshold of the previous note and of a different
shape. Threshold: `.chart` `65R/192`, `.mid` `R/3 + 1`; `hopo_frequency` / `eighthnote_hopo`
(or its alias `hopofreq`) comes first, then `eighthnote_hopo` (`R/2`, plus 1 in `.mid`); both come
from `song.ini` or `.sng` metadata. A source note's effective type is its natural
type after its force/tap flags.

- **Hard:** HOPO only if the source note is HOPO or tap, it is a single note differing from the
  previous retained shape, and its source predecessor was also retained. Otherwise strum.
- **Medium, Easy:** always strum.
- A force flag is written only when the wanted type differs from the target's natural type.
  Tap flags are never written.

### 4.5 Sustains

`len` = longest sustain among the event's source notes. If there is a next retained event,
`len = min(len, next.tick − tick − max(1, gap))`. If `len < R/2`, `len = 0`. One length per chord.
Dropped notes never lengthen others. In `.mid`, a source note shorter than the sustain cutoff
(`sustain_cutoff_threshold`, default `R/3 + 1`) has no sustain.

### 4.6 Star Power and solos

Phrase boundaries stay where they are. `.chart` keeps them per section: copy every `S` and `E`
line of the source section. `.mid` marks them track-wide: nothing to write. Each Star Power
phrase with source notes keeps at least one note at every level (the `forced` rule; if two
forced events are closer than `g`, both stay).

In `.mid`, Star Power is note 116; a track without any 116 uses 103 (older charts). `multiplier_note`
or `star_power_note` (103 or 116, `song.ini` or `.sng` metadata) overrides this.

## 5. Fret remapping (Viterbi, Medium and Easy)

Always map from **source** frets. `K` = 4 (Medium) or 3 (Easy) lanes. Positions are in
half-frets: source `p = lo + hi` (a single fret counts twice), range 0..8; open `p = −2`.

States per event: single note `d ∈ [0, K−1]`, `q = 2d`. Chord of width `w`: root
`r ∈ [0, K−1−w]`, `q = 2r + w`. Kept open: one state, `q = −2`.

`Cost(prev_src, cur_src, prev_dst, cur_dst) = anchor + contour + jump + repeat`

| Term | Value |
|---|---|
| anchor | `λ · \|4q − max(p,0)·(K−1)\|`, `λ = 2` if `p ∈ {0, 8}` else 1; 0 for a kept open |
| contour | `s = sign(p − p_prev)`, `u = sign(q − q_prev)`: `s = u` → 0; one is 0 → 24; opposite → 64 |
| jump | `J[\|q − q_prev\|]`, `J = {0,0,0,2,4,7,10}`; 0 if either side is open |
| repeat | 10000 if same source mask and same kind (single/chord) but a different target mask (a kept open is a kind of its own) |

The first event of a phrase pays only its anchor. Each phrase is solved alone, so identical
phrases separated by breaks map identically. Ties take the lowest fret. Time `O(N·K²)`, `K ≤ 4`.

Golden cases (one phrase of single notes; `P` = open, being remapped):

| Source | Medium | Easy |
|---|---|---|
| `GGRRYY` | `GGRRYY` | `GGRRYY` |
| `BBYYRR` | `YYRRGG` | `YYRRGG` |
| `GRYRG` | `GRYRG` | `GRYRG` |
| `GOGOGO` | `GBGBGB` | `GYGYGY` |
| `YBOBY` | `RYBYR` | `GRYRG` |
| `PGPGPG` | `GRGRGR` | `GRGRGR` |
| `OOOO` | `BBBB` | `YYYY` |

## 6. Files and integration

Parsers treat input as untrusted (songs come from the internet and peers): bound every length
and count, cap a notes file at 16 MiB, return errors, never panic.
If a song has both `notes.mid` and `notes.chart`, analyse and patch each from its own content.

### 6.1 `notes.chart`

Do not re-serialise. Locate section byte spans and **splice**: append new sections at the end,
or replace the whole span of an existing section that has no playable note. All other bytes,
including unknown sections, BOM and line endings, stay identical. UTF-16 is unsupported.

Lines: `tick = N type len` (0–4 frets, 5 force flip, 6 tap, 7 open), `tick = S type len`,
`tick = E text`. Emit sorted by tick in the file's line-ending style.

### 6.2 `notes.mid`

Support SMF format 1. Find tracks by name meta `FF 03`. Running status is accepted across meta and
SysEx events, since some tools write it that way.

| | Expert | Hard | Medium | Easy |
|---|---|---|---|---|
| Frets G..O | 96–100 | 84–88 | 72–76 | 60–64 |
| Force HOPO / strum | 101 / 102 | 89 / 90 | 77 / 78 | 65 / 66 |
| Open (only with `[ENHANCED_OPENS]`) | 95 | 83 | 71 | 59 |
| SysEx difficulty byte | 3 | 2 | 1 | 0 |

- Open and tap also come as SysEx `F0 08 50 53 00 00 dd tt vv F7` (`tt` 01 open, 04 tap;
  `vv` on/off; `dd = FF` all). An open SysEx turns a green note into an open one.
- Write only in the target level's notes and SysEx. **59, 71, 83 are written or removed only
  with `[ENHANCED_OPENS]`**; otherwise 59 is a hand-position animation. Stray force markers or
  SysEx of a missing level are removed. Hard opens use whichever method the source uses.
- Leave 103 (solo / old Star Power), 104 (tap), 116 (Star Power) and all other notes alone.
  104 and `dd = FF` taps are track-wide, so generated levels inherit them; report a warning.
- Rewrite only the edited track chunks. Copy original event bytes verbatim, recompute deltas,
  and restore a status byte where an insertion would break running status. Other chunks are
  byte-identical.
- New notes: channel 0, velocity 100; length = sustain, or `R/16` without one. At equal ticks,
  note-offs precede note-ons. Keep End of Track last (move it later if a new note needs it).

### 6.3 `.sng`: repack in place

Extracting to a folder would change `file_path` and `file_type`, which sync sees as delete plus
add (tombstones, detached play history, possible bulk-delete brake). So rewrite the container.

Layout (little-endian): header `SNGPKG`, version u32, mask[16]; metadata (length u64, count u64,
pairs); file index (length u64, count u64, entries `nameLen u8, name, size u64, offset u64`);
data (length u64, bytes). Every section length counts the bytes after its own field, metadata strings
have an int32 length, and file offsets are absolute from the start of the package. Byte `i` of each
file (restarting at 0 per file) is XORed with `mask[i%16] ^ byte(i)`.

- Unmask only the notes entry, patch it, re-mask with the same key.
- Copy header and metadata verbatim. Stream other entries' stored bytes unchanged (their mask is
  relative to their own start). Update the notes size, later offsets, and add the size delta to
  the data length.
- Accept version 1 only. Reject overlapping or out-of-range entries, gaps, trailing bytes, a wrong
  data length and duplicate notes files.

### 6.4 Atomic commit

1. `diskspace.CheckSpace`; build output in `os.MkdirTemp(songsRoot, scanner.TempPrefix+"*")`.
   Never inside a song folder: `scanFolder` hashes every file there. Flush and close.
2. Re-parse the output and check section 7 invariants.
3. Take `scanner.Lock()`. Re-hash with `scanner.ScanOne`; if it differs from the analysed hash,
   abort (409).
4. Keep the files being replaced in a `scanner.TempPrefix` folder of the songs root (hard link, else
   copy; scans ignore it), then `os.Rename` the temp file over the original. With two notes files,
   restore the first if the second fails. Restore if step 5 fails; remove the folder afterwards.
5. `ScanOne` + `UpsertSong` for this song only (not `ScanAndSync`, which takes the same lock).

A rename that fails because Clone Hero or a peer transfer holds the file returns a retryable error.

### 6.5 Serverus integration

Admin only:
- `GET /api/songs/{id}/downchart` → `format`, `supported` (with `reason`), `read_only`, the current
  `file_hash`, and per file and instrument: `authored`, `missing`, `source`, warnings.
- `POST /api/songs/{id}/downchart` with optional `levels` (default: every missing one) and
  `file_hash` → new hash and note counts; 403 read-only, 409 stale or busy, 422 unsupported,
  507 disk full.

**Only on the user's choice.** Library: "Generate Difficulties" shows what exists and what will be
created. Download: `POST …/downloads` and request approval accept `downchart`; the UI preference is
ask (default), always or off, and nothing is asked when the search metadata shows nothing is missing.
The worker generates before indexing, so peers receive the finished chart at once. It never fails a
download: the outcome is stored in `downloads.note` (migration `009`).

The Library dialog warns: existing high scores may not carry over because the chart file changes.

**P2P:** no protocol change. `UpsertSong` bumps `modified_at` when the hash changes, peers fetch
the newer copy of the same path, verify SHA-256 and swap it in. Song ID and history remain.
Deterministic output means two nodes generating the same levels converge on one hash; different
choices resolve by newest `modified_at`. On `read_only` nodes every chart edit is refused (the
mirror would diverge).

### 6.6 Code layout

`internal/downcharter/` (files under ~200 lines). Core: `model.go`, `timing.go`, `weights.go`,
`select.go`, `shapes.go`, `viterbi.go`, `plan.go`. Formats: `chart.go`, `chart_file.go`,
`midi_read.go`, `midi_decode.go`, `midi_write.go`, `sng.go`. API: `inspect.go` (`Inspect`),
`rewrite.go` (output check of section 7), `song.go` (loading), `stage.go` (`Generate`, `Result.Stage`,
`Staged.Commit`). `Generate` only reads; `Stage` writes temporary files outside the song folder and
`Commit` renames them. Lock, re-hash, disk-space check, backup and database work (6.4) belong to
`internal/server/downchart.go`; the download step is `internal/downloader/downchart.go`.

## 7. Verification

`X` source, `H, M, E` generated, `ev_i` consecutive events. Unit tests assert:

| # | Invariant |
|---|---|
| 1 | `tick_i < tick_{i+1}`; `ticks(E) ⊆ ticks(M) ⊆ ticks(H) ⊆ ticks(X)` |
| 2 | Frets and chord size within 3.4; Medium has no `G+B`; Easy has no chord or open |
| 3 | `t_{i+1} − t_i ≥ g` (except two forced events; doubled inside trill runs) |
| 4 | `len = 0`, or `len ≥ R/2` and `tick_i + len ≤ tick_{i+1} − gap` |
| 5 | Segment count `≤ max(B, protected count)` |
| 6 | Source has notes ⇒ every generated level has notes; Star Power coverage (4.6) |
| 7 | Over same-phrase pairs with `p` changing: same direction ≥ 0.85 (M), ≥ 0.75 (E); inversions ≤ 0.02 |
| 8 | Adjacent equal source mask and kind ⇒ equal target mask |
| 9 | `.chart`: removing inserted spans restores the input bytes |
| 10 | `.mid`: untouched chunks equal; edited tracks minus inserted events equal the originals (tick + bytes) |
| 11 | `.sng`: metadata and every other entry's stored bytes equal |
| 12 | Same input ⇒ identical bytes; a second run finds nothing missing and writes nothing |
| 13 | Authored levels decode to the same events before and after |

Also: table tests for 4.1 and section 5 goldens; DP cost equals brute force on short inputs;
`go test -fuzz` for each parser; commit tests for stale hash, failed rename and full disk.
Build fixtures in test code; commit no third-party charts. A throwaway script over random
4/4 charts met invariants 1–6 (not asserting the trill doubling or the Medium `G+B` rule) and,
on the single-note ones, reached ≥ 0.96 (M) and ≥ 0.89 (E) on invariant 7.

## 8. Verify before implementing

Checked in December 2026 against the public format documentation
([SngFileFormat](https://github.com/mdsitton/SngFileFormat),
[GuitarGame_ChartFormats](https://github.com/TheNathannator/GuitarGame_ChartFormats)). No real song
files were available, so nothing is verified against real files or in game yet.
- [x] `.sng` header, metadata, index and data layout, XOR mask.
- [x] MIDI note numbers, `[ENHANCED_OPENS]`, SysEx types (01 open, 04 tap); `.chart` syntax.
- [x] HOPO defaults (`.chart` `65R/192`, `.mid` `R/3 + 1`); `.mid` sustain cutoff (1/12th step).
- [ ] SysEx framing and difficulty bytes (not in the pages read); exact cutoff tick and the
  `eighthnote_hopo` value.
- [ ] Round-trip of real `.sng`, `.mid` and `.chart` files.
- [ ] High scores keyed by chart-file hash; which file wins when `.mid` and `.chart` coexist.
- [ ] Gaps, budgets and cost weights by playtesting; bump the algorithm version when they change.
