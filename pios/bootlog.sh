#!/bin/sh
# Leave a diagnostic report on the boot partition, readable from any PC.
sleep "${MAOS_BOOTLOG_DELAY:-45}"
{ date; uname -a; echo "== links"; ip -br link; echo "== addresses"; ip -br a
  echo "== services"; systemctl --no-pager status maos-ui maos-provision maos-music NetworkManager 2>&1
  echo "== ui log"; journalctl -u maos-ui -n 30 --no-pager
  echo "== audio"; aplay -l 2>&1
  echo "== kernel"; dmesg | grep -iE 'macb|r8169|eth|usb|snd|error|fail' | tail -80
} > /boot/firmware/maos-boot.log 2>&1
sync
