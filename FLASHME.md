# FLASHME — flash and first boot

Only use successful, verified artifacts from [BUILDME.md](BUILDME.md). This guide is for experimental images, not unattended production deployment.

## 1. Choose the hardware

- A: Raspberry Pi 4 or 5; its matching image, spare microSD, adequate board-rated power, Ethernet, display and keyboard for first boot.
- Default topology (see README): A is the CM4 on a dual-LAN carrier, B is the Pi connected to the DAC. Where this guide pairs boards differently, follow this line. A: onboard port to router, second port cabled to B (10.77.0.1 and 10.77.0.2). CM4 Lite uses microSD; eMMC module needs rpiboot and carrier-specific boot-mode procedure.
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

Connect only to an isolated trusted lab LAN. These images are not hardened: root console and services, HTTP Basic auth without TLS on A, key-based root SSH on B. Set a strong local password immediately at console using passwd; never expose port 8080 or SSH to the Internet. DHCP is expected on eth0. Verify:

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
ssh root@BOX_B_IP
exit
ssh -o BatchMode=yes -o StrictHostKeyChecking=yes root@BOX_B_IP 'aplay -l'
```

Replace BOX_B_IP with its actual address. If the host fingerprint changed after a reflash, verify the new fingerprint on B console before updating the known_hosts entry. Do not disable StrictHostKeyChecking. Inspect Dropbear startup and flags if password login or forwarding remains available; source intent is not runtime evidence.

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
| No IP | Ethernet link, DHCP, eth0 naming, board config |
| UI unavailable | A address, process, token file, startup script |
| SSH failure | B host key verification, authorized key permissions, IP, service |
| DAC missing | USB host mode, cable, input, kernel audio config |
| RAM staging failure | tmpfs mount, free space, file limit, stale lock after crash |
| PCM unsupported | Source format, DAC stream0 and exact negotiated ALSA rate; do not use plughw to hide errors |

Keep previous boot media untouched. Recover by reverting to known-good media or stock Raspberry Pi OS Lite, not by overwriting the only working copy. A/B update, automatic rollback and eMMC recovery have not been qualified.

Next: [PLAYME.md](PLAYME.md).
