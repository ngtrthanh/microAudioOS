# Subsystem Dossier 07 — Closed-Loop Audio Intelligence (`μBrain`), Diagnostics & MCP (`μAgent`)

- **Subsystem:** Evidence-Driven Profile Selection (CFLO Transfer), Provenance Telemetry, Offline Audio Forensics & Workstation MCP Bridge
- **Evidence Depth:** `D2` (Source inspection of `docs/INTELLIGENCE.md`, `docs/DIFFERENTIATION.md`, `ui/agent.go`, `agent/server.py`, CFLO principles, Roon Signal Path, Audirvana Audio Scan, CamillaDSP telemetry, Process Lasso Watchdog); `D4` (`BLOCKED: physical sensor/loopback/APx ground-truth data`)
- **Primary References Inspected (Pinned):**
  - mAOS `docs/INTELLIGENCE.md`, `docs/DIFFERENTIATION.md` (`acc7984`), `ui/agent.go`, `agent/server.py` (`a611f38`)
  - Sibling CFLO architecture reference (`plantops-cp-filling-ctrl`: single local output authority, field-evidence hierarchy, versioned run records, bounded offline adaptation)
  - Roon `Signal Path` (`help.roonlabs.com`), Audirvana `Audio Scan` (`audirvana.com`), Process Lasso `Watchdog` (`bitsum.com`), Model Context Protocol Python SDK (`2.3.0`)

---

## 1. Component Boundaries & Evidence Hierarchy

```mermaid
flowchart TD
  subgraph Endpoint_B["Box B / Local Output Authority (Deterministic, Zero LLM, Zero Polling During Music)"]
    ENGINE["Persistent Audio Engine"] --> COUNTERS["Post-Track Atomic Session Summary (hw_params, frames_written, xrun_count, max_temp_mC, irq_delta)"]
  end

  subgraph Server_A["Box A Control & CFLO Ledger (Go + SQLite)"]
    COUNTERS --> LEDGER["Versioned Session & Trial Ledger (board, kernel, DAC VID:PID, rate, profile, outcome)"]
    SCAN["Offline Audio Forensics (Optional: True Bit-Depth / Clipping / MD5 Check on A)"] --> LEDGER
    LEDGER --> POLICY["Bounded Between-Track Policy Evaluator (Observe -> Advise -> Opt-In Randomized A/B)"]
  end

  subgraph Workstation["External Trusted Workstation (On-Demand Only)"]
    LEDGER -- "Read-Only HTTP /api/agent/* (Separate Token)" --> MCP["μAgent MCP Bridge (stdio)"]
  end
```

---

## 2. Challenging Hidden Assumptions in `docs/INTELLIGENCE.md` & Industry Comparators

