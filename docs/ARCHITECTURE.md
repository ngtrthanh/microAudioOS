# Architecture and decisions
A (CM4, dual-LAN carrier): library, web UI, FLAC decoding. B (Pi 4/5): small Linux, Ethernet, RAM, ALSA hw, USB DAC. Topology: router - A - B - DAC. PCM transport uses SSH instead of inventing a protocol for v0.1. Whole-track transfer and SHA256 verification occur before ALSA starts; TCP/SSH control and unrelated LAN traffic may still occur during playback. Dedicated wired Ethernet, no WAN exposure. Baseline and Buildroot use same receiver to isolate OS effects.
## Roadmap
v0.1: stock baseline, Buildroot starter, 128 MiB cap, manual format verification.
v0.2: C ALSA engine requiring exact rate/channel/format; sample-level tests and capture; bounded ring/dual buffer; controlled XRUN reporting, stop and queue. Non-root least-privilege Buildroot endpoint; image update and rollback.
v0.3: server library UI, MPD/UPnP integration; quiet playback mode, CPU affinity and frequency experiments; I2S after carrier/DAC selection.
v0.4: DSD/DoP only with supported DAC and verified digital capture; gapless and longer reliability tests; reproducible analog/noise measurements.
No custom hypervisor, AI inference, forced RT scheduler, arbitrary kernel patching, or claimed sonic improvement. Change one variable at a time.
