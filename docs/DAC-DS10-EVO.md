# Reference DAC: Gold Note DS-10 EVO
Owner-confirmed hardware. Reference: https://www.goldnote.it/digital-sources/ds-10-evo/
Manufacturer-rated USB-B asynchronous PCM 32-bit/384 kHz, DSD512; coaxial/AES/Toslink PCM 24-bit/192 kHz. Native network streaming supports UPnP/DLNA and Roon. These are manufacturer specifications, not verified ALSA capabilities of the actual unit.
## Morning test
1. Native network playback from Box A (UPnP/DLNA server) to DS-10 EVO: mandatory baseline.
2. Direct Pi/USB baseline if practical; then Pi A -> Ethernet -> CM4 B -> USB-B DS-10 EVO, first stock OS and then custom OS if built and booted.
3. Optional fiber Ethernet isolation between A and B, same DAC USB path. Optional Toslink comparison requires suitable digital interface and stays within rated formats. Do not assume an audible improvement.
4. Hold DAC Chameleon/filter, de-emphasis, output gain, amplifier, PSU and track constant. Start at safe low volume. Record firmware, carrier board, USB VID:PID and ALSA capabilities.
## CM4 probe
```sh
lsusb
aplay -l
cat /proc/asound/cards
cat /proc/asound/card*/stream0
```
Use stable ALSA card ID, never guess. Test 16/44.1, 24/48, 24/96, 24/192, then 32/384 when supported. Packed 24-bit WAV vs 32-bit hardware containers may need exact integer repacking in future engine; no resampling. Verify hw_params and DAC display. DSD/DoP deferred until actual ALSA formats and native DSD capability verified; no claim of DSD512 support by mAOS v0.1.
USB async DAC controls its sample clock; CPU jitter is not equivalent to analog output jitter. Compare analog noise/THD+N and blind listening under controlled conditions. mAOS must earn its added endpoint complexity against native streaming.
