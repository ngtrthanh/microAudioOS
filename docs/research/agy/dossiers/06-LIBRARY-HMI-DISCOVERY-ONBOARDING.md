# Subsystem Dossier 06 — Library Indexing, Classical/Jazz Discovery, HMI & Safe Onboarding

- **Subsystem:** Music Metadata Extraction, Relational/FTS Indexing, Album-First Listening Room HMI, Multi-Platform Dev Portability & First-Boot Security/Onboarding
- **Evidence Depth:** `D2` (Source inspection of `ui/main.go`, `ui/flac.go`, `ui/import.go`, `buildroot/provision.sh`, PR #18 `ui/login.go` + teardowns of Roon, Innuos Sense, Melco/MinimServer/SongKong, Navidrome, myMPD, Volumio, LUMIN, OwnTone) + `D3` (`verify_maos_architecture.py` multi-tag Vorbis audit + Windows `go test` portability failure verified); `D4` (`BLOCKED: 100k-track physical USB SSD scan & mobile phone onboarding test`)
- **Primary References Inspected (Pinned):**
  - mAOS `ui/main.go`, `ui/flac.go`, `ui/import.go`, `buildroot/provision.sh` (`a611f38`) & PR #18 (`6e86439`)
  - Roon (`Valence` entity graph + `Signal Path`, `help.roonlabs.com`), Innuos `Sense` (`innuos.com/kb/`), Melco/DELA + `MinimServer 2` + `SongKong` (`minimserver.com/melco/`)
  - Navidrome (`navidrome.org`, GPLv3 Go + SQLite + OpenSubsonic), `myMPD` / `myMPDos` (`jcorporation`, GPLv3), `Volumio 3`, `LUMIN` (OpenHome), `OwnTone` (`owntone-server`, GPLv2)
  - Permissive Go libraries: `modernc.org/sqlite` (`BSD-3-Clause`, `CGO_ENABLED=0` FTS5) & `github.com/dhowden/tag` (`BSD-2-Clause`)

---

## 1. Component Boundaries & Data Flow (Box A Control & Library Plane)

```mermaid
flowchart LR
  subgraph Onboarding["Physical-Presence Bootstrap (FAT32 Boot Partition)"]
    CARD["FAT32 Boot Card: maos-login.txt (or pre-flash owner secret)"] --> AUTH["Authenticated Session / Token Store (0600)"]
  end

  subgraph Scanner["Incremental Library Scanner (Box A Go Control Plane)"]
    FS["/mnt/music (ext4 RO or RW Import)"] --> PARSE["Multi-Value Tag & Artwork Parser (FLAC, WAV/LIST/ID3, DSF)"]
    PARSE --> DB["modernc.org/sqlite (WAL + FTS5 + track_tags junction table)"]
  end

  AUTH --> UI["mAOS Graphite Gold HMI (6 Skins, Album/Work-First, Honest Signal Path)"]
  DB --> UI
  DB --> SUB["Optional Read-Only OpenSubsonic / UPnP Media Feed"]
```

---

## 2. Industry Teardown: Library Discovery & Onboarding Mechanisms

| System | Storage & Query Engine | Classical / Jazz Metadata Handling | Cover Art Handling | First-Boot Onboarding & Auth Model | Reusable Lesson for mAOS |
|---|---|---|---|---|---|
| **Roon** | Custom local object DB + cloud `Valence` graph | First-class **Composer → Work → Movement (`PART`) → Performance / Conductor / Soloist** separation | Multi-page PDF booklets + embedded + folder art | Account login; local ROCK web status page | **Separate `Work`/`Movement` grouping** and **Signal Path** transparency badge (`Source ->Staging -> Engine -> ALSA hw_params`). |
| **Melco + MinimServer 2** | In-memory compact tag index backed by file cache | **Industry benchmark for tag browsing:** multi-value tags (`ARTIST`, `COMPOSER`, `CONDUCTOR`, `ORCHESTRA`) drill down dynamically in any order! | Folder + embedded art via HTTP | Front OLED + headless LAN DHCP + `PLAYER` port | **Never flatten multi-value Vorbis tags into a single string!** (`AGY-F07`). |
| **Innuos Sense** | Custom fast local DB (migrated off Perl LMS) | Album-first grid, Composer/Release Type/Resolution filters, Qobuz/TIDAL merge | Embedded + local cached thumbnails | `my.innuos.com` / mDNS discovery + explicit `System Modes` | Keep mAOS's clean **Listening Room** aesthetic; expose explicit `Standalone` vs `Dual-Box` role status. |
| **Navidrome** | **Go + SQLite** (`album`, `media_file`, `artist`, `media_file_artists` M:N junction + FTS) | Full multi-artist/role support (`composer`, `conductor`, `performer`) in modern v0.53+ schema; scales >500k tracks in `<150 MB` RAM | Streaming extracted embedded art + resized cache | First-visit admin creation *(designed for localhost/reverse-proxy setup, risky on raw port 8080 LAN)* | Proves **Go + SQLite** handles 100k–500k tracks effortlessly; **do not copy GPLv3 code**—build clean `MIT-0` schema on `modernc.org/sqlite`. |
| **myMPD / `myMPDos`** | MPD tag cache + smart playlists | Exposes MPD multi-tag filters (`Composer`, `Performer`, `Work`) | Embedded `readpicture` + folder art | **`bootstrap-simple.txt` on FAT boot partition** + PIN/ACL | **Gold-standard headless Pi bootstrap:** zero serial cable, physical SD card ownership proves identity! |
| **mAOS RC1 (`a611f38`) & PR #18 (`6e86439`)** | **Flat `[]Track` RAM slice capped at `30,000` tracks**; full walk on every scan (`ui/main.go:91`) | **Drops repeated Vorbis keys** (`ui/flac.go:55`); ignores WAV `LIST INFO`/`ID3v2` tags; no `WORK`/`CONDUCTOR` | Folder `cover.jpg` only (**no embedded FLAC `METADATA_BLOCK_PICTURE` type 6!**) | RC1 requires serial console (`cat /root/.maos-ui/token`); **PR #18 allows unauthenticated first LAN client to set `PIN 0000` or `none`!** | Fix all four gaps cleanly in Go without bloated JS frameworks or GPLv3 dependencies! |

### Three Source-Verified Defects Found in `ui/` (`D2` + `D3` Evidence)
1. **Multi-Value Vorbis Tag Truncation (`AGY-F07`):** Verified by `verify_maos_architecture.py` (`flac_vorbis_multi_tag_audit`): in `ui/flac.go` line 55, `if v!=""&&tags[k]==""{tags[k]=v}` discards `ARTIST=Leonard Bernstein` when `ARTIST=Wiener Philharmoniker` appeared first, and discards secondary `GENRE` or `COMPOSER` tags.
2. **Missing Embedded FLAC Artwork (`METADATA_BLOCK_PICTURE`, Block Type `6`):** Most digital purchases from Qobuz, Bandcamp, Presto Classical, and 2L embed artwork inside FLAC block type `6` without separate `cover.jpg` files. Adding ~35 lines in `ui/flac.go` to record `(picture_offset, picture_length, mime)` (without keeping image bytes in RAM!) serves embedded covers in `O(1)` memory!
3. **Broken Cross-Platform Host Build (`ui/import.go`):** Executed `go test` on Windows (`Go 1.25.2`): `ui/import.go` fails to compile (`undefined: syscall.O_DIRECTORY`, `syscall.Statfs_t`, plus Linux-only `/proc/self/fd/%d`) because it lacks `//go:build linux` + a non-Linux host stub, breaking `BUILDME.md` §7 ("Fast UI development without an image") on Windows and macOS workstations!
4. **PR #18 First-Run Security Flaw:** Letting the first unauthenticated HTTP visitor on port `8080` choose `"no password"` or `"0000"` creates an unauthenticated takeover race on shared home routers and leaves cleartext sessions exposed without logout/revocation.

---

## 3. Dependencies & Licensing

| Component | License | CGO Required? | Role in mAOS (`MIT-0`) |
|---|---|---|---|
| **mAOS Graphite Gold Single-Page UI (`ui/index.html`)** | `MIT-0` | No | Retain! Zero npm/React supply-chain attack surface; fast, distinctive, owner-approved. |
| **`modernc.org/sqlite`** | `BSD-3-Clause` | **`CGO_ENABLED=0`!** | Persistent incremental track `(mtime, size)` index + **FTS5** instant search past `250,000+` tracks while keeping `build-image.sh`'s pure-Go ARM64 cross-compile intact! |
| **Native `ui/flac.go` + `dhowden/tag` (optional)** | `MIT-0` / `BSD-2-Clause` | **`CGO_ENABLED=0`!** | Multi-value Vorbis comments, FLAC `PICTURE` block offset indexing, and WAV `ID3v2`/`LIST INFO` support. |

---

## 4. ADR-AGY-006 — Library Index, HMI, Metadata & Safe Onboarding

- **Decision Recommendation:**
  1. **KEEP mAOS's Original Graphite Gold HMI & Go Control Plane** (rejecting Volumio, LMS, and pCP UIs per owner constraint).
  2. **ADOPT `modernc.org/sqlite` (`BSD-3-Clause`, `CGO_ENABLED=0`)** on Box A to replace the 30,000-track full-walk RAM slice with an incremental `(path, size, mtime_ns)` scanner, multi-value `track_tags(track_id, role, value)` table (`COMPOSER`, `CONDUCTOR`, `ENSEMBLE`, `WORK`, `ARTIST`, `GENRE`), FTS5 search, and persistent queue/favorites/session ledger.
  3. **EXTEND `ui/flac.go`** (~50 LoC `MIT-0`) to retain all multi-value Vorbis tags, index embedded FLAC `METADATA_BLOCK_PICTURE` byte offsets (zero RAM bloat), and isolate Linux-specific `openat` syscalls behind `import_linux.go` + `import_other.go` so `go test ./...` passes on Linux, macOS, and Windows!
  4. **ADOPT Physical-Presence FAT32 Credential Bootstrap (Replacing PR #18's Unauthenticated Web Setup):** During first boot (`S45maosprovision`), generate a high-entropy token (e.g. `xxxx-xxxx-xxxx-xxxx`) and write `maos-credentials.txt` onto the FAT32 boot partition (and also accept an owner-created `maos-set-password.txt` placed on the SD card right after flashing!). Only *after* authenticating with that physical-possession credential may the owner opt into LAN-open listening room mode with a clear warning banner and idle-only system shutdown button.
- **Counterargument:** "Adding `modernc.org/sqlite` increases the Box A Go binary size by ~6–8 MiB." *Rebuttal:* Box A has 1–8 GiB RAM and a dedicated storage partition; trading 7 MiB of static binary size on Box A to remove the 30,000-track ceiling, enable `<10 ms` FTS5 search, support classical multi-tag navigation, and store CFLO experimental session logs in ACID SQLite is an overwhelmingly positive engineering trade. (Box B never runs `maos-ui` or SQLite!)
- **Next Validation Gate:** Benchmark incremental scan time and peak RSS on a synthetic 100,000-track multi-tag classical/jazz fixture (`<5 s` warm incremental scan, `<5 ms` FTS5 query) + browser responsiveness check across `390/768/1024/1440 px`.
