# Gate 0B — Engineering deep dive, not a product-name survey
2026-11-29. Owner finding: piCorePlayer was in the 26-product survey, but the survey failed to surface its reusable OS architecture as a decision-driving alternative before implementation. EL-011 needs an evidence-depth gate, not merely a larger list.

## Separate evidence and decision
Keep the original 26-product survey as discovery (D1). For each candidate that overlaps a P0 requirement, inspect its component boundaries, actual implementation/configuration, packages/dependencies, lifecycle, interface, license and operational constraints (D2); demonstrate the core path with a small reproducible experiment (D3); compare on the same target/workload (D4). D1/D2 are not measured performance; unknowns cannot be rated as absent. For proprietary code use available documentation, permitted black-box tests, and mark unavailable implementation evidence. Do not claim every commercial product is inspectable.
A candidate is not "researched" for an architecture decision until the reusable subsystem is identified, alternative routes evaluated, blockers and test evidence recorded, and an explicit Adopt / Adapt / Build / Buy / Defer ADR is reviewed. If access is blocked, mark blocked; record a conditional decision, not a fabricated test.

## First corrected dossier — piCore / piCorePlayer
- Historical piCore documentation (2020) reports 21.5 MB raw base image. The owner's historical ARMv6 README at http://tinycorelinux.net/7.x/armv6/releases/RPi/README timed out; its 36 MB figure has not been independently verified. Neither is contemporary ARM64 resident memory.
- piCore is a toolkit, not necessarily piCorePlayer. Boot RAM copy, read-only TCZ extensions and optional copy mode are distinct. A mounted extension on media does not imply all its contents are physically resident. Investigate onboot list, dependency closure, loop mounts versus copy2fs and actual persistent storage access.
- piCorePlayer documentation specifies optional Lyrion server, player, combined and controller modes. Its player-only model and database server shutdown requirements differ. Do not generalize player-only power-cut tolerance to A with a writable database/music disk.
- Persistence is selective: filetool.sh, /opt/.filetool.lst and mydata.tgz; /opt/bootlocal.sh for startup. Evaluate crash consistency, credential retention, persistence of favorites/history, recovery, update, and scope of writes. Do not replace atomic per-session state with an untested shutdown-only backup.
- 11.1.0 release notes: 6.12.67 kernel, Squeezelite 2.0.0-1542, default optional LMS install 9.1.0, ARM64 image for Pi4/5. Release notes specify first-connection SSH password setup, hostname discovery, boot-partition Wi-Fi provisioning. These are reusable *patterns*, not a claim of direct compatibility with our carrier.
- Owner rejects piCorePlayer UI and LMS experience; preserve mAOS HMI/Go control plane, μBrain, μAgent. LMS not a required dependency. Bare piCore + mAOS endpoint, bare piCore + headless MPD and Buildroot RAM-root are distinct alternatives. Stock pCP/Squeezelite+Lyrion is a control. No forced migration.
- Open: current piCore ARM64 binary/package inspection, actual CM4 second NIC driver/firmware and USB host, .tcz packaging of our binaries/ALSA dependencies, architecture/ABI, persistence/auth, upstream license and maintenance. Binary access and physical hardware tests remain blocked in current session. No performance or acoustic result.
Sources: https://docs.picoreplayer.org/components/picore/ ; https://docs.picoreplayer.org/components/picoreplayer/ ; https://docs.picoreplayer.org/releases/pcp1110/ ; https://docs.picoreplayer.org/information/picore_extensions/ ; https://docs.picoreplayer.org/tags/backup/ ; https://wiki.tinycorelinux.net/doku.php?id=wiki:persistence_for_dummies ; https://wiki.tinycorelinux.net/doku.php?id=wiki:bootlocal.sh_and_shutdown.sh .

## Prioritized depth backlog (not completed)
| Subsystem | Deep-dive references from original survey | Required output before decision |
|---|---|---|
| OS/rootfs/boot | piCore, Buildroot, GentooPlayer, AudioLinux | kernel/initramfs/modules, package closure, persistence model, boot/recovery, measured memory/storage; bare piCore spike |
| Playback | MPD, Squeezelite, native PCM, moOde | API/queue/state machine, ALSA negotiation, exact samples, XRUN, stop/pause/seek/gapless, resource tests |
| Transport | NAA, Diretta, Antipodes, native staged SSH | control/data boundary, buffering, failure semantics, latency, licensing; no invented proprietary details |
| Library/HMI | Roon, Innuos, Euphony, Navidrome, Melco, Volumio | workflows, metadata/index, API and UI evaluation; prototype representative library navigation |
| Resource policy | AudioLinux, Snakeoil, Process Lasso, Fidelizer, GentooPlayer | actual knobs, safety limits, topology, measurable policy effects, reversibility |
| Cache | Euphony, Aurender, Daphile | cache unit, lifetime, copies, RAM/SSD trade-offs, failure/eviction behavior; unknowns explicitly marked |
| Onboarding | pCP, moOde, Volumio | actual first boot, auth, setup, upgrade/rollback, discoverable LAN, recovery |
| Intelligence | CFLO, existing diagnostic systems, MCP | policy states, evidence model, measurable advantage against fixed presets, no LLM in PCM path |

Every dossier has: requirement; upstream version and precise links; component diagram; implementation evidence; reusable interfaces; dependency/license inventory; limits; experiment command + expected observable + actual evidence; alternatives; decision record and independent review. Rank candidates on relevance and feasibility, not a marketing feature count. Preserve the original landscape and roadmap; no credit toward 96/100 for a dossier alone.
