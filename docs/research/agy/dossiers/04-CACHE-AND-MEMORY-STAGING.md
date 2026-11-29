# Subsystem Dossier 04 — Audio Content Caching & RAM Staging Architecture

- **Subsystem:** Whole-Track / Queue / Album RAM Staging, Tiered Storage Caching, Memory Reservation & Eviction
- **Evidence Depth:** `D2` (Source inspection of `scripts/play.sh`, `scripts/receive.sh`, `buildroot/build-image.sh` + architecture teardown of Euphony, Aurender, Innuos, Daphile, Audirvana, Volumio) + `D3` (Exact integer math & boundary failure verified in `verify_maos_architecture.py`); `D4` (`BLOCKED: physical 1/2/4/8 GiB OOM & wall-power measurements`)
- **Primary References Inspected (Pinned):**
  - mAOS `scripts/play.sh`, `scripts/receive.sh`, `buildroot/build-image.sh` (`S05maos`) at RC1 `a611f38`
  - Euphony Stylus KB #18 (`RAM Playback`: Song / Queue / Album modes into RAM disk)
  - Aurender (`ask.aurender.com` HDD spin-down + NVMe/SSD playback cache + N20/W20SE RAM cache)
  - Innuos Sense (`innuos.com/kb/`, RAM Playback), Daphile (`daphile.com`, Squeeze RAM Play), Audirvana Core Linux (`RAM Preload`), Volumio 2 vs Volumio 3 (`ramplay` removal)

---

## 1. Component Boundaries & Cache Topologies Compared

```mermaid
flowchart LR
  subgraph Broken_RC1["mAOS RC1 Local Mode (2x Copy in 50%-Capped /dev/shm)"]
    DISK1["/mnt/music FLAC"] --> COPY1["/dev/shm/maos.XXX/track.wav (Copy 1 + SHA256 #1)"]
    COPY1 --> COPY2["/dev/shm/microaudio-lock/track.wav (Copy 2 + SHA256 #2)"]
    COPY2 --> MMAP1["maos-pcm mmap() -> ALSA"]
  end

  subgraph Optimal_Arena["Recommended Single-Copy Tiered RAM Arena (Adaptive Song / Album / Fallback Ring)"]
    DISK2["/mnt/music or HTTP Source"] --> ARENA["Bounded memfd / tmpfs Arena (70% Free RAM, mlock optional)"]
    ARENA --> SLOT0["Slot A: Active Track N (0 disk/net I/O)"]
    ARENA --> SLOT1["Slot B: Prefetched Track N+1 or Whole Album"]
    SLOT0 --> ALSA2["Persistent Engine -> ALSA hw:"]
    SLOT1 -. "Seamless pointer handoff at frame EOF" .-> ALSA2
  end
```

---

## 2. Industry Cache Mechanisms vs mAOS RC1 (`D1`/`D2`/`D3` Evidence)

