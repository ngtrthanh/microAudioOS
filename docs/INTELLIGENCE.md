# Adaptive Audio Intelligence (AAI)
Status: design specification, not implemented or hardware validated.
## Objective and invariants
Lexicographic: (1) exact source PCM samples and intended DAC rate/format, (2) zero XRUN/dropout, (3) thermal and operational stability, (4) minimize measured electrical noise, energy and background activity. Never trade a higher objective for a lower one. No resampling, digital gain, EQ, dithering, clock or firmware modification without explicit user mode change. An input file checksum alone does not certify output PCM.
## Placement
Box A (Pi 4/5): policy, history, baseline comparisons, scoring, experiments. Box B (CM4): deterministic state machine, ALSA, RAM buffer, health events, local counters. No LLM, database, polling daemon or autonomous kernel patching on B. Collect snapshots before/after tracks; diagnostics during playback only in explicitly marked test runs.
## State machine
IDLE -> STAGING -> VERIFYING -> READY -> PLAYING -> COMPLETED -> IDLE.
Any state -> ERROR on integrity, hardware or playback failure. A failed staging never starts playback. On XRUN or DAC disconnect stop or mute using a verified mechanism, mark trial failed; no silent format conversion. v0.1 uses aplay and does not yet implement complete event capture or exact ALSA negotiation.
## Observable variables
Source rate, bit depth, channels, bytes, hash; negotiated ALSA rate, sample format, period/buffer frames, XRUN count, playback duration; staging speed, remaining RAM, packet loss/retransmit; CPU residency/frequency, interrupts and context-switch deltas, temperature, throttling, storage I/O; optional external mean/peak current, common-mode noise, DAC THD+N/noise floor/jitter sidebands. Missing sensors are unknown, not zero. ALSA status snapshots do not prove bit-perfect; use independent digital capture.
## Policy
v0.1 OBSERVE only. Maintain stock baseline. v0.2 ADVISE between tracks: reject profile if unsupported format, underruns, thermal issues or insufficient RAM; if data missing, request a measurement, not an optimization. v0.3 bounded ADAPT between tracks: compare pre-approved profile candidates with repeated randomized trials, change one variable at a time, preserve a known-good profile; roll back on regression. No online tuning during a song in quiet mode. Safety faults override quiet policy. Optional experimental during-track control requires separate qualification.
## Candidate controls
RAM staging budget, ALSA buffer/period, CPU affinity, CPU governor/frequency constraints, IRQ routing, background service scheduling, network staging timing. No arbitrary overclocking/undervolting. Thermal limits set from verified hardware specifications. Power and noise metrics require external instruments; CPU wakeups are proxies only.
## Model
Start with rules + measured profile table indexed by board, DAC, sample format/rate, PSU and kernel. Learn distributions and confidence intervals offline. Do not use reinforcement learning without sufficient repeatable ground truth; no proxy metric alone is a sound quality score. A profile with unknown analog results is not acoustically ranked.
## Morning trial
1. Run stock baseline and CM4 Buildroot only if image built and boot verified.
2. Record idle and playback diagnostics from scripts/snapshot.sh in dedicated test runs. Save source hash, ALSA hw_params and outcome per track on A.
3. Compare identical hardware and audio, one variable at a time. No autonomous tuning in the first trial.
4. Gate: verified transport, intended ALSA format, playback without observed XRUN, repeatable data. Analog improvements remain unverified until measured.
