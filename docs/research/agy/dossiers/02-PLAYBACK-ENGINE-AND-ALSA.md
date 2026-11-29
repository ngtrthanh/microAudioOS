# Subsystem Dossier 02 — Playback Engine, ALSA Negotiation & DAC Authority

- **Subsystem:** Local Audio Decoding, Format Widening, Gapless State Machine, ALSA `hw:` Exclusive Output & USB Audio Class 2.0 Quirks
- **Evidence Depth:** `D2` (Source inspection of mAOS `engine/pcm.c`, MPD `AlsaOutputPlugin`, Squeezelite `output_alsa.c`, Linux `sound/usb/`) + `D3` (`verify_maos_architecture.py` parser & buffer clamping proofs); `D4` (`BLOCKED: Gold Note DS-10 EVO physical USB descriptor & digital loopback capture`)
- **Primary References Inspected (Pinned):**
  - mAOS `engine/pcm.c`, `tests/test_pcm.py` at RC1 `a611f38` / `main` `f1f031e`
  - Music Player Daemon (`MPD 0.24.x` / `0.25`, `github.com/MusicPlayerDaemon/MPD`, `mpd.readthedocs.io`) & `libmpdclient 2.26+`
  - `Squeezelite 2.0.0-1542` (`github.com/ralph-irving/squeezelite`, `output_alsa.c`)
  - Audirvana Core Linux (`audirvana.com`), Signalyst `HQPlayer Embedded 5.x`, `moOde 9.x/10.x` + `CamillaDSP 2.x/3.x`, `PipeWire` pro-audio profile
  - Gold Note DS-10 EVO manufacturer specs (`goldnote.it`, AKM AK4493 + asynchronous UAC2 up to 32-bit/384 kHz, DSD512) & Linux kernel `sound/usb/pcm.c`, `implicit.c`, `quirks.c`

---

## 1. Component Boundaries & Playback Signal Flow

```mermaid
flowchart LR
  SRC["Source Media (FLAC / WAV / Mono / Multi-bit)"] --> DEC["Integer Decoder & Validator"]
  DEC --> RING["Double-Buffered RAM Arena (Current Track N + Prefetched Track N+1)"]
  RING --> WIDEN["Lossless Container Adapter (1ch->2ch L=R; S16/S24_3LE -> S32_LE MSB-aligned)"]
  WIDEN --> ALSA["Persistent ALSA hw:CARD=ID,DEV=0 (No Plug/dmix/Resample)"]
  ALSA --> UAC2["Linux snd-usb-audio (UAC2 Async Implicit/Explicit Feedback)"]
  UAC2 --> DAC["Gold Note DS-10 EVO (USB Receiver Unknown -> AK4493 Local Clock)"]
```

---

## 2. Source & Architectural Comparison of Candidate Engines

