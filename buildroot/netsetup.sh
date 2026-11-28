#!/bin/sh
# mAOS networking. A: onboard port = router (DHCP), other port = private link to B.
# B: single port, static address on the private link.
role=$(cat "${MAOS_ROLE_FILE:-/etc/maos-role}")
sys=${MAOS_SYSNET:-/sys/class/net}
A_LINK=10.77.0.1/24
B_LINK=10.77.0.2/24
[ "${1:-}" = start ] || exit 0

# Physical Ethernet only (has a device node, is not wireless).
ports() {
 for p in "$sys"/*; do
  [ -e "$p/device" ] && [ ! -e "$p/wireless" ] && [ "$(cat "$p/type")" = 1 ] && echo "${p##*/}"
 done
}
driver() { basename "$(readlink -f "$sys/$1/device/driver")"; }
onboard() { case "$(driver "$1")" in bcmgenet|macb) return 0;; *) return 1;; esac; }

want=1; [ "$role" = A ] && want=2
# PCIe or USB network controllers can appear after boot.
n=0
while [ "$(ports | wc -l)" -lt "$want" ] && [ "$n" -lt "${MAOS_NET_WAIT:-15}" ]; do sleep 1; n=$((n+1)); done

wan=; link=
for i in $(ports); do
 if [ -z "$wan" ] && onboard "$i"; then wan=$i; elif [ -z "$link" ]; then link=$i; fi
done

if [ "$role" = B ]; then
 port=${wan:-$link}
 [ -n "$port" ] || { echo "mAOS: no Ethernet port" >&2; exit 1; }
 ip link set "$port" up && ip addr add "$B_LINK" dev "$port"
 exit
fi
[ -n "$wan" ] || { echo "mAOS: onboard Ethernet not found" >&2; exit 1; }
ip link set "$wan" up
udhcpc -b -i "$wan" -p "/var/run/udhcpc.$wan.pid"
[ -n "$link" ] || { echo "mAOS: second Ethernet port not found; Box B link unavailable" >&2; exit 1; }
ip link set "$link" up && ip addr add "$A_LINK" dev "$link"
