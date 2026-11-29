# Differentiation ADR candidate — CFLO intelligence, MCP, minimal kernel

2026-11-29 ICT. Owner direction: differentiate on three sibling ideas rather than cloning mature audio products. This is a strategy proposal on PR7, not implementation or novelty proof. Complete Gate 0 comparison before adopting components.

## 1. CFLO-derived closed-loop engineering
Reference: https://github.com/plantops/plantops-cp-filling-ctrl/tree/gt/field-io-test-20260918 (README: independent local output authority, field-evidence precedence, machine configuration, per-bag logging, feature packs; self-learning explicitly not yet implemented).
Transfer concepts, not cement code or an unverified learning algorithm. One local playback authority owns the DAC. UI, agent, diagnostics and recommendations are not additional output owners. Event-driven state and bounded configuration; record each session with versioned hardware/kernel/DAC/format context. Ground truth precedence: independent digital/analog measurements > target logs and actual ALSA negotiation > executable source and configuration > docs > subjective assumptions.
Lexicographic objectives: exact source samples/rate/channels; continuous playback; thermal/resource/security and recovery limits; minimize measured disturbance/energy. Do not optimize CPU proxy metrics as if they were acoustic quality. Unknown sensor data stays unknown.
Stages: observe (session baseline and deltas); explain (reason codes and confidence); advise (prequalified candidate); adapt between tracks (explicit opt-in, validation and rollback); learn from repeated controlled trials. No live tuning during listening by default; a fault can stop playback through the local controller. Separate music recommendation from audio resource policy.
State machine proposal: idle -> prepare -> verify -> ready -> play -> complete; explicit error/stopped states and local cancellation authority. Do not write a second playback engine before MPD/Squeezelite comparison and license review.

## 2. MCP-native diagnostics and engineering
PR5 already provides separately authenticated, opt-in read-only health/playback/search tools; exact-head host CI passed, not merged/target-qualified at snapshot. Extend only after review.
External agent on workstation (not B); no continuous agent telemetry. A may return cached session evidence, profile eligibility, capability inventory, benchmark records, fault explanation and signed/hashed version provenance. Expose typed schemas, bounded results, untrusted metadata, no secret/raw path/shell. No arbitrary sysctl or remote execution. Profile experiments require explicit user approval, allowlist, idle-only local policy validation, time budget, audit and rollback. Keep diagnostic reads and control authorization separate. Agent offline must not affect playback. Maintain deterministic behavior without any model. Agent-generated conclusions are not measurement. Treat model behavior as unverified and not guaranteed.
MCP is an integration standard, not evidence of market exclusivity. Measure time to diagnosis, evidence completeness and operator effort versus normal UI.

## 3. Ultra-minimal audio OS/kernel
Retain maintained upstream Linux and known board drivers; use Buildroot or an evaluated upstream minimal distro. No new general-purpose kernel and no LLM patching live kernel instructions. Kernel and root filesystem are distinct size metrics. Compare stock Linux, Buildroot defaults, piCorePlayer/Tiny Core and candidate pruned images; research RAM-root on B and x86 UEFI. Build reproducibly from a board-specific manifest and role capabilities. Keep USB audio/host controller, Ethernet, timers, scheduler, memory, thermal, storage/provisioning, security, recovery and actual runtime dependencies. Record removed options with tests and rationale. Do not assume smaller kernel or fewer processes means better sound. Never remove protections to win footprint numbers. Test target boot, USB/ALSA formats, memory pressure, link failures, recovery, and 72h playback. Include compressed kernel, rootfs/image size, memory resident, process count, wakeups, IRQ/CPU time, wall power, measured analog output and uncertainty. Compare one change at a time.
Use A CM4 / B Pi4 or Pi5 first; later x86 NUC as A/standalone, same role contracts. Hardware-aware core selection must respect actual topology and capability. No CPU purchase required solely for audio AI.

## Proposed architecture
Control plane: Go UI/API + library + policy + session evidence on A.
Data plane: adopted or native qualified player; deterministic local output authority; minimal Linux on B or standalone.
Agent plane: external MCP on demand, read-only by default.
Measurement plane: explicit diagnostic runs and external instrumentation when analog claims are made.

## Differentiation metrics (not claimed results)
- Exact verified sample handling and no observed XRUN in defined test.
- Comparative resource footprint and activity with confidence/uncertainty; report both A and B, not only endpoint.
- Repeatability and improvement of selected profiles vs stock and fixed preset under same hardware; no acoustic superiority without controlled measurement.
- Reduction in diagnosis time and number of manual adjustments on a defined fault corpus; compare agent and non-agent workflows.
- Local playback unaffected by loss of UI/agent/network after staging where supported; validate stop semantics separately.
- Independent review and regression evidence across supported platforms.

## Priority
P0: validated basic playback and recovery, integrate PR5/PR6 after exact-head review; compare mature engines, no reinvention without ADR.
P1: versioned session evidence and capability discovery, profile recommender in shadow mode; MCP evidence tools on external workstation.
P2: bounded adaptive experiments, A/B profile tests, minimal kernel manifests and RAM-root candidate, x86 qualification.
P3: optional music intelligence and approved experiment orchestration. No LLM in PCM path, no autonomous live kernel modification.
No score increase for writing this ADR candidate. Roadmap and competitive rubric remain release gates.