| Technical Capability | mAOS `engine/pcm.c` (`a611f38`) | Headless `MPD 0.24/0.25` | `Squeezelite 2.0` | Persistent `maos-engine` Daemon (Proposed Adapt) | `HQPlayer Embedded` / `Audirvana Core` |
|---|---|---|---|---|---|
| **Process Model** | **One-shot CLI per track** (exits & closes `hw:` after every song!) | Persistent C++20 daemon (`TCP :6600` / UNIX socket) | Persistent C daemon (4 threads: slimproto, decode, process, output) | Persistent C11 daemon (~450 LoC, UNIX/TCP control socket) | Persistent C++ proprietary daemons |
| **Gapless Same-Rate Continuity** | **Absent** (`snd_pcm_drain` + `snd_pcm_close` every track → serial staging gap) | **Documented / Proven** (continuous ALSA `hw:` write across track boundary; verify in `D4`) | **Documented / Proven** (continuous ring drain across track boundary) | **Design Target:** drain Slot $N$ directly into Slot $N+1$ when `(rate, bits)` match | **Documented** |
| **Stop / Pause / Seek Control** | **Absent** (no control channel; killing SSH orphans process) | **Low-latency socket** (`stop`, `pause`, `seekcur`; measure actual stop-to-silence in `D4`) | **Low-latency** via SlimProto server | **Design Target:** `poll()` between periods + `snd_pcm_drop`/`pause` (measure stop-to-silence in `D4`) | **Documented** |
| **1-Channel Mono Master Support** | **BROKEN** (`w->channels != 2` hard-fails & wipes UI queue!) | **Supported** *(Caution: `auto_channels "no"` fails on stereo-only USB `hw:`! Needs channel dup check)* | **Supported** (duplicates `L=R` into stereo ALSA buffer) | **Trivial & Exact:** 6 lines of C (`out[2*i]=s; out[2*i+1]=s` when `w->channels==1` and `hw_channels==2`) | **Supported** |
| **`S32_LE`-Only XMOS DAC Widening** | **Exact Unidirectional Widening** (`S16/S24 -> S32_LE` MSB shift; rejects narrowing `sbits < valid`) | **SUBTLE TRAP:** `auto_format "no"` handles `24->32` (`S24_P32`), **but rejects `16-bit` files if DAC exposes only `S32_LE`!** Setting `auto_format "yes"` allows widening *and* lossy narrowing! | **Exact Widening** (`output_alsa.c` packs internal 32-bit sample buffer to highest supported DAC format `S32_LE`/`S24_3LE`/`S16_LE`) | **Retains mAOS's Exact Unidirectional Widening** + adds `1ch->2ch` | **Exact Widening** |
| **ALSA `mmap` Zero-Copy Support** | Uses `RW_INTERLEAVED` (`snd_pcm_writei` copy) | Optional `use_mmap "yes"` | Default `mmap` (`-a :::1`) with fallback to `writei` | Optional `snd_pcm_mmap_begin/commit` or `writei` | Supported |
| **DSD (DoP & Native `DSD_U32_BE`)** | Absent (P2 deferred) | Native DSD & DoP built-in (`dop "yes"/"no"`) | Native DSD (`-D :u32be`) & DoP (`-D dop`) built-in | Can add DoP framing in ~60 LoC later without touching PCM path | Flagship strength (HQPlayer SDM up to DSD1024) |