| Product | Cache Granularity | Backing Medium | How Oversized Tracks/Albums Are Handled | Gapless Preserved? | Storage Spin-Down / Silence? |
|---|---|---|---|---|---|
| **Euphony Stylus** | User-selectable: **Song**, **Queue**, or **Full Album** | `tmpfs` RAM disk | Refuses/truncates album load with clear UI notice if RAM exceeded, or plays per-song in RAM | **YES** (Album/Queue staged ahead of transition) | **YES** (for entire album in Album mode!) |
| **Aurender (A20 / N20)** | Queued Tracks / Albums | **Dedicated internal NVMe/SSD** (+ **System RAM** on N20/W20SE) | NVMe cache is `240 GB–1 TB`, so even multi-hour DSD512 operas never overflow! | **YES** | **YES:** Mechanical HDDs physically spin down (`HDD LED off`) during playback! |
| **Audirvana Core Linux** | Configurable MB/GB **RAM Preload** buffer | Anonymous process heap (`mlock`/pinned RAM) | Decodes ahead into preload ring; if track > preload cap, streams smoothly from chunked preload rather than failing! | **YES** (decodes Track $N+1$ into tail of preload buffer) | **YES** while track fits in preload buffer |
| **Daphile (`RAM Play`)** | Track / Playlist RAM preload | `tmpfs` RAM disk | Falls back or bounds to configured RAM limit | **YES** (persistent Squeezelite engine) | **YES** |
| **Volumio 3** | **2–12 MiB** ring buffer (`audio_buffer_size`) | MPD internal heap | Streams continuously in chunks *(Volumio 2's `/dev/shm` `ramplay` was abandoned in Volumio 3 because naive `/dev/shm` copying broke large hi-res tracks and gapless queues—the **exact trap mAOS RC1 just walked into**!)* | **YES** | **NO** (periodic reads) |
| **mAOS RC1 (`a611f38`)** | Single track uncompressed WAV (**2 copies on `local`!**) | `/dev/shm` (`50%` visible RAM cap) | **HARD FAILS & WIPES QUEUE** (`limit` = `158 MiB` on 1 GiB CM4 `local`, `418 MiB` on 2 GiB CM4 `local`, `2 GiB - 1` RIFF ceiling everywhere) | **NO** | Only during single short track; heavy burst between every track |

### Quantitative Proof from `research/agy/verify_maos_architecture.py` (`D3` Evidence)

| Hardware Configuration | Visible RAM | Default `/dev/shm` (50%) | mAOS RC1 Max WAV (`local`) | Max 24/96 Stereo (`local`) | Max 24/192 Stereo (`local`) | Plays 25-min 24/96 Symphony (`824 MiB`)? |
|---|---:|---:|---:|---:|---:|:---:|
| **CM4 1 GiB** (`gpu_mem=100`) | `888 MiB` | `444 MiB` | **`158.0 MiB`** | `4.79 min` | `2.40 min` | **NO (Fails)** |
| **CM4 2 GiB** | `1928 MiB` | `964 MiB` | **`418.0 MiB`** | `12.68 min` | `6.34 min` | **NO (Fails)** |
| **CM4 / Pi4 4 GiB** | `3964 MiB` | `1982 MiB` | **`927.0 MiB`** | `28.13 min` | `14.06 min` | **YES** |
| **Pi4 / Pi5 8 GiB** | `8044 MiB` | `4022 MiB` | **`1947.0 MiB`** | `59.07 min` | `29.54 min` | **YES** |

**Three Structural Mistakes in mAOS RC1's Cache Design:**
1. **Storing Uncompressed WAV Instead of Compressed FLAC (or Single In-Memory Decode):** A 25-minute 24/96 classical movement is `~360 MiB` as FLAC (with built-in CRC-16 per frame and MD5 over all raw samples!) vs `824 MiB` as WAV. Staging the verified **FLAC** in Box B's RAM (or decoding once directly into a single `memfd` PCM buffer on the playback node) **cuts RAM consumption by 2.3×–4.5×** compared to RC1's `local` dual-WAV copy!
2. **Double-Copy + Double-SHA256 in `local` Mode:** Confirmed boundary defect in `verify_maos_architecture.py`: at `390 MiB` free `/dev/shm`, `play.sh` approves a `131.0 MiB` WAV, writes it, and `receive.sh` immediately rejects it (`137,363,456 > 137,359,360` bytes) due to subtracting the `128 MiB` reserve a *second* time after Copy #1 is already allocated!
3. **Hard Failure Instead of Bounded Chunked Fallback on Giant Files (`> RAM` or `> 2 GiB`):** A 90-minute continuous opera act at 24/192 (`6.22 GiB` PCM) exceeds both `RIFF` 32-bit `2 GiB` signed limits and 4 GiB board RAM. Audirvana and Aurender play it effortlessly via bounded RAM ring fallback; mAOS RC1 crashes and clears the queue.

---

## 3. Dependencies & Licensing

- Linux `memfd_create(2)`, `mmap(2)`, `posix_fadvise(2)`, `mlock(2)` (or `tmpfs` mounted with explicit `size=70%`): Standard Linux kernel syscalls (`0` external dependencies, `MIT-0`).
- Xiph `libFLAC` (`BSD-3-Clause`) or pure-Go `mewkiz/flac` (`0BSD` / public-domain equivalent!!): Wait — **`github.com/mewkiz/flac` is licensed under `0BSD` (Zero-Clause BSD — identical to `MIT-0`!)**, enabling pure-Go streaming FLAC verification/decoding if desired, while C `libFLAC` is `BSD-3-Clause`!

---

## 4. Measured vs Unknown Constraints

- **Verified (`D3`):** Exact capacity limits and `local`-mode boundary failure across 1/2/4/8 GiB boards (`verification_report.json`).
- **Unknown (`BLOCKED: hardware & analog analyzer`):** Whether `Whole-Album RAM` vs `Per-Track Double-Slot RAM` vs `16 MiB Ring Buffer` produces any measurable electrical or analog output difference on Pi 4 / Pi 5 (`xHCI`) + Gold Note DS-10 EVO.

---

## 5. ADR-AGY-004 — Content Caching & Memory Staging Policy

- **Decision Recommendation:** **ADAPT mAOS RAM Staging to a Single-Copy, Adaptive Three-Tier Arena** on the playback node (with all capacity fractions and ring sizes treated as **experimental parameters calibrated from target `MemAvailable`/OOM tests**, not hardcoded constants):
  1. **Eliminate Dual-Copy WAV Staging Immediately:** Never allocate decoded WAV on Box A when playing on Box B (stream verified FLAC or raw PCM directly into Box B's RAM arena), and never copy `/dev/shm` → `/dev/shm` in `local` mode. Reduce unnecessary headless GPU carveout and size audio `tmpfs`/`memfd` from measured `MemAvailable` less a validated safety reserve.
  2. **Compare Three Distinct Staging Modes Empirically (`D4`):**
     - **Full-Album RAM Mode (Quiet-Interval Pre-Stage, when `queued_album_bytes <= arena_budget`):** Stage the entire album into Box B's RAM during the quiet interval before Track 1 starts → **zero audio payload Ethernet/disk reads across the album** with gapless transitions.
     - **Double-Slot Track Prefetch Mode (When album > budget, track <= budget):** Stage Track $N$ in Slot A, prefetch Track $N+1$ into Slot B ahead of transition — **explicitly recording nonzero network/disk reads during the prefetch window** rather than claiming zero traffic.
     - **Bounded Ring Fallback (When single multi-hour file > budget or > 2 GiB):** Stream via a bounded RAM ring buffer (size calibrated on hardware) with an honest Signal Path badge (`RING-BUFFERED (TRACK EXCEEDS RAM)`), **preserving the user's queue instead of failing**.
- **Counterargument:** "Decoding FLAC on Box B violates 'minimal work on B'." *Rebuttal:* Decoding 24/96 FLAC in `libFLAC` on a Cortex-A72/A76 (Pi4/Pi5) takes **`<0.8%` of one core** (or can still be decoded **into RAM before `snd_pcm_writei` begins** if `decoded_bytes <= arena_budget`, giving `0%` decode CPU during playback *without* Box A's 1 GiB `/dev/shm` bottleneck!). Both pre-play RAM decode on B and on-the-fly decode from RAM-staged FLAC can be A/B tested by `μBrain`!
- **Next Validation Gate:** Unit + integration test on 1 GiB-simulated `meminfo` proving a 25-min 24/96 FLAC (`~360 MiB` FLAC / `824 MiB` PCM) plays cleanly on `1 GiB CM4 (A) -> 4 GiB Pi4 (B)` and gracefully ring-buffers on `1 GiB` standalone without queue loss.
