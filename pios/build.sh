#!/usr/bin/env bash
# Build a Box A image on top of official Raspberry Pi OS Lite (64-bit).
# Needs an arm64 Linux host and root. Usage: sudo pios/build.sh OUTPUT_DIR
set -euo pipefail
[[ $(uname -m) == aarch64 && $EUID == 0 && $# == 1 ]] || { echo "usage (arm64 host, root): $0 OUTPUT_DIR" >&2; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd); out=$(realpath -m "$1"); work=$(mktemp -d); mkdir -p "$out"
name=mAOS-A-cm5-pios-arm64.img
url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' https://downloads.raspberrypi.com/raspios_lite_arm64_latest)
curl -fsSL --retry 3 -o "$work/base.img.xz" "$url"
sum=$(curl -fsSL --retry 3 "$url.sha256" | awk '{print $1}')
echo "$sum  $work/base.img.xz" | sha256sum -c -
xz -dc "$work/base.img.xz" > "$out/$name"; rm "$work/base.img.xz"
truncate -s +512M "$out/$name"
parted -s "$out/$name" resizepart 2 100%
loop=$(losetup -Pf --show "$out/$name"); r=$work/root; mkdir -p "$r"
cleanup(){ for m in dev/pts dev proc sys run boot/firmware ""; do mountpoint -q "$r/$m" && umount "$r/$m" || true; done; losetup -d "$loop" 2>/dev/null || true; }
trap cleanup EXIT
e2fsck -pf "${loop}p2" || [[ $? == 1 ]]
resize2fs "${loop}p2"
mount "${loop}p2" "$r"; mount "${loop}p1" "$r/boot/firmware"
for m in dev dev/pts proc sys; do mount --bind "/$m" "$r/$m"; done
mount -t tmpfs tmpfs "$r/run"
# Package downloads need name resolution inside the chroot.
mv "$r/etc/resolv.conf" "$work/resolv.conf" 2>/dev/null || true
cp -L /etc/resolv.conf "$r/etc/resolv.conf"
printf '#!/bin/sh\nexit 101\n' > "$r/usr/sbin/policy-rc.d"; chmod 755 "$r/usr/sbin/policy-rc.d"
chroot "$r" apt-get update
chroot "$r" env DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends flac alsa-utils openssh-client
chroot "$r" apt-get clean
rm "$r/usr/sbin/policy-rc.d" "$r/etc/resolv.conf"
[[ ! -e $work/resolv.conf && ! -L $work/resolv.conf ]] || mv "$work/resolv.conf" "$r/etc/resolv.conf"

(cd "$root/ui" && CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "$r/usr/local/bin/maos-ui" .)
cc -std=c11 -O2 -Wall -Wextra -Werror "$root/engine/pcm.c" -lasound -o "$r/usr/local/bin/maos-pcm"
install -m 755 "$root/scripts/play.sh" "$r/usr/local/bin/microaudio-play"
install -m 755 "$root/scripts/receive.sh" "$r/usr/local/bin/microaudio-receive"
install -m 755 "$root/buildroot/provision.sh" "$r/usr/local/sbin/maos-provision"
install -m 755 "$root/buildroot/music-mount.sh" "$r/usr/local/sbin/maos-music"
install -m 755 "$root/pios/bootlog.sh" "$r/usr/local/sbin/maos-bootlog"
touch "$r/etc/maos-strict-pcm"; echo A > "$r/etc/maos-role"; mkdir -p "$r/mnt/music"
install -m 644 "$root"/pios/*.service "$r/etc/systemd/system/"
install -D -m 600 "$root/pios/maos-link.nmconnection" "$r/etc/NetworkManager/system-connections/maos-link.nmconnection"
systemctl --root="$r" enable maos-provision.service maos-music.service maos-ui.service maos-bootlog.service
printf '\n[all]\n# mAOS: second Ethernet port (external PCIe)\ndtparam=pciex1\n' >> "$r/boot/firmware/config.txt"

# Smoke test inside the target root: libraries resolve and the UI answers.
libs=$(chroot "$r" ldd /usr/local/bin/maos-pcm)
if grep -q 'not found' <<<"$libs"; then echo "missing library: $libs" >&2; exit 1; fi
for c in bash flac ssh ssh-keygen aplay sha256sum timeout nmcli; do chroot "$r" sh -c "command -v $c" >/dev/null || { echo "missing $c" >&2; exit 1; }; done
chroot "$r" /usr/local/bin/maos-ui -listen 127.0.0.1:18080 -music /mnt/music -state /run/maos-smoke & ui=$!
code=000; for i in 1 2 3 4 5 6 7 8 9 10; do sleep 1; code=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:18080/ || true); [[ $code != 000 ]] && break; done
kill "$ui" 2>/dev/null || true; pkill -f 'listen 127.0.0.1:18080' || true; wait "$ui" 2>/dev/null || true
echo "UI smoke HTTP $code"; [[ $code == 200 || $code == 303 || $code == 401 ]]
sync; cleanup; trap - EXIT
printf 'commit=%s\nboard=cm5\nrole=A\nbase=%s\nbase_sha256=%s\n' "$(git -c safe.directory="$root" -C "$root" rev-parse HEAD)" "$url" "$sum" > "$out/$name.buildinfo"
(cd "$out" && sha256sum "$name" > "$name.sha256")
echo "Built $out/$name (not boot-tested)"
