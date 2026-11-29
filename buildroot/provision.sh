#!/bin/sh
# First-boot provisioning through the FAT boot partition (editable on any PC).
#   A creates its own key and publishes maos-id_ed25519.pub; imports maos-known_hosts
#   A forgets the web login choice when maos-reset-login exists
#   B imports maos-authorized_keys and publishes maos-host.pub
# The partition stays read-only unless something has to be written.
[ "${1:-}" = start ] || exit 0
umask 077
r=${MAOS_ROOT:-}
role=$(cat "$r/etc/maos-role")
ssh=$r/root/.ssh
boot=${MAOS_BOOT:-}
dev=
mounted=
if [ -z "$boot" ]; then
 # Partition 1 on the same disk as the root filesystem.
 dev=$(sed -n 's/.*root=\(\/dev\/[a-z0-9]*\).*/\1/p' /proc/cmdline)
 case "$dev" in *mmcblk*p2|*nvme*p2) dev=${dev%2}1;; /dev/sd?2) dev=${dev%2}1;; *) dev=;; esac
 boot=/mnt/maos-boot
 mkdir -p "$boot"
 if [ -n "$dev" ] && mount -t vfat -o ro,nosuid,nodev,noexec "$dev" "$boot"; then mounted=1; else
  echo "mAOS: boot partition unavailable; provisioning files not read" >&2; boot=
 fi
fi
# Dropbear refuses keys under a group- or world-writable home.
mkdir -p "$ssh" && chmod go-w "$r/root" && chmod 700 "$ssh"
writable() { [ -z "$mounted" ] || [ "$mounted" = rw ] || { mount -o remount,rw "$boot" && mounted=rw; }; }
have() { [ -n "$boot" ] && [ -s "$boot/$1" ]; }
# Copy a text file from the card, removing Windows line endings.
take() { tr -d '\r' < "$boot/$1" > "$2.new" && chmod 600 "$2.new" && mv "$2.new" "$2"; }
# An imported file is renamed so later boots do not overwrite local edits.
applied() { writable && mv -f "$boot/$1" "$boot/$1.applied"; }
# Write a line to the card only when it differs.
publish() {
 [ -n "$boot" ] || return 0
 [ "$(cat "$boot/$1" 2>/dev/null)" != "$2" ] || return 0
 writable && echo "$2" > "$boot/$1.new" && mv -f "$boot/$1.new" "$boot/$1"
}

if [ "$role" = B ]; then
 if have maos-authorized_keys; then
  if tr -d '\r' < "$boot/maos-authorized_keys" | grep -Evq '^(ssh-ed25519 [A-Za-z0-9+/=]+( .*)?|#.*|)$'; then
   echo "mAOS: maos-authorized_keys rejected (ssh-ed25519 public keys only)" >&2
  else take maos-authorized_keys "$ssh/authorized_keys" && applied maos-authorized_keys; fi
 fi
 # Create the host key now so it can be pinned on A before first contact.
 d=$r/etc/dropbear
 if [ -L "$d" ]; then rm -f "$d"; fi
 mkdir -p "$d"
 key=$d/dropbear_ed25519_host_key
 if [ ! -s "$key" ]; then
  rm -f "$key.new"; dropbearkey -t ed25519 -f "$key.new" >/dev/null && mv "$key.new" "$key"
 fi
 pub=$(dropbearkey -y -f "$key" | grep '^ssh-ed25519 ')
 dropbearkey -y -f "$key" | grep '^Fingerprint' || true
 if [ -n "$pub" ]; then publish maos-host.pub "10.77.0.2 ${pub% *}"; fi
else
 # Forget the web login choice; the next visitor chooses again.
 if [ -n "$boot" ] && [ -e "$boot/maos-reset-login" ]; then
  rm -f "$r/root/.maos-ui/auth.json" && applied maos-reset-login
 fi
 # The private key is created here and never leaves A.
 key=$ssh/id_ed25519
 if [ ! -s "$key" ]; then
  rm -f "$key.new" "$key.new.pub"
  ssh-keygen -q -t ed25519 -N '' -C maos-box-a -f "$key.new" && mv "$key.new.pub" "$key.pub" && mv "$key.new" "$key"
 fi
 pub=$(ssh-keygen -y -P '' -f "$key") && publish maos-id_ed25519.pub "$pub"
 if have maos-known_hosts; then take maos-known_hosts "$ssh/known_hosts" && applied maos-known_hosts; fi
fi
sync
[ -z "$mounted" ] || umount "$boot"
