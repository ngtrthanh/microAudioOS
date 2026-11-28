# microAudioOS
Minimal, measurement-driven network audio transport.

## Hardware
- Box A: Raspberry Pi 4 or 5, Raspberry Pi OS Lite 64-bit, wired Ethernet, music library and decoding.
- Box B: Compute Module 4, wired Ethernet, USB Audio Class 2 DAC (I2S carrier-specific work deferred).

## v0.1 morning trial (2026-11-29 ICT)
First validate playback on stock Raspberry Pi OS Lite, then boot the experimental Buildroot endpoint. Do not confuse baseline with a custom kernel release.
Transport: SSH with verified host key and key-only login, whole-track WAV staged to tmpfs, SHA-256 checked before playback, direct ALSA hw device. No network audio payload during playback. No software volume or DSP. PCM only; DSD, streaming services, gapless and browser UI deferred.
See [morning runbook](docs/MORNING.md), [architecture](docs/ARCHITECTURE.md) and [benchmark](docs/BENCHMARK.md).
No audio quality improvement is claimed before controlled analog measurements and listening tests. No hardware tests have been performed at bootstrap.
