# v0.6 — Standalone Audiophile Mode
Box B is optional. Box A (Pi 4/5) must support direct USB DAC playback using the same RAM staging and ALSA hardware path as CM4. DS-10 EVO is the reference DAC.
## Implemented in source
Set output target to local in UI, select actual hw:CARD=...,DEV=0, probe local ALSA devices. CLI: microaudio-play local hw:CARD=ACTUAL_ID,DEV=0 /mnt/music/test.flac. Buildroot A includes USB audio kernel fragment and ALSA. No SSH connection needed in direct mode. Remote mode remains available. Native UPnP is a future mode, not yet implemented.
Both modes use the same receiver and 128 MiB maximum decoded WAV. Local FLAC decode plus staging temporarily requires two RAM copies. No deliberate sample conversion, gain or DSP. SHA256 verifies staged bytes only; ALSA negotiation and analog output still need testing.
## Acceptance
Compare A direct, A+B, and DS-10 EVO native streaming at equal output level, DAC settings, track, PSU and amplifier. Test 16/44.1, 24/96, 24/192 and other formats only if DAC accepts them. Record actual ALSA format/rate, underruns, CPU/IRQ, power and temperature; digital capture where feasible. Analog comparison: noise spectrum, THD+N, jitter sidebands; level-matched blind listening. No audible superiority or equivalence claim until measured.
## Quiet mode roadmap
Suspend scanning/enrichment during playback; minimize logging, avoid unnecessary storage I/O, predecode audio, limit UI refresh, evaluate affinity/IRQ/frequency policies with controlled experiments. Do not disable thermal protection or security. Keep known-good profiles and no tuning mid-track. Existing scan lock already rejects rescans during playback; other tuning remains a roadmap.
## Release state
Source implemented for direct playback; not compiled or hardware validated here. v0.6 is an additional milestone, not a released version or an overnight delivery commitment. Existing v0.5 gates still apply.
