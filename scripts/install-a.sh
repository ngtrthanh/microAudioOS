#!/bin/sh
set -eu
sudo apt-get update
sudo apt-get install -y flac openssh-client alsa-utils
sudo install -m 755 "$(dirname "$0")/play.sh" /usr/local/bin/microaudio-play
sudo install -m 755 "$(dirname "$0")/receive.sh" /usr/local/bin/microaudio-receive
