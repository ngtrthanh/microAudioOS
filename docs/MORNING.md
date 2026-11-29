# Morning trial — 29 November 2026 (ICT)
> **Historical (v0.1).** Roles and build steps here are outdated: A is now the CM4 and B the Pi. Follow FLASHME.md.
## Gate 0: hardware and safe setup
CM4 Lite boots microSD; eMMC CM4 needs carrier USB boot jumper/rpiboot on a host. Back up existing media. Use spare media; no destructive commands are automated. Pi 4/5 use Raspberry Pi OS Lite 64-bit. Connect wired LAN and DHCP. Start amplifier volume low. USB DAC assumed; for CM4 host port consult carrier documentation (often [cm4] dtoverlay=dwc2,dr_mode=host, or otg_mode=1, not both blindly). Confirm USB host and aplay -l.
## Gate 1: baseline, target 08:00–09:00
Both nodes: provision Raspberry Pi OS Lite with your own login and SSH key, no default credentials. Clone this repo on both (install git if needed).
Box B:
    sh scripts/install-b.sh
    aplay -l
    ls -l /dev/snd
    id
If necessary add your dedicated login to audio group and log in again. Confirm /dev/shm is tmpfs and free memory > decoded track size. Verify endpoint SSH host fingerprint locally, then accept on A. Use key-only login and disable password auth once key access verified. No internet exposure.
Box A:
    sh scripts/install-a.sh
    ssh user@BOX_B_IP
    microaudio-play user@BOX_B_IP hw:CARD=DAC,DEV=0 /path/to/track.flac
Replace user, IP and ALSA card ID. Start with 16-bit 44.1kHz stereo, then 24-bit 96kHz WAV if DAC supports it. 24-bit packed format may be rejected by some DACs; do not use plughw silently. v0.1 is one track at a time, max 128 MiB decoded WAV; no gapless, playlist or GUI.
During playback inspect on B:
    cat /proc/asound/card*/pcm*p/sub*/hw_params
    sh scripts/snapshot.sh
PASS only if SHA256 and size agree, hardware rate/format/channels are as intended, no audible dropout or reported underrun, and process exits successfully. This is not a digital capture or analog bit-perfect certification.
## Gate 2: custom endpoint build (parallel, target start 08:00)
On a Linux x86-64 build host, not the Pi, install build prerequisites (Debian/Ubuntu: build-essential git bash bc bison flex cpio rsync file wget unzip python3 libncurses-dev libssl-dev). Download Buildroot 2026.08.1 from https://buildroot.org/downloads/ and verify official signature with a trusted release key. Extract. Run:
    MICROAUDIO_PUBKEY=$HOME/.ssh/id_ed25519.pub bash buildroot/build-cm4.sh /path/to/buildroot-2026.08.1
Output: out/cm4/images/sdcard.img and checksum. No key: console-only SSH authentication by design. Use isolated LAN; experimental Buildroot SSH is root key-only, not a hardened production image. Verify the new host key after boot. Flash to spare media using Raspberry Pi Imager custom image. For eMMC use rpiboot and carefully select the correct device.
Before flashing verify CM4 DTB, config.txt USB host settings, kernel audio config, image checksum. At console confirm DHCP, tmpfs, aplay and DAC. If /dev/shm is not mounted, provision tmpfs and document before playback. Try same Box A commands with root@BOX_B_IP. Buildroot uses board defaults + audio fragment, not yet aggressively stripped.
## Gate 3: acceptance, target 09:00–11:00 for baseline; custom image only when build and boot succeed
Compare identical file, DAC, PSU, carrier, LAN and volume. Run 10 tracks and then a continuous session. Capture logs and snapshots. If Buildroot fails, keep baseline running and record exact failure. Do not claim a ready custom image before a real successful build and boot.
