#!/bin/sh
# Mount the ext4 filesystem labelled MAOS-MUSIC for the library (Box A).
[ "${1:-}" = start ] || exit 0
target=${MAOS_MUSIC:-/mnt/music}
n=0
while :; do
 # The leading space excludes PARTLABEL= from util-linux blkid.
 line=$(blkid | grep ' LABEL="MAOS-MUSIC"')
 [ -n "$line" ] || [ "$n" -ge "${MAOS_MUSIC_WAIT:-15}" ] && break
 sleep 1; n=$((n+1))
done
[ -n "$line" ] || { echo "mAOS: no disk labelled MAOS-MUSIC" >&2; exit 0; }
[ "$(echo "$line" | wc -l)" -eq 1 ] || { echo "mAOS: several disks labelled MAOS-MUSIC; none mounted" >&2; exit 1; }
mkdir -p "$target"
mount -t ext4 -o rw,nosuid,nodev,noexec,noatime "${line%%:*}" "$target"
