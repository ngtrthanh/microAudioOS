#!/bin/sh
# First-boot provisioning from the FAT boot partition (editable on any PC).
#   B reads maos-authorized_keys and publishes maos-host.pub
#   A reads maos-id_ed25519 (moved off the card) and maos-known_hosts
[ "${1:-}" = start ] || exit 0
umask 077
r=${MAOS_ROOT:-}
role=$(cat "$r/etc/maos-role")
ssh=$r/root/.ssh
boot=${MAOS_BOOT:-}
mounted=
if [ -z "$boot" ]; then
 # Partition 1 on the same disk as the root filesystem.
 dev=$(sed -n 's/.*root=\(\/dev\/[a-z0-9]*\).*/\1/p' /proc/cmdline)
 case "$dev" in *mmcblk*p2|*nvme*p2) dev=${dev%2}1;; /dev/sd?2) dev=${dev%2}1;; *) dev=;; esac
 boot=/mnt/maos-boot
 mkdir -p "$boot"
 if [ -n "$dev" ] && mount -t vfat -o nosuid,nodev,noexec "$dev" "$boot"; then mounted=1; else
  echo "mAOS: boot partition unavailable; provisioning files not read" >&2; boot=
 fi
fi
# Dropbear refuses keys under a group- or world-writable home.
mkdir -p "$ssh" && chmod go-w "$r/root" && chmod 700 "$ssh"
# Copy a text file from the boot partition, removing Windows line endings.
take() { tr -d '\r' < "$boot/$1" > "$2.new" && chmod 600 "$2.new" && mv "$2.new" "$2"; }
have() { [ -n "$boot" ] && [ -s "$boot/$1" ]; }

if [ "$role" = B ]; then
 if have maos-authorized_keys; then
  if tr -d '\r' < "$boot/maos-authorized_keys" | grep -Evq '^(ssh-ed25519 [A-Za-z0-9+/=]+( .*)?|#.*|)$'; then
   echo "mAOS: maos-authorized_keys rejected (ssh-ed25519 public keys only)" >&2
  else take maos-authorized_keys "$ssh/authorized_keys"; fi
 fi
 # Create the host key now so its fingerprint can be checked before first contact.
 d=$r/etc/dropbear
 if [ -L "$d" ]; then rm -f "$d"; fi
 mkdir -p "$d"
 key=$d/dropbear_ed25519_host_key
 [ -s "$key" ] || dropbearkey -t ed25519 -f "$key" >/dev/null
 pub=$(dropbearkey -y -f "$key" | grep '^ssh-ed25519 ')
 dropbearkey -y -f "$key" | grep '^Fingerprint' || true
 if [ -n "$boot" ] && [ -n "$pub" ]; then echo "10.77.0.2 ${pub% *}" > "$boot/maos-host.pub"; fi
else
 if have maos-id_ed25519; then
  # Remove the card copy only after the key parses.
  if take maos-id_ed25519 "$ssh/id_ed25519.import" && ssh-keygen -y -P '' -f "$ssh/id_ed25519.import" > "$ssh/id_ed25519.pub.new"; then
   mv "$ssh/id_ed25519.import" "$ssh/id_ed25519"; mv "$ssh/id_ed25519.pub.new" "$ssh/id_ed25519.pub"
   rm -f "$boot/maos-id_ed25519"
  else
   rm -f "$ssh/id_ed25519.import" "$ssh/id_ed25519.pub.new"
   echo "mAOS: maos-id_ed25519 rejected (unencrypted OpenSSH private key required)" >&2
  fi
 fi
 if have maos-known_hosts; then take maos-known_hosts "$ssh/known_hosts"; fi
fi
sync
[ -z "$mounted" ] || umount "$boot"
