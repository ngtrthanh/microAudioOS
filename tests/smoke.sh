#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
for f in receive install-a install-b snapshot; do sh -n "$root/scripts/$f.sh"; done
bash -n "$root/scripts/play.sh" "$root/buildroot/build-cm4.sh"
if sh "$root/scripts/receive.sh" default 50 0000; then echo "invalid device accepted"; exit 1; fi
if sh "$root/scripts/receive.sh" hw:0 999999999 0000; then echo "oversize accepted"; exit 1; fi
if sh "$root/scripts/receive.sh" hw:0 50 not-a-hash; then echo "bad hash accepted"; exit 1; fi
if bash "$root/scripts/play.sh" '-bad' hw:0 missing.wav; then echo "bad target accepted"; exit 1; fi
echo "syntax and input rejection PASS (no audio/hardware exercised)"
