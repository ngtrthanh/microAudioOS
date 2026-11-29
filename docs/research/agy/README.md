# AGY Independent Industry Teardown & Architectural Challenge (Gate 0B)

- **Issue Mandate:** [#19 — Research sprint: AGY independent industry teardown (Gate 0B)](https://github.com/ngtrthanh/microAudioOS/issues/19)
- **Coordination:** [#7 — Gate 0: competitive benchmark and research-before-build lesson](https://github.com/ngtrthanh/microAudioOS/pull/7)
- **Branch:** `research/agy-industry-deepdive` (branched cleanly from `main` `f1f031e49fddc5abf2253449150638a37abbabe7`; zero production files modified)
- **Date:** 2026-11-29

---

## Navigation & Deliverable Map

| Document / Artifact | Scope & Purpose | Key Decision / Output |
|---|---|---|
| **[CHALLENGE-REPORT-CHATGPT-CLAUDE-MAOS.md](CHALLENGE-REPORT-CHATGPT-CLAUDE-MAOS.md)** | Independent technical critique of mAOS (`RC1 a611f38`), ChatGPT (PR #7 `acc7984`), and Claude's reviews/spikes *(Rev 2 peer-reviewed)* | Surfaces source/model/executed findings (`AGY-F01`–`AGY-F07`, with `F04` retracted/corrected for Linux `6.12` and `F06` narrowed per `WAVEFORMATEXTENSIBLE` spec), resolves `piCore-7.0.zip` (`36,034,980 B`), and exposes the `CM4 dwc2` vs `Pi4/Pi5 xHCI` benchmark confound. |
| **[DISSENTING-ADR-000-FOUNDATIONAL-ARCHITECTURE.md](DISSENTING-ADR-000-FOUNDATIONAL-ARCHITECTURE.md)** | Principal Challenger's Dissenting ADR | Dissents against (1) per-track one-shot SSH WAV push, (2) premature OS migration from Buildroot to bare `piCore` `.tcz`, and (3) confounded `CM4-direct` USB audio benchmarking. |
| **[CROSS-INDEX-26-BENCHMARK-AND-OVERLOOKED.md](CROSS-INDEX-26-BENCHMARK-AND-OVERLOOKED.md)** | Complete mechanism-level cross-index of **all 26 original benchmark references + 10 overlooked OSS projects (36 total)** | Replaces marketing summaries and unnecessary `?` cells with primary-source mechanisms, licenses, evidence depth (`D1`, `D2`, `D2-model`, `D3`, `D4`), and `Adopt/Adapt/Build/Buy/Defer` dispositions. |
| **[dossiers/01-OS-ROOTFS-BOOT-PERSISTENCE.md](dossiers/01-OS-ROOTFS-BOOT-PERSISTENCE.md)** | OS packaging, RAM-root (`cpio.xz` vs `piCore` vs `Alpine diskless` vs `zram0` vs `SquashFS`), CM4 drivers & persistence | **ADR-AGY-001:** Prioritize Buildroot `BR2_TARGET_ROOTFS_CPIO_XZ` (`initramfs ... followkernel`) spike on Box B; compare `Alpine diskless` (`myMPDos` model) and bare `piCore 17.0`. |
| **[dossiers/02-PLAYBACK-ENGINE-AND-ALSA.md](dossiers/02-PLAYBACK-ENGINE-AND-ALSA.md)** | Playback engines (`engine/pcm.c`, `MPD`, `Squeezelite`, `HQPlayer`, `Audirvana`, `moOde`/`CamillaDSP`) & UAC2 `stream0` checks | **ADR-AGY-002:** Spike Headless `MPD` (separate `GPLv2+` process + Go `stream0` guard) vs Persistent `maos-engine` daemon behind a 6-method Go adapter; fix mono & queue-wipe behavior. |
| **[dossiers/03-NETWORK-AUDIO-TRANSPORT.md](dossiers/03-NETWORK-AUDIO-TRANSPORT.md)** | Transport protocols (`SSH`, `RAAT`, `NAA`, `Diretta`, `SlimProto`, `MPD HTTP`, `OpenHome`, `Snapcast`) | **ADR-AGY-003:** Replace per-track `ssh -T` stdin scripts with persistent control + prefetch channel; use UPnP Media Server + Control Point (not `upmpdcli` renderer) for external DS-10 EVO baseline. |
| **[dossiers/04-CACHE-AND-MEMORY-STAGING.md](dossiers/04-CACHE-AND-MEMORY-STAGING.md)** | Content caching (`Euphony` Song/Queue/Album RAM, `Aurender` NVMe+RAM, `Daphile`, `Innuos`, `Audirvana`, `Volumio`) | **ADR-AGY-004:** Eliminate `/dev/shm` dual-copy WAV bottleneck; compare **Full-Album RAM** (quiet-interval stage) vs **Double-Slot Prefetch** (nonzero window I/O) vs **Bounded Ring** on hardware. |
| **[dossiers/05-SCHEDULING-IRQ-POWER-POLICY.md](dossiers/05-SCHEDULING-IRQ-POWER-POLICY.md)** | Kernel `EEVDF`/`PREEMPT_RT`, `cgroup v2 cpuset`, GIC/RP1 IRQ steering, `cpufreq` & Windows optimizer comparators | **ADR-AGY-005:** Upgrade process-only `max_cpu` preset with optional topology-discovered `cgroup v2` exclusive `cpuset` partitions + hardware-spec thermal watchdog after baseline qualification. |
| **[dossiers/06-LIBRARY-HMI-DISCOVERY-ONBOARDING.md](dossiers/06-LIBRARY-HMI-DISCOVERY-ONBOARDING.md)** | Classical/jazz multi-tag indexing, Graphite Gold HMI, cross-platform Go build & first-boot auth security | **ADR-AGY-006:** Keep mAOS HMI; adopt `modernc.org/sqlite` (`BSD-3`, `CGO_ENABLED=0` FTS5) + multi-value Vorbis/embedded FLAC cover indexing + FAT32 physical-presence credential bootstrap. |
| **[dossiers/07-INTELLIGENCE-DIAGNOSTICS-MCP.md](dossiers/07-INTELLIGENCE-DIAGNOSTICS-MCP.md)** | CFLO closed-loop transfer, USB async clock physics, Blinded ABX trials, offline audio forensics & MCP (`μAgent`) | **ADR-AGY-007:** Prohibit proxy-metric sound-quality scores; ship hardware-verified Signal Path, Blinded Equal-Delay ABX profile trials, idle source forensics, and TLS-pinned MCP session diagnostics. |
| **[../../../research/agy/verify_maos_architecture.py](../../../research/agy/verify_maos_architecture.py)** | Reproducible Python 3 + Go verification suite *(Rev 2: pinned `RC1 a611f38`, strict assertions)* + **[verification_report.json](../../../research/agy/results/verification_report.json)** | Pins exact `RC1 a611f38` SHA-256 blobs (`D2-source`), asserts shell staging math (`D2-model`), and compiles/executes unmodified `RC1 ui/flac.go` + cross-OS `go vet` (`D3-executed`, plus POSIX C inspect on Linux). |

---

## Reproducing the Verification Evidence (`D2-source` / `D2-model` / `D3-executed`)

From repository root (pins `RC1 a611f38d869c948990b530cdcbf76241ce1f7090`, executes real Go checks when `go` is present, and compiles/runs native `engine/pcm.c -DMAOS_INSPECT_ONLY` when run on POSIX with `cc`; exits non-zero on any assertion failure):

```sh
python3 research/agy/verify_maos_architecture.py
```

### Summary of Executed Checks in This Sprint (Rev 2)

| Check | Command | Environment | Evidence Level & Result | Notes |
|---|---|---|---|---|
| Pinned `RC1 a611f38` source digest + shell staging model + executed Go `ui/flac.go` & cross-OS `go vet` | `python research/agy/verify_maos_architecture.py` | Windows host, Python `3.13.1`, Go `1.25.2` | **PASS (`exit 0`, assertions enforced)** | `D2-source` SHA-256 audit + `D2-model` staging boundary proof + **`D3-executed`** unmodified `a611f38:ui/flac.go` multi-tag drop & `linux/arm64` (`0`) vs `windows/amd64` (`1`) `go vet`. |
| Native POSIX C `a611f38:engine/pcm.c` (`-DMAOS_INSPECT_ONLY`) | Auto-run inside `verify_maos_architecture.py` on POSIX | Windows host lacks `<sys/mman.h>` | **NOT RUN on Windows** *(runs automatically on Linux)* | `D2-model` parser assertions verified; Linux CI/host runs `D3-executed` C binary automatically. |
| Linux host full `tests/check.sh` (`alsa-lib`, ASan/UBSan) | `sh tests/check.sh` | Linux host required | **NOT RUN** | Windows host lacks Linux `libasound2-dev` / POSIX `/dev/shm`. |
| Physical Pi4 / Pi5 / CM4 + Gold Note DS-10 EVO boot & playback | Target hardware | Physical lab | **BLOCKED (Hardware `D4`)** | Explicitly declared per Issue `#19`; zero target RAM, CPU, timing, or acoustic numbers invented. |

---

## Research Exit Gate Checklist (Issue #19)

- [x] **All 26 original benchmark products** inspected at mechanism/architecture level (`CROSS-INDEX-26-BENCHMARK-AND-OVERLOOKED.md` §A).
- [x] **10 overlooked open-source alternatives** surfaced and evaluated (`Buildroot cpio.xz`, `Alpine diskless / myMPDos`, `gokrazy`, `rAudio`, `DietPi`, `RoPieee`, `upmpdcli / OpenHome`, `Snapcast`, `CamillaDSP`, `modernc.org/sqlite + dhowden/tag`).
- [x] **All P0 requirements mapped to credible alternatives** (`CHALLENGE-REPORT-CHATGPT-CLAUDE-MAOS.md` §Part 4).
- [x] **One documented ADR per core subsystem** (`ADR-AGY-001` OS, `ADR-AGY-002` Playback, `ADR-AGY-003` Transport, `ADR-AGY-004` Cache, `ADR-AGY-005` Policy, `ADR-AGY-006` Library/HMI/Onboarding, `ADR-AGY-007` Intelligence/MCP) **plus** foundational **Dissenting `ADR-AGY-000`**.
- [x] **Independent critique of both ChatGPT and Claude** with primary-source corrections and reproducible source/math evidence.
- [x] **Repeatable verification script executed** (`research/agy/verify_maos_architecture.py`) and **blocked target/binary tests explicitly declared** without invented numbers.
- [x] **Strict branch & scope isolation:** Only `docs/research/agy/**` and `research/agy/**` created from `main`; zero production code edits, firmware changes, or merges.
