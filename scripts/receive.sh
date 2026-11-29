#!/bin/sh
# Box B. Invoked over SSH; no listener or remote shell input interpolation here.
set -eu
umask 077
{ [ "$#" -eq 3 ] || [ "$#" -eq 4 ]; } || exit 2
device=$1; size=$2; hash=$3; profile=${4:-balanced}
case "$profile" in balanced|quiet|pinned) ;; *) echo "invalid profile" >&2; exit 2;; esac
case "$device" in hw:*) ;; *) exit 2;; esac
case "$device" in *[!a-zA-Z0-9_:,=.-]*) exit 2;; esac
case "$size" in ''|0*|*[!0-9]*) exit 2;; esac
[ "${#size}" -le 10 ] && [ "$size" -gt 44 ] && [ "$size" -le 2147483647 ] || exit 2
case "$hash" in *[!a-f0-9]*) exit 2;; esac
[ "${#hash}" -eq 64 ] || exit 2
# Refuse to fall back to disk. /dev/shm is tmpfs on the supported profiles.
grep -q ' /dev/shm tmpfs ' /proc/mounts || { echo "tmpfs missing" >&2; exit 1; }
# Private per-user lock; all callers must use the same dedicated account.
lock=/dev/shm/microaudio-lock-$(id -u)
mkdir "$lock" || { echo "busy (or stale lock after SIGKILL)" >&2; exit 1; }
trap 'rm -rf "$lock"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
wav=$lock/track.wav
# Adaptive limit: smaller of free tmpfs and available RAM, less a 128 MiB reserve.
meminfo=${MAOS_MEMINFO:-/proc/meminfo}
ram=$(awk '/^MemAvailable:/{print $2}' "$meminfo")
shm=$(df -Pk "$lock" | awk 'NR==2{print $4}')
case "$ram" in ''|*[!0-9]*) echo "invalid MemAvailable" >&2; exit 1;; esac
case "$shm" in ''|*[!0-9]*) echo "invalid tmpfs capacity" >&2; exit 1;; esac
[ "$shm" -lt "$ram" ] && ram=$shm
limit=$(( (ram - 131072) * 1024 ))
[ "$size" -le "$limit" ] || { echo "track needs $((size/1048576)) MiB; RAM allows $((limit > 0 ? limit/1048576 : 0)) MiB" >&2; exit 1; }
# Read at most the declared length + 1; reject truncation or trailing bytes.
timeout "$((120 + size/5242880))" head -c "$((size+1))" > "$wav"
actual=$(wc -c < "$wav")
[ "$actual" -eq "$size" ] || { echo "length mismatch" >&2; exit 1; }
actual_hash=$(sha256sum < "$wav"); actual_hash=${actual_hash%% *}
[ "$hash" = "$actual_hash" ] || { echo "hash mismatch" >&2; exit 1; }
echo "verified WAV SHA256=$hash bytes=$size" >&2
# Strict image requires the native engine; do not silently downgrade.
if [ -x /usr/local/bin/maos-pcm ]; then
  if [ "$profile" = balanced ]; then
    /usr/local/bin/maos-pcm "$device" "$wav"
  else
    /usr/local/bin/maos-pcm "$device" "$wav" "$profile"
  fi
elif [ -e /etc/maos-strict-pcm ]; then
  echo "strict PCM engine missing" >&2; exit 1
else
  [ "$profile" = balanced ] || { echo "nondefault profile requires native PCM engine" >&2; exit 1; }
  echo "mAOS baseline ALSA playback starting (exact hardware negotiation not verified)" >&2
  aplay -D "$device" -t wav --disable-resample --disable-channels --disable-format --fatal-errors --buffer-time=500000 --period-time=125000 "$wav"
fi
