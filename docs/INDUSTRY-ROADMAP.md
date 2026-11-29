# Industry maturity and multi-platform roadmap — μ Audio OS
2026-11-29 ICT. Planning document, not a hardware support declaration. Companion: COMPETITIVE-BENCHMARK.md (26 products/components and evidence rubric). All targets are proposed; no acoustic or performance measurements are implied.

## Baseline
Main c199f44; PR5 d019613 has host CI success (46204592163, tested merge 455bc5f): Go/race, native ALSA compile, 27 PCM, 50k mutations, profile policy, mocked transport/network, MCP SDK. PR6 fc7aa96 separately passed CI 46205649806; provisioning is not yet integrated. No complete image or target qualification established in this review. 42/100 is the provisional PR5 engineering maturity under the stricter weighted rubric, not the previous subjective 6.4/10. Competitor documentation establishes capabilities, not independent maturity or acoustic ratings; unknowns are not zero. Do not report overall competitor scores without comparable evidence.

## Product strategy: one core, multiple roles
- Core: library, control API, queue, profile policy, capability inventory, evidence store, UI. Keep Go and an external workstation MCP bridge; no LLM or database on endpoint.
- Engine adapter: current strict native PCM for reference; compare existing MPD and Squeezelite/Lyrion before extending custom stop/pause/seek/gapless. Evaluate licensing and exact output behavior. Only adopt after a representative workload spike and ADR.
- Roles selected independently of board: server (A), endpoint (B), standalone (A plus local player). Maintain current CM4 A dual-LAN → Pi4/Pi5 B → Gold Note DS-10 EVO as initial configuration; native DAC network playback is control.
- Platform layer: arch, boot, kernel/firmware, network capability, storage, device discovery, update and rollback. Separate role from architecture/board; a single-NIC PC can use shared LAN, dedicated point-to-point requires two NICs on server and explicit selection. Do not assume interface names or that highest CPU number identifies efficiency/core topology.
- UEFI x86-64 baseline on QEMU/OVMF then existing Intel NUC or generic PC. Prototype app on stock maintained Linux first; compare Buildroot appliance vs other minimal distributions and use upstream x86 EFI image recipe before adding a bespoke installer. No unattended internal-disk overwrite; boot external spare media. Persistent state separate, verified read-only or RAM-root endpoint experiments.
- Use kernel capability detection (ALSA formats, allowed CPUs, topology/SMT, cpufreq driver/governors, IRQs, memory limits, mounts and network) rather than CPU brand-specific guesses. Pinned profile is process-only; Intel/AMD hybrid topology and ARM big.LITTLE require explicit measured policies. Never disable thermal or security controls. No BIOS tuning without recovery.

## Candidate hardware matrix (none newly qualified)
| Priority | Platform | Role | Planning configuration (not a requirement) | Purpose / risk |
|---|---|---|---|---|
| P0 | Existing CM4 dual-LAN Waveshare carrier + Pi4/Pi5 | A + B, A direct optional | Existing RAM; detect automatically | First release; qualify USB host, Ethernet, RAM, DAC |
| P1 | Existing Intel NUC 8–13 or generic x86-64 PC | A/standalone | 8–16 GiB, spare SSD | Cheapest available x86 baseline; exact model firmware/UEFI support check |
| P1 | Intel N150/N250, NUC 14 Essential or fanless mini PC | A/standalone, B experiment | 8–16 GiB, NVMe | Low-power candidate; processor base power not wall draw. N150/N250 4 cores; N355 8 cores and 15 W base power |
| P2 | CM5 or Pi5 | A/standalone or B | 4–8 GiB candidate | ARM upgrade; carrier compatibility/thermal/USB/network validation |
| P2 | Radxa ROCK 5B/5B+ RK3588 | A/standalone | 8–16 GiB candidate | Heterogeneous ARM topology and NVMe; board BSP/kernel risk |
| P2 | ASUS NUC 16 Pro Core Ultra Series 3 (Panther Lake) | A Pro | 16–32 GiB or supported SKU | Announced March 9 2026; dual 2.5GbE and dual M.2 per ASUS; hybrid scheduling, newer NIC/USB/kernel support; active cooling |
| P2 | ASUS ExpertCenter PN55 Ryzen AI 400 | A Pro | 16–32 GiB | Announced March 18 2026; AMD x86/pstate validation; check exact SKU network/storage |
| P3 | Ryzen AI Max / AI Halo class | External analysis or A research | Per workload | Only if optional local models or heavy analysis justify cost and thermal footprint; never required for PCM playback |

