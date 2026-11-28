# Benchmark matrix
Baseline Raspberry Pi OS Lite vs Buildroot on same CM4, carrier, PSU, network, DAC, music and analog gain.
Record board/firmware/kernel versions, DAC ID, format, PSU, cables, room temperature. Save idle snapshot and playback snapshots at identical elapsed times. Snapshot only during measurement runs (sampling itself adds activity).
- PCM: input SHA256/size; verify ALSA hw_params during playback; independent digital loopback or analyzer needed for sample-level bit-perfect.
- Reliability: 10 tracks across 44.1/48/96 kHz as DAC supports, zero reported XRUN/dropout target; 1 hour baseline, 72-hour soak later.
- OS: compressed image bytes, RAM MemAvailable and idle tasks, boot time excluding firmware, interrupts/sec and context switches/sec from two timed /proc snapshots.
- Electrical: mean/peak current and current spectral variation, USB common-mode noise, DAC analog noise floor, THD+N and jitter sidebands using adequate calibrated instrument. Same bandwidth and gain. No numerical improvement assumed.
- Listening: level-matched blind ABX if differences are suspected.
Report observed data separately from target. Targets (not measurements): B <=64 MiB idle RAM eventually, zero underruns, image size minimized after functionality. Do not trade sample correctness for image size.
