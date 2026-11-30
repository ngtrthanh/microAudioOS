# Research retrospective — 2026-11-30

Owner field report: experimental firmware did not boot on CM5. Raspberry Pi OS did boot on CM5; automatic USB DAC discovery, music folder import, playback and player operation failed; song-list scanning succeeded. Exact image/configuration/logs not supplied. CM5 was outside the previously built CM4/Pi4/Pi5 matrix. Do not generalize this outcome to untested boards or infer the specific fault.

**Publication withdrawn. Engineering recommendation: NO-GO for continued standalone product development; preserve evidence and redirect resources.** This is a reversible recommendation, not a claim that the owner has authorized permanent repository deletion. No new development or release is requested by this change.

## Findings to retain
- Existing approaches: piCore RAM-root; Buildroot initramfs; Alpine diskless/myMPDos. No comparison of actual resident memory or acoustic superiority without target measurements.
- Mature playback and transport candidates: MPD, Squeezelite, NAA, Diretta; library patterns: Roon, Innuos, Melco, Navidrome. Own UI and OS are separate architectural choices.
- RC1 source observations independently reviewed: dual-copy FLAC local staging; mono rejection and queue clearing on error; per-track ALSA lifecycle; highest CPU selection; first-value-only tags. No causal attribution to the CM5 field failures without logs.
- AGY report is a valuable dissent, not fully verified: fixed 1MiB USB ALSA ceiling not established for modern kernels, padding validity needs standards, simulations not physical engine tests, confounded USB controller comparison.
- Adopt research-depth gate D1 survey → D2 technical evidence → D3 executable spike → D4 same-target measurement. First demonstrate boot, detection, import, playback and stop before optimization or public announcements.

## Source archive
- [Original survey and research gate](https://github.com/ngtrthanh/microAudioOS/tree/acc7984ee6c49df2730fd8d62d7016df806bbf14/docs)
- [AGY dossier collection](https://github.com/ngtrthanh/microAudioOS/tree/86b3d429957e98fc7489f06adb243e5cd39770f3/docs/research/agy)
- [Independent review](https://github.com/ngtrthanh/microAudioOS/issues/19#issuecomment-7253131885)

Public community assets now consist only of the research retrospective. No downloads, installation wizard, forum, pledges, or admin API. Prior source and artifacts remain historical; no D1 data deletion and no release asset deletion. Cloudflare production must deploy this revision, and historical previews must be separately retired if still reachable.
