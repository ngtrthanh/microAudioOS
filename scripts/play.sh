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
  *.[Ff][Ll][Aa][Cc]) (ulimit -f 131072; flac -d -s -o "$work/track.wav" -- "$source"); wav=$work/track.wav ;;
  *.[Ww][Aa][Vv]) wav=$source ;;
  *) echo "only WAV and FLAC in v0.1" >&2; exit 2 ;;
esac
size=$(wc -c < "$wav" | tr -d '[:space:]')
(( size > 44 && size <= 134217728 )) || { echo "WAV must be <=128 MiB and nonempty" >&2; exit 2; }
hash=$(sha256sum < "$wav"); hash=${hash%% *}
if [[ $target == local ]]; then
  /usr/local/bin/microaudio-receive "$device" "$size" "$hash" < "$wav"
else
  ssh -T -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=5 "$target" "/usr/local/bin/microaudio-receive $device $size $hash" < "$wav"
fi
