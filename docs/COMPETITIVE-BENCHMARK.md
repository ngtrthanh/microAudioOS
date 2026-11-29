# Competitive benchmark v0.1 — Research before build

Research snapshot 2026-11-29 ICT. Evidence is public product documentation, not hands-on measurements. Product editions, licenses and hardware support must be rechecked at selection time. No ranking of sound quality, no invented timing/CPU/RAM/noise figures. Native Gold Note DS-10 EVO network playback is an additional reference.

## Scope and evidence scoring

Three populations: complete music OS/player/server; optimizer or transport components; hardware-bound ecosystems. Never rank an optimizer as a full player. Rate applicable criteria 0–5: 0 demonstrated absent, 1 proof-of-concept, 2 implemented but incomplete, 3 reproducible normal use, 4 supported failure recovery and broad coverage, 5 independently repeatable qualification against the agreed workload. Unknown = U, not zero. Record evidence level D (official documentation), S (source inspection), H (executed host test), T (target test), M (instrumented measurement). D alone establishes a documented capability, not a maturity rating of 4 or 5. A competitor with unknown dimensions receives no aggregate quality score. Report score coverage and unknown weight. Never use subjective listening reports as measurement.

| Dimension | Weight |
|---|---:|
| PCM integrity/format handling | 20 |
| CPU/RAM/kernel policy | 15 |
| Server/endpoint architecture | 10 |
| Library/intelligence | 10 |
| UX/responsive | 10 |
| Transport controls/gapless | 10 |
| Streaming/interoperability | 10 |
| Deployment/recovery | 5 |
| Diagnostics/automation/agent | 5 |
| Security/maintenance | 5 |

Weighted points = sum(weight * rating / 5). The 96/100 target requires full evidence coverage and all P0 gates, not arithmetic alone. Re-evaluate after every accepted release, independently by ChatGPT and Claude.

## Source-grounded landscape and candidate adoption

