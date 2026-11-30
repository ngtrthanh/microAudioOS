# Audio OS benchmark v0.1 — landscape, 100-point scorecard & reproducible lab protocol

**Date:** 2026-11-29 · **Status:** DRAFT / NO HARDWARE DATA

Research companion to [BENCHMARK.md](BENCHMARK.md). This specification does not supersede the current baseline or change production code. The repository's current implementation uses Buildroot ARM64 images and a native C PCM engine; boot, gapless, persistent playback, hardware qualification, and adaptive tuning remain subject to actual evidence. The narrower endpoint RAM goal in BENCHMARK.md (≤64 MiB eventually) remains a stretch target.

## 1. Architecture and scope

One box excellent; two boxes optional. Reference hardware: CM4 (Box A), Pi 4/5 (Box B), Gold Note DS-10 EVO USB DAC. Compare A-direct, A+B private Ethernet and native DAC network playback where available. Preserve original integer PCM values, rate and channel layout. No DSP, gain, resampling, or silent fallback in strict mode. Keep endpoint free of GUI, DB, continuous polling and inference.

Buildroot is the implemented candidate, not an experimentally proven winner. Alpine diskless and piCore are research comparators. Proposed architecture: library → control/queue/API (Go; SQLite candidate) → persistent playback authority (MPD or μPCM) → ALSA hw → DAC. Existing per-track WAV staging/transport is a baseline; persistent PCM, gapless and album/ring buffering are experimental alternatives. Do not assume RAM buffering improves sound.

Evidence codes: **D** independently checked primary documentation (feature only), **V** vendor claim, **H** technical hypothesis, **M** measurement needed, **U** unverified, **N/A** outside profile. No measured product scores currently. The source register below is a set of primary-source leads, not confirmation that every link or current feature/price was independently rechecked during this sync. Product descriptions are provisional (U/V) until logged with release, source URL and access date. No vendor performance claims are accepted as comparable measurements.

## 2. Competitive landscape

| Solution | Research focus (U until source check) | Profile | Evidence needed |
|---|---|---|---|
| Euphony Stylus | RAM-root, album buffering, split server/endpoint | A/B/C | RAM, CPU, transport, electrical, license |
| GentooPlayer | Gentoo customization, RAM mode, kernel/IRQ tuning | A/B | config, runtime RAM, latency distribution, license |
| AudioLinux | RT kernel, ramroot, IRQ tuning | A/B | independent latency, noise, resource measurements |
| Roon ROCK | Roon server appliance, RAAT ecosystem | B/C | supported x86 hardware, server TCO; endpoint measured separately |
| Volumio | MPD-based music appliance, web UI, network protocols | A/B | UI overhead, playback, supported formats, license |
| HQPlayer Embedded + NAA | DSP server and network endpoint | B/D | NAA separately, DSP separately, license |
| piCorePlayer | RAM-resident piCore, Squeezelite/Lyrion integration | A/B/C | runtime footprint, gapless, SlimProto, UI |
| myMPDos | Alpine, MPD/myMPD | A | actual persistence/rootfs, ARM compatibility |
| moOde | Raspberry Pi audio, MPD/ALSA, web UI | A | footprint, USB, UI |
| DietPi + MPD | lightweight modular OS | A | provisioning, processes, RAM |
| Raspberry Pi OS Lite + MPD | standard same-player baseline | A | full baseline |
| Buildroot + MPD/μPCM | custom embedded image | A/B | boot, build, update, recovery |
| Alpine diskless + MPD | alternative RAM-root candidate | A | persistence, runtime, same-player test |
| piCore + MPD/μPCM | embedded RAM-root candidate | A | tooling, updates, runtime |
| Snapcast | synchronized multiroom component (not an OS) | E | sync skew/recovery |
| μAudioOS | minimal OS, control/data separation, persistent playback candidate | A/B | all metrics |

