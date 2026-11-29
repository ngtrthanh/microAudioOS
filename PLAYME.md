# PLAYME — listen, verify and compare

## 1. Music storage (Box A)

Use trusted local media, preferably a read-only mount. Identify the actual partition via /proc/partitions and dmesg; do not copy placeholder commands blindly. Example for a known ext4 data partition:

```sh
mkdir -p /mnt/music
mount -t ext4 -o ro,noload /dev/ACTUAL_PARTITION /mnt/music
ls /mnt/music
df -h /dev/shm
```

Organize Artist/Album/Track.flac or .wav; local cover.jpg, folder.jpg, front.jpg, cover.png or folder.png are supported. Native FLAC tags and stream parameters override folder fallbacks when present. WAV tags and embedded artwork are not implemented. Rootfs is 256 MiB; do not copy your library there. NAS mounting is not an integrated feature yet.

## Windows folder upload (no NAS)

Use a dedicated writable ext4 USB SSD/HDD or separate ext4 data partition. Unlike the read-only playback mount example above, imports require read/write access. Do not reformat a disk containing music. Identify the actual existing data partition, then mount on A:

```sh
mkdir -p /mnt/music
mount -t ext4 -o rw /dev/ACTUAL_DATA_PARTITION /mnt/music
df -h /mnt/music
```

The import endpoint refuses the OS filesystem, read-only mounts and insufficient space (256 MiB free reserve). Atomic no-overwrite publication requires filesystem hard links; ext4 recommended. The stock 256 MiB image root is not music storage. Keep Box A on an isolated trusted LAN.

1. In Edge or Chrome on Windows open http://BOX_A_IP:8080 and log in.
2. Select Import music (or Library → Import folder), check destination and free space.
3. Choose folder in the native picker. Select one entire album or artist tree. Optional artist prefix adds an artist directory when the selected root is an album.
4. Select Upload. The browser sends individual files sequentially without a ZIP, transcoding or archive extraction. It displays file and batch progress. FLAC/WAV (up to 2 GiB each), JPG/JPEG/PNG/CUE/LOG/TXT (up to 10 MiB each) are accepted; other types and empty files skipped by the picker.
5. Existing filenames are skipped without comparing contents; no overwrite. If cancelled or interrupted, completed files remain; select the same folder to retry. An incomplete file is not published under its final name. Process crashes may leave hidden temporary files, requiring manual cleanup with no upload active.
6. The browser requests library rescan after completion or partial success. If playback or another operation blocks the scan, rescan manually when idle. Upload requests are rejected during active playback; there is no batch-level lock between files, nor byte-range resume. Upload cap is separate from the playback engine's RAM-based decoded track limit.

No cloud or NAS dependency. LAN transfer speed depends on Windows disk, network, Box A disk and fsync overhead; not benchmarked. This feature is currently source-only, and browser/end-to-end testing is pending.

## 2. Select output

In Listening Room → Audio setup:

| Field | Standalone A | Dual A+B |
|---|---|---|
| Output target | local | root@10.77.0.2 |
| ALSA device | hw:CARD=ACTUAL_ID,DEV=0 | hw:CARD=ACTUAL_ID,DEV=0 |

Save the target first (device may be blank), then probe while idle to discover the actual card ID. Save the hardware device before enqueuing. Alternatively use aplay -l on the node connected to the DAC. Save endpoint, open Signal intelligence and probe while idle. Do not use default or plughw. Set DAC to USB-B, amplifier gain low. Native DS-10 EVO UPnP playback is an external baseline, not a supported mAOS output target.

## 3. Web playback

1. Music library → Rescan after mounting music.
2. Search, filter or open an album, select + Queue. Queuing while idle starts playback automatically.
3. Signal path changes with local/separated output. During staging the PCM is decoded/transferred and verified; then the DAC is opened. The logged hardware line reports ALSA negotiation when available, not analog measurement.
4. Now Playing → Focus view for artwork; choose among six skins under Audio setup. Quiet display reduces decorative animation and polling on A, not an audio tuning guarantee.
5. Clear upcoming / Finish track clears queued tracks only; the current song continues. Pause, seek, instant stop and gapless are not implemented. For an unexpected loud signal use the amplifier/DAC physical mute or volume control immediately.

## My collection

