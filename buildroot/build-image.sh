#!/usr/bin/env bash
# Build an experimental flash image. Linux non-root build user.
set -euo pipefail
# Default topology: router - CM5 or CM4 (A, dual LAN) - Pi (B) - USB DAC.
[[ $# == 3 || $# == 4 ]] || { echo "usage: $0 pi4|pi5|cm4|cm5 BUILDROOT_SOURCE OUTPUT [A|B]"; exit 2; }
board=$1; br=$(realpath "$2"); out=$(realpath -m "$3")
root=$(cd "$(dirname "$0")/.." && pwd)
case "$board" in
 pi4) def=raspberrypi4_64_defconfig; role=B;;
 pi5) def=raspberrypi5_defconfig; role=B;;
 cm4) def=raspberrypicm4io_64_defconfig; role=A;;
 cm5) def=raspberrypicm5io_defconfig; role=A;;
 *) exit 2;;
esac
role=${4:-$role}
[[ $role == A || $role == B ]] || exit 2
test -f "$br/configs/$def"
mkdir -p "$out"
make -C "$br" O="$out" "$def"
overlay=$out/maos-overlay
mkdir -p "$overlay/etc/init.d" "$overlay/usr/local/bin" "$overlay/etc/default" "$overlay/root/.ssh"
chmod 700 "$overlay/root/.ssh"
cfg=$out/.config
# Replace existing options instead of appending duplicate assignments.
setcfg() {
 local key=$1 value=$2
 sed -i -e "/^$key=/d" -e "/^# $key is not set$/d" "$cfg"
 printf '%s=%s\n' "$key" "$value" >> "$cfg"
}
setcfg BR2_TARGET_GENERIC_HOSTNAME "\"maos-$role-$board\""
# netsetup.sh owns the Ethernet ports.
setcfg BR2_SYSTEM_DHCP '""'
setcfg BR2_ROOTFS_OVERLAY "\"$overlay\""
setcfg BR2_TARGET_ROOTFS_EXT2_SIZE '"256M"'
if [[ $board == cm5 ]]; then
 # The external PCIe lane (second Ethernet on dual-LAN carriers) is disabled in the CM5 device tree.
 cm5cfg=$(sed -n 's/^BR2_PACKAGE_RPI_FIRMWARE_CONFIG_FILE="\(.*\)"/\1/p' "$cfg")
 test -f "$br/$cm5cfg"
 { cat "$br/$cm5cfg"; printf '\n# mAOS: external PCIe for the second Ethernet port\ndtparam=pciex1\n'; } > "$out/maos-config.txt"
 setcfg BR2_PACKAGE_RPI_FIRMWARE_CONFIG_FILE "\"$out/maos-config.txt\""
fi
# Set mount points at runtime; do not let playback fall back to disk.
cat > "$overlay/etc/init.d/S05maos" <<'INIT'
#!/bin/sh
case "$1" in
start)
 mkdir -p /dev/shm
 grep -q ' /dev/shm tmpfs ' /proc/mounts || mount -t tmpfs -o mode=1777,nosuid,nodev tmpfs /dev/shm
 ;;
esac
INIT
chmod 755 "$overlay/etc/init.d/S05maos"
install -m 755 "$root/buildroot/netsetup.sh" "$overlay/etc/init.d/S41maosnet"
printf '%s\n' "$role" > "$overlay/etc/maos-role"
install -m 755 "$root/buildroot/provision.sh" "$overlay/etc/init.d/S45maosprovision"
required=()
# Both boards support direct ALSA USB playback.
for key in BR2_PACKAGE_ALSA_LIB BR2_PACKAGE_ALSA_UTILS BR2_PACKAGE_ALSA_UTILS_APLAY; do setcfg "$key" y; required+=("$key"); done
install -m 755 "$root/scripts/receive.sh" "$overlay/usr/local/bin/microaudio-receive"
old=$(sed -n 's/^BR2_LINUX_KERNEL_CONFIG_FRAGMENT_FILES="\(.*\)"/\1/p' "$cfg")
fragments="$old $root/buildroot/audio.fragment"
if [[ $role == A ]]; then
 fragments="$fragments $root/buildroot/dual-lan.fragment"
 setcfg BR2_PACKAGE_LINUX_FIRMWARE y
 setcfg BR2_PACKAGE_LINUX_FIRMWARE_RTL_8169 y
 required+=(BR2_PACKAGE_LINUX_FIRMWARE_RTL_8169)