### Challenge 1: The "Proxy Metric Fallacy" on Asynchronous USB DACs
- **Industry Trap:** Audiophile optimizers (AudioLinux marketing, Fidelizer, AudiophileOptimizer, VitOS) routinely imply that reducing `context_switches/sec` or `interrupts/sec` on the host computer monotonically improves DAC analog sound quality.
- **Physical Reality (`docs/DAC-DS10-EVO.md` line 17):** In Asynchronous USB Audio Class 2.0, the **AK4493 master crystal oscillator inside the Gold Note DS-10 EVO clocks D/A conversion**, pulling packet counts via USB feedback. Host CPU scheduling jitter *cannot* alter sample clock timing unless:
  1. An **XRUN / dropped URB** corrupts sample continuity (Objective #1/#2 failure), OR
  2. Host VRM/ground-plane current modulation (`dI/dt` in the 20 Hz–100 kHz audio band) couples common-mode electrical noise across the USB cable shield/VBUS into a poorly isolated DAC analog stage (Objective #4).
- **Consequence for `μBrain`:** Notice how **Diretta** *increases* network interrupts/packets per second intentionally to push `dI/dt` above the audio band, whereas **RAM-staging** drives network packets to `0` during a track! Because two credible engineering theories predict **opposite** optimal wakeup/packet patterns, **`μBrain` MUST NEVER optimize `min(interrupts)` or `min(context_switches)` as a surrogate for sound quality!** Proxy counters are *explanatory covariates*, never the reward function!

### Challenge 2: What `μBrain` *Can* Uniquely & Verifiably Do Better Than Any Surveyed Competitor
Comparing against all 26 benchmark products reveals **four high-value, 100% honest capabilities** where mAOS (`μBrain` + `μAgent`) genuinely differentiates without snake oil:

| Capability | Closest Competitor Precedent | How mAOS `μBrain` + `μAgent` Advances the State of the Art |
|---|---|---|
| **1. Hardware-Verified Bit-Perfect Contract (`stream0` + `hw_params` + FLAC `MD5`)** | **Roon Signal Path** (shows software intent, does not read back Linux `/proc/asound/.../stream0` USB altset feedback mode or verify lossless container widening) | Cross-checks FLAC `STREAMINFO` MD5 + exact `hw_params` + kernel USB `stream0` altset/feedback descriptor; flags any clamped buffer (`AGY-F04`) or unsupported narrowing *before* claiming strict bit-perfect status. |
| **2. Offline Source Forensics on Box A (Idle Only)** | **Audirvana `Audio Scan`** (checks fake upsampled hi-res files) | On Box A while idle, inspect tracks for **wasted zero LSBs** (e.g., fake "24-bit" files that only have 16 active bits!), **intersample/0 dBFS clipping runs**, and **FLAC MD5 corruption**—giving audiophiles objective proof of recording provenance without touching playback! |
| **3. Randomized, Blinded A/B Profile Trials (`μ Audio Lab` Integration)** | **None of the 26 products!** (Snakeoil, Euphony, GentooPlayer, Fidelizer expose raw knobs with 100% sighted placebo bias!) | `μBrain` can run a **double-blind randomized profile sequence** (`Trial 1..20`: hidden randomized assignment of `Balanced` vs `Isolated Core` vs `Album-RAM`, switching only between tracks with identical transition delay!) so listeners or external analyzers (`REW` / `APx` / `Cosmos ADC`) test whether a profile difference is real ($p < 0.05$ binomial ABX) or placebo! |
| **4. MCP-Native Fault & Experiment Co-Pilot (`μAgent`)** | **None of the 26 products!** | External workstation agent queries structured `/api/agent/health`, `/api/agent/sessions`, `/api/agent/dac_capabilities`, and `/api/agent/abx_summary` to diagnose XRUNs, USB `dwc2` hub contention, thermal throttling, or library tag anomalies in seconds. |

---

## 3. Source Audit of Current mAOS MCP Implementation (`ui/agent.go` & `agent/server.py`)

- **Strengths Verified (`D2`):**
  - Strictly separated `maos-agent` 64-hex-char credential (`mode 0600`), incapable of calling UI admin endpoints.
  - Hard response cap (`512 KiB`), no HTTP redirects (`NoRedirect`), explicit `metadata_is_untrusted: true` prompt-injection warning, zero shell/path exposure, zero daemon on Box B.
- **Gaps Identified for P1 (`D2`):**
  1. `ui/agent.go` only exposes transient in-memory `a.state` (`completed_this_boot`); once SQLite session logging (`ADR-AGY-006`) is added, adding read-only `/api/agent/sessions` (last $N$ track outcomes, XRUN counts, peak temperatures, negotiated vs requested buffer) makes CFLO root-cause diagnosis possible across reboots.
  2. Plaintext HTTP Basic over LAN (`http://BOX_A_IP:8080`) exposes `agent-token` to passive Wi-Fi/LAN sniffing; adding auto-generated self-signed TLS with SPKI SHA-256 pinning (`MAOS_TLS_PIN_SHA256`) in `agent/server.py` (~25 LoC Python + Go `tls.Cert`) encrypts workstation-to-Box-A agent traffic with zero CA hassle!

---

## 4. Dependencies & Licensing

- Box A CFLO ledger & ABX controller: Pure Go stdlib + `modernc.org/sqlite` (`BSD-3-Clause`, `MIT-0`).
- Workstation MCP server: Python `3.11+` + official `mcp` SDK (`MIT` license). Zero target OS dependencies.

---

## 5. ADR-AGY-007 — CFLO Closed-Loop Intelligence & MCP Architecture

- **Decision Recommendation:** **ADOPT the 4-Pillar Honest Intelligence Scope** and **STRICTLY PROHIBIT Proxy-Metric Sound-Quality Scoring**:
  1. **Lexicographic Hard Gates Only for Automatic Action:** `μBrain` may automatically reject/rollback a profile *only* on objective invariants: (a) sample/format integrity violation, (b) `xrun_count > 0`, (c) hardware-spec thermal limit / kernel `throttled != 0`, or (d) staging timeout / low RAM margin.
  2. **Blinded Between-Track A/B Engine:** Build a deterministic **Blinded Profile Trial (`ABX`) mode** on Box A (equalizing inter-track switch time across profiles so timing cues don't leak the active profile!) as mAOS's killer scientific differentiator for `μ Audio Lab`.
  3. **Offline Provenance Scanner on Box A (Idle Only):** Verify FLAC `STREAMINFO` MD5, actual non-zero bit depth (`16-in-24` detection), and clipping sample counts when idle.
  4. **Extend Read-Only MCP (`μAgent`) with Session Ledger + Self-Signed TLS SPKI Pinning:** Keep `μAgent` strictly off Box B and read-only by default; add `/api/agent/sessions` and `/api/agent/capabilities` once target hardware `stream0` + `/proc/interrupts` snapshots are wired.
- **Counterargument:** "Users expect AI to automatically 'tune for best sound' out of the box." *Rebuttal:* Claiming an algorithm optimizes subjective sound quality from CPU wakeup counters without an analog/listening ground-truth sensor would violate `docs/INTELLIGENCE.md` line 4 and collapse mAOS's scientific credibility into the exact audiophile pseudoscience mAOS was built to transcend. Blinded A/B + verified hardware bit-perfection + instant MCP diagnostics is genuinely novel, defensible, and honest.
- **Next Validation Gate:** Schema + host unit tests for versioned session records, blinded A/B Equal-Delay switcher, and TLS-pinned MCP read tools after P0 hardware playback is qualified.
