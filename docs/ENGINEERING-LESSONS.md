# Engineering lessons — independent Claude review
Snapshot: 2026-11-29 ICT. Sources: PR #1 https://github.com/ngtrthanh/microAudioOS/pull/1, merged commit ace2bbc06522c3a50107836a664842271fbec697; PR #2 https://github.com/ngtrthanh/microAudioOS/pull/2, head ffeabe3c34888add2c07b5692c5c9f775c1cab20 (open at review time).
## Confirmed source defects
| ID | Severity | Defect / cause | Regression gate |
|---|---|---|---|
| EL-001 | P0 | receive.sh called timeout but image did not explicitly enable CONFIG_TIMEOUT. Host GNU tools masked the target dependency. | Enumerate every runtime command, package, applet, option, interpreter, shared library and mount. Verify final rootfs and execute under target BusyBox/ARM64; missing command blocks release. PR1 adds fragment and executable check. |
| EL-002 | P1 | Library indexed dotfiles and hidden directories (e.g. AppleDouble ._track.flac), despite importer rejecting hidden paths. | Shared policy across scanner, API and browser; fixture for dotfile, nested hidden folder, Unicode, duplicates and malformed media. |
| EL-003 | P1 | Filename order instead of disc/track metadata. | Assert real enqueue order for 2/10, multidisc, missing/mixed tags and compilation albums. PR1 implements folder-first/tag sorting; cross-folder multidisc ordering remains to validate. |
| EL-004 | P1 | Arbitrary 128 MiB decoded PCM cap excludes ordinary high-resolution tracks. 24-bit/192 kHz stereo 200 s is 230.4 MB before header. | Compute capacity from actual resource budgets, copies and format limits; test long tracks and low-memory refusal. PR2 proposes adaptive cap; not yet merged at snapshot. |
## Independent follow-up on PR2 (review findings, not measured)
- Remote FLAC decode still uses default mktemp directory. If backed by the 256 MiB OS rootfs, long-track decoding may be refused or compete with OS storage. Specify scratch filesystem and account for its free space. Do not assume /tmp is tmpfs.
- MemAvailable and df are snapshots, not reservations. Test concurrent sessions, memory pressure, cgroup limits if relevant, 1/2/4/8 GiB board configurations, and reserve margin. Explicitly enable and exercise newly used awk and df -Pk options on target BusyBox.
- 2 GiB parser ceiling is not a product promise that every track plays. Report decoded PCM size, selected node and actual budget; consider bounded streaming/gapless separately.
- Fixed transfer timeout must reflect track size and measured link behavior. Test slow, truncated, disconnected and retry paths.
## Rules for every subsequent project / change
1. Start with executable acceptance criteria and failure scenarios, not version or UI claims.
2. Identify actual target platform, versions, runtime packages and capabilities; do not assume development host parity. Verify artifacts from the exact commit, not just syntax or package installation.
3. For resource limits use dimensional calculations, actual resource measurement, peak simultaneous allocations and reserve; exercise normal, boundary and failure cases.
4. Keep domain semantics (album ordering, workflow status, units, validation) consistent across storage/API/UI. Test actual end-to-end workflow, not only helper functions.
5. Never claim a test passed without command, environment, commit, exit status and durable evidence. Distinguish source inspection, host build, simulated execution, target build, physical integration and measurement. A mocked ALSA path is not a physical DAC test.
6. Treat every independent review finding as a regression test or executable release gate. Re-read this document before touching build, transport, playback or library code. Record new findings with source, impact, root cause, correction and test evidence.
7. Do not push competing changes to active reviewer branches or merge without examining the latest diff and gate evidence.
## Evidence status
PR1 author reports host Go/race, smoke, PCM tests, three Buildroot config stages, BusyBox receiver and Chromium import tests; PR2 author reports smoke, PCM/fuzz and long-track mocked playback. These are reviewer-reported results, not independently rerun here. Full OS images, real Pi/CM4 boot, actual DAC, OOM margins and analog measurements remain unverified at this snapshot.

## Qualification follow-up (review/qualification-96)
- EL-004 follow-up: both routes decode in /dev/shm; serialize sender; reject missing/malformed RAM readings. Regression tests cover mocked remote transport and invalid RAM values. Peak RAM on real boards remains unmeasured.
- EL-005: UI must reflect hardware role changes and allow discovery before a device ID is known. Default target root@10.77.0.2; blank device allowed for probe, not playback. Mobile navigation wraps and signal card starts collapsed.
- EL-006: log markers can split across arbitrary pipe chunks; parse complete lines, not the last entire buffer. Added regression test.
- EL-007: tagged disc order precedes folder name order within metadata album groups. Added CD 1/2/10 regression.
- No new hardware or CI result is claimed by this commit. Read the PR run before merging. Stop/pause/seek/gapless, provisioning and production security remain open.

## EL-011 — ITW: research before inventing the wheel (owner feedback)
- Root cause: implementation started before a sufficiently broad market, architecture and reuse survey. Existing piCorePlayer RAM-root, MPD/myMPD transport/UI, and Euphony caching/profile designs were investigated too late. This increases duplicated work and late architectural reversals; it does not prove that every custom component was unnecessary.
- Gate 0 before any major feature or subsystem: problem and acceptance criteria; at least three credible alternatives when available (include FOSS); primary-source evidence and comparable benchmark; maintenance, license, security, resource and lifecycle cost; ADR choosing Adopt/Adapt/Build/Buy/Defer. A timeboxed spike is allowed before the decision. Document exceptions and review them. Reopen when new evidence changes the decision.
- Mandatory engineering review: compare existing component vs custom on the same representative workload; unknown evidence stays unknown. No claims about sound or performance from marketing alone. See [COMPETITIVE-BENCHMARK.md](COMPETITIVE-BENCHMARK.md).
- Generalize to other engineering projects through AppGate's proposed intake/design research gate; do not change an existing assessment rubric or version silently.
