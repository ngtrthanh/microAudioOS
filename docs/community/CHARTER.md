# Community Engineering charter — modular Hi-Fi research

**North star:** build an open, evidence-driven ecosystem of reusable Hi-Fi building blocks that listeners can choose and assemble for their own equipment, room, preferences and budget. The primary contributor benefit is a personally useful, portable system blueprint and shared verified knowledge, not a token reward, financial perk, product license or guaranteed acoustic improvement.

The previous standalone audio OS release remains withdrawn. This is an invitation to research, experiment and contribute small components; neither a new firmware release nor a commitment to ship an audio OS.

## Purpose and scope
Read [μAOS — The Freedom to Create](VISION.md) as the product/research north star: Quality, Satisfaction, Value and Freedom from music sources through room, listener, satisfaction and investment effectiveness. The existing builder covers a draft digital chain only. Reuse established solutions, respect provider access and licenses, and require evidence before claims. AI-assisted creation does not remove engineering responsibilities.

## KISS + LEAN — No Quality Sacrifice
One public entry, two paths (build or contribute), one task, one prompt, one report. Use progressive disclosure: advanced configuration and research details remain accessible but are not prerequisites to join. Use existing tools and GitHub issue/PR workflow; no new scheduler, database, login or orchestration unless a measured bottleneck justifies it. Eliminate duplicated process, not interface contracts, evidence, security, licensing, human approval or acceptance criteria. Never claim qualification without the required evidence. Track owner/maintainer review effort and keep tasks bounded. A contributor can start from the public task selector; the registry and full prompt are authoritative for agents.

## Volunteer Agent Engineering (VAE)
Inspired by volunteer computing (BOINC, SETI@home, Folding@home), distributed AI inference (AI Horde) and open-source component maintenance. We start with human-mediated work units, not a distributed remote-execution service. Contributors donate their own time, authorized AI usage, local computing, hardware access or expertise. No pooled API keys, subscription accounts, cryptocurrency, monetary solicitation or remote execution on participant devices. Comply with model provider and software terms. Contributors may stop any time.

WBS has 12 independent component groups (W01 research, W02 hardware, W03 OS, W04 playback, W05 transport, W06 library, W07 DSP, W08 measurement, W09 psychoacoustics, W10 adaptive policy, W11 HMI, W12 integration). Initial proposals are in [work-units.json](../../community/work-units.json). Discuss claims at [Issue #23](https://github.com/ngtrthanh/microAudioOS/issues/23). Each contribution must have a human reviewer, exact scope and acceptance criteria. Multiple agents may independently reproduce an experiment, not overwrite each other's branches.

## LEGO contract
Each future qualified component should have a version, interface, input/output capabilities, dependencies, license and redistribution scope, configuration schema, test evidence, unsupported conditions, and rollback/recovery contract. The catalog distinguishes candidate, documented, reproducible, hardware-qualified and retired; no automatic qualification by composition. A compatible individual block does not establish end-to-end compatibility. Test the assembled chain on the actual equipment.

The website builder is a **local planning prototype**, not installer or device controller. It exports a draft blueprint with dependencies, gaps and required verification; no profile is certified. Reuse working OS/player/library before writing new ones. Pure Fidelity keeps DSP off; Reference Adaptive and Personal Adaptive are explicit opt-in research modes. Distinguish measured fidelity, audibility and preference. Do not collect identifying listening/hearing information.

## Review lifecycle
Propose → maintainer acknowledges scope → isolated execution → human-reviewed PR/report → independent reproduction/review → accept evidence or return findings → qualify component only after applicable tests. Failed/blocked experiments are valuable evidence but not passed acceptance. Integration, release and production rights remain with maintainers. Do not silently alter the withdrawn release.

## Evidence and contribution ledger
GitHub issue/PR history is the initial ledger; no fabricated counters or financial claims. Record accepted artifacts, verified tests, reproducible findings and optional self-reported resources; distinguish requested from used tokens, actual hardware tests from mock tests. No public personal contact or hearing data. Do not add central scheduler, D1 intake, API key storage or compute execution until privacy, consent, abuse and isolation are designed and approved.

## References
- https://boinc.berkeley.edu/ — volunteer computing
- https://foldingathome.org/ — distributed scientific work
- https://aihorde.net/ — distributed AI inference
- [License and reuse review](../LICENSE-REUSE-REVIEW.md)
- [Research retrospective](../RESEARCH-RETROSPECTIVE.md)
- [Standard prompt](WORK-UNIT-PROMPT.md)
