#!/bin/sh
# All host checks from CI in one command. No DAC is opened. Not a hardware test.
set -eu
cd "$(dirname "$0")/.."
if [ -e /usr/local/bin/maos-pcm ] || [ -e /etc/maos-strict-pcm ]; then
 echo "refusing: installed mAOS files would break mock isolation; use a clean VM" >&2; exit 1
fi
for c in go node cc python3 flac bash; do command -v "$c" >/dev/null || { echo "missing tool: $c" >&2; exit 1; }; done
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
step() { echo "== $1"; }
step "go vet + race"; (cd ui && go vet ./... && go test -race ./...)
step "UI JavaScript syntax"
python3 -c 'import pathlib,re,sys; s=pathlib.Path("ui/index.html").read_text(); pathlib.Path(sys.argv[1]).write_text(re.search(r"<script>(.*?)</script>",s,re.S).group(1))' "$t/ui.js"
node --check "$t/ui.js"
step "PCM engine + WAV cases"
cc -std=c11 -O2 -Wall -Wextra -Werror engine/pcm.c -lasound -o "$t/pcm"
python3 tests/test_pcm.py "$t/pcm"
step "PCM mutation under sanitizers"
cc -std=c11 -Wall -Wextra -Werror -O1 -g -fsanitize=address,undefined -fno-omit-frame-pointer engine/fuzz_pcm.c -o "$t/fuzz"
ASAN_OPTIONS=halt_on_error=1 UBSAN_OPTIONS=halt_on_error=1 "$t/fuzz"
step "transport smoke (mock)"; sh tests/smoke.sh
step "network roles (mock)"; sh tests/test_net.sh
echo "ALL HOST CHECKS PASSED"
