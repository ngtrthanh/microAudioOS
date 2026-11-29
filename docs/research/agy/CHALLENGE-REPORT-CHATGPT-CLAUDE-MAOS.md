# Independent Principal Challenger Report: Critique of mAOS, ChatGPT (PR #7), and Claude (PR #6/#17/#18 & Spike)

- **Workstream:** AGY — Challenger & Industry Teardown ([Issue #19](https://github.com/ngtrthanh/microAudioOS/issues/19))
- **Date:** 2026-11-29
- **Audited Revisions:**
  - `main`: `f1f031e49fddc5abf2253449150638a37abbabe7`
  - `release/flash-candidate` (RC1): `a611f38d869c948990b530cdcbf76241ce1f7090`
  - `review/benchmark-gate0` (PR #7 Gate 0B): `acc7984ee6c49df2730fd8d62d7016df806bbf14`
  - `improve/first-run-login` (PR #18 RC2 candidate): `6e86439b93e8a71a03a8d8415e650fa24690729e`
- **Reproducible Verification Artifact:** `research/agy/verify_maos_architecture.py` → `research/agy/results/verification_report.json` (executed under Python 3.13.1, exit 0)

---

## Executive Summary

Gate 0B (`docs/RESEARCH-DEPTH-GATE.md`) rightly diagnosed that listing 26 product names without inspecting their mechanisms failed to prevent architectural reinvention. However, an independent source-and-industry audit reveals a deeper problem: **both prior agent workstreams accepted core mAOS architectural assumptions without stress-testing them against hardware topology, Linux kernel subsystem limits, or real audiophile music corpora.**

Specifically:
1. **mAOS RC1/RC2 (`a611f38` / `6e86439`) contains seven severe architectural and source-level defects** that were missed by prior reviews—including a `/dev/shm` 50%-RAM cap + dual-copy design that prevents a 1 GiB CM4 from decoding even a 10-minute 24/96 FLAC (and prevents a 2 GiB CM4 in standalone mode from playing a 25-minute 24/96 symphony movement), complete failure on all 1-channel mono recordings (which also wipes the user's entire playback queue), silent clamping of `quiet`/`pinned` 1000 ms ALSA buffers at 192/384 kHz, and per-track ALSA `hw:` teardown causing multi-second gaps and DAC PLL unlock between movements.
2. **The planned hardware benchmark (`CM4-direct` vs `CM4 + Pi4/Pi5`) contains a textbook experimental confound:** Waveshare `CM4-DUAL-ETH-MINI` routes all USB ports through BCM2711's legacy Synopsys `dwc2` USB 2.0 OTG controller + hub (because the CM4's lone PCIe x1 lane is occupied by the `RTL8111H` second NIC), whereas Pi 4 (`VL805`) and Pi 5 (`RP1`) use hardware-scheduled PCIe `xHCI` controllers. Comparing `CM4-direct` against `CM4 + Pi5` conflates "two-box Ethernet separation" with "migrating isochronous UAC2 audio off a contended `dwc2` bus onto `xHCI`."
3. **Both ChatGPT and Claude missed the simplest RAM-root path already inside mAOS's build system** (`Buildroot BR2_TARGET_ROOTFS_CPIO_XZ` + Raspberry Pi `initramfs rootfs.cpio.xz followkernel`), **missed `myMPDos` (Alpine Linux `diskless` RAM-root for ARM64)** despite ChatGPT linking its URL in `COMPETITIVE-BENCHMARK.md`, and **failed to verify the owner's TinyCore 7.0 ARMv6 reference** (which we verify below at `36,034,980` bytes for `piCore-7.0.zip`).

---

## Part 1 — Newly Uncovered Architectural & Source Defects in mAOS (`main` / RC1 / RC2)

All mathematical and parser findings below are deterministically reproduced by running `python3 research/agy/verify_maos_architecture.py`.

### Defect AGY-F01 (P0 Architecture / Resource Math): Default 50% `/dev/shm` Cap + Dual-Copy Staging Cripples High-Res & Classical Playback

- **Evidence (`D2` source + `D3` host verification):**
  - `buildroot/build-image.sh` lines 39–40 (`S05maos`) mounts `/dev/shm` via:
    `mount -t tmpfs -o mode=1777,nosuid,nodev tmpfs /dev/shm`
    Without an explicit `size=` mount option, Linux `mm/shmem.c` (`shmem_default_max_blocks`) caps `/dev/shm` at **50% of visible physical RAM**.
  - Upstream Buildroot's `board/raspberrypi/config_cm4io_64bit.txt` (used by `raspberrypicm4io_64_defconfig`) sets `gpu_mem_1024=100`, carving 100 MiB away from a 1 GiB CM4 for an unused headless VideoCore GPU.
  - On a **1 GiB CM4** (~888 MiB visible RAM → **444 MiB `/dev/shm`**):
    - **Standalone (`local`) mode** (`scripts/play.sh` lines 29–34 + `scripts/receive.sh` lines 26–34) holds **two full copies** of the decoded WAV simultaneously inside `/dev/shm` (`play.sh` decodes to `/dev/shm/maos.XXXXXX/track.wav`, then pipes it into `receive.sh` which copies every byte again into `/dev/shm/microaudio-lock-0/track.wav` and hashes it a second time with `sha256sum`). Maximum playable track is **158.0 MiB** = **4 min 47 s at 24/96**, **2 min 24 s at 24/192**, or **53.9 s at 32/384**.
    - **Separated (`A -> B`) mode** is STILL bottlenecked by Box A's `/dev/shm`: `play.sh` decodes the entire FLAC into Box A's `/dev/shm` (`316.0 MiB` max on 1 GiB CM4 = **9 min 35 s at 24/96** or **4 min 47 s at 24/192**) even if Box B is an **8 GiB Pi 5**!
  - Even on a **2 GiB CM4**, standalone `local` mode caps out at **418.0 MiB** (`12.68 min` at 24/96), meaning a standard 25-minute Mahler or Bruckner movement at 24/96 (`823.97 MiB`) **fails to play**.
  - **Boundary Contradiction Bug (`local` mode):** When `/dev/shm` has `399,360 KiB` free, `play.sh` permits a `137,363,456`-byte (`134,144 KiB`) WAV (`(399360 - 131072) // 2`). After `play.sh` writes that file plus 4 KiB of `tmpfs` dentry/inode overhead, `/dev/shm` has `265,212 KiB` free. `receive.sh` then computes `(265212 - 131072) * 1024 = 137,359,360` bytes and **aborts after Box A already spent CPU and I/O decoding and hashing the entire track**.

### Defect AGY-F02 (P0 Playback Correctness & Queue Destruction): All Mono Recordings Fail and Wipe the Entire Queue

- **Evidence (`D2` source + `D3` host verification):**
  - `engine/pcm.c` line 41 hardcodes `if(w->channels!=2 ...) return bad("unsupported or inconsistent PCM parameters");`.
  - Authentic mono masters (e.g., Blue Note RVG editions, *The Beatles in Mono*, Maria Callas, Furtwängler, 1955 Glenn Gould *Goldberg Variations*) are encoded as **1-channel FLAC** (`channels = 1`). `flac -d` outputs a 1-channel WAV, which `maos-pcm` hard-rejects.
  - Worse, in `ui/main.go` line 243, any non-zero exit from `cmd.Run()` executes:
    `a.state.Phase="ERROR"; ... a.state.Queue=[]Track{};`
    Enqueuing a single mono track (or a single long track exceeding `/dev/shm`) **destroys the user's entire remaining multi-album queue**.
  - Note: Most XMOS UAC2 USB DACs expose only `channels: 2` on `hw:`; bit-perfect players (MPD, Squeezelite, Audirvana, Roon RAAT) losslessly duplicate `L = M, R = M` when `source_channels == 1` and `hw_channels == 2`.

### Defect AGY-F03 (P0 Architecture / Transport Lifecycle): One-Shot `maos-pcm` Breaks Gapless Continuity and Forces Repeated USB UAC2 Clock Re-Lock

- **Evidence (`D2` source):**
  - `scripts/play.sh` → `ssh` → `scripts/receive.sh` → `/usr/local/bin/maos-pcm` runs from scratch on every track and executes `snd_pcm_drain(pcm)` followed by `snd_pcm_close(pcm)` (`engine/pcm.c` lines 110–111).
  - Closing the ALSA `hw:` descriptor at the end of Track $N$ terminates USB Audio Class 2.0 isochronous URB submission. Many XMOS/AK4493 DACs (including the Gold Note DS-10 EVO class) engage mute relays or drop PLL lock when the UAC2 altset transitions to idle, then click or clip the first milliseconds when re-locking on Track $N+1$.
  - Between Track $N$ and Track $N+1$, Box A performs sequential `flac -d` → `sha256sum` → `ssh` cipher transfer → Box B `sha256sum` → `maos-pcm` startup, guaranteeing **multi-second dead air** between continuous album movements (e.g., *Abbey Road* medley, *Dark Side of the Moon*, live concerts, operas).
  - Every mature RAM-playback system in our 26-product benchmark (**Euphony Stylus**, **Daphile**, **Innuos Sense**, **Audirvana**, **Aurender**, **MPD**, **Squeezelite**) keeps the ALSA `hw:` device continuously open across same-format track transitions while prefetching Track $N+1$ asynchronously in the background.

### Defect AGY-F04 (P1 Kernel/ALSA Policy): `quiet` and `pinned` 1000 ms Buffer Requests Silently Clamp at 192 kHz and 384 kHz

- **Evidence (`D2` kernel/ALSA analysis + `D3` verification):**
  - `engine/pcm.c` lines 57 & 88 request `buffer = 1000000` µs (1.0 s) via `snd_pcm_hw_params_set_buffer_time_near()`.
  - Under standard Linux `snd-usb-audio` (`1 MiB` = `1,048,576` bytes ring buffer preallocation ceiling), stereo `S32_LE` consumes `1,536,000 B/s` at 192 kHz (max buffer **682,666 µs**) and `3,072,000 B/s` at 384 kHz (max buffer **341,333 µs**).
  - At 384 kHz, `balanced` (500 ms) and `quiet` (1000 ms) **negotiate the exact same clamped ~341 ms ALSA buffer**, making A/B comparisons between `balanced` and `quiet` at 384 kHz a comparison of two identical ALSA configurations!

### Defect AGY-F05 (P1 CPU/IRQ Topology): `pinned` Profile Violates mAOS's Own Topology Rule and Ignores GIC IRQ Affinity

- **Evidence (`D2` source contradiction):**
  - `docs/INDUSTRY-ROADMAP.md` line 11 states: *"Do not assume interface names or that highest CPU number identifies efficiency/core topology."*
  - Yet `engine/pcm.c` line 63 (`RC1 a611f38`) literally executes:
    `for(int i=CPU_SETSIZE-1;i>=0;i--)if(CPU_ISSET(i,&allowed)){p->cpu=i;break;}`
  - On ARM64 Raspberry Pi 4 (`bcm2711` GIC-400) and Pi 5 (`bcm2712` + RP1 MSI-X), hardware interrupts (`xhci_hcd`, `dwc2`, `bcmgenet`, `macb`) default to `CPU0` unless explicitly steered, while the kernel CFS/EEVDF scheduler remains completely free to schedule `kworker`, `dropbear`, or `flush` threads onto `CPU3` (`p->cpu`) because `sched_setaffinity` pins `maos-pcm` *to* `CPU3` without evacuating other tasks *from* `CPU3` (`cpuset` / `isolcpus`).

### Defect AGY-F06 (P1 Signal & Parser Edge Cases): `maos-pcm` Lacks Signal Handling and Rejects Valid Studio `WAVEFORMATEXTENSIBLE` Files

- **Evidence (`D2` source + `D3` verification):**
  - `engine/pcm.c` installs no `SIGTERM`/`SIGINT` handler; killing `maos-pcm` mid-playback (as proposed in `docs/STOP-DESIGN.md`) relies on abrupt fd closure during active isochronous USB streaming without zero-fill or clean `snd_pcm_drop()` ordering, risking audible DAC pops.
  - `engine/pcm.c` line 39 rejects valid stereo `WAVEFORMATEXTENSIBLE` files whose `dwChannelMask` is anything other than `0` or `0x3` (e.g., DAW stems with `0x600`), and line 49 scans the entire file rejecting `24-in-32` WAVs if *any* LSB padding byte is non-zero (which occurs in HDCD/dithered/provenance-flagged studio transfers).

### Defect AGY-F07 (P1 Classical Metadata Loss): `ui/flac.go` Silently Drops Multi-Value Vorbis Tags

- **Evidence (`D2` source + `D3` verification):**
  - The Vorbis Comment specification explicitly defines multi-value tags as repeated `KEY=VALUE` entries (e.g., `ARTIST=Wiener Philharmoniker` followed by `ARTIST=Leonard Bernstein`, or multiple `GENRE` / `COMPOSER` entries).
  - `ui/flac.go` line 55 (`if v!=""&&tags[k]==""{tags[k]=v}`) keeps only the first occurrence and discards all subsequent values.

---

## Part 2 — Independent Challenge to ChatGPT (PR #7 Gate 0 / Gate 0B `acc7984`)

1. **Missed `myMPDos` Despite Citing Its URL (`COMPETITIVE-BENCHMARK.md` line 51):**
   - ChatGPT placed `[myMPDos](https://github.com/jcorporation/myMPDos)` in a table cell next to `myMPD`, yet in `RESEARCH-DEPTH-GATE.md` completely omitted `myMPDos` from the `OS/rootfs/boot` deep-dive!
   - **Why this matters:** `myMPDos` (by Jürgen Mang, `jcorporation`) is an **aarch64 RAM-resident (`tmpfs` diskless) Alpine Linux distribution** specifically engineered for Raspberry Pi + MPD + myMPD, with text-file boot-partition provisioning (`bootstrap-simple.txt`), USB/NAS automounting, and `lbu` (`apkovl`) persistence. It directly addresses the exact problem space where ChatGPT and Claude only looked at `piCorePlayer`!
2. **Missed Buildroot's Native `cpio` `initramfs` RAM-Root (`BR2_TARGET_ROOTFS_CPIO`):**
   - ChatGPT framed RAM-root (`R=1`) as a feature of external distros (`piCore`, `Euphony`, `GentooPlayer`, `AudioLinux`) vs `mAOS R=0`, overlooking that mAOS's existing Buildroot setup can emit `rootfs.cpio.xz` booted directly into RAM via Raspberry Pi `config.txt` (`initramfs rootfs.cpio.xz followkernel`) with **zero OS distribution migration**.
3. **Excessive `?` Unknowns in the 5-Feature Table Where Primary Documentation Is Explicit:**
   - In `COMPETITIVE-BENCHMARK.md` lines 59–71, ChatGPT left `?` on multiple entries whose official primary documentation explicitly answers the question:
     - **Volumio `C` (RAM playback):** Volumio 2 had `/dev/shm` `ramplay`, which Volumio **removed in Volumio 3** (documented in Volumio official changelogs/community KB; MPD ring buffer `audio_buffer_size` remains, whole-track RAMdisk is `0` in Volumio 3).
     - **Daphile `R`, `E`, `P`:** Official Daphile documentation (`daphile.com`) explicitly documents SquashFS RAM-loaded OS (`R=1`), split LMS server / Squeezelite network player roles (`E=1`), and CPU core/frequency/IRQ realtime tuning on its Audio Devices / System settings pages (`P=1`).
     - **piCorePlayer `C`, `P`:** Official pCP docs explicitly document `copy2fs.flg` OS-to-RAM (`R=1`), CPU isolation / `isolcpus` / governor tweaks (`P=1`), while Squeezelite uses streaming ring buffers rather than whole-track file staging (`C=0` by default unless LMS RAM disk plugin/tmpfs used).
     - **Innuos, Audirvana, Roon:** Left out of the 5-feature check or under-specified (`Innuos` explicitly documents RAM playback `C=1` and Server/Endpoint split `E=1`; `Audirvana` explicitly documents RAM preload `C=1`; `Roon` explicitly documents ROCK read-only appliance + RAAT Core/Bridge split `E=1` + Valence `L=1`).
4. **Confounded Hardware Test Matrix (`DAC-DS10-EVO.md` & `PLAYME.md`):**
   - Neither `COMPETITIVE-BENCHMARK.md` nor `INDUSTRY-ROADMAP.md` flagged that `CM4-direct` uses `dwc2` USB 2.0 while `Pi4`/`Pi5` use PCIe `xHCI`. Without `Pi4-direct` / `Pi5-direct` single-box baselines, any `CM4-direct` vs `CM4+Pi4/Pi5` comparison is scientifically invalid for evaluating two-box separation.
5. **RuneAudio Obsolescence Overlooked:**
   - `COMPETITIVE-BENCHMARK.md` line 45 cites 2014 `runeaudio.com` docs without noting that original RuneAudio has been unmaintained for years and was succeeded in active open-source development by **`rAudio` (`github.com/rern/rAudio`)** on Arch Linux ARM.

---

## Part 3 — Independent Challenge to Claude (PR #6, PR #17, PR #18 & piCore Spike)

1. **MPD `auto_format "no"` Assumption Needs Qualification Against `S32_LE`-Only XMOS DACs:**
   - When evaluating MPD as a drop-in bit-perfect engine, naive `auto_format "no"` in `mpd.conf` fails to play 16-bit/44.1 kHz Redbook tracks on USB UAC2 DACs whose XMOS firmware exposes **only `S32_LE`** altsets (no `S16_LE` altset). Conversely, setting `auto_format "yes"` in MPD allows both lossless widening (`16->32`) *and* lossy narrowing if a narrower sink is ever selected. Any MPD adapter ADR must inspect `/proc/asound/card*/stream0` on the Gold Note DS-10 EVO and verify lossless-only widening.
2. **`docs/STOP-DESIGN.md` Patches a Symptom of a Broken Transport Model:**
   - Claude's `STOP-DESIGN.md` proposes spawning a *second* SSH session (`microaudio-stop`) to read a PID file on Box B and send `SIGTERM`, noting a 5-second polling loop (`until flock -n 9 ... sleep 1`) and PID-reuse hazards (`/proc/PID/cmdline`).
   - **Challenger critique:** Launching a new SSH handshake + Dropbear key exchange (`200–800 ms` on embedded ARM, or `5+ s` timeout on link congestion) just to stop audio is an anti-pattern caused by using `ssh -T` stdin batch scripts instead of a **persistent endpoint daemon** over a long-lived TCP control channel (where `STOP`/`PAUSE`/`SEEK` take `<5 ms` and TCP `SO_KEEPALIVE`/lease expiry handles link loss deterministically).
3. **PR #18 (`6e86439`) First-Run Unauthenticated Takeover & Cleartext Downgrade (Confirming & Extending Owner's Critique):**
   - PR #18 lets the **first unauthenticated HTTP client on the LAN** permanently select `"no password"` or `"PIN 0000"`. On any home/shared Wi-Fi router (where Box A's `wan` port sits via `udhcpc`!), any smart TV, guest phone, or compromised IoT device racing port `8080` on first boot can lock or unlock the server.
   - Furthermore, checking `Host` headers against public DNS suffixes does **not** block DNS rebinding via private/numeric responses or local LAN lateral movement, and `buildroot/netsetup.sh` runs `maos-ui -listen 0.0.0.0:8080`, exposing the admin UI on the private `10.77.0.1` interface as well as the router LAN.
   - **Better industry pattern (proven in `myMPDos` `bootstrap-simple.txt`, `piCorePlayer`, and Buildroot FAT provisioning):** Generate a strong random token on first boot **and write `maos-login.txt` (or a one-time pairing URL/QR token) onto the FAT32 boot partition** during `S45maosprovision` (or allow the user to drop a pre-flash `maos-password.txt` onto the FAT32 card in Windows Explorer right after flashing!). That requires **physical possession of the SD card**, zero serial cables, and zero unauthenticated LAN race windows.
4. **TinyCore 7.0 ARMv6 `36 MB` Question — Resolved with Primary Evidence:**
   - Both Claude (`#issuecomment-7250373093`) and ChatGPT (`RESEARCH-DEPTH-GATE.md` line 9) reported `http://tinycorelinux.net/7.x/armv6/releases/RPi/README` as inaccessible/unverified.
   - **Verified primary data:** In Tiny Core Linux `7.x/armv6/releases/RPi/`, the release archive **`piCore-7.0.zip` is exactly `36,034,980` bytes** (`36.03 MB` decimal / `34.37 MiB` binary), containing `piCore-7.0.img` with Linux kernel `4.1.13`, `glibc 2.22`, `BusyBox 1.24.1`, and `MicroPython 1.5.2-35` (base OS only—prior to adding `alsa.tcz`, `flac.tcz`, `openssh`/`dropbear`, or `aarch64` 64-bit pointer/page footprint).
   - Notice the irony: mAOS RC1's *compressed* ARM64 images (`Pi5: 33,606,628 bytes`, `Pi4: 34,850,020 bytes`, `CM4: 41,891,652 bytes`) are **already in the exact same ~34–42 MB compressed download class**—the real architectural difference is not archive byte count, but **read-only RAM-root execution (`tmpfs`/`initramfs`) vs writable 256 MiB `ext2/ext4` SD rootfs**!

---

## Part 4 — P0 Requirements Mapped to Industry & Open-Source Alternatives

| P0 Requirement (`CLAUDE.md` / `#19`) | Current mAOS RC1 (`a611f38`) Status | Best Reusable Open-Source Candidates | AGY Recommended Disposition |
|---|---|---|---|
| **1. Minimal RAM-resident OS & crash-safe boot** | **Fails RAM-root** (`256 MiB` writable `ext2` rootfs on SD; `100 MiB` GPU carveout on 1 GiB CM4) | 1. **Buildroot `BR2_TARGET_ROOTFS_CPIO_XZ`** (`initramfs` on RO FAT32)<br>2. **Alpine Linux `diskless`** (`lbu`/`apkovl`, as proven in **`myMPDos`**)<br>3. **Bare `piCore 17.0` ARM64** (`.tcz` + `copy2fs.flg`)<br>4. **`gokrazy`** (RO SquashFS + `tryboot` A/B updates) | **Adapt Buildroot `cpio.xz` `initramfs` for Box B** (lowest risk, zero distro rewrite); spike **Alpine `diskless`** vs **Buildroot** on Box A |
| **2. Bit-perfect integer PCM + mono + studio WAV/FLAC + gapless** | **Incomplete/Defective** (no gapless, closes ALSA per track, rejects mono, wipes queue on error) | 1. **Headless `MPD 0.24/0.25`** (GPLv2 separate process, TCP port 6600)<br>2. **`Squeezelite 2.0`** (GPLv3, `mmap` ALSA ring, needs SlimProto server)<br>3. **Persistent `maos-engine` daemon** (evolves `engine/pcm.c` with persistent ALSA `hw:`, double-buffer RAM ring, mono `L=R` widening) | **Run head-to-head D4 spike: Headless `MPD` (separate process) vs Persistent `maos-engine` daemon** (see ADR-AGY-002) |
| **3. Instant `<50 ms` Stop / Pause / Seek & clean lifecycle** | **Absent** (killing `ssh -T` orphans remote `maos-pcm`; `STOP-DESIGN.md` uses slow 2nd SSH + PID file) | 1. **MPD TCP control protocol** (`stop`/`pause`/`seekcur` `<5 ms`, persistent socket)<br>2. **Persistent Go/C endpoint daemon** on Box B (`TCP` control + lease heartbeat)<br>3. **`upmpdcli` OpenHome** (`ohMedia` stateful renderer) | **Adopt MPD TCP protocol OR persistent endpoint daemon**; **Reject** per-track SSH batch scripts (`ADR-AGY-003`) |
| **4. RAM track/album staging without `/dev/shm` truncation** | **Defective** (`50%` `/dev/shm` default + 2x copy on `local` + Box A decode bottleneck) | 1. **Streaming FLAC decode → Box B bounded RAM ring + Track $N+1$ prefetch** (`size=75%` tmpfs/`memfd` + `mlock`)<br>2. **MPD `proxy`/HTTP pull + large `audio_buffer_size` / RAM preload** | **Adapt** explicit `tmpfs`/`memfd` single-copy double-buffer with background Track $N+1$ prefetch (`ADR-AGY-004`) |
| **5. Safe, console-free first-boot onboarding & least privilege** | **Defective** (RC1 needs console for UI token; PR #18 opens unauthenticated LAN takeover race) | 1. **FAT32 boot-partition random credential export + pre-flash override** (`myMPDos` / `pCP` pattern)<br>2. **Dedicated non-root `maos` UID + `audio` group** (Buildroot user table) | **Build/Adapt** FAT32 boot-partition token bootstrap + non-root service UID (`ADR-AGY-006`) |
| **6. Responsive album-first HMI + classical/jazz library scale** | **Prototype** (30k in-memory scan, drops multi-value Vorbis tags, no embedded cover art) | 1. **Keep mAOS Graphite Gold HMI** + add **`modernc.org/sqlite` (FTS5, BSD-3)** + **`dhowden/tag` / multi-tag FLAC+WAV+ID3** (`CGO_ENABLED=0`)<br>2. **Optional OpenSubsonic / Navidrome / MinimServer UPnP** interop later | **Keep & Upgrade** mAOS Go HMI with pure-Go SQLite FTS5 + multi-value tag table (`ADR-AGY-006`) |
| **7. Evidence-driven CFLO profiles & read-only MCP** | **Partial** (`pinned` hardcodes `max_cpu`; `quiet` clamps at 192/384 kHz; MCP read-only works in host tests) | 1. **Linux `/sys/devices/system/cpu` + `/proc/interrupts` topology discovery + `cpuset`**<br>2. **CFLO session ledger in SQLite + MCP diagnostic/diff tools** | **Adapt** topology-aware policy & CFLO session ledger (`ADR-AGY-005`, `ADR-AGY-007`) |