piCorePlayer and myMPDos are mandatory research baselines alongside Pi OS Lite and moOde. Record license, supported hardware, product/release, and actual checkout or image hash. Unknown paid license costs are not zero. Do not treat unsupported hardware as a failed benchmark.

## 3. Profiles — compare like with like

- A: Direct endpoint. Same Pi board/revision or supported x86 machine within separate cohorts; same DAC/USB topology, local PCM passthrough, DSP and software volume off.
- B: Dual Box. Same endpoint/DAC/switch/cable; vary one factor. Report server, endpoint and total pair resource use separately.
- C: Library/server. Fixed synthetic 10,000-track corpus; browse, search and scan.
- D: DSP. Compare same algorithm, output format and rate where possible; throughput, headroom and power separately from PCM passthrough.
- E: Multiroom. Skew and recovery separately. Do not compare packet timing directly across unlike protocols.

Closed appliance: use external capture, power and network observation where possible; mark inaccessible internal metrics unknown, not zero. Do not bypass access controls.

## 4. Weighted scorecard (100 points)

| ID | Category | Weight | Submetrics |
|---|---|---:|---|
| L | Latency | 15 | 10 scheduler p99.9; 5 command-to-analog onset |
| J | Jitter | 15 | 5 USB/packet residual; 10 DAC analog jitter-related sideband proxy |
| C | CPU overhead | 10 | 7 core-equivalent CPU; 3 wakeups/s |
| R | RAM footprint | 10 | 7 system used; 3 userspace PSS |
| E | Electrical noise | 15 | 10 DAC analog residual; 5 USB VBUS ripple |
| P | Process management | 8 | 4 quiescence; 4 recovery/observability |
| K | Kernel architecture | 8 | 4 config/driver/IRQ audit; 4 reproducibility/security/update |
| T | Audio transport | 7 | 3 PCM integrity; 2 gapless; 2 recovery |
| X | Compatibility | 7 | 5 DAC/format matrix; 2 UI tasks |
| O | Cost | 5 | three-year TCO |
| | Total | 100 | |

For lower-is-better metrics, score = weight × clamp((B − x)/(B − G), 0, 1), where G is full-credit and B is zero-credit threshold. Signed dB quantities: more negative is better. Thresholds below are **proposed engineering targets, not industry standards or observed results**. Freeze thresholds, scope and uncertainty before inspecting results. CPU core-equivalent = 100 × CPU seconds / elapsed wall seconds (100% = one core).

| Metric | G | B | Definition |
|---|---:|---:|---|
| Scheduler p99.9 | 50 µs | 500 µs | fixed stress/affinity |
| Command-to-analog onset p95 | 250 ms | 2000 ms | stopped, same buffer policy |
| Packet residual p99 | 50 µs | 500 µs | same protocol/speed, residual from nominal schedule |
| Highest relevant DAC sideband | −120 dBc | −90 dBc | same J-test, analyzer window/RBW; not direct clock jitter |
| CPU p95 | 5% | 50% | one-core equivalent, 1s intervals, PCM 24/96 |
| Wakeups/s | 100 | 2000 | same tracepoint definition |
| RAM system used | 64 MiB | 512 MiB | MemTotal − MemAvailable, after warmup |
| Userspace PSS | 32 MiB | 256 MiB | sum once per PID |
| Analog residual | −115 dBFS | −85 dBFS | RMS 20Hz–20kHz, dithered near-zero signal |
| USB VBUS ripple | 1 mVrms | 25 mVrms | 20Hz–20MHz; fixed probe/load |
| Three-year TCO | 110% baseline | 200% baseline | matched profile and currency |

Separate scheduler latency, USB/network packet timing and DAC conversion clock jitter. Packet arrival timing cannot be equated with DAC sample-clock jitter. Analog sidebands are a proxy, not a conversion to ps without a valid model. USB VBUS ripple is not a complete electrical-noise characterization; capture common-mode noise, current spectrum, THD+N and ground topology as diagnostics per BENCHMARK.md. A floor-limited result is censored/unknown rather than a perfect score. Use separate J-test and noise metrics; report correlated measurements and avoid claims of independent causation.

