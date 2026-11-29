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
1. **mAOS RC1 (`a611f38`) contains source-confirmed architectural and implementation gaps (`AGY-F01`–`AGY-F03`, `AGY-F05`–`AGY-F07`)**—including a `/dev/shm` default 50%-RAM mount + local dual-copy staging design that caps playable track length well below physical RAM (with modeled examples and a proven boundary failure between `play.sh` and `receive.sh`), rejection of all 1-channel mono recordings combined with `ui/main.go` wiping the entire remaining playback queue on any track error, per-track ALSA `hw:` teardown that precludes genuine gapless playback, missing `SIGTERM` handling in `pcm.c`, multi-value Vorbis tag truncation (`D3-executed` against unmodified `a611f38:ui/flac.go`), and unguarded Linux-only syscalls in `ui/import.go` (`D3-executed` cross-OS `go vet`). *(Peer-review update Rev 2: Our initial `F04` 1 MiB static USB buffer-cap assumption has been retracted and corrected for Linux `6.12` `sound/usb/pcm.c`, and `F06` has been narrowed to respect Microsoft's `WAVEFORMATEXTENSIBLE` zero-LSB specification.)*
2. **The planned hardware benchmark (`CM4-direct` vs `CM4 + Pi4/Pi5`) contains a textbook experimental confound:** Waveshare `CM4-DUAL-ETH-MINI` routes all USB ports through BCM2711's legacy Synopsys `dwc2` USB 2.0 OTG controller + hub (because the CM4's lone PCIe x1 lane is occupied by the `RTL8111H` second NIC), whereas Pi 4 (`VL805`) and Pi 5 (`RP1`) use hardware-scheduled PCIe `xHCI` controllers. Comparing `CM4-direct` against `CM4 + Pi5` conflates "two-box Ethernet separation" with "migrating isochronous UAC2 audio off a contended `dwc2` bus onto `xHCI`."
3. **Both ChatGPT and Claude initially missed the simplest RAM-root path already inside mAOS's build system** (`Buildroot BR2_TARGET_ROOTFS_CPIO_XZ` + Raspberry Pi `initramfs rootfs.cpio.xz followkernel`), **missed `myMPDos` (Alpine Linux `diskless` RAM-root for ARM64)** despite ChatGPT linking its URL in `COMPETITIVE-BENCHMARK.md`, and **had not verified the owner's TinyCore 7.0 ARMv6 reference** (verified below at `36,034,980` bytes for `piCore-7.0.zip`). ChatGPT's independent review on `#19` has since confirmed and accepted both missed OS candidates.

---

## Part 1 — Architectural & Source Findings in mAOS (`RC1 a611f38`, Rev 2 Peer-Reviewed)

All source digests (`D2-source`), shell-math models (`D2-model`), and executed Go checks (`D3-executed`) below are reproducibly verified with strict assertions by `python3 research/agy/verify_maos_architecture.py --rc1-commit a611f38d869c948990b530cdcbf76241ce1f7090`.

### Finding AGY-F01 (P0 Architecture / Resource Math): Default 50% `/dev/shm` Mount + Local Dual-Copy Staging & Box A Bottleneck

- **Evidence (`D2-source` confirmed on `a611f38` + `D2-model` parameterized capacity math):**
  - `buildroot/build-image.sh` lines 39–40 (`S05maos`) mounts `/dev/shm` via:
    `mount -t tmpfs -o mode=1777,nosuid,nodev tmpfs /dev/shm`
    Without an explicit `size=` mount option, Linux `mm/shmem.c` (`shmem_default_max_blocks`) defaults `/dev/shm` capacity to **50% of visible physical RAM**.
  - Upstream Buildroot's `board/raspberrypi/config_cm4io_64bit.txt` (referenced by `raspberrypicm4io_64_defconfig`) sets `gpu_mem_1024=100` on 1 GiB CM4.
  - *Modeled illustrative capacities (`D2-model` — exact runtime limits on hardware remain conditional on actual `MemAvailable`, `tmpfs` free blocks, kernel/GPU reservations, and page rounding):*
    - Under modeled **1 GiB CM4** assumptions (`~888 MiB` visible RAM → `~444 MiB` `/dev/shm`), **Standalone (`local`) mode** (`scripts/play.sh:29-34` + `scripts/receive.sh:26-34`) holds **two full copies** of the decoded WAV simultaneously inside `/dev/shm`, capping modeled track size around **`158.0 MiB`** (`~4.79 min` at 24/96; `~2.40 min` at 24/192). Even in **Separated (`A -> B`) mode**, Box A's `play.sh` still decodes the full WAV into Box A's `/dev/shm` (`~316.0 MiB` modeled max on 1 GiB CM4) regardless of whether Box B has 4 or 8 GiB RAM.
    - Under modeled **2 GiB CM4** assumptions, standalone `local` mode caps around **`418.0 MiB`** (`~12.68 min` at 24/96), well short of a 25-minute 24/96 symphony movement (`823.97 MiB`).
  - **Deterministic Boundary Bug (`D2-model` exact shell arithmetic assertion passed):** When `/dev/shm` has `399,360 KiB` free, `play.sh` permits a `137,363,456`-byte (`134,144 KiB`) WAV (`(399360 - 131072) // 2`). After `play.sh` writes Copy #1 plus even `4 KiB` of `tmpfs` dentry overhead (`265,212 KiB` remaining), `receive.sh` subtracts `131,072 KiB` a *second* time (`137,359,360` bytes allowed) and **aborts after Box A already decoded and hashed the track**.

