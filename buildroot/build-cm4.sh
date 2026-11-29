#!/usr/bin/env bash
# Kept for old instructions: the CM4 is now Box A. See build-image.sh.
set -euo pipefail
exec bash "$(dirname "$0")/build-image.sh" cm4 "${1:?usage: build-cm4.sh BUILDROOT_SOURCE [OUTPUT]}" "${2:-$(dirname "$0")/../out/cm4}"