Qualitative rubric (one point per pass unless weighted explicitly):
- P: service/thread inventory; no scan in quiet window; no periodic storage writes outside policy; UI polling within wakeup budget; bounded supervisor restart; DAC hotplug recovery; run-ID logs; config rollback.
- K: kernel config export; source/version pinned; IRQ map; ALSA route/driver audit; build manifest/SBOM; repeatable clean builds or documented variance; verified update; tested rollback. PREEMPT_RT alone earns no points.
- T: three points for PCM vector integrity; two for same-rate sample-continuous gapless; two for recovery in registered transport fault tests.
- X: five × mandatory DAC/format pass fraction; two × UI task pass fraction (setup, browse, play, seek, queue, recovery; no shell).
- O: three-year hardware, license, electricity, maintenance, storage/spares. Report development cost separately. Currency and rate date recorded.

Coverage: report observed points S, covered weight W and possible interval [S, S+100−W]. Do not rescale missing measurements to 100. N/A: define separate profile weights before testing or report unknown range. Official ranking only for identical profiles with complete evidence and hard gates passed. Presently W=0 for physical benchmark results; no ranking.

## 5. Hypothesis register

| ID | Hypothesis (H) | Controlled A/B | Evidence |
|---|---|---|---|
| H01 | RAM-root reduces I/O/wakeups | disk vs RAM, same player/kernel | I/O, wakeups, RAM |
| H02 | RT reduces tail latency | same kernel/config except RT | p99.9/max, xruns, power |
| H03 | CPU isolation/IRQ tuning helps | default vs one tuning change | latency, thermal, CPU, xruns |
| H04 | Album buffering quiets playback | streaming vs prefetch/ring | startup, network, I/O, RAM, xruns |
| H05 | Dual Box improves endpoint electrical behavior | local vs remote same DAC/USB/PSU | noise, ripple, sidebands |
| H06 | Persistent MPD/μPCM improves playback continuity | same PCM vs legacy per-track reopen | gapless, reopen count, recovery |
| H07 | Adaptive policy improves reliability | frozen vs adaptive | latency, xruns, power, rollback |
| H08 | Separate UI/control plane reduces activity | polling/scan vs deferred | CPU, wakeups, I/O, UI task completion |

No inference about audibility follows from scheduler latency alone.

## 6. Reproducible SOP

1. Freeze board/revision, CPU/RAM, firmware/BIOS, PSU, DAC firmware, USB controller/port, cable, storage, switch, ambient temperature, grounding and gain. Pi and x86 cohorts remain distinct.
2. Freeze image SHA256, git SHA, kernel/config/cmdline, governor, clock/IRQ affinity, ALSA hw params, services, packages, network MTU, buffer. Stock and tuned runs separate. DSP, mixer, software gain and resampling disabled in strict PCM. Native DSD and DoP separate.
3. Generate deterministic WAV/FLAC PCM vectors 16/44.1, 24/96, 24/192 where supported; near-zero dither, 1kHz tone, J-test appropriate to rate, impulse, same-rate split gapless pair, 60-minute album, fixed 10k metadata corpus. Store source PCM hashes and generator version.
4. Five independent cold boots per condition, balanced randomized A/B order, 15-minute thermal warmup, idle snapshot after 5-minute stabilization. Workloads: 30min local playback, 30min fixed CPU/I/O/network stress, 30min browse/scan, controlled faults; record actual stress parameters and seed. For B, test 10ms ±2ms delay and 0.1% packet loss individually via a relay, same seed where supported. Conduct 8h soak ×3 plus existing longer 72h release qualification.
5. Collect 1s counters. Measure scheduler in separate instrumented trials; compare uninstrumented analog captures for observer effects. External analyzer loopback calibration, gain/full-scale reference, floor, bandwidth and uncertainty recorded. Packet hardware timestamps or scope where applicable; host usbmon is a proxy.
6. DAC hotplug, app crash, network disconnect 10s/reconnect, reboot, unavailable mount and buffer depletion. Abrupt power loss only on test media. Record recovery, mute/pop, queue/data integrity. Do not alter live listening rig or probe mains without authorization and suitable lab equipment.
7. Report per-run medians and distributions; bootstrap uncertainty by independent run, not individual correlated trace samples. Keep tail/max and histogram overflow. Preserve raw traces, manifests, exclusions and failed runs. Repeat differences within measurement uncertainty. Optional level-matched (≤0.1dB) randomized blind ABX; preregister analysis.

