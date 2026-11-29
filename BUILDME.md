# BUILDME — build and verify mAOS

This is the canonical build guide for the development branch. A successful build is not a successful boot or playback test.

## 1. CI route (recommended)

Open [Actions → mAOS flash images](https://github.com/ngtrthanh/microAudioOS/actions). Select the workflow and Run workflow on main, if Actions is enabled. The workflow tests before building Pi4, Pi5 and CM4 in parallel. Pushes to engine/, ui/, scripts/, tests/ and buildroot/ also trigger builds. New runs may cancel earlier ones on the same ref. Use the run's commit SHA; don't mix artifacts from different revisions.

Successful artifacts per board (pi4, pi5, cm4, cm5): mAOS-BOARD-arm64 is a ZIP holding exactly one raw .img — extract it and flash the .img (Raspberry Pi Imager can also take that single-file ZIP). mAOS-BOARD-meta holds the .img.xz, checksums for both forms, Buildroot config and buildinfo; do not select this multi-file ZIP in Imager. Retention currently 14 days. Missing artifact means no downloadable image has been established.

## 2. Local host requirements

Use a non-root x86-64 Linux build user (Ubuntu 24.04 is CI baseline), GNU tools, network access, stable Go >=1.22, a C compiler, Node.js for syntax checking, Python 3 and adequate disk/RAM. Planning allowance: 50–100 GB free disk, 16 GB RAM for a local multi-board build; actual needs vary. Avoid building directly on a Pi for the first test. No Docker required.

```sh
sudo apt-get update
sudo apt-get install -y build-essential git bash bc bison flex cpio rsync file wget unzip python3 libncurses-dev libssl-dev xz-utils gawk device-tree-compiler libasound2-dev flac
go version
node --version
git clone https://github.com/ngtrthanh/microAudioOS.git
cd microAudioOS
git rev-parse HEAD
```

Install Go and Node from trusted upstream distributions if absent. The host libasound2-dev is for host verification, not target linking.

## 3. Host test gate

Run from repository root. Tests must not use the connected DAC; the transport smoke suite uses a mocked player and tmpfs. Inspect tests/smoke.sh before executing on a host that already has /usr/local/bin/maos-pcm or /etc/maos-strict-pcm; that installed state can invalidate mock isolation. Prefer a disposable build VM.

```sh
(cd ui && go vet ./... && go test -race ./...)
bash -n scripts/play.sh
bash -n buildroot/build-image.sh
sh -n scripts/receive.sh
sh tests/smoke.sh
python3 -c 'import pathlib,re; s=pathlib.Path("ui/index.html").read_text(); pathlib.Path("/tmp/maos-ui.js").write_text(re.search(r"<script>(.*?)</script>",s,re.S).group(1))'
node --check /tmp/maos-ui.js
cc -std=c11 -O2 -Wall -Wextra -Werror engine/pcm.c -lasound -o /tmp/maos-pcm
python3 tests/test_pcm.py /tmp/maos-pcm
cc -std=c11 -Wall -Wextra -Werror -O1 -g -fsanitize=address,undefined -fno-omit-frame-pointer engine/fuzz_pcm.c -o /tmp/maos-fuzz
ASAN_OPTIONS=halt_on_error=1 UBSAN_OPTIONS=halt_on_error=1 /tmp/maos-fuzz
```

Expected suite scope: 27 PCM cases and 50,000 deterministic mutations. Archive actual stdout, stderr, exit status and compiler versions. For a parser-only check without ALSA headers, compile with -DMAOS_INSPECT_ONLY; that does not establish native ALSA build success. CI uses the full ALSA build.

## 4. Buildroot source

Workflow currently pins tag 2026.08.2. Verify the tag exists before building; record the resolved commit. If unavailable, stop and review a supported upstream release rather than silently changing versions. For stronger provenance verify the upstream signed release through a trusted key and pin the resolved commit.

```sh
git clone --depth 1 --branch 2026.08.2 https://github.com/buildroot/buildroot.git ../buildroot-2026.08.2
git -C ../buildroot-2026.08.2 rev-parse HEAD
ls ../buildroot-2026.08.2/configs/raspberrypi4_64_defconfig
ls ../buildroot-2026.08.2/configs/raspberrypi5_defconfig
ls ../buildroot-2026.08.2/configs/raspberrypicm4io_64_defconfig
```

## 5. Compile images

Run one at a time on a constrained host. Use separate output directories. JOBS controls the make parallelism.

```sh
JOBS=4 bash buildroot/build-image.sh pi4 ../buildroot-2026.08.2 out/pi4
JOBS=4 bash buildroot/build-image.sh pi5 ../buildroot-2026.08.2 out/pi5
JOBS=4 bash buildroot/build-image.sh cm4 ../buildroot-2026.08.2 out/cm4
```

Default roles: CM4 is A, Pi4/Pi5 is B (override with a fourth argument A or B). Build the CM4 image plus the image matching your Pi. The script configures board defaults, ALSA and audio kernel fragment, builds the native player with the Buildroot cross-compiler, embeds the ARM64 Go UI on A, builds the SD image, then compresses and hashes it.

| Board | Output relative to repository |
|---|---|
| Pi4 | out/pi4/dist/mAOS-B-pi4-arm64.img.xz |
| Pi5 | out/pi5/dist/mAOS-B-pi5-arm64.img.xz |
| CM4 | out/cm4/dist/mAOS-A-cm4-arm64.img.xz |

Each dist directory also contains .img.xz.sha256, .config and .buildinfo files. Uncompressed image is under out/BOARD/images/sdcard.img. Check file existence and checksum; do not infer success merely from a build starting.

```sh
(cd out/pi4/dist && sha256sum -c mAOS-B-pi4-arm64.img.xz.sha256)
(cd out/cm4/dist && sha256sum -c mAOS-A-cm4-arm64.img.xz.sha256)
file out/pi4/target/usr/local/bin/maos-pcm
file out/cm4/target/usr/local/bin/maos-ui
file out/cm4/target/usr/local/bin/maos-pcm
```

## 6. Build blockers and review checks

- Verify Buildroot release/profile/package symbols (ALSA utils, OpenSSH client), toolchain glob, sysroot and target install paths against actual pinned source.
- Verify the target runtime command inventory checked in build-image.sh; actual option behavior still requires target execution.
- Check kernel final .config and CM4 device tree/USB host boot configuration. Inspect rootfs size, first boot credential policy and Dropbear args.
- Validate generated image partition layout, boot files, firmware, and dependencies with target readelf. Run legal-info before redistributing images; audit license obligations.
- Current build scripts use 256 MiB rootfs, DHCP on A's onboard Ethernet, static private link and prototype root services. There is no proven OTA/rollback, read-only rootfs, SBOM or reproducible binary build yet.
- A failed test or missing artifact blocks experimental image release. Never mark v1.0 stable before real device acceptance.

## 7. Fast UI development without an image

```sh
cd ui
go test ./...
go build -o maos-ui .
./maos-ui -listen 127.0.0.1:8080 -music /absolute/path/to/music -state ./local-state
```

Open http://127.0.0.1:8080; the first visit asks for a login option, saved in local-state/auth.json. CLI playback requires the installed player or a deliberate -player override. UI tests alone do not test hardware. See [FLASHME.md](FLASHME.md) and [PLAYME.md](PLAYME.md).
