#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
for f in receive install-a install-b snapshot; do sh -n "$root/scripts/$f.sh"; done
bash -n "$root/scripts/play.sh"
# The image uses BusyBox: applets required by receive.sh must be enabled.
grep -qx 'CONFIG_TIMEOUT=y' "$root/buildroot/busybox.fragment"
grep -q 'busybox.fragment' "$root/buildroot/build-image.sh"
bash -n "$root/buildroot/build-cm4.sh"
sh "$root/tests/test_provision.sh"
if sh "$root/scripts/receive.sh" default 50 0000; then echo "invalid device accepted"; exit 1; fi
if sh "$root/scripts/receive.sh" hw:0 99999999999 0000; then echo "oversize accepted"; exit 1; fi
if sh "$root/scripts/receive.sh" hw:0 50 not-a-hash; then echo "bad hash accepted"; exit 1; fi
if bash "$root/scripts/play.sh" '-bad' hw:0 missing.wav; then echo "bad target accepted"; exit 1; fi
# Exercise staging and integrity with a fake ALSA executable, if tmpfs exists.
if grep -q ' /dev/shm tmpfs ' /proc/mounts; then
  work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
  printf '%s\n' '#!/bin/sh' 'echo played > "$MICROAUDIO_TEST_MARKER"' > "$work/aplay"
  chmod +x "$work/aplay"
  PATH="$work:$PATH"; export PATH
  MICROAUDIO_TEST_MARKER=$work/played; export MICROAUDIO_TEST_MARKER
  head -c 64 /dev/zero > "$work/input"
  hash=$(sha256sum < "$work/input"); hash=${hash%% *}
  sh "$root/scripts/receive.sh" hw:0 64 "$hash" < "$work/input"
  test -f "$MICROAUDIO_TEST_MARKER"
  rm "$MICROAUDIO_TEST_MARKER"
  if sh "$root/scripts/receive.sh" hw:0 65 "$hash" < "$work/input"; then exit 1; fi
  if sh "$root/scripts/receive.sh" hw:0 63 "$hash" < "$work/input"; then exit 1; fi
  bad=$(printf '%064d' 0)
  if sh "$root/scripts/receive.sh" hw:0 64 "$bad" < "$work/input"; then exit 1; fi
  test ! -e "$MICROAUDIO_TEST_MARKER"
  # Little available RAM must be refused before playback.
  echo 'MemAvailable: 131072 kB' > "$work/meminfo"
  if MAOS_MEMINFO="$work/meminfo" sh "$root/scripts/receive.sh" hw:0 64 "$hash" < "$work/input"; then echo "RAM limit ignored"; exit 1; fi
  test ! -e "$MICROAUDIO_TEST_MARKER"
  printf '%s\n' 'MemAvailable: invalid kB' > "$work/meminfo"
  if MAOS_MEMINFO="$work/meminfo" sh "$root/scripts/receive.sh" hw:0 64 "$hash" < "$work/input"; then echo "invalid RAM data accepted"; exit 1; fi
  test ! -e "$MICROAUDIO_TEST_MARKER"
  # Real FLAC decode to tmpfs, remote transport mocked. No DAC or real SSH.
  if command -v flac >/dev/null && command -v python3 >/dev/null; then
   python3 -c 'import sys,wave; w=wave.open(sys.argv[1],"wb"); w.setparams((2,2,44100,0,"NONE","")); w.writeframes(bytes(4096)); w.close()' "$work/test.wav"
   flac -s -o "$work/test.flac" "$work/test.wav"
   printf '%s\n' '#!/bin/sh' 'cat > "$MAOS_TEST_DECODED"' > "$work/ssh"
   chmod +x "$work/ssh"
   MAOS_TEST_DECODED="$work/decoded.wav" bash "$root/scripts/play.sh" root@10.77.0.2 hw:0 "$work/test.flac"
   cmp "$work/test.wav" "$work/decoded.wav"
   test ! -d "/dev/shm/maos-sender-$(id -u)"
  else
   echo "SKIP FLAC sender test (missing host dependencies)"
  fi
else
  echo "SKIP tmpfs staging test"
fi
echo "smoke PASS (mock ALSA only; no hardware exercised)"