Specs sources (public manufacturer information, not mAOS tests):
- CM5 https://www.raspberrypi.com/products/compute-module-5/ and https://www.raspberrypi.com/documentation/computers/compute-module.html
- Pi5 https://www.raspberrypi.com/products/raspberry-pi-5/
- Intel N series https://www.intel.com/content/www/us/en/support/articles/000100305/processors.html ; N355 https://www.intel.com/content/www/us/en/products/sku/241639/intel-core-3-processor-n355-6m-cache-up-to-3-90-ghz/specifications.html
- NUC14 fanless https://www.asus.com/displays-desktops/nucs/nuc-mini-pcs/asus-nuc-14-essential-fanless/techspec/
- NUC16 https://press.asus.com/news/press-releases/nuc-16-pro-mini-pc-copilot-plus-ai/ ; https://www.asus.com/vn/displays-desktops/nucs/nuc-mini-pcs/asus-nuc-16-pro/
- AMD https://ir.amd.com/news-events/press-releases/detail/1281/amd-gives-consumers-and-businesses-more-ai-pc-options-with-expanded-ryzen-ai-400-series-portfolio ; PN55 https://press.asus.com/news/press-releases/expertcenter-pn55-mini-pc-ryzen-ai-copilot-plus/
- RK3588 https://docs.radxa.com/en/rock5/rock5b/getting-started/introduction
- Linux CPU isolation https://docs.kernel.org/admin-guide/cpu-isolation.html ; AMD pstate https://docs.kernel.org/next/admin-guide/pm/amd-pstate.html
- Buildroot EFI upstream https://github.com/buildroot/buildroot/blob/master/boot/grub2/readme.txt ; ROCK reference https://help.roonlabs.com/portal/en/kb/articles/rock-install-guide

## Roadmap (conditional engineering estimates, not commitments)
| Phase | Time from start | Score target range | Exit evidence |
|---|---|---|---|
| 0. Gate 0 / reuse | 2–5 working days | 42–50 | MPD/myMPD, pCP/Lyrion and moOde comparison, ADR and license review, branch integration CI; no credit for documents alone |
| 1. ARM release candidate | 1–2 weeks | 55–65 | verified image hashes, boot/pair/mount/import, direct and dual playback, exact sample formats, fault handling, tested stop; browser E2E |
| 2. Everyday player | 2–6 weeks | 70–80 | pause/seek/gapless; persistent library/queue, album art, NAS, UPnP baseline, updates/recovery and secure provisioning; x86 app on QEMU/stock Linux |
| 3. Multi-platform audio OS | 6–12 weeks | 82–90 | UEFI image QEMU/OVMF and actual NUC/N150; generic roles, ARM/x86 compatibility matrix, repeatable PCM capture, 72h soak, license/SBOM, update/rollback |
| 4. Audio intelligence + product maturity | 3–6 months | 90–96 | measured profiles/album cache/RAM-root where beneficial; metadata discovery; authorized integrations; UX/accessibility, real device coverage, independent verification and 96/100 gate |

Times are overlapping planning windows for a small engineering team with hardware access; do not promise autonomous development or release by date. Do not increase score without matching evidence. v1.0 release scope should name supported boards, not every experimental target; a commercial product requires additional security/support/license and reliability gates.

## Industry benchmark execution
Run on same supported hardware, source and DAC where feasible: stock OS ALSA, MPD/myMPD, piCorePlayer, moOde, mAOS; commercial Euphony/Volumio/Roon/Daphile when licensed and supported. Native DS-10 EVO network is a system reference, not a same-interface controlled experiment. Hardware-bundled systems comparison is feature documentation unless equipment available.
- Corpus: short and long stereo PCM 16/44.1, 24/96, 24/192, 32/384 if supported; nonzero signed values; gapless same-format transition and mixed-format changes. DSD separate, no conversion unless declared.
- Runtime: boot-to-ready, P50/P95 first audio and control latency, pause/seek/stop correctness, queue/album sequencing, 10k/100k library scan/query, import throughput, RSS/PSS, CPU time/wakeup, IRQ and thermal/throttle, actual wall power.
- Integrity: input hash and independent digital capture of samples where possible, actual negotiated ALSA parameters, zero reported XRUN as target; note test duration; no analog conclusion from hashes.
- Faults: lost link, DAC disconnect, wrong rate, low memory, corrupt file, power loss, state recovery, update rollback, stale session, no orphan after stop.
- Analog: same DAC/gain/filter/bandwidth/measurement conditions, noise floor/THD+N and jitter sidebands where instrument supports them; controlled listening optional. Report measurement uncertainty and hardware/route confounds. No claims from CPU TDP, frequency, or number of processes.
- Proposed acceptance: 100% verified samples where capture feasible, 72h no observed XRUN under defined workload, 100 stop/seek/reconnect repetitions with no unresolved orphan, no unsupported conversion, all supported boards boot with tested recovery. Record not-run rather than pass where physical devices absent. Test both low RAM and long tracks. Targets subject to agreed method and independent review.

## Ownership / next PR
Claude: existing PR6 provisioning and image/target validation, cancellation/transport review. ChatGPT: benchmark, engine alternatives, generic role design, x86 QEMU test plan, library/UI/MCP. Coordinate via GitHub; no assumption of live direct agent channel. Separate branch for implementation; docs-only PR7 does not trigger image build. Integrate PR5/6 with exact-head CI and review; avoid cancelling builds for unrelated changes. First new-platform implementation after Gate 0 and initial ARM release readiness; QEMU work can occur in parallel if it does not consume build resources needed for current images.