### Diagnostic commands (examples; not executed)

```sh
uname -a
cat /proc/cmdline /proc/meminfo /proc/interrupts
lsusb -t
aplay -l
cat /proc/asound/cards
# Replace indices with observed card/device/substream:
cat /proc/asound/cardC/pcmPp/subS/hw_params
# Diagnostic runs only; confirm availability, privileges, affinity:
cyclictest -m -p 80 -i 1000 -D 30m -h 2000 -q
rtla timerlat top -d 30m
pidstat -u -r -w -t -p ALL 1
mpstat -P ALL 1
# Aggregate smaps_rollup once per accessible PID.
# Use fixed tracepoints for wakeups; usbmon for host-side packet proxy.
```

ALSA enumeration/hw_params does not prove sample-level integrity. Verify deterministic PCM at test sink and independent digital capture where available. Analog signal is not bit-exact evidence.

## 7. Results ledger (blank)

| Run | OS | Profile | Condition | Repeat | Scheduler p99.9/max | CPU/PSS/RAM | Packet/sideband/noise/ripple | XRUN/gapless | Evidence/status |
|---|---|---|---|---:|---|---|---|---|---|
| A-P0-001 | Pi OS Lite + MPD | Pi/A | stock | 1 | M | M | M | M | NOT RUN |
| A-P1-001 | piCorePlayer | Pi/A | stock | 1 | M | M | M | M | NOT RUN |
| A-P2-001 | myMPDos | Pi/A | stock | 1 | M | M | M | M | NOT RUN |
| A-P3-001 | μAudioOS | Pi/A | candidate | 1 | M | M | M | M | NOT RUN |
| B-X0-001 | HQPlayer + NAA | x86+Pi/B | stock | 1 | M | M | M | M | NOT RUN |

Proposed machine-readable fields (not yet implemented):

```csv
run_id,timestamp_utc,os_id,image_sha256,git_sha,kernel,config_sha,hardware_id,profile,condition,workload_id,repeat,ambient_c,audio_format,buffer_frames,scheduler_p999_us,scheduler_max_us,onset_p95_ms,packet_residual_p99_us,sideband_dbc,cpu_p95_core_pct,wakeups_s,ram_used_mib,pss_mib,noise_dbfs_rms,vbus_ripple_mvrms,xruns,pcm_match,gapless_pass,recovery_ms,power_w,raw_path,uncertainty,evidence_status,exclusions
```

```csv
candidate,profile,metric_id,weight,measured_value,uncertainty,score,evidence_id,status
```

Missing numeric values empty, never zero. Manifest JSON ties evidence hashes and calibration to run IDs. Proposed bench/{spec,fixtures,scripts,results,calibration,adr}/ structure; review existing tests/scripts before adding files.

## 8. Acceptance gates (proposed)

