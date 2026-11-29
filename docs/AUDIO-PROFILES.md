# Audio profiles — μ Audio OS
Source implementation; host policy tests and real hardware qualification are separate.
Inspired by RuneAudio kernel profiles, Euphony Expert Settings and Volumio buffering. No upstream tuning code copied.
| Name | ALSA requested buffer | Requested period | Process affinity |
|---|---:|---:|---|
| Balanced (default) | 500 ms | 125 ms | Existing scheduler mask |
| Quiet Buffer | 1000 ms | 250 ms | Existing scheduler mask |
| Pinned CPU | 1000 ms | 250 ms | Highest allowed logical CPU; requires at least two allowed CPUs |
Choose in Audio setup while idle, or append quiet/pinned as fourth argument to microaudio-play. New native PCM engine required for nondefault profiles, both boxes must use compatible scripts. Actual ALSA values can differ; log reports negotiated times and chosen core. Pinned CPU is process affinity only, not exclusive core/IRQ isolation. No governor, frequency, voltage, kernel sysctl, memory protection or RT changes. RAM limits remain adaptive with 128 MiB reserve and format ceiling; no claim that full-album buffering or RAM-root exists.
Test policy without DAC: maos-pcm --profile-info balanced (also quiet/pinned). Inspect actual log line mAOS profile=... during playback. Compare same route, track, DAC, settings and level. Record actual periods, XRUN, CPU wakeups, IRQ, memory, temperature, power, analog noise and optional controlled listening. Do not infer audible improvement from larger buffer or affinity. Revert to Balanced for baseline.
Future: capability-aware governor experiments, IRQ placement, RAM-root, album prefetch, bounded gapless and adaptive policy selection only after real evidence. No automatic tuning.
References:
- https://www.runeaudio.com/documentation/runeui/settings/
- https://euphony-audio.com/hesk/knowledgebase.php?article=25
- https://euphony-audio.com/hesk/knowledgebase.php?article=23
- https://euphony-audio.com/hesk/knowledgebase.php/knowledgebase.php?article=18
- https://help.volumio.com/en/articles/198-playback-issues
- https://help.roonlabs.com/portal/en/kb/articles/sound-quality-in-one-computer
