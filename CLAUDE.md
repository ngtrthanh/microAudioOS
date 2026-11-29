# Independent review mandate — microAudioOS

Review the complete repository as an independent principal embedded Linux/audio engineer. The owner wants a real flashable experimental build, not a version-label exercise. Do not accept prior claims without reproducible evidence. Read README.md, BUILDME.md, FLASHME.md, PLAYME.md first; inspect all source and CI. Work on a review branch / PR; avoid rewriting main or destructive deployment operations. Do not request secrets or publish private audio files.

## Owner constraints

- Box A: CM4 on dual-LAN carrier; Go is acceptable. Direct USB remains optional.
- Optional B: Pi4/Pi5; minimal runtime, no UI/database/LLM. Private Ethernet 10.77.0.1/24 → 10.77.0.2/24.
- Reference DAC: Gold Note DS-10 EVO; actual ALSA ID and capabilities not yet verified.
- Preserve integer samples, avoid intentional resampling/DSP, explicit errors, quiet playback, measurable outcomes.
- v1.0 is a release gate, not a version already achieved. Morning 09:00 ICT is a target, not a promise of unattended work.

## Review order (P0 first)

| Priority | Area | Concrete review |
|---|---|---|
| P0 | Reproducible build | Verify actual upstream Buildroot 2026.08.2 tag/profile symbols, host deps, ARM64 compiler/sysroot, image layout, boot firmware/DTB, Pi5 config, CM4 USB host and tmpfs/BusyBox applets. Run CI and retain exact artifact/checksum. |
| P0 | Native PCM | Compile full ALSA code with -Werror, verify exact rate/channels/format and significant bits, test S16/S24 packed widening including negative values and 24-in-32 alignment, short writes, drain/XRUN/disconnect, hostile RIFF. Do not trust file hash as DAC certification. |
| P0 | Process lifecycle | Design safe cancellation and instant stop for local and SSH playback with no orphaned remote process or stale lock; bound transfer/decoding/playback time and RAM; test concurrency and failure recovery. |
| P0 | Security | Root HTTP service and cleartext Basic auth are experimental only. Move to least privilege, trusted media path containment (including ancestor symlinks and TOCTOU), secret/host-key provisioning, safe SSH command restrictions, authenticated writes, queue races and request limits. No Internet exposure. |
| P0 | Testing | Run Go race/vet, host native compile, all 27 PCM cases, 50k ASan/UBSan mutations, transport smoke in clean environment. Fix mock isolation; verify no real DAC access during automated tests. Check runtime behavior not just syntax. |
| P1 | UX | Browser tests at 390/768/1024/1440px, contrast for all six skins, focus controls, filter/sort, actual direct/separated path, honest session state. Real stop/pause/seek before exposing controls. |
| P1 | Library | Tag ordering (disc/track), embedded art with bounded parsing, large-library index, favorites/history and persistence; NAS with safe mount workflow. |
| P1 | Playback | Gapless and exact ALSA engine; consider MPD or a small native persistent engine based on evidence. Current per-track staging intentionally has gaps. |
| P1 | Intelligence | Baseline first, repeatable measurements; pre-approved profiles between tracks only. Thermal/security limits preserved. No proxy-only sound-quality score. |
| P2 | Roon alternative | Native UPnP, MusicBrainz, streaming providers through authorized interfaces, DSD/DoP only with real capability tests; defer until P0/P1 gates. |

## Music import (new review scope)

Review ui/import.go, ui/import_test.go and the Import music view. Test Windows Edge/Chrome directory selection, large files, Unicode, interrupted/cancelled requests, duplicate no-overwrite, free-space reserve, same-filesystem rejection, symlink and nested-mount containment, hard-link support, deadlines, concurrent playback/scan, and crash cleanup. Verify raw body uploads do not buffer entire files in RAM; review untrusted media and artwork handling. Current batch uses sequential requests with per-file exclusion, no transactional album commit and no byte-range resume. Use isolated LAN only.

## Known source-level concerns to challenge

- Native parser/ALSA integration is recent; previous commentary described parser test passes, but no durable logs are available in the repository handoff. Independently reproduce before recording PASS.
- Verify 32-bit FLAC encoder/decoder availability in the pinned build and host test environment; source parser supports only specified integer cases.
- Receiver checksum phase must not be confused with hardware playback. Review current capture parsing across arbitrary stderr chunks and stale logs on errors.
- Temporary files and lock cleanup are not robust against every signal/crash. Remote and direct FLAC decoding use tmpfs on A in qualification branch; direct mode uses two copies. Validate sender serialization and crash cleanup.
- Track limit now adapts to free RAM (2 GiB ceiling). Verify on 1/2/4/8 GB boards, including OOM margin and long-transfer timeout.
- UI source and tests exist but real browser rendering/controls and OS boot not verified. No guaranteed nightly build completion.
- Review licensing, SBOM, source provenance and Buildroot legal-info before distributing images. No repository license selected in this handoff.

## Deliverables from the reviewer

1. Critical findings ranked P0/P1/P2, with exact file/line, reproduction, impact and proposed correction.
2. Implement fixes in small commits, tests for every material defect, preserve behavior and document decisions.
3. Evidence matrix: command, commit SHA, environment, exit code, artifact/log path, PASS/FAIL/NOT RUN. Separate host tests, image builds, boot tests, DAC tests and analog tests.
4. Build artifacts for CM4 A and Pi4/Pi5 B variants; do not call them stable without hardware evidence.
5. Updated four root guides and release notes; open remaining issues explicitly.

Use the upstream references already linked in docs. Original UI design, no copying proprietary assets. If adopting open-source dependencies, review their licenses and actual maintenance/security tradeoffs.

## v1.0 release gate

P0 findings closed; reproducible three-board build (or clearly narrowed supported hardware); confirmed boot and playback on actual Pi4/Pi5/CM4 and DS-10 EVO; reliable stop and queue recovery; supported sample formats and 72-hour soak with observed errors recorded; explicit security model; real-browser UI test; repeatable measurement protocol; no invented quality or completion claims. If not met, publish only an experimental candidate with limitations.

## Agent and collection review

Review docs/AGENT-MCP.md, ui/agent.go, ui/collection.go, and agent/. Independent opt-in agent credential must never allow UI writes; no redirects, no proxies, bounded result, no shell. Test MCP discovery/call with SDK and read-only HTTP. Favorites are idle-only and history writes between completed tracks. Test corrupt state, stale queue mutation, data loss, and browser behavior. MCP on the external agent workstation only; no polling on B.