fi
setcfg BR2_LINUX_KERNEL_CONFIG_FRAGMENT_FILES "\"$fragments\""
setcfg BR2_PACKAGE_BUSYBOX_CONFIG_FRAGMENT_FILES "\"$root/buildroot/busybox.fragment\""
if [[ $role == A ]]; then
 for key in BR2_PACKAGE_BASH BR2_PACKAGE_FLAC BR2_PACKAGE_OPENSSH BR2_PACKAGE_OPENSSH_CLIENT BR2_PACKAGE_E2FSPROGS; do setcfg "$key" y; required+=("$key"); done
 setcfg BR2_PACKAGE_OPENSSH_SERVER n
 install -m 755 "$root/scripts/play.sh" "$overlay/usr/local/bin/microaudio-play"
 command -v go >/dev/null || { echo "Go compiler required for Box A UI"; exit 1; }
 (cd "$root/ui" && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o "$overlay/usr/local/bin/maos-ui" .)
 mkdir -p "$overlay/mnt/music"
 install -m 755 "$root/buildroot/music-mount.sh" "$overlay/etc/init.d/S89maosmusic"
 cat > "$overlay/etc/init.d/S90maos-ui" <<'INITUI'
#!/bin/sh
case "$1" in
 start) start-stop-daemon -S -b -m -p /var/run/maos-ui.pid -x /usr/local/bin/maos-ui -- -listen 0.0.0.0:8080 ;;
 stop) start-stop-daemon -K -p /var/run/maos-ui.pid -x /usr/local/bin/maos-ui ;;
 restart) "$0" stop; "$0" start ;;
 *) exit 1 ;;
esac
INITUI
 chmod 755 "$overlay/etc/init.d/S90maos-ui"
 # HTTP UI is limited to trusted LAN; no SSH server on A.
else
 for key in BR2_PACKAGE_DROPBEAR; do setcfg "$key" y; required+=("$key"); done
 install -m 755 "$root/scripts/snapshot.sh" "$overlay/usr/local/bin/microaudio-snapshot"
 printf '%s\n' 'DROPBEAR_ARGS="-s -j -k"' > "$overlay/etc/default/dropbear"
 # The generic image contains no public or private user keys.
 # Provision locally at console, then enable key-based remote access.

fi
make -C "$br" O="$out" olddefconfig
for key in "${required[@]}"; do grep -qx "$key=y" "$cfg" || { echo "missing $key"; exit 1; }; done
# Build the target ALSA library and toolchain before compiling the native player.
make -C "$br" O="$out" -j"${JOBS:-$(nproc)}" alsa-lib
# Prefer the canonical Buildroot compiler, not its architecture aliases.
shopt -s nullglob
cross=("$out"/host/bin/aarch64*-buildroot-linux*-gcc)
if [[ ${#cross[@]} -eq 0 ]]; then cross=("$out"/host/bin/aarch64*-gcc); fi
[[ ${#cross[@]} -eq 1 && -x ${cross[0]} ]] || { echo "ambiguous or absent ARM64 toolchain"; exit 1; }
"${cross[0]}" -std=c11 -O2 -Wall -Wextra -Werror "$root/engine/pcm.c" -lasound -o "$overlay/usr/local/bin/maos-pcm"
readelf -h "$overlay/usr/local/bin/maos-pcm" | grep -q AArch64
touch "$overlay/etc/maos-strict-pcm"
make -C "$br" O="$out" -j"${JOBS:-$(nproc)}"
test -x "$out/target/usr/local/bin/maos-pcm"
test -f "$out/target/etc/maos-strict-pcm"
# Verify deployed command inventory, not host PATH. Actual options still require target execution.
require_target_command(){
 local name=$1 dir
 for dir in bin sbin usr/bin usr/sbin usr/local/bin; do
  if [[ -x "$out/target/$dir/$name" ]]; then return 0; fi
 done
 echo "missing target runtime command: $name" >&2; exit 1
}
for cmd in sh awk basename cat df grep head id mkdir mount rm sha256sum sleep timeout wc ip readlink aplay tr sed sync umount; do require_target_command "$cmd"; done
if [[ $role == A ]]; then
 for cmd in bash mktemp rmdir tr flac ssh ssh-keygen start-stop-daemon udhcpc blkid mke2fs mkfs.ext4; do require_target_command "$cmd"; done
else
 for cmd in dropbear dropbearkey; do require_target_command "$cmd"; done
fi
if [[ $role == A ]]; then
 test -x "$out/target/bin/bash" || test -x "$out/target/usr/bin/bash"
 test -x "$out/target/usr/bin/flac"
 test -x "$out/target/usr/bin/ssh"
 test -x "$out/target/usr/local/bin/maos-ui"
 test -x "$out/target/usr/bin/aplay"
else
 test -x "$out/target/usr/bin/aplay"
 test -x "$out/target/usr/sbin/dropbear"
fi
test -s "$out/images/sdcard.img"
dist=$out/dist; mkdir -p "$dist"
name=mAOS-$role-$board-arm64
xz -T2 -3 -c "$out/images/sdcard.img" > "$dist/$name.img.xz"
(cd "$dist"; sha256sum "$name.img.xz" > "$name.img.xz.sha256")
cp "$cfg" "$dist/$name.config"
printf 'commit=%s\nboard=%s\nrole=%s\n' "$(git -C "$root" rev-parse HEAD)" "$board" "$role" > "$dist/$name.buildinfo"
echo "Built $dist/$name.img.xz (not boot-tested)"
