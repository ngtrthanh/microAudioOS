# Dissenting Architecture Decision Record — ADR-AGY-000: Foundational Architecture Challenge

- **Status:** Proposed (Dissenting Challenger Record — Gate 0B, Issue #19)
- **Author:** AGY (Independent Principal Researcher & Technical Challenger)
- **Date:** 2026-11-29
- **Supersedes / Challenges:**
  - `docs/ARCHITECTURE.md` (Per-track SSH whole-WAV staging + one-shot ALSA invocation)
  - `docs/STOP-DESIGN.md` (Second-SSH PID-file remote termination)
  - `PLAYME.md` §7 & `docs/DAC-DS10-EVO.md` (`CM4-direct` vs `CM4 + Pi4/Pi5` benchmark design)
  - Implicit premise in PR #7 comments that adopting RAM-root requires migrating the OS from Buildroot to `piCore` `.tcz`

---

## 1. Context & Problem Statement

microAudioOS (`mAOS`) aims to deliver:
1. **Uncompromised integer PCM fidelity** to an asynchronous USB DAC (reference: Gold Note DS-10 EVO),
2. **"One box excellent. Two boxes optional"** with RAM-staged playback so storage/network bursts are decoupled from listening,
3. **Own album-first Graphite Gold HMI**, **CFLO-style closed-loop engineering intelligence (`μBrain`)**, and **MCP-native diagnostics (`μAgent`)** without mandatory LMS or piCorePlayer web UIs.

During early v0.1–v0.7 prototyping (`main` `f1f031e`, RC1 `a611f38`), three architectural shortcuts hardened into de facto design constraints:
- **Shortcut A (Transport & Engine):** Decoding an entire FLAC file on Box A into `/dev/shm`, piping the uncompressed WAV over a one-shot `ssh -T` command into `receive.sh` on Box B, SHA-256 hashing the file twice, and launching a fresh one-shot `maos-pcm` process that opens and closes ALSA `hw:` on every single track.
- **Shortcut B (OS Pivot Reaction):** Upon realizing `piCorePlayer` already runs from RAM, jumping toward replacing Buildroot with bare `piCore` `.tcz` extensions before evaluating native Buildroot `initramfs` (`BR2_TARGET_ROOTFS_CPIO_XZ`) or `Alpine diskless` (`myMPDos`).
- **Shortcut C (Hardware Baseline):** Selecting `CM4` on `Waveshare CM4-DUAL-ETH-MINI` as both Box A *and* the "Standalone Direct USB" comparison baseline against `CM4 + Pi4/Pi5`.

As independent technical challenger, **I formally dissent from all three choices.** Keeping Shortcut A while debating OS distributions will trap mAOS in an architecture that can never achieve gapless playback, instant transport controls, continuous DAC clock lock, or reliable playback of long high-resolution symphonies on 1–2 GiB hardware.

---

## 2. Dissent Pillar I: Reject Per-Track One-Shot SSH WAV Push; Adopt Persistent Output Authority + AsynchronousRAM Double-Buffering

### Why the Current `play.sh → ssh → receive.sh → maos-pcm` Design Is an Architectural Cul-de-Sac

| Failure Mode | Mechanism in RC1 (`a611f38`) | Impact on Listener & Hardware |
|---|---|---|
| **1. Impossible Gapless Transitions** | `maos-pcm` drains and closes ALSA `hw:` at EOF; Box A only begins decoding Track $N+1$ after Track $N$'s SSH process exits. | 2–15+ seconds of dead silence between continuous album tracks (*Dark Side of the Moon*, operas, live jazz, classical movements). |
| **2. Repeated USB UAC2 Clock Unlock & Relay Clicks** | `snd_pcm_close()` halts UAC2 isochronous packets between tracks even when Track $N$ and $N+1$ share the exact same sample rate/bit depth. | Asynchronous USB DACs (XMOS + AK4493 in DS-10 EVO) drop lock or cycle mute relays unnecessarily between movements. |
| **3. Broken Memory Scaling (`/dev/shm` Bottleneck)** | Box A decodes full WAV into `/dev/shm` (50% RAM cap); `local` mode copies WAV a second time inside `/dev/shm` (`verify_maos_architecture.py`). | 1 GiB CM4 fails on >4.8 min of 24/96 (`local`) or >9.6 min of 24/96 (`remote`, even with an 8 GiB Box B!). 2 GiB CM4 `local` fails on a 25-min 24/96 symphony (`824 MiB` > `418 MiB`). |
| **4. Brittle Cancellation (`STOP-DESIGN.md`)** | Killing `ssh` on A leaves `maos-pcm` orphaned on B; `STOP-DESIGN.md` spawns a second SSH login + `sleep 1` poll loop + PID file kill. | High stop latency (hundreds of ms to 5 s), no `PAUSE`, no `SEEK`, and abrupt process death without clean ALSA fade/drop semantics. |

### How Industry Leaders Actually Solve RAM Playback + Network Isolation

Every surveyed product that implements RAM playback *and* gapless continuity (**Euphony Stylus**, **Daphile**, **Innuos Sense**, **Audirvana Core**, **Aurender**) follows **two invariants**:
1. **Persistent Local Output Authority:** A long-lived playback daemon on the DAC node holds `hw:` open continuously across same-rate track boundaries, switching `hw_params` *only* when sample rate or format changes (or on explicit `STOP` / idle timeout).
2. **Asynchronous Double-Buffer / Track-$N+1$ RAM Prefetch:** Track $N$ is loaded into RAM Slot 0 (`memfd` or explicitly sized `tmpfs`) before playback starts (preserving **zero network/disk reads during Track $N$** when Track $N$ fits in Slot 0). Crucially, for gapless albums, Track $N+1$ is staged into RAM Slot 1 (either during a configurable pre-transition window or whole-album staging when `album_bytes <= ram_budget`, exactly like **Euphony Stylus's Song / Queue / Album RAM modes**!), and for extreme multi-hour tracks exceeding RAM (`> ram_budget`), the engine degrades gracefully to bounded large-chunk ring buffering rather than crashing and wiping the queue.

### Concrete Architectural Replacement (Two Credible Paths to Spike in Gate 0B/D4)

- **Path 1 (Adopt/Adapt Mature FOSS Engine): Headless `MPD 0.24/0.25` as Separate Process on Playback Node**
  - Controlled from mAOS's Go server over MPD's documented, zero-dependency TCP protocol (`port 6600`).
  - Licensing: `MPD` is `GPLv2` executed as an unmodified separate OS process via standard TCP socket IPC; mAOS Go UI/control plane (`MIT-0`) links zero GPL code.
  - Gives instant `<5 ms` `stop`, `pause`, `seekcur`, gapless same-rate ALSA continuity, mono/multichannel handling, and DSD/DoP capability out of the box—*subject to verifying lossless `S16 -> S32_LE` widening on the DS-10 EVO (`ADR-AGY-002`) and configuring RAM staging (`tmpfs` playlist staging or large `audio_buffer_size`)*.
- **Path 2 (Adapt mAOS Native Engine into Persistent `maos-engine` Daemon):**
  - If strict zero-dependency C code is preferred over MPD's dependency graph, refactor `engine/pcm.c` (~350–500 LoC C11) from a one-shot CLI into a persistent local daemon listening on a local UNIX socket (direct mode) or authenticated persistent TCP/TLS socket on `10.77.0.2` (separated mode), backed by two `memfd_create()` RAM slots (`current` + `next` for gapless) and lossless `1ch -> 2ch` + `16/24 -> 32` integer widening.

---

## 3. Dissent Pillar II: Do Not Migrate Buildroot to Bare `piCore` `.tcz` Without Comparing Buildroot `initramfs` (`cpio.xz`) and Alpine `diskless`

### Why Bare `piCore` Is Harder and Riskier Than Realizing RAM-Root in Buildroot (or Alpine)

Gate 0B rightly recognized `piCorePlayer` as proof that an entire Raspberry Pi audio endpoint can run from RAM inside `<100 MB`. However, **conflating "RAM-root architecture" with "switching to Tiny Core's `.tcz` ecosystem" is a category error**:

1. **Buildroot Already Builds Pure RAM-Root Appliances Natively (`BR2_TARGET_ROOTFS_CPIO_XZ=y`):**
   - Adding `BR2_TARGET_ROOTFS_CPIO=y`, `BR2_TARGET_ROOTFS_CPIO_XZ=y`, and `initramfs rootfs.cpio.xz followkernel` in `config.txt` makes the Raspberry Pi bootloader load the entire Box B root filesystem directly into RAM (`rootfs` / `tmpfs`) from a **single read-only FAT32 partition**.
   - Zero `.tcz` extension dependency chains, zero `/tmp/tcloop` symlink indirection, zero `mydata.tgz` shutdown-tarball race conditions, deterministic single-commit CI builds, and **100% power-cut immunity** on Box B.
2. **If a Package-Managed RAM-Root Distro Is Wanted (e.g., to Pull Upstream `mpd`), `Alpine Linux diskless` (`myMPDos` Architecture) Beats `piCore` on Technical Merits:**
   - `piCore` ARM64 (`aarch64`) relies on a very small volunteer team packaging `.tcz` archives manually on forum threads (`tinycorelinux.net`), with sparse security advisories and lagging audio package versions (e.g., MPD and library dependencies often require custom `.tcz` compilation anyway).
   - **Alpine Linux `diskless` mode** (proven directly in audio by **`myMPDos`**) runs 100% from `tmpfs` RAM with SquashFS `modloop` kernel modules and `lbu` (`*.apkovl.tar.gz`) config overlays, while providing **official automated `aarch64` AND `x86_64` UEFI security-patched APK repositories** with current `mpd`, `alsa-utils`, `flac`, `dropbear`, and `linux-lts`/`linux-rpi` kernels!

**Dissent Recommendation:** Compare **(A) Buildroot `cpio.xz` RAM-root**, **(B) Alpine `diskless` (`myMPDos` pattern)**, and **(C) Bare `piCore 17.0`** on identical Pi 4 / Pi 5 hardware before abandoning Buildroot's reproducible single-repo build!

---

## 4. Dissent Pillar III: Correct the `CM4-Direct` USB `dwc2` Confound in Hardware Benchmarking

### The Hidden Hardware Asymmetry

- **Waveshare `CM4-DUAL-ETH-MINI` (Box A):** Uses the CM4's **only PCIe Gen2 x1 lane** for the `RTL8111H` Gigabit NIC (`ETH1`). Consequently, **every USB port on Box A uses BCM2711's internal Synopsys DesignWare `dwc2` USB 2.0 OTG controller** behind an onboard USB 2.0 Transaction Translator hub. In Linux audio history (`raspberrypi/linux#2215`), sharing `dwc2` between Bulk mass storage (`/mnt/music` USB SSD) and Isochronous UAC2 audio (`125 µs` microframes) is a well-known generator of scheduling jitter and XRUNs.
- **Raspberry Pi 4 (`VL805`) & Raspberry Pi 5 (`RP1`) (Box B):** Route USB ports through dedicated **PCIe `xHCI` host controllers** engineered with hardware periodic ring scheduling.

### Required Benchmark Correction

If mAOS only tests `CM4-direct` vs `CM4 (A) -> Pi4/Pi5 (B)` (`PLAYME.md` §7), any measured reduction in XRUNs or analog noise on `CM4 -> Pi5` **cannot be attributed to two-box network separation**, because USB host hardware changed simultaneously from `dwc2` to `RP1 xHCI`!

**Mandatory 4-Way Matched Test Matrix on Gold Note DS-10 EVO:**
1. **Control 0 (Network Native):** Box A UPnP/OpenHome (`MinimServer` or `upmpdcli`/HTTP) → Ethernet → **DS-10 EVO internal streamer** (zero USB cable).
2. **Control 1 (Single-Box `xHCI`):** **Pi 4 or Pi 5 Standalone Direct** (`xHCI` USB → DS-10 EVO, music on separate USB3 port or RAM). *This tests "One box excellent" honestly!*
3. **Experiment 2 (Two-Box Split):** **CM4 Dual-LAN (A)** → `10.77.0.0/24` → **Pi 4 or Pi 5 (B, RAM-root)** → `xHCI` USB → DS-10 EVO. *(Comparing #3 vs #2 isolates the true effect of two-box separation on identical `xHCI` + DAC hardware!)*
4. **Diagnostic Only:** **CM4 Standalone Direct** (`dwc2` USB → DS-10 EVO) — qualify whether `dwc2` simultaneously handles USB SSD + 384 kHz UAC2 without XRUNs before marketing CM4 as a standalone USB DAC player.

---

## 5. Counterarguments Considered

- *Counterargument 1:* "One-shot `ssh` + `maos-pcm` is tiny (~230 lines of shell + C) and guarantees zero network packets during a song."
  - *Rebuttal:* A persistent daemon that stages Track $N$ into RAM Slot 0 before starting playback (and stages Whole Album into RAM when `album_bytes <= free_ram`, which holds for >95% of albums on 2–8 GiB Pi4/Pi5!) **also achieves zero network packets during listening**, *while* keeping the DAC clock locked, supporting gapless albums, playing >2 GiB / long symphonies safely, and stopping in `<5 ms`.
- *Counterargument 2:* "piCorePlayer already proved `piCore` works on millions of Pis."
  - *Rebuttal:* `piCorePlayer` succeeds because the pCP maintainer team builds and curates its own custom kernel, `Squeezelite` binary, and custom `.tcz` repository. Since the mAOS owner explicitly rejected both the pCP UI and mandatory LMS dependency, adopting bare `piCore` strips away pCP's turnkey value while importing `.tcz` maintenance burden that Buildroot `cpio.xz` or Alpine `diskless` handles far more cleanly across both ARM64 and x86-64 UEFI.

---

## 6. Decision Gate Criteria (Before Any Production Rewrite)

1. Owner reviews this Dissenting ADR alongside Claude's OS spike and ChatGPT's synthesis.
2. Execute a timeboxed target comparison on Pi 4 / Pi 5 + Gold Note DS-10 EVO:
   - Dump `/proc/asound/card*/stream0` on DS-10 EVO to record exact UAC2 altsets (`S16_LE` vs `S24_3LE` vs `S32_LE`, implicit feedback, native `DSD_U32_BE`).
   - Compare **Headless MPD (separate process)** vs **Persistent `maos-engine` prototype** on gapless transition, mono handling, 16/24/32-bit exact integer output, `<50 ms` stop/pause/seek, and RSS/CPU/IRQ deltas.
   - Compare **Pi4/Pi5 Standalone (`xHCI`)** vs **CM4 A + Pi4/Pi5 B** vs **DS-10 EVO Native UPnP/OpenHome** under matched level and blind/instrumented conditions.
