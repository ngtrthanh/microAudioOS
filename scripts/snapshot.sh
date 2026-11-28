#!/bin/sh
set -eu
echo "=== time ==="; date -u
echo "=== kernel ==="; uname -a
echo "=== memory ==="; cat /proc/meminfo
echo "=== CPU ==="; cat /proc/stat
echo "=== interrupts ==="; cat /proc/interrupts
echo "=== tasks ==="; ps
echo "=== ALSA ==="; aplay -l
for f in /proc/asound/card*/pcm*p/sub*/hw_params /proc/asound/card*/pcm*p/sub*/status; do
 [ ! -r "$f" ] || { echo "$f"; cat "$f"; }
done
