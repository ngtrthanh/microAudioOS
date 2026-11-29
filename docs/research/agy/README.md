# AGY Independent Industry Teardown & Architectural Challenge (Gate 0B)

- **Issue Mandate:** [#19 — Research sprint: AGY independent industry teardown (Gate 0B)](https://github.com/ngtrthanh/microAudioOS/issues/19)
- **Coordination:** [#7 — Gate 0: competitive benchmark and research-before-build lesson](https://github.com/ngtrthanh/microAudioOS/pull/7)
- **Branch:** `research/agy-industry-deepdive` (branched cleanly from `main` `f1f031e49fddc5abf2253449150638a37abbabe7`; zero production files modified)
- **Date:** 2026-11-29

---

## Navigation & Deliverable Map

| Document / Artifact | Scope & Purpose | Key Decision / Output |
|---|---|---|
| **[CHALLENGE-REPORT-CHATGPT-CLAUDE-MAOS.md](CHALLENGE-REPORT-CHATGPT-CLAUDE-MAOS.md)** | Independent technical critique of mAOS (`main`, RC1 `a611f38`, PR #18 `6e86439`), ChatGPT (PR #7 `acc7984`), and Claude's reviews/spikes | Surfaces **7 source/math defects (`AGY-F01`–`AGY-F07`)**, resolves the `piCore-7.0.zip` `36,034,980 B` question, exposes the `CM4 dwc2` vs `Pi4/Pi5 xHCI` benchmark confound, and maps all P0 gates. |
| **[DISSENTING-ADR-000-FOUNDATIONAL-ARCHITECTURE.md](DISSENTING-ADR-000-FOUNDATIONAL-ARCHITECTURE.md)** | Principal Challenger's Dissenting ADR | Dissents against (1) per-track one-shot SSH WAV push, (2) premature OS migration from Buildroot to bare `piCore` `.tcz`, and (3) confounded `CM4-direct` USB audio benchmarking. |
| **[CROSS-INDEX-26-BENCHMARK-AND-OVERLOOKED.md](CROSS-INDEX-26-BENCHMARK-AND-OVERLOOKED.md)** | Complete mechanism-level cross-index of **all 26 original benchmark references + 10 overlooked OSS projects (36 total)** | Replaces marketing summaries and unnecessary `?` cells with primary-source mechanisms, licenses, evidence depth (`D1`–`D4`), and `Adopt/Adapt/Build/Buy/Defer` dispositions. |
| **[dossiers/01-OS-ROOTFS-BOOT-PERSISTENCE.md](dossiers/01-OS-ROOTFS-BOOT-PERSISTENCE.md)** | OS packaging, RAM-root (`cpio.xz` vs `piCore` vs `Alpine diskless` vs `zram0` vs `SquashFS`), CM4 drivers & persistence | **ADR-AGY-001:** Adapt Buildroot `BR2_TARGET_ROOTFS_CPIO_XZ` (`initramfs ... followkernel`) + `gpu_mem=16` on Box B; spike `Alpine diskless` (`myMPDos` model) vs `piCore 17.0`. |
| **[dossiers/02-PLAYBACK-ENGINE-AND-ALSA.md](dossiers/02-PLAYBACK-ENGINE-AND-ALSA.md)** | Playback engines (`engine/pcm.c`, `MPD`, `Squeezelite`, `HQPlayer`, `Audirvana`, `moOde`/`CamillaDSP`) & XMOS UAC2 `stream0` quirks | **ADR-AGY-002:** Spike Headless `MPD` (separate `GPLv2+` process + Go `stream0` guard) vs Persistent `maos-engine` daemon behind a 6-method Go adapter; fix mono & 384 kHz buffer clamping. |
| **[dossiers/03-NETWORK-AUDIO-TRANSPORT.md](dossiers/03-NETWORK-AUDIO-TRANSPORT.md)** | Transport protocols (`SSH`, `RAAT`, `NAA`, `Diretta`, `SlimProto`, `MPD HTTP`, `OpenHome`/`upmpdcli`, `Snapcast`) | **ADR-AGY-003:** Replace per-track `ssh -T` stdin scripts with persistent control + prefetch channel (`<20 ms` stop/pause/seek); expose HTTP/UPnP on A for native DS-10 EVO control baseline. |
| **[dossiers/04-CACHE-AND-MEMORY-STAGING.md](dossiers/04-CACHE-AND-MEMORY-STAGING.md)** | Content caching (`Euphony` Song/Queue/Album RAM, `Aurender` NVMe+RAM, `Daphile`, `Innuos`, `Audirvana`, `Volumio`) | **ADR-AGY-004:** Eliminate `/dev/shm` 50%-cap dual-copy WAV bottleneck; adopt single-copy Adaptive Arena (**Album-RAM** → **Double-Slot Track-RAM** → **64 MiB Ring Fallback**). |
| **[dossiers/05-SCHEDULING-IRQ-POWER-POLICY.md](dossiers/05-SCHEDULING-IRQ-POWER-POLICY.md)** | Kernel `EEVDF`/`PREEMPT_RT`, `cgroup v2 cpuset`, GIC/RP1 IRQ steering, `cpufreq` & Windows optimizer comparators | **ADR-AGY-005:** Replace naive `max_cpu` `sched_setaffinity` with topology-discovered `cgroup v2` exclusive `cpuset` partitions + Process-Lasso-style `70 °C` thermal watchdog. |
| **[dossiers/06-LIBRARY-HMI-DISCOVERY-ONBOARDING.md](dossiers/06-LIBRARY-HMI-DISCOVERY-ONBOARDING.md)** | Classical/jazz multi-tag indexing, Graphite Gold HMI, cross-platform Go build & first-boot auth security | **ADR-AGY-006:** Keep mAOS HMI; adopt `modernc.org/sqlite` (`BSD-3`, `CGO_ENABLED=0` FTS5) + multi-value Vorbis/embedded FLAC cover indexing + FAT32 physical-presence credential bootstrap. |
| **[dossiers/07-INTELLIGENCE-DIAGNOSTICS-MCP.md](dossiers/07-INTELLIGENCE-DIAGNOSTICS-MCP.md)** | CFLO closed-loop transfer, USB async clock physics, Blinded ABX trials, offline audio forensics & MCP (`μAgent`) | **ADR-AGY-007:** Prohibit proxy-metric sound-quality scores; ship hardware-verified Signal Path, Blinded Equal-Delay ABX profile trials, idle source forensics, and TLS-pinned MCP session diagnostics. |
| **[../../../research/agy/verify_maos_architecture.py](../../../research/agy/verify_maos_architecture.py)** | Reproducible zero-dependency Python 3 verification suite + **[verification_report.json](../../../research/agy/results/verification_report.json)** | Deterministically verifies `/dev/shm` math across 1/2/4/8 GiB boards, `local`-mode double-copy boundary failure, `pcm.c` mono/extensible edge cases, 192/384 kHz USB buffer clamping, and Vorbis multi-tag loss. |

---

## Reproducing the Host Verification Evidence (`D3`)

From repository root (requires only Python `>= 3.10`, zero third-party packages, opens no audio hardware):

```sh
python3 research/agy/verify_maos_architecture.py
```

### Summary of Executed Checks in This Sprint

| Check | Command | Environment | Result | Notes |
|---|---|---|---|---|
| AGY mathematical, parser & source invariant suite | `python research/agy/verify_maos_architecture.py` | Windows host, Python `3.13.1`, commit base `f1f031e` | **PASS (`exit 0`)** | Confirmed `AGY-F01` through `AGY-F07`; output archived at `research/agy/results/verification_report.json`. |
| Native Windows Go UI test portability check | `go -C ui test -v -run TestFLAC` | Windows host, Go `1.25.2` | **FAIL (`exit 1`)** | Confirmed unguarded Linux-only syscalls (`syscall.O_DIRECTORY`, `syscall.Statfs_t`) in `ui/import.go` break non-Linux host dev (`BUILDME.md` §7). |
| Linux host full `tests/check.sh` (`alsa-lib`, ASan/UBSan) | `sh tests/check.sh` | Linux host required | **NOT RUN** | Windows host lacks Linux `libasound2-dev` / POSIX `/dev/shm`. |
| Physical Pi4 / Pi5 / CM4 + Gold Note DS-10 EVO boot & playback | Target hardware | Physical lab | **BLOCKED (Hardware)** | Explicitly declared per Issue `#19`; zero target RAM, CPU, timing, or acoustic numbers invented. |

---

## Research Exit Gate Checklist (Issue #19)

- [x] **All 26 original benchmark products** inspected at mechanism/architecture level (`CROSS-INDEX-26-BENCHMARK-AND-OVERLOOKED.md` §A).
- [x] **10 overlooked open-source alternatives** surfaced and evaluated (`Buildroot cpio.xz`, `Alpine diskless / myMPDos`, `gokrazy`, `rAudio`, `DietPi`, `RoPieee`, `upmpdcli / OpenHome`, `Snapcast`, `CamillaDSP`, `modernc.org/sqlite + dhowden/tag`).
- [x] **All P0 requirements mapped to credible alternatives** (`CHALLENGE-REPORT-CHATGPT-CLAUDE-MAOS.md` §Part 4).
- [x] **One documented ADR per core subsystem** (`ADR-AGY-001` OS, `ADR-AGY-002` Playback, `ADR-AGY-003` Transport, `ADR-AGY-004` Cache, `ADR-AGY-005` Policy, `ADR-AGY-006` Library/HMI/Onboarding, `ADR-AGY-007` Intelligence/MCP) **plus** foundational **Dissenting `ADR-AGY-000`**.
- [x] **Independent critique of both ChatGPT and Claude** with primary-source corrections and reproducible source/math evidence.
- [x] **Repeatable verification script executed** (`research/agy/verify_maos_architecture.py`) and **blocked target/binary tests explicitly declared** without invented numbers.
- [x] **Strict branch & scope isolation:** Only `docs/research/agy/**` and `research/agy/**` created from `main`; zero production code edits, firmware changes, or merges.
