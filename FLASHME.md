# FLASHME — flash and first boot

Only use successful, verified artifacts from [BUILDME.md](BUILDME.md). This guide is for experimental images, not unattended production deployment.

## 1. Choose the hardware

- A: CM4 on Waveshare CM4-DUAL-ETH-MINI; onboard port to router (DHCP), second port directly to B (10.77.0.1/24). CM4 Lite uses microSD; eMMC needs rpiboot. Use a compatible powered USB hub for keyboard and music storage, or provision before connecting the disk. Confirm actual carrier behavior.
- B: Pi4 or Pi5, matching image, spare microSD, board-rated power, Ethernet and USB DAC. Static 10.77.0.2/24; no default gateway.
- DAC: Gold Note DS-10 EVO, USB-B input. Start with amplifier volume low; use only one audio USB source at a time.

## 2. Verify and flash

Extract the Actions artifact ZIP. From the extracted directory:

```sh
sha256sum -c mAOS-A-cm4-arm64.img.xz.sha256
xz -t mAOS-A-cm4-arm64.img.xz
```

Substitute the exact filename for the Pi image. On Windows use Get-FileHash -Algorithm SHA256 FILE.img.xz and compare to the supplied .sha256. Record the buildinfo commit for both boxes.

Use [Raspberry Pi Imager](https://www.raspberrypi.com/software/) → Choose OS → Use custom → select matching .img.xz (decompress first if the installed imager does not accept it). Select a spare target by capacity and device identity. **Flashing erases that target.** Back up existing media. Do not use automatic OS customization expecting it to configure Buildroot.

For CM4 eMMC consult [official Compute Module documentation](https://www.raspberrypi.com/documentation/computers/compute-module.html) and carrier vendor instructions: power down, set boot-mode jumper, attach USB device-mode programming port, run rpiboot on the programming host, identify the newly exposed eMMC disk, flash, eject, power down and restore normal boot mode. Do not confuse programming port with USB host port. No generic destructive dd command is provided.

## 3. First boot (both boxes)

Connect only to an isolated trusted lab LAN. These images are not hardened: root console and services, HTTP Basic auth without TLS on A, key-based root SSH on B. Set a strong local password immediately at console using passwd; never expose port 8080 or SSH to the Internet. A uses DHCP on its onboard NIC and a static private link; B uses only static 10.77.0.2/24. Interface names may vary. Verify:

```sh
uname -a
cat /etc/hostname
ip addr
ip route
cat /proc/mounts
df -h /dev/shm
free -m
ls -l /usr/local/bin/maos-pcm
```

Expected hostnames maos-A-cm4, maos-B-pi4 or maos-B-pi5. Use actual IP address, not an assumption about mDNS. Ensure /dev/shm is tmpfs. If absent diagnose S05maos startup rather than staging audio on disk. Inspect boot errors and kernel messages with dmesg.

## 4. Box A UI

```sh
cat /root/.maos-ui/token
ps
```

Open http://BOX_A_IP:8080 from tablet/phone/desktop; username maos, password is that private token. Do not share the token with reviewers. If not running inspect /etc/init.d/S90maos-ui, start it from console and review errors. Box A has an SSH client, not an intended SSH server. Direct playback requires no Box B pairing.

## 5. Pair B (only separated mode)

### Without a console (recommended)

Files go on the FAT boot partition of each card (visible on Windows; CM4 eMMC needs rpiboot). A creates its own key; the private key stays on A. Only public keys are copied.

1. Boot A once, power it off, and copy `maos-id_ed25519.pub` from its boot partition.
2. Card B: save that file as `maos-authorized_keys`. Boot B once, power it off, and copy `maos-host.pub` from its card.
3. Card A: save `maos-host.pub` as `maos-known_hosts`. Boot A.

Imported files are renamed to `*.applied`, so later console edits are kept. To re-pair, copy a new file under the original name. Anyone who can write to a card can change these keys; keep the cards under your control.

### Music disk on A

At boot, A mounts the ext4 filesystem labelled `MAOS-MUSIC` at `/mnt/music`, read-write so the UI can import. Windows cannot create ext4. To prepare an **empty** disk, connect it to A, identify it with `cat /proc/partitions`, then run:

```sh
mke2fs -t ext4 -L MAOS-MUSIC /dev/sdXN   # ERASES that partition
```

Check the device name twice. Nothing is formatted or relabelled automatically. Reboot A afterwards.

### Manual alternative

On A console generate an SSH key if one does not exist (do not overwrite an existing key):

```sh
mkdir -p /root/.ssh
chmod 700 /root/.ssh
ssh-keygen -t ed25519 -f /root/.ssh/id_ed25519
cat /root/.ssh/id_ed25519.pub
```

For this unattended playback prototype the key must be available without interactive prompting (a dedicated lab-only key). On B console:

```sh
mkdir -p /root/.ssh
chmod 700 /root/.ssh
# Paste ONLY the single A public-key line into authorized_keys using a local editor.
chmod 600 /root/.ssh/authorized_keys
ls /etc/dropbear
```

Locate the actual host key; obtain its fingerprint locally with dropbearkey -y -f /etc/dropbear/ACTUAL_HOST_KEY. Verify the fingerprint on A before accepting the first SSH connection:

```sh
ssh root@10.77.0.2
exit
ssh -o BatchMode=yes -o StrictHostKeyChecking=yes root@10.77.0.2 'aplay -l'
```

Verify the private addresses with ip addr before pairing. If the host fingerprint changed after a reflash, verify the new fingerprint on B console before updating the known_hosts entry. Do not disable StrictHostKeyChecking. Inspect Dropbear startup and flags if password login or forwarding remains available; source intent is not runtime evidence.

## 6. DAC detection

Connect DAC USB-B to the selected playback box, select USB input on the DAC:

```sh
aplay -l
cat /proc/asound/cards
cat /proc/asound/card*/stream0
```

Use actual stable card ID (not the example DAC). CM4 may need carrier-specific USB host configuration; consult documentation before editing config.txt. If aplay shows no hardware, inspect dmesg, USB host port/cable, kernel configuration, and DAC input. Do not blindly combine USB overlays.

## 7. Troubleshooting and recovery

| Symptom | Check |
|---|---|
| No boot | Correct board image, media, checksum, power, firmware/DTB |
| No IP | Ethernet link, onboard/PCIe NIC detection, router DHCP on A, static private addresses |
| UI unavailable | A address, process, token file, startup script |
| SSH failure | B host key verification, authorized key permissions, IP, service |
| DAC missing | USB host mode, cable, input, kernel audio config |
| RAM staging failure | tmpfs mount, free space, file limit, stale lock after crash |
| PCM unsupported | Source format, DAC stream0 and exact negotiated ALSA rate; do not use plughw to hide errors |

Keep previous boot media untouched. Recover by reverting to known-good media or stock Raspberry Pi OS Lite, not by overwriting the only working copy. A/B update, automatic rollback and eMMC recovery have not been qualified.

Next: [PLAYME.md](PLAYME.md).
