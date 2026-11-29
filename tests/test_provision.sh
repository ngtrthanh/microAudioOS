#!/bin/sh
# Provisioning logic with temporary directories and mock key tools.
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
mkdir "$t/bin"
cat > "$t/bin/dropbearkey" <<'M'
#!/bin/sh
if [ "$1" = -y ]; then printf 'Public key portion is:\nssh-ed25519 AAAAHOST root@b\nFingerprint: SHA256:mock\n'; else while [ "$1" != -f ]; do shift; done; echo key > "$2"; fi
M
cat > "$t/bin/ssh-keygen" <<'M'
#!/bin/sh
mode=$1; for a in "$@"; do f=$a; done
if [ "$mode" = -y ]; then cat "$f.pub"; else echo PRIVATE > "$f"; echo "ssh-ed25519 AAAA$$ maos-box-a" > "$f.pub"; fi
M
cat > "$t/bin/blkid" <<'M'
#!/bin/sh
cat "$BLKID_OUT"
M
printf '#!/bin/sh\necho "$*" >> "$MOUNT_LOG"\n' > "$t/bin/mount"
chmod +x "$t/bin/"*
fail() { echo "FAIL: $1"; exit 1; }
run() { PATH="$t/bin:$PATH" MAOS_ROOT="$t/$1" MAOS_BOOT="$t/$1/boot" sh "$root/buildroot/provision.sh" start; }
setup() { mkdir -p "$t/$1/etc" "$t/$1/boot"; echo "$2" > "$t/$1/etc/maos-role"; }

setup b B; ln -s /var/run/dropbear "$t/b/etc/dropbear"
printf 'ssh-ed25519 AAAAC3 me@pc\r\n' > "$t/b/boot/maos-authorized_keys"
run b >/dev/null
[ "$(cat "$t/b/root/.ssh/authorized_keys")" = 'ssh-ed25519 AAAAC3 me@pc' ] || fail "B key import"
[ ! -L "$t/b/etc/dropbear" ] && [ -s "$t/b/etc/dropbear/dropbear_ed25519_host_key" ] || fail "host key"
[ "$(cat "$t/b/boot/maos-host.pub")" = '10.77.0.2 ssh-ed25519 AAAAHOST' ] || fail "known_hosts line"
[ -e "$t/b/boot/maos-authorized_keys.applied" ] && [ ! -e "$t/b/boot/maos-authorized_keys" ] || fail "import not marked"
echo 'ssh-ed25519 LOCAL' > "$t/b/root/.ssh/authorized_keys"; run b >/dev/null
grep -q LOCAL "$t/b/root/.ssh/authorized_keys" || fail "reboot overwrote local edit"
echo 'command="x" ssh-rsa AAAA' > "$t/b/boot/maos-authorized_keys"; run b >/dev/null 2>&1
grep -q LOCAL "$t/b/root/.ssh/authorized_keys" || fail "bad key replaced good one"

setup a A; echo '10.77.0.2 ssh-ed25519 AAAAHOST' > "$t/a/boot/maos-known_hosts"; run a
[ -s "$t/a/root/.ssh/id_ed25519" ] || fail "A key generation"
cmp -s "$t/a/boot/maos-id_ed25519.pub" "$t/a/root/.ssh/id_ed25519.pub" || fail "A public key published"
[ ! -e "$t/a/boot/maos-id_ed25519" ] || fail "private key on card"
[ -s "$t/a/root/.ssh/known_hosts" ] || fail "known_hosts"
first=$(cat "$t/a/boot/maos-id_ed25519.pub"); run a
[ "$(cat "$t/a/boot/maos-id_ed25519.pub")" = "$first" ] || fail "key changed on reboot"

mkdir -p "$t/a/root/.maos-ui"; echo '{}' > "$t/a/root/.maos-ui/auth.json"; run a
[ -e "$t/a/root/.maos-ui/auth.json" ] || fail "login forgotten without request"
: > "$t/a/boot/maos-reset-login"; run a
[ ! -e "$t/a/root/.maos-ui/auth.json" ] || fail "login reset"
[ ! -e "$t/a/boot/maos-reset-login" ] || fail "reset repeats every boot"

music() { : > "$t/mount.log"; PATH="$t/bin:$PATH" BLKID_OUT="$t/blk" MOUNT_LOG="$t/mount.log" MAOS_MUSIC="$t/music" MAOS_MUSIC_WAIT=0 sh "$root/buildroot/music-mount.sh" start; }
echo '/dev/sda1: LABEL="MAOS-MUSIC" UUID="x" TYPE="ext4"' > "$t/blk"; music
grep -q 'nosuid,nodev,noexec.* /dev/sda1 ' "$t/mount.log" || fail "music mount"
echo '/dev/sda1: LABEL="OTHER" PARTLABEL="MAOS-MUSIC"' > "$t/blk"; music 2>/dev/null; [ ! -s "$t/mount.log" ] || fail "mounted wrong disk"
printf '/dev/sda1: LABEL="MAOS-MUSIC"\n/dev/sdb1: LABEL="MAOS-MUSIC"\n' > "$t/blk"; if music 2>/dev/null; then fail "ambiguous label"; fi
echo "provisioning test PASS (mock only)"