### Finding AGY-F02 (P0 Playback Correctness & Queue Preservation): All Mono Recordings Fail and Wipe the Entire Queue

- **Evidence (`D2-source` confirmed on `a611f38`):**
  - `engine/pcm.c` line 41 hardcodes `if(w->channels!=2 ...) return bad("unsupported or inconsistent PCM parameters");`. Authentic 1-channel mono masters (e.g., mono classical/jazz reissues) decoded by `flac -d` produce 1-channel WAVs and are rejected.
  - Worse, in `ui/main.go` line 243, any non-zero exit from `cmd.Run()` executes `a.state.Phase="ERROR"; ... a.state.Queue=[]Track{};` — **destroying the user's entire remaining multi-album queue** because one track failed!
  - Note (`D4` target check needed): Whether the Gold Note DS-10 EVO USB interface exposes a 1-channel altset or requires stereo (`channels=2`, lossless `L=M, R=M` duplication) is **`Unknown`** until `cat /proc/asound/card*/stream0` is captured on hardware.

### Finding AGY-F03 (P0 Architecture / Transport Lifecycle): One-Shot `maos-pcm` Precludes Gapless Playback

- **Evidence (`D2-source` confirmed on `a611f38`; acoustic/PLL effects `Unknown` pending `D4`):**
  - `scripts/play.sh` → `ssh` → `scripts/receive.sh` → `/usr/local/bin/maos-pcm` runs one process per track and executes `snd_pcm_drain(pcm)` + `snd_pcm_close(pcm)` (`engine/pcm.c:110-111`) before Box A begins decoding, hashing, and transferring Track $N+1$.
  - This serial per-track teardown structurally precludes gapless playback across continuous album movements. Actual inter-track dead-time duration and whether the Gold Note DS-10 EVO drops PLL lock or clicks mute relays on `snd_pcm_close` remain **`Unknown`** until measured on physical hardware (`D4`).

### Finding AGY-F04 (Retracted Static 1 MiB Assumption → Target `hw_params` Verification Gate)

- **Peer-Review Correction (`D2-source` Linux `6.12` verified):**
  - Our `d068b94` draft cited the legacy `<5.19` Linux `snd-usb-audio` `1 MiB` (`1024 * 1024`) static buffer ceiling. As ChatGPT rightly flagged (`lkml.iu.edu/2204.2/01219.html`, `sound/usb/pcm.c`, `sound/usb/stream.c`), Linux `>= 5.19` / `6.12` sets `.buffer_bytes_max = INT_MAX` constrained by `SNDRV_PCM_HW_PARAM_BUFFER_TIME` (`<= 2,000,000 µs`) and allocates via `SNDRV_DMA_TYPE_VMALLOC` by default (`snd_usb_use_vmalloc=true`; `512 KiB` SG cap applies only if `use_vmalloc=0`). Furthermore, `RC1 engine/pcm.c:96-99` already reads back and logs achieved `period_us` and `buffer_us`.
  - **Corrected Status (`Unknown` pending `D4`):** Fixed `1 MiB` silent clamping is **not** established on Linux `6.12`. Because `snd_pcm_hw_params_set_buffer_time_near` accepts driver-clamped values without failing, target qualification (`D4`) must still inspect the logged `period_us`/`buffer_us` across 44.1–384 kHz on the actual DS-10 EVO and compare requested vs achieved values.

### Finding AGY-F05 (P1 Policy Scope): `pinned` Profile Is Process-Only `max_cpu`, Not Topology Discovery or Core Isolation

- **Evidence (`D2-source` confirmed on `a611f38`):**
  - `docs/AUDIO-PROFILES.md` honestly documents `pinned` as process affinity to the highest allowed logical CPU, not exclusive core/IRQ isolation. While not a bug relative to its narrow RC1 doc, `for(int i=CPU_SETSIZE-1;i>=0;i--)` (`engine/pcm.c:63`) does not evacuate kernel/other threads from that core (`cgroup v2 cpuset`), does not inspect `/proc/interrupts` (`GIC`/`RP1` IRQ routing), and will select efficiency/SMT cores on future hybrid x86/ARM targets (`docs/INDUSTRY-ROADMAP.md:11`) unless replaced by capability-based topology discovery.

### Finding AGY-F06 (P1 Lifecycle & Error Handling, Narrowed per `WAVEFORMATEXTENSIBLE` Spec)

