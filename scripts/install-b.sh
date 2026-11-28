#!/bin/sh
set -eu
sudo apt-get update
sudo apt-get install -y alsa-utils openssh-server
sudo install -m 755 "$(dirname "$0")/receive.sh" /usr/local/bin/microaudio-receive
sudo systemctl enable --now ssh
echo "Provision SSH key and verify DAC access for your login; see docs/MORNING.md"
