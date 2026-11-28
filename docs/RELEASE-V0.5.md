# v0.5 release gate — 09:00 ICT
Owner requests v0.5 by the next morning at 09:00 local time. This is a target, not an assurance or a scheduled unattended development job.
## Deliverables
- Pi 4 or Pi 5 Box A image, CM4 Box B image, SHA256, build provenance, flash and pairing runbook.
- Responsive listening room with real library, FLAC tags, album artwork, search, queue, persistent endpoint config, transport states and DS-10 EVO reference.
- Playback engine: source PCM integrity, exact hardware negotiation, reliable stop/pause/seek, gapless with controlled buffer policy. Native DSD only if tested.
- NAS library and UPnP native streaming baseline. MusicBrainz enrichment and smart playlists/history. Streaming services only via authorized providers with real credentials and tests.
- Audio intelligence: observe first, measured evidence, safe profile comparison; no unqualified acoustic claims.
## Gate order
P0 build and verify image artifacts; P0 actual CM4 USB host/DAC detection, verified sample formats and playback; P0 clean stop and queue control; P1 library and NAS; P1 UPnP baseline; P2 discovery/providers and adaptive profiles.
## Definition of done
A passing source build is not a boot test. A SHA256 transfer check is not a DAC bit-perfect test. Report test results and build artifacts by commit. Do not label an incomplete milestone v0.5 stable; publish a clearly labeled experimental candidate only after actual build success. Hardware-specific acceptance requires the real Pi/CM4 and DS-10 EVO.
## Current state
Existing implementation: Go UI, WAV/FLAC RAM staging via SSH, ALSA direct, board build scripts, CI workflow, FLAC tag reader and tests. Tests and image build not verified by this session. No confirmed downloadable image, no hardware playback result, no Rust engine, no pause/seek/instant stop, no gapless, no UPnP, no commercial streaming or MusicBrainz graph. Preserve the stock Pi OS baseline if custom image fails.
## Morning test sequence
1. Download successful build artifacts from Actions; verify checksums; flash spare media.
2. Boot A and B, configure wired Ethernet, SSH host verification, DAC hardware ID and music storage.
3. Test 16/44.1, 24/96, 24/192 if supported; capture actual ALSA parameters; compare native DS-10 EVO streaming; test failure cases.
4. Record passed, failed and untested items, no fabricated status.