Save or unsave tracks while idle; select My collection to view favorites and up to 500 completed playback sessions, newest first. History records successful player exits, not DAC verification. The collection is stored atomically in collection.json under the Box A private state directory. A damaged collection file is not silently overwritten; correct or restore it locally and restart. A stale queue removal is rejected and the UI refreshes.

## 4. CLI playback

From A console, while UI playback is idle:

```sh
microaudio-play local hw:CARD=ACTUAL_ID,DEV=0 /mnt/music/Artist/Album/test.flac
microaudio-play root@10.77.0.2 hw:CARD=ACTUAL_ID,DEV=0 /mnt/music/Artist/Album/test.flac
```

Run one route at a time, substitute actual values and quote paths containing spaces. For native parser inspection of a known WAV (not FLAC) on a box containing maos-pcm:

```sh
maos-pcm --inspect /path/to/test.wav
```

Playback supports stereo integer PCM WAV, FLAC decoded on A, 16/24/32-bit container (including supported 24-valid-in-32), rates 8–384 kHz at parser level. Actual DAC support may be smaller. A native engine may widen 16/24-bit to 32-bit by integer left-alignment when needed; no resampling or software gain intended. Decoded track size is limited by free RAM (free tmpfs or available memory, less 128 MiB; local FLAC playback needs two copies), with a 2 GiB format ceiling. Both remote and direct FLAC decode now use /dev/shm on A; the sender is serialized. Use short test files first. DSD/DoP, float, multichannel, RF64 and unsupported formats are outside the current scope.

## 5. Read the evidence

Expected strict-mode diagnostics:
```text
verified WAV SHA256=... bytes=...
mAOS hardware PCM rate=... channels=... format=... source_valid_bits=... repack=...
```

The first line confirms the staged file matches the supplied byte count/hash. The second reports negotiated hardware parameters. Neither proves the DAC analog signal or end-to-end bit-perfect output. A stock-OS fallback using aplay explicitly logs that exact hardware negotiation is unverified. Strict images with /etc/maos-strict-pcm must fail if the native player is missing.

During a dedicated measurement run (not a quiet listening run) inspect the selected playback node:
```sh
cat /proc/asound/card*/pcm*p/sub*/hw_params
cat /proc/asound/card*/pcm*p/sub*/status
cat /proc/interrupts
cat /proc/stat
cat /proc/meminfo
```

On B, microaudio-snapshot captures a broader diagnostic snapshot. Do not interpret missing metrics as zero. Store measurements off the endpoint; avoid repeated polling while listening.

## 6. Minimum acceptance matrix

| Test | Pass criterion |
|---|---|
| 16/44.1 stereo | Correct source and negotiated rate; track ends without reported error |
| 24/48, 24/96, 24/192 | Same criterion when DAC supports formats; use short samples |
| 32/384 | Optional capability probe and short playback only if supported |
| Wrong hash/truncation | Rejected before audio output |
| Wrong device/rate/unsupported WAV | Clear error; no silent conversion |
| DAC disconnect / XRUN | Report error and fail session, verify real behavior |
| Queue | Correct track order, visible error, clearing upcoming behaves as documented |
| UI | Skin persistence, artwork, search, direct/separated path on mobile/tablet/desktop |

Long sessions and 72-hour soak are v1.0 gates. Keep actual PASS/FAIL/NOT RUN and logs with hardware/firmware/commit. Do not report fabricated counts.

## 7. Audio comparison

Compare CM4-direct, CM4+Pi4, CM4+Pi5, and native DS-10 EVO streaming with same track, gain, DAC filter/Chameleon, amplifier and measurement bandwidth. Where feasible, perform digital sample capture plus analog noise spectrum, THD+N, jitter sidebands, CPU/IRQ and power measurements. Level-matched blind listening if differences are suspected. A smaller OS, fewer interrupts or successful checksums alone do not establish audibly better sound.

## 8. Baseline if custom image fails

On stock Raspberry Pi OS Lite with your existing login, install A or B script as appropriate from repository:
```sh
sh scripts/install-a.sh
# On the separate B only:
sh scripts/install-b.sh
```

Use the same CLI routes and actual DAC IDs; stock fallback may use aplay. To test the UI separately follow BUILDME.md section 7. This is a baseline, not a released custom OS.