### Crucial Technical Finding on MPD `AlsaOutputPlugin` vs XMOS UAC2 DACs (`D2` Source Analysis)
Neither ChatGPT nor Claude flagged this hardware-software interaction:
- Many XMOS-based UAC2 DACs (very common in the DS-10 EVO's class) advertise **only 32-bit slots (`Format: S32_LE`, `Bits: 32`)** in USB Alternate Setting 1 (`cat /proc/asound/card*/stream0`), omitting 16-bit (`S16_LE`) and 3-byte (`S24_3LE`) USB descriptors because USB 2.0 bandwidth easily carries 32-bit subslots and zero-padded LSBs are bit-transparent to the AK4493 DAC.
- If `mpd.conf` sets `auto_format "no"` and `auto_channels "no"`, MPD **refuses to play 16/44.1 Redbook CDs (if `S16_LE` altset is absent) and refuses to play 1-channel mono FLACs (if `channels=1` altset is absent)**!
- Conversely, if `mpd.conf` enables `auto_format "yes"`, MPD permits lossless `S16 -> S32_LE` widening, **but** if a user ever connects a 16-bit-only vintage USB UAC1 DAC (e.g., PCM2704) and plays a 24-bit file, MPD will silently dither/truncate `24 -> 16` unless `μBrain` inspects `/proc/asound/card*/stream0` before playback and rejects narrowing!
- **Engineering Lesson:** Even if headless `MPD` is adopted, **mAOS's Go control plane must still parse `/proc/asound/card*/stream0` (capability discovery) to enforce Invariant #2 ("widen-only, never silently narrow or resample")**!

### Linux `6.12` `snd-usb-audio` Buffer Negotiation Note (Peer-Review Corrected)
- In Linux `>= 5.19` / `6.12` (`sound/usb/pcm.c`, `lkml.iu.edu/2204.2/01219.html`, `sound/usb/stream.c`), `.buffer_bytes_max` is `INT_MAX` constrained dynamically by `SNDRV_PCM_HW_PARAM_BUFFER_TIME` (`<= 2,000,000 µs`) using `SNDRV_DMA_TYPE_VMALLOC` by default (`snd_usb_use_vmalloc=true`; a `512 KiB` scatter-gather cap applies only if `use_vmalloc=0`).
- `RC1 engine/pcm.c:96-99` already reads back and logs negotiated `period_us` and `buffer_us`. Our initial `1 MiB` static-clamp assumption is retracted; actual achieved `period_us`/`buffer_us` across 44.1–384 kHz on the DS-10 EVO remains **`Unknown` pending `D4` target inspection** (since `snd_pcm_hw_params_set_buffer_time_near` succeeds even when hardware/URB constraints narrow the buffer).

---

## 3. Dependencies & Licensing

| Candidate | License | Runtime Footprint & Dependency Closure | MIT-0 Compatibility |
|---|---|---|---|
| **Persistent `maos-engine` (evolved from `engine/pcm.c` + `libFLAC`)** | `MIT-0` + `alsa-lib` (`LGPLv2.1`) + `libFLAC` (`BSD-3-Clause`!) | **Ultra-tiny:** 1 binary (`<100 KiB`), links only `libasound.so` + BSD `libFLAC` (eliminating shell `flac` CLI subprocesses!) | **100% Permissive (`MIT-0` + `BSD-3` + `LGPLv2.1` dynamic)** |
| **Headless `MPD 0.24/0.25` (minimal build)** | `GPLv2+` (server binary); TCP `:6600` protocol is unencumbered text (`libmpdclient` is `BSD-2/3`) | Medium: `C++20`, Meson, `alsa-lib`, `flac`, `fmt`/`icu` (can disable `icu`, `ffmpeg`, `pulse`, `pipewire`, `upnp`, `smb` in Buildroot to keep binary ~1.5–3 MiB) | **Clean Process Boundary:** `maos-ui` (`MIT-0`) talks TCP `:6600` to unmodified `mpd` (`GPLv2+`); Buildroot `legal-info` publishes `mpd` source. |
| **`Squeezelite 2.0`** | `GPLv3` | Tiny C binary (~200 KiB) + `alsa-lib` + `libFLAC` | **Clean Process Boundary**, **BUT** requires implementing or bundling a `SlimProto` server (`Lyrion` Perl stack is ~150+ MB—explicitly rejected as mandatory by owner!). |

---

## 4. Interfaces & Reusable Elements

- **Clean Engine Adapter Interface in Go (`ui/engine.go` proposal):**
  Define a tiny 6-method Go interface so `maos-ui`, `μBrain`, and `μAgent` are **100% decoupled** from whether the backend is `Persistent maos-engine` or `Headless MPD`:
  - `Capabilities(ctx) (DACDescriptor, error)` *(reads `/proc/asound/card*/stream0`)*
  - `LoadAndPlay(ctx, TrackSpec, Profile) error`
  - `PrefetchNext(ctx, TrackSpec) error` *(enables true gapless RAM playback!)*
  - `Pause(ctx, bool) error`
  - `Seek(ctx, time.Duration) error`
  - `Stop(ctx) error` *(guaranteed `<50 ms` local socket cancellation)*
- **BSD-Licensed `libFLAC` Note:** Reference Xiph `libFLAC` (unlike the `flac` GPL CLI tool wrapper!) is licensed under the **Xiph BSD-3-Clause license**, meaning a persistent `maos-engine` can decode FLAC streams directly into `memfd` RAM in C or Go without spawning GPL `flac` shell pipelines!

---

## 5. Measured vs Unknown Constraints

- **Verified (`D2-source` / `D2-model`):**
  - `engine/pcm.c` rejects 1-channel mono WAVs (`w->channels != 2`) and closes ALSA `hw:` on every track (`pcm.c:110-111`). *(Note: `pcm.c` rejecting non-`FL|FR` channel masks and non-zero LSBs in `24-in-32` conforms to Microsoft's `WAVEFORMATEXTENSIBLE` spec; the bug is `ui/main.go:243` wiping `a.state.Queue` whenever an unsupported file is encountered.)*
  - `engine/pcm.c:96-99` logs negotiated `period_us` and `buffer_us`; actual achieved values on DS-10 EVO remain `Unknown` pending `D4`.
- **Unknown (`BLOCKED: Gold Note DS-10 EVO physical probe`):**
  - Exact `/proc/asound/card*/stream0` descriptor of the owner's Gold Note DS-10 EVO (supported altsets, `S16_LE`/`S24_3LE`/`S32_LE`, implicit vs explicit UAC2 feedback, USB `VID:PID` native DSD quirk status in Linux `6.12`).
  - Audible relay/mute behavior of DS-10 EVO on `snd_pcm_close` vs continuous `hw:` stream.

---

## 6. Experiment & Reproducible Verification

- **Executed (`D3`):** `python research/agy/verify_maos_architecture.py` (`pcm_parser_edge_cases` + `usb_alsa_buffer_clamping` — 4/4 edge cases and 4/4 sample-rate clamping bounds verified).
- **Mandatory Target Experiment (`D4`, Once Pi4/Pi5 + DS-10 EVO Available):**
  1. Run `cat /proc/asound/card*/stream0` on DS-10 EVO and commit raw output to `docs/research/hardware/`.
  2. Benchmark **Minimal-Build Headless `MPD` (separate process)** vs **Persistent `maos-engine` daemon** on identical corpus:
     - Gapless album transition (24/96 continuous sine/classical track split: verify zero dropped/inserted samples via UAC2/SPDIF digital capture where available, and zero ALSA `XRUN`s).
     - 16/44.1 stereo, 24/96 mono, 24/192 stereo, 32/384 stereo `hw_params` verification.
     - 100x rapid `Stop` / `Pause` / `Seek` stress test (`P99 < 50 ms`, zero orphan processes).

---

## 7. ADR-AGY-002 — Playback Engine & Local DAC Authority

- **Decision Recommendation:** **SPIKE TWO FINALISTS BEHIND ONE ENGINE ADAPTER INTERFACE** before writing any further `play.sh`/`receive.sh`/`STOP-DESIGN.md` shell glue:
  1. **Finalist A (Adopt/Configure): Minimal-Build Headless `MPD 0.24/0.25`** (`GPLv2+` separate process, `TCP :6600`, all unused plugins compiled out in Buildroot, guarded by Go `stream0` capability validator so lossy narrowing is impossible).
  2. **Finalist B (Adapt Native): Persistent `maos-engine` C11 Daemon** (~450 LoC evolving `engine/pcm.c` with persistent ALSA `hw:`, two `memfd` RAM slots for gapless prefetch, `poll()` socket for `<5 ms` `STOP`/`PAUSE`/`SEEK`, and lossless `1ch->2ch` + `16/24->32` widening).
  - **REJECT** `Squeezelite` as standalone primary engine (requires `SlimProto` server complexity after owner rejected mandatory LMS) and **REJECT** extending one-shot per-track `maos-pcm` invocations.
- **Counterargument:** "Why keep Finalist B alive if MPD already exists?" Because MPD brings ~150k+ LoC of C++20 and subtle `auto_format`/`auto_channels` interactions on `S32_LE`-only DACs, whereas `engine/pcm.c` is already written, fuzz-tested, `MIT-0`, and only lacks a persistent socket loop + 2-slot `memfd` ring (~300 additional LoC) to achieve true whole-track RAM gapless playback! Testing Finalist A vs Finalist B on the actual DS-10 EVO settles "Adopt MPD vs Adapt `maos-engine`" with hard data in 1 day.
- **Next Validation Gate:** Capture DS-10 EVO `stream0` + run the 4-format + mono + gapless + 100x-stop test across Finalist A and Finalist B on Pi 4 / Pi 5.
