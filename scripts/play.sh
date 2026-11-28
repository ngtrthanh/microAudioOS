#!/usr/bin/env bash
# Box A. Usage: play.sh user@host hw:CARD=DAC,DEV=0 track.flac
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 user@host hw:CARD=DAC,DEV=0 file.wav|file.flac" >&2; exit 2; }
target=$1; device=$2; source=$3
[[ $target == local || $target =~ ^[a-zA-Z0-9_][a-zA-Z0-9_.-]*@[a-zA-Z0-9][a-zA-Z0-9.-]*$ ]] || exit 2
[[ $device =~ ^hw:[a-zA-Z0-9_=,.-]+$ ]] || exit 2
[[ -f $source ]] || exit 2
if [[ $target == local ]]; then
  grep -q ' /dev/shm tmpfs ' /proc/mounts || { echo "tmpfs missing" >&2; exit 1; }
  work=$(mktemp -d /dev/shm/maos.XXXXXX)
else
  work=$(mktemp -d)
fi
 trap 'rm -rf -- "$work"' EXIT
case "$source" in
  *.[Ff][Ll][Aa][Cc])
    # Adaptive decode limit from free space and available RAM, less 128 MiB.
    # Local playback holds two copies (decode and staging), so each gets half.
    ram=$(awk '/^MemAvailable:/{print $2}' "${MAOS_MEMINFO:-/proc/meminfo}")
    free=$(df -Pk "$work" | awk 'NR==2{print $4}')
    (( free < ram )) && ram=$free
    limit=$(( ram - 131072 ))
    [[ $target == local ]] && limit=$(( limit / 2 ))
    (( limit > 2097151 )) && limit=2097151
    (( limit > 0 )) || { echo "not enough free RAM to decode" >&2; exit 1; }
    (ulimit -f "$limit"; flac -d -s -o "$work/track.wav" -- "$source") || { echo "decode failed or track exceeds RAM limit of $((limit/1024)) MiB" >&2; exit 1; }
    wav=$work/track.wav ;;
  *.[Ww][Aa][Vv]) wav=$source ;;
  *) echo "only WAV and FLAC in v0.1" >&2; exit 2 ;;
esac
size=$(wc -c < "$wav" | tr -d '[:space:]')
(( size > 44 && size <= 2147483647 )) || { echo "WAV must be under 2 GiB and nonempty" >&2; exit 2; }
hash=$(sha256sum < "$wav"); hash=${hash%% *}
if [[ $target == local ]]; then
  /usr/local/bin/microaudio-receive "$device" "$size" "$hash" < "$wav"
else
  ssh -T -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=5 "$target" "/usr/local/bin/microaudio-receive $device $size $hash" < "$wav"
fi