| Product | Scope | Documented differentiator (not an acoustic result) | mAOS research task | Primary source |
|---|---|---|---|---|
| Euphony / Stylus | Audio OS | RAM-root, song/queue/album buffering, expert settings | RAM-root feasibility on B; album prefetch and profile rollback | [Stylus](https://euphony-audio.com/v4/stylus/), [expert](https://euphony-audio.com/hesk/knowledgebase.php?article=23), [RAM playback](https://euphony-audio.com/hesk/knowledgebase.php/knowledgebase.php?article=18) |
| GentooPlayer | Audio OS | Gentoo customization, RAM system and RAM disk | compare kernel configs, image and update complexity | [official](https://gentooplayers.com/) |
| AudioLinux | Audio OS | realtime kernels, CPU/IRQ isolation tooling and ramroot references | isolate only after scheduling, IRQ and thermal measurements; compare stock kernel | [official](https://www.audio-linux.com/), [release notes](https://www.audio-linux.com/html/release.html) |
| Snakeoil OS | Audio OS | cpusets, RAM disk and selectable audio parameters | capability detection and safe experiment UI | [advanced guide](https://kb.snakeoil-os.net/books/1-advanced-guide/page/tweaks-to-do-music-your-way) |
| Volumio | Audio OS | local formats, web UI, premium TIDAL/Qobuz Connect and multiroom | onboarding, streaming authorization, renderer interoperability; inspect RAM mode availability by edition | [features](https://volumio.com/experience/), [free vs premium](https://help.volumio.com/en/articles/205-volumio-free-vs-premium) |
| Daphile | Audio OS | RAM playback, Squeezebox/Squeezelite and storage integrations | reuse-vs-build comparison of Lyrion/Squeezelite | [official](https://www.daphile.com/index.html) |
| JPLAY FEMTO | Network player/server | UPnP renderer/server and ASIO ecosystem | compare endpoint lifecycle and control protocol | [manual](https://jplay.eu/manual/) |
| AudiophileOptimizer | Windows optimizer | Windows Server Core and role-based optimization | bounded profile and recovery design, not Windows setting port | [official](https://www.highend-audiopc.com/audiophile-optimizer), [changelog](https://www.highend-audiopc.com/changelog) |
| Fidelizer Pro | Windows optimizer | configurable audio profiles | experiment design, reversible changes | [guide](https://fidelizer-audio.com/user-guide/) |
| Process Lasso | General Windows optimizer | persistent affinity/CPU sets, rules and Watchdog | policy engine, allowed-core selection, revert on threshold | [rules](https://dl.bitsum.com/apps/process-lasso/docs/rules/), [affinity](https://bitsum.com/apps/process-lasso/docs/rules/cpu-affinities/) |
| Innuos Sense | Hardware ecosystem | server/streamer modes, library, streaming and maintenance | user-centered system modes, import, metadata | [modes](https://innuos.com/kb/system-modes-explained/), [settings](https://innuos.com/kb/settings-overview/) |
| Taiko XDMS | Hardware ecosystem | proprietary server/player/controller | architecture comparison only; implementation and measurable benefits unknown | [manufacturer support](https://support.taikoaudio.com/knowledge/article/190) |
| Antipodes AMS | Hardware ecosystem | selectable server/player apps, Squeeze/MPD integration | compatible engine presets, capability matrix | [AMS release](https://antipodes.support/t/antipodes-audio-amsv5-release-information/1967), [legacy](https://antipodes.audio/legacy) |
| Aurender Conductor | Hardware ecosystem | SSD caching and queue-based playback | compare RAM vs SSD cache under resource budgets | [A20](https://aurender.com/home/a20/), [cache support](https://ask.aurender.com/hc/en-us/articles/360026675294-What-does-the-HDD-light-on-my-Aurender-screen-indicate) |
| LUMIN | Hardware ecosystem | Roon Ready, UPnP and network library support | renderer discovery and interoperability | [Roon Ready](https://www.luminmusic.com/manual/roon-ready.html), [support](https://www.luminmusic.com/support.html) |
| Melco / DELA | Hardware ecosystem | SongKong + MinimServer intelligent browsing | tag-based navigation, classical/jazz metadata | [MinimServer integration](https://minimserver.com/melco/) |
| Silent Angel VitOS | Hardware ecosystem | Roon, Spotify, DLNA add-on packages | optional service profiles, provisioning | [apps](https://silentangel.com/app/) |
| RuneAudio | Audio OS | switchable kernel profiles and settings backup/restore | reversible policy and baseline | [settings](https://www.runeaudio.com/documentation/runeui/settings/) |
| Roon | Music server | discovery through rich metadata and visible signal path | music graph, exact provenance and source/output distinction | [Discover](https://help.roonlabs.com/portal/en/kb/articles/discover), [signal path](https://help.roonlabs.com/portal/en/kb/articles/signal-path) |
| Audirvana | Player | exclusive playback, audio scan, local library | exact path, optional analysis off playback node | [audio features](https://audirvana.com/advanced-audio-features/), [bit perfect](https://help.audirvana.com/en/support/solutions/articles/202000051094-is-audirv%C4%81na-bit-perfect-) |
| HQPlayer + NAA | Player/transport | separate lightweight network endpoint and optional DSP | benchmark endpoint lifecycle; no mandatory DSP | [embedded](https://signalyst.com/hqplayer-embedded/) |
| Diretta | Transport | Host/Target network architecture | protocol behavior and licensing; not interchangeable with SSH staging | [official](https://www.diretta.link/) |
| piCorePlayer + Lyrion + Squeezelite | Free baseline | small RAM-resident Linux; combined or split server/player | P0 compare complete free ARM solution before new transport development | [piCorePlayer](https://docs.picoreplayer.org/components/picoreplayer/), [LMS](https://docs.picoreplayer.org/components/lms/) |
| MPD + myMPD / myMPDos | FOSS baseline | player protocol and lightweight responsive client; smart playlists | P0 playback lifecycle, gapless, NAS, library and control spike; audit GPL obligations | [MPD](https://github.com/MusicPlayerDaemon/MPD), [myMPD](https://github.com/jcorporation/myMPD), [myMPDos](https://github.com/jcorporation/myMPDos) |
| moOde | FOSS baseline | Raspberry Pi audio streamer and multiroom | P0 real hardware baseline, DAC setup and recovery | [setup](https://github.com/moode-player/docs/blob/main/setup_guide.md) |
| Navidrome | FOSS server | Go-based tagged library and OpenSubsonic ecosystem | compare metadata/index architecture; GPLv3 review before code reuse | [overview](https://navidrome.org/docs/overview/), [license/product](https://www.navidrome.org/) |

## First quantified feature evidence check (not maturity or acoustic scoring)

Five specific features: R = OS root can run from RAM; C = playback-content RAM/SSD caching explicitly documented (not ordinary ALSA buffer); E = split host/player endpoint explicitly documented; P = selectable CPU/kernel/audio-system optimization profile explicitly documented; L = library discovery via rich tags/metadata explicitly documented. 1 = documented, ? = not established by sources in this initial scan, 0 = absent in inspected mAOS revision. Sum is lower-bound confirmed feature count, not a performance ranking. Leave uncertain entries unknown. Different product roles are not comparable by this count.

| Reference | R | C | E | P | L | Confirmed/5 |
|---|---|---|---|---|---|---|
| Euphony | 1 | 1 | ? | 1 | ? | >=3 |
| GentooPlayer | 1 | 1 | ? | ? | ? | >=2 |
| AudioLinux | 1 | ? | 1 | 1 | ? | >=3 |
| Snakeoil | ? | 1 | ? | 1 | ? | >=2 |
| Volumio | ? | ? | ? | ? | ? | 0 confirmed in this subset |
| Daphile | ? | 1 | ? | ? | ? | >=1 |
| piCorePlayer + LMS | 1 | ? | 1 | ? | ? | >=2 |
| Aurender | ? | 1 | ? | ? | ? | >=1 |
| Melco / DELA | ? | ? | ? | ? | 1 | >=1 |
| Roon | ? | ? | ? | ? | 1 | >=1 |
| HQPlayer/NAA | ? | ? | 1 | ? | ? | >=1 |
| mAOS main c199f44 | 0 | 1 | 1 | 0 | 0 | 2 (source) |
| mAOS PR5 d019613 | 0 | 1 | 1 | 1 | 0 | 3 (source/host policy) |

Do not mistake this count for a ten-dimension score: e.g. Roon's low documented count says nothing about the richness of the full product. Complete vendor-specific acceptance sheets in the next research round. An optional feature is not automatically desirable.

## mAOS host maturity baseline (provisional engineering estimate, not released version)

PR5 at d019613, tested merge ref 455bc5f in CI 46204592163: Go vet/race, native ALSA host compile, PCM 27 cases, mutation 50k, 3 profile policy tests, mock transport/network and MCP SDK tests passed. PR6 provisioning is separate; don't count it as integrated. Full image, target boot, actual ALSA negotiation, output capture, OOM and analog results remain unverified.

| Criterion | Proposed 0–5 | Weight | Reason |
|---|---:|---:|---|
| PCM | 3 | 20 | native compile and parser tests; DAC not measured |
| CPU/RAM/kernel | 2 | 15 | RAM limits and profiles; no target validation |
| split architecture | 3 | 10 | mock transfer and network; no physical deployment |
| library | 2 | 10 | tags, import, favorites/history; no large index/discovery |
| UX | 2 | 10 | UI implemented; latest real browser coverage incomplete |
| controls | 1 | 10 | queue; no real stop/pause/seek/gapless |
| streaming | 1 | 10 | local WAV/FLAC; no native UPnP or providers |
| deployment | 1 | 5 | no verified complete image |
| diagnostics/agent | 3 | 5 | SDK and API tests; no live device metrics |
| security | 2 | 5 | auth/isolation tests; prototype root and plaintext HTTP |
| total | | 100 | 42/100 |

This conservative rubric intentionally resets earlier subjective scores; not comparable to the prior 6.4/10 engineering opinion. It cannot award target-level points on host evidence alone. Reviewer may adjust ratings only with logged evidence and rationale.

## Next work, in order
1. Gate 0 spikes: MPD/myMPD, piCorePlayer/Lyrion/Squeezelite and moOde. Compare existing code with upstream on same hardware/workload. License/security/resource assessment precedes adoption. Do not rewrite transport/control/library features already solved by a suitable component without an ADR.
2. Provisioning, verified images and simple stop/pause/seek. Compare gapless and queue semantics before custom engine work.
3. Native DS-10 EVO UPnP and local direct reference; evaluate OpenSubsonic, UPnP/OpenHome, music metadata, streaming only through authorized APIs.
4. CPU/IRQ/cache policy study: Balanced default, no global tuning until target capability and rollback tests.
5. Benchmark common tracks (16/44.1, 24/96, 24/192, 32/384 where supported), fixed DAC settings, short/long tracks, same board and conditions where possible. Record hashes, exact formats, time-to-first-audio, actual XRUN, idle/play RAM/CPU/wakeups/IRQ/temperature, power and fault recovery. For analog compare noise floor/THD+N, level-matched controlled listening. Hardware-bound competitors must be evaluated on their own hardware and confounding differences reported; no claim that software caused the result.
6. ChatGPT: benchmark/library/UI/agent. Claude: target build, provisioning, transport/control review. Both record ADRs and independent evidence. No direct Claude communication assumed; PR discussion is the handoff.

## Gate 0 — Research Before Build (ITW)
Origin: owner feedback 2026-11-29. Before new core/module, document problem, acceptance, 3+ alternatives including free/open source when available, license/maintenance/security and actual integration/operations cost. Choose Adopt, Adapt, Build, Buy or Defer. A short proof-of-concept is allowed before the decision; production feature coding requires an ADR or an explicitly justified exception. Reopen at major architectural decisions or when a defect points to a mature upstream solution. Reuse is not mandatory; evidence-based decisions are. See engineering lessons.