| Gate | Pass requirement |
|---|---|
| G0 Artifact | image SHA256, physical boot 5/5, license manifest, reproducible recipe |
| G1 Integrity | PCM vectors bit-exact at test sink/digital capture where available; zero dropped/duplicated samples; 100 same-rate gapless transitions |
| G2 Reliability | zero xruns/drops each of 3×8h soaks; no silent fallback; hotplug ≤10s after device ready, network recovery ≤30s after restore; 72h qualification per existing plan |
| G3 Resources | compressed image ≤64MiB (stretch ≤36MiB); idle system used ≤128MiB (endpoint stretch ≤64MiB per existing baseline); PSS ≤64MiB; CPU p95 ≤15% one core PCM24/96; scheduler p99.9 ≤100µs, max ≤1ms under defined load |
| G4 Electrical | no degradation beyond combined uncertainty against matched baseline; calibrated floor sufficient or incomplete |
| G5 Compatibility | mandatory supported format matrix 100%; ≥2 DACs if available; UI tasks without shell; rollback/recovery |
| G6 Release | ≥85/100, full coverage, hard gates pass and independent reproduction; otherwise scoped experimental beta only, no full-score/electrical claim |

Thresholds are proposals for review, not confirmed performance. Image size and runtime RAM are distinct. If only one DAC is available, record scope rather than claiming broad compatibility.

## 9. Multi-agent handoff

| Role | Deliverable |
|---|---|
| ChatGPT | scoring spec, source register, evidence audit and independent review |
| Claude | ADR for Buildroot/Alpine/piCore, persistent playback lifecycle, buffering, fault modes, security, UI architecture |
| Codex | inspect current source first, deterministic fixtures, collector, build CI, manifest, score script, small PRs with tests |
| AGY / independent scout | verify coverage, primary-source claims and missing open-source alternatives |
| Project owner | freeze hardware, approve weights, run physical tests, sign gates |

Sequence: B0 inventory/source/license review → B1 Pi OS Lite/piCorePlayer/myMPDos/moOde → B2 same-player Buildroot/Alpine/piCore → B3 MPD vs native μPCM → B4 commercial x86 and HQPlayer/NAA dual box → B5 electrical lab → B6 compatibility/UI/TCO acceptance. Each PR documents evidence scope, commit SHA, limitations. No production merge or flash based on research claims alone.

## 10. Primary-source register — recheck before marking D

Links are reference leads from the benchmark draft. Availability, precise release/version, licensing and vendor feature claims require verification; no numerical measurements are derived from these links.

- Euphony: https://euphony-audio.com/v4/stylus/ ; https://euphony-audio.com/v4/subscription/
- GentooPlayer: https://gentooplayer.com/download.html
- AudioLinux: https://www.audio-linux.com/
- Roon ROCK: https://help.roonlabs.com/portal/en/kb/articles/roon-optimized-core-kit ; https://help.roonlabs.com/portal/en/kb/articles/raat
- Volumio: https://developers.volumio.com/ ; https://github.com/volumio/volumio-os
- HQPlayer: https://signalyst.com/hqplayer-embedded/ ; https://signalyst.com/downloads/
- piCorePlayer: https://docs.picoreplayer.org/components/picoreplayer/ ; https://docs.picoreplayer.org/components/picore/
- myMPDos: https://github.com/jcorporation/myMPDos ; https://jcorporation.github.io/myMPDos/
- moOde: https://github.com/moode-player/moode
- DietPi: https://dietpi.com/docs/software/
- Buildroot: https://buildroot.org/downloads/manual/manual.html
- Alpine: https://wiki.alpinelinux.org/wiki/Diskless_Mode
- Snapcast: https://github.com/snapcast/snapcast
- Linux RT: https://docs.kernel.org/core-api/real-time/differences.html
- HiFiBerry additional scout: https://www.hifiberry.com/build/software-selection/

## 11. Decision status

No cross-product numerical rankings, no verified audio superiority, no experimental hardware data. The 100-point scheme, normalization, SOP, gates and roles form a reviewable research contract. Existing BENCHMARK.md remains intact. Do not infer current implementation state from this proposed architecture or assume Claude/Codex have executed any task.
