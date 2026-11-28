#!/bin/sh
# Port-role selection with a fake sysfs and fake ip/udhcpc. No real network changes.
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
mkdir "$t/bin"
for c in ip udhcpc; do printf '#!/bin/sh\necho "%s $*" >> "$LOG"\n' "$c" > "$t/bin/$c"; chmod +x "$t/bin/$c"; done
port() { mkdir -p "$t/$1/net/$2/device" "$t/drv/$3"; echo 1 > "$t/$1/net/$2/type"; ln -s "$t/drv/$3" "$t/$1/net/$2/device/driver"; }
run() { echo "$2" > "$t/$1/role"; : > "$t/$1/log"; LOG="$t/$1/log" MAOS_ROLE_FILE="$t/$1/role" MAOS_SYSNET="$t/$1/net" MAOS_NET_WAIT=0 PATH="$t/bin:$PATH" sh "$root/buildroot/netsetup.sh" start; }
has() { grep -qx "$2" "$t/$1/log" || { echo "FAIL $1: $2"; cat "$t/$1/log"; exit 1; }; }
# Onboard port enumerates second: still used for the router.
port a eth0 r8169; port a eth1 bcmgenet; run a A
has a 'udhcpc -b -i eth1 -p /var/run/udhcpc.eth1.pid'
has a 'ip addr add 10.77.0.1/24 dev eth0'
port b eth0 macb; run b B
has b 'ip addr add 10.77.0.2/24 dev eth0'
if grep -q udhcpc "$t/b/log"; then echo "FAIL: B used DHCP"; exit 1; fi
# A with a missing second port reports failure but keeps router access.
port c eth0 bcmgenet; if run c A; then echo "FAIL: missing port accepted"; exit 1; fi
has c 'udhcpc -b -i eth0 -p /var/run/udhcpc.eth0.pid'
echo "network role test PASS (mock only)"
