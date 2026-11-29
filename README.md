# μ Audio OS

Repository: microAudioOS · Technical shorthand: mAOS

**One box excellent. Two boxes optional.**

An independent, minimal Linux music server and digital audio transport for Raspberry Pi and USB DACs. The project combines an album-first listening room, whole-track RAM playback, strict integer PCM handling, and measurement-driven audio intelligence. It is not a Roon clone or a claim of superior sound.

**Status: development toward v1.0; v0.7 UI milestone plus native PCM engine integration. No stable v1.0 release, confirmed flash artifact, or hardware qualification is established by the current handoff.** The next milestone is a reproducible, reviewable experimental image and real listening test.

## Start here

| Document | Purpose |
|---|---|
| [BUILDME.md](BUILDME.md) | Reproduce host tests and build all ARM64 images |
| [FLASHME.md](FLASHME.md) | Verify images, flash safely, boot, pair and troubleshoot |
| [PLAYME.md](PLAYME.md) | Mount music, configure DAC, use UI/CLI and collect evidence |
| [CLAUDE.md](CLAUDE.md) | Independent reviewer mandate and priority defects |
| [GitHub Actions](https://github.com/ngtrthanh/microAudioOS/actions) | Actual build results and downloadable artifacts, when successful |

## Hardware and routing

```text
Router (phone / PC) --- LAN --- Box A: CM4, dual LAN (library, UI, FLAC decode)
                                   |
                          private Ethernet 10.77.0.0/24
                                   |
                                Box B: Pi 4 or Pi 5 (RAM, ALSA)
                                   |
                                 USB-B --- Gold Note DS-10 EVO
```

Default topology: A on its onboard port takes DHCP from the router; the second port is 10.77.0.1 and B is 10.77.0.2. Set the UI target to root@10.77.0.2. Other role assignments need the fourth build argument and are not covered by CI. Native DS-10 EVO network streaming is a comparison baseline and planned integration, not a currently implemented mAOS output mode.

| Board | Role | Buildroot profile |
|---|---|---|
| Raspberry Pi 4 | B, endpoint | raspberrypi4_64_defconfig |
| Raspberry Pi 5 | B, endpoint | raspberrypi5_defconfig |
| Compute Module 4 + dual-LAN carrier | A, server | raspberrypicm4io_64_defconfig |

All profiles target ARM64; actual carrier, USB host configuration, firmware, RAM size and storage must be verified on each unit. Gold Note DS-10 EVO is the reference, not a hardcoded ALSA card name.

## Import music directly from Windows

Open Listening Room → Import music (or Library → Import folder). Select an entire album/artist folder; upload to a writable separate music disk or data partition mounted at /mnt/music. No NAS or Windows client install required. Relative paths and supported artwork/sidecars are retained; existing files are skipped; completed files survive cancellation. See PLAYME.md. Upload feature is implemented in source, not yet hardware-qualified.

## Implemented in source

- Go HTTP server with embedded HTML/CSS/JS, album grid, local cover files, search, queue, FLAC tags and STREAMINFO, six original skins, focus and quiet display modes.
- Persistent favorites and bounded completed-session history; writes occur between tracks. Queue removal validates revision and track identity.
- Direct USB on A or separated A-to-B playback; persistent endpoint configuration, explicit idle probe, signal-path graphics and session logs.
- FLAC decoding on A; WAV staging in tmpfs on the playback node; byte-count and SHA-256 checks; no intentional audio payload streaming during the current track.
- Native C PCM player: bounded RIFF/WAVE parser, stereo integer PCM 16/24/32-bit, supported 24-in-32 extensible PCM, exact ALSA rate/channel selection, lossless widening to S32_LE where necessary, failure on ALSA write errors. This is source-level behavior pending compilation and hardware verification.
- Buildroot image assembly and CI test gates; no cloud dependency or frontend framework. The current kernel uses board defaults plus audio configuration, not a fully stripped or real-time-qualified kernel.

## Agent integration (opt-in)

Read-only diagnostics and music search through an MCP stdio bridge running on a separate workstation. No extra audio endpoint service. Independent credential, explicit local enable/revoke, no shell or playback mutation. See [AGENT-MCP.md](docs/AGENT-MCP.md).

## Explicitly not complete

Instant stop/pause/seek; gapless; durable queue; indexed SQLite library; embedded artwork; managed NAS setup; UPnP integration; streaming subscriptions; DSD/DoP; actual adaptive audio profiles; secure production provisioning, updates and recovery. Root services and HTTP Basic authentication on trusted isolated LAN are prototype choices. No automatic sound-quality score.

## Engineering invariants

1. Original integer PCM sample values and intended rate/channel layout outrank performance and image size.
2. No DSP, gain, resampling or silent format fallback in strict mode. Exact integer container widening is permissible and must be tested.
3. Fail visibly on unsupported inputs or playback errors; never report an unmeasured DAC output as verified.
4. Keep Box B free of GUI, database, continuous telemetry polling and LLM inference.
5. Compare A-direct, A+B and native DAC streaming on equal gain, DAC settings and hardware; measure before optimizing.
6. Do not trade thermal protection, security, operational stability or data integrity for perceived sound quality.

## Tests and release evidence

The repository contains Go unit tests, transport smoke tests, 27 deterministic PCM cases (including three FLAC round-trips), a 50,000-input mutation harness, and a CI workflow for host tests and three ARM64 builds. These counts describe the suites, not a verified passing run. JavaScript syntax was checked in the prior development turn; browser interaction, native ALSA compilation, sanitizer output and image build must be independently reproduced and archived. No physical DAC test is documented. See [BUILDME.md](BUILDME.md) and [CLAUDE.md](CLAUDE.md).

## Source map

| Path | Role |
|---|---|
| ui/ | Go application, FLAC metadata, embedded UI and Go tests |
| engine/pcm.c | Strict native ALSA playback |
| engine/fuzz_pcm.c | Deterministic parser mutation harness |
| scripts/ | Playback, receiving, baseline installation and snapshots |
| buildroot/ | ARM64 image build and kernel fragment |
| tests/ | Transport and PCM tests |
| .github/workflows/flash-images.yml | Test/build pipeline |
| docs/ | Architecture, intelligence, DAC, benchmarks and milestone specifications |

[Architecture](docs/ARCHITECTURE.md) · [Audio intelligence](docs/INTELLIGENCE.md) · [Reference DAC](docs/DAC-DS10-EVO.md) · [Benchmark](docs/BENCHMARK.md) · [v0.5](docs/RELEASE-V0.5.md) · [v0.6](docs/RELEASE-V0.6.md) · [v0.7](docs/RELEASE-V0.7.md)

## License and provenance

No third-party UI code or artwork is intentionally copied from the products surveyed. Buildroot, Linux, BusyBox, ALSA, FLAC and other bundled components have their own licenses and redistribution obligations. Repository license selection and complete image license manifest must be resolved before public binary distribution; do not infer a license from GitHub visibility.