- **Evidence (`D2-source` confirmed, narrowed in Rev 2):**
  - **Correction accepted:** Microsoft's `WAVEFORMATEXTENSIBLE` (`ksmedia.h`) specification explicitly requires low-order `(wBitsPerSample - wValidBitsPerSample)` padding bits to be zero (`pcm.c:49` is valid spec enforcement, not a parser defect), and `mask != 0 && mask != 3` (`pcm.c:39`) is an intentional strict `FL|FR` layout check.
  - **Remaining Confirmed Gaps:** (1) `engine/pcm.c` installs no `SIGTERM`/`SIGINT` handler for clean stop ordering (`snd_pcm_drop` vs abrupt fd close); and (2) `ui/main.go:243` treats an unsupported file layout (mono or non-`FL|FR` extensible stem) identically to a fatal hardware error, wiping the entire playback queue instead of rejecting/skipping only the unsupported track.

### Finding AGY-F07 (P1 Metadata & Dev Portability): `ui/flac.go` Drops Multi-Value Vorbis Tags & `ui/import.go` Breaks Non-Linux `go vet`

- **Evidence (`D3-executed` against unmodified `RC1 a611f38` Go code):**
  - `verify_maos_architecture.py` extracts unmodified `a611f38:ui/flac.go` and executes `enrichFLAC()` under `Go 1.25.2` on a spec-valid binary FLAC stream with `ARTIST=Wiener Philharmoniker`, `ARTIST=Leonard Bernstein`, `GENRE=Classical`, `GENRE=Symphony` — confirming `ui/flac.go:55` (`tags[k]==""`) silently discards `Leonard Bernstein` and `Symphony`.
  - `verify_maos_architecture.py` also executes `go vet ./...` on the full unmodified `a611f38:ui/` tree: `GOOS=linux GOARCH=arm64` passes (`exit 0`), whereas `GOOS=windows GOARCH=amd64` fails (`exit != 0`) due to unguarded Linux-only syscalls in `ui/import.go`, breaking local UI development (`BUILDME.md` §7) on non-Linux hosts.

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
| **3. Fast Stop / Pause / Seek & clean lifecycle** | **Absent** (killing `ssh -T` orphans remote `maos-pcm`; `STOP-DESIGN.md` uses 2nd SSH + PID file) | 1. **MPD TCP control protocol** (`stop`/`pause`/`seekcur`, persistent socket)<br>2. **Persistent Go/C endpoint daemon** on Box B (`TCP` control + lease heartbeat)<br>3. **UPnP/OpenHome Media Server + Control Point** *(for external DS-10 EVO baseline; note `upmpdcli` is a renderer frontend, not a control point)* | **Adopt MPD TCP protocol OR persistent endpoint daemon** (`D4` verify stop-to-silence latency); **Reject** per-track SSH batch scripts (`ADR-AGY-003`) |
| **4. RAM track/album staging without `/dev/shm` truncation** | **Defective** (`50%` `/dev/shm` default + 2x copy on `local` + Box A decode bottleneck) | 1. **Full-Album RAM staging (quiet interval) vs Double-Slot Track prefetch (nonzero background I/O) vs Bounded Ring fallback**<br>2. **MPD `proxy`/HTTP pull + measured `audio_buffer_size` / RAM preload** | **Adapt** explicit `tmpfs`/`memfd` single-copy staging; compare Album-RAM vs Double-Slot vs Ring on hardware before fixing thresholds (`ADR-AGY-004`) |
| **5. Safe, console-free first-boot onboarding & least privilege** | **Defective** (RC1 needs console for UI token; PR #18 opens unauthenticated LAN takeover race) | 1. **FAT32 boot-partition random credential export + pre-flash override** (`myMPDos` / `pCP` pattern)<br>2. **Dedicated non-root `maos` UID + `audio` group** (Buildroot user table) | **Build/Adapt** FAT32 boot-partition token bootstrap + non-root service UID (`ADR-AGY-006`) |
| **6. Responsive album-first HMI + classical/jazz library scale** | **Prototype** (30k in-memory scan, drops multi-value Vorbis tags, no embedded cover art) | 1. **Keep mAOS Graphite Gold HMI** + add **`modernc.org/sqlite` (FTS5, BSD-3)** + **`dhowden/tag` / multi-tag FLAC+WAV+ID3** (`CGO_ENABLED=0`)<br>2. **Optional OpenSubsonic / MinimServer UPnP server** interop later | **Keep & Upgrade** mAOS Go HMI with pure-Go SQLite FTS5 + multi-value tag table (`ADR-AGY-006`) |
| **7. Evidence-driven CFLO profiles & read-only MCP** | **Partial** (`pinned` is process-only `max_cpu`; target `hw_params` unmeasured; MCP read-only works in host tests) | 1. **Linux `/sys/devices/system/cpu` + `/proc/interrupts` topology discovery + `cpuset`**<br>2. **CFLO session ledger in SQLite + MCP diagnostic/diff tools** | **Adapt** topology-aware policy & CFLO session ledger after baseline target measurements (`ADR-AGY-005`, `ADR-AGY-007`) |
