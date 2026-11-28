#!/usr/bin/env bash
# Experimental, not yet built or hardware-qualified. Run on an x86-64 Linux build host.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
br=$(realpath "${1:?usage: build-cm4.sh /path/to/verified/buildroot-2026.08.1 [output-dir]}")
out=$(realpath -m "${2:-$root/out/cm4}")
mkdir -p "$out"
[[ -f $br/configs/raspberrypicm4io_64_defconfig ]] || exit 2
make -C "$br" O="$out" raspberrypicm4io_64_defconfig
overlay=$out/microaudio-overlay
mkdir -p "$overlay/usr/local/bin" "$overlay/etc/default" "$overlay/root/.ssh"
install -m 755 "$root/scripts/receive.sh" "$overlay/usr/local/bin/microaudio-receive"
install -m 755 "$root/scripts/snapshot.sh" "$overlay/usr/local/bin/microaudio-snapshot"
printf '%s\n' 'DROPBEAR_ARGS="-s"' > "$overlay/etc/default/dropbear"
chmod 700 "$overlay/root/.ssh"
# Console-only until a specific authorized public key is provided. Never copy private keys.
if [[ -n ${MICROAUDIO_PUBKEY:-} ]]; then
  [[ $(wc -l < "$MICROAUDIO_PUBKEY") -eq 1 ]] && grep -Eq "^(ssh-ed25519|ssh-rsa|ecdsa-sha2-nistp(256|384|521)) [A-Za-z0-9+/=]+( |$)" "$MICROAUDIO_PUBKEY" || { echo "expected one public key line" >&2; exit 2; }
  ssh-keygen -l -f "$MICROAUDIO_PUBKEY" >/dev/null
  install -m 600 "$MICROAUDIO_PUBKEY" "$overlay/root/.ssh/authorized_keys"
else
  rm -f "$overlay/root/.ssh/authorized_keys"
fi
# Preserve board defaults; add required packages and explicit DHCP interface.
cat >> "$out/.config" <<EOF
BR2_TARGET_GENERIC_HOSTNAME="microaudio-b"
BR2_SYSTEM_DHCP="eth0"
BR2_PACKAGE_ALSA_LIB=y
BR2_PACKAGE_ALSA_UTILS=y
BR2_PACKAGE_ALSA_UTILS_APLAY=y
BR2_PACKAGE_DROPBEAR=y
BR2_ROOTFS_OVERLAY="$overlay"
BR2_LINUX_KERNEL_CONFIG_FRAGMENT_FILES="$root/buildroot/audio.fragment"
EOF
make -C "$br" O="$out" olddefconfig
for opt in BR2_PACKAGE_ALSA_UTILS_APLAY BR2_PACKAGE_DROPBEAR; do
  grep -qx "$opt=y" "$out/.config" || { echo "missing $opt" >&2; exit 1; }
done
make -C "$br" O="$out" -j"${JOBS:-$(nproc)}"
find "$out/images" -maxdepth 2 -type f -print
test -f "$out/images/sdcard.img"
sha256sum "$out/images/sdcard.img" > "$out/images/sdcard.img.sha256"
