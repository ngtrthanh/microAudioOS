# Subsystem Dossier 01 — OS, Root Filesystem, Boot & Persistence

- **Subsystem:** Operating System Packaging, RAM-Root Execution, Hardware Drivers & State Persistence
- **Evidence Depth:** `D2` (Source, build config, and upstream distribution mechanics inspected) + `D3` (Host memory/config audit in `verify_maos_architecture.py`); `D4` (`BLOCKED: physical Pi4/Pi5/CM4 & upstream image download restricted in sandbox`)
- **Primary References Inspected (Pinned):**
  - mAOS `buildroot/build-image.sh`, `buildroot/audio.fragment`, `buildroot/dual-lan.fragment`, `buildroot/provision.sh` at RC1 `a611f38` / `main` `f1f031e`
  - Buildroot `2026.08.2` (`configs/raspberrypicm4io_64_defconfig`, `board/raspberrypi/config_cm4io_64bit.txt`, manual §`BR2_TARGET_ROOTFS_CPIO`)
  - Tiny Core Linux historical `piCore-7.0.zip` (`http://tinycorelinux.net/7.x/armv6/releases/RPi/`, `36,034,980` bytes, kernel `4.1.13`) & modern `piCore 17.0.0` (`aarch64`, kernel `6.18.37`)
  - `piCorePlayer 11.1.0` (`docs.picoreplayer.org/releases/pcp1110/`, kernel `6.12.67`, ARM64 image `100,730,844` B `.img.xz` / `226,492,416` B raw)
  - `myMPDos` (`github.com/jcorporation/myMPDos`, Alpine Linux `aarch64` `diskless` mode) & Alpine Wiki `Diskless Mode` (`lbu` / `apkovl` / `modloop`)
  - `gokrazy` (`gokrazy.org`, SquashFS + `tryboot` A/B updates)
  - Euphony v4 (`zram0` `RAMroot`), AudioLinux (`ramroot`), GentooPlayer (`RamSystem`), Daphile (SquashFS RAM boot), DietPi (`RAMlog`), Silent Angel `VitOS`

---

## 1. Component Boundaries & Boot Data Flow

```mermaid
flowchart LR
  subgraph Current_mAOS_RC1["Current mAOS RC1 (Writable ext2 SD Root)"]
    FAT1["p1: FAT32 Boot (start4.elf, Image, DTB)"] --> K1["Linux Kernel"]
    EXT2["p2: 256 MiB ext2 Rootfs (R/W SD/eMMC)"] --> K1
    K1 --> SHM1["/dev/shm tmpfs (default 50% RAM cap)"]
  end

  subgraph Proposed_BoxB_RAMRoot["Proposed Box B RAM-Root (Single RO FAT32 Partition)"]
    FAT2["p1: RO FAT32 (Image, DTB, rootfs.cpio.xz, maos-config)"] --> K2["Linux Kernel + initramfs"]
    K2 --> TMPFS["100% RAM Rootfs (~25-40 MiB) + Dedicated Audio Arena"]
  end
```

---

## 2. Source, Configuration & Mechanism Comparison Across Industry Candidates

| Mechanism Dimension | Current mAOS Buildroot (`a611f38`) | Buildroot `cpio.xz` `initramfs` (Overlooked!) | Bare `piCore 17.0` / `pCP 11.1.0` | Alpine `diskless` (`myMPDos` Pattern) | Euphony `RAMroot` | `gokrazy` |
|---|---|---|---|---|---|---|
| **Rootfs Backing at Runtime** | Writable `256 MiB` `ext2` on SD/eMMC (`BR2_TARGET_ROOTFS_EXT2_SIZE="256M"`) | Pure RAM (`rootfs` unpacked from `rootfs.cpio.xz` via `initramfs ... followkernel`) | `tmpfs` base + `.tcz` SquashFS loop-mounts (`/tmp/tcloop/*`) or `copy2fs.flg` copy-to-RAM | `tmpfs` `/` + read-only SquashFS `/.modloop` for kernel modules | Compressed RAM block device (`/dev/zram0`) | Read-only `SquashFS` partition (`p2`/`p3` A/B) + `tmpfs` `/tmp` |
| **Power-Cut Resilience (Box B)** | **Weak** (writable `256 MiB` `ext2` superblock mounted `rw`) | **High** (eliminates writable rootfs mount; FAT32 boot media exposed only during explicit provisioning writes) | **High** (when `mydata.tgz` is not actively writing) | **High** (FAT/boot media read-only except during explicit `lbu commit`) | **High** in `RAMroot` | **High** (RO SquashFS; optional `perm` partition if mounted) |
| **Persistence Mechanism** | Direct writes to `/root/.maos-ui/` on `ext2` | Boot FAT32 declarative config on B; dedicated `ext4` `/mnt/music` + `/var/lib/maos` on A | `filetool.sh` tarballs `/opt/.filetool.lst` → `mydata.tgz` (fragile on crash if unsaved!) | `lbu commit` writes atomic `*.apkovl.tar.gz` + optional persistent `/var/cache` | Separate config partition | Separate `perm` ext4 partition + HTTP A/B image swap |
| **CM4 Dual-LAN (`RTL8111H` + `dwc2`)** | Enabled via `dual-lan.fragment` (`CONFIG_R8169=y` + `RTL_8169` fw) + `config_cm4io_64bit.txt` (`dwc2`) | **Identical kernel & firmware** (reuses exact mAOS fragments!) | **Unverified / Risk:** must check `r8169.ko` + `rtl_nic/rtl8168h-2.fw` in piCore `net-modules.tcz` & manually add `dtoverlay=dwc2,dr_mode=host` | Supported in `linux-rpi` `modloop` (`r8169` + `linux-firmware-rtl_nic`) + `usercfg.txt` | x86-64 only (no ARM64 CM4 support) | Supported via RPi kernel + custom `config.txt` |
| **x86-64 UEFI Portability (P1)** | Supported (`pc_x86_64_efi_defconfig`) | Supported (`grub2` + `bzImage` + `rootfs.cpio.xz`) | Separate x86 `CorePure64` repo (divergent kernel/scripts from `piCore`!) | **Identical `apk` & `lbu` workflow** across `aarch64` and `x86_64` UEFI! | Native target | Native target |

### Critical Source Findings in Current mAOS `buildroot/` (`D2` Evidence)
1. **Unnecessary 100 MiB GPU Carveout on 1 GiB CM4:** `raspberrypicm4io_64_defconfig` inherits Buildroot's `board/raspberrypi/config_cm4io_64bit.txt`, which specifies `gpu_mem_256=100`, `gpu_mem_512=100`, `gpu_mem_1024=100` and `dtoverlay=i2c-rtc,pcf85063a,i2c_si_dsi` (for the Official CM4 IO Board's RTC, not Waveshare `CM4-DUAL-ETH-MINI`). On a headless audio server/endpoint, `gpu_mem=16` recovers **84 MiB of physical RAM** immediately!
2. **Writable `ext2` on Box B Contradicts Stateless Endpoint Goal:** Box B (`Pi4`/`Pi5`) holds zero library database and zero user collection—only `authorized_keys` and `dropbear_ed25519_host_key` (already handled via FAT32 `provision.sh`!). Putting Box B on a writable `256 MiB ext2` filesystem exposes an unattended audio appliance to filesystem corruption on wall-switch power-off for zero functional benefit.
3. **Resolution of the `piCore-7.0` `36 MB` Reference:** Primary directory metadata for `http://tinycorelinux.net/7.x/armv6/releases/RPi/` confirms `piCore-7.0.zip` is **`36,034,980` bytes** (`34.37 MiB`), containing a raw SD image with Linux `4.1.13`, `glibc 2.22`, `BusyBox 1.24.1`, and `MicroPython 1.5.2-35` (no ALSA, no FLAC, no audio daemon). Modern 64-bit `piCorePlayer 11.1.0` is `100,730,844` bytes compressed (`226,492,416` bytes expanded), whereas mAOS RC1 compressed ARM64 images are already `33.6 MB` (Pi5), `34.9 MB` (Pi4), and `41.9 MB` (CM4).

---

## 3. Dependencies & Licensing

| Option | Core Licenses | Redistribution Obligations for mAOS (`MIT-0` Repo) |
|---|---|---|
| **Buildroot `cpio.xz` RAM-root** | Linux (`GPLv2`), BusyBox (`GPLv2`), `alsa-lib` (`LGPLv2.1`), Dropbear (`MIT`), mAOS code (`MIT-0`) | Run `make legal-info` before publishing binary `.img.xz` releases (Issue `#11`); provide exact source tarball/commit bundle for `GPLv2`/`LGPLv2.1` packages. Zero copyleft contagion onto standalone `MIT-0` binaries (`maos-ui`, `maos-pcm`). |
| **Alpine `diskless` (`myMPDos` pattern)** | Linux (`GPLv2`), `musl` (`MIT`), BusyBox (`GPLv2`), `apk-tools` (`GPLv2`), optional `mpd` (`GPLv2+`) | Standard binary image source-offer compliance for unmodified Alpine APK packages; mAOS control plane remains `MIT-0`. |
| **Bare `piCore 17.0`** | Tiny Core scripts (`GPLv2`), Linux (`GPLv2`), `.tcz` extensions (per-extension GPL/LGPL/BSD) | Must audit every bundled `.tcz` individually (Tiny Core `.tcz.info` files are often incomplete on license text/source commit pins compared to Buildroot `legal-info` or Alpine `APKBUILD`s!). |
| **`gokrazy`** | `gokrazy` init/packer (`BSD-3-Clause`), Linux kernel (`GPLv2`) | Permissive userland; only kernel/firmware require standard GPLv2/redistributable binary notices. |

---

## 4. Interfaces & Reusable Elements

- **Directly Reusable Today in Buildroot:**
  - `BR2_TARGET_ROOTFS_CPIO=y` + `BR2_TARGET_ROOTFS_CPIO_XZ=y` (verifying kernel `CONFIG_BLK_DEV_INITRD=y` and `CONFIG_RD_XZ=y`) + custom `genimage` single-FAT32 config for Box B (`initramfs rootfs.cpio.xz followkernel` in `config.txt`, removing `root=/dev/mmcblk0p2` from `cmdline.txt`).
  - Custom `buildroot/config_cm4_dual_eth.txt` testing reduced headless GPU carveout (e.g. `gpu_mem=16`), `arm_64bit=1`, `dtoverlay=dwc2,dr_mode=host`, and removing unused `pcf85063a` I2C RTC overlay.
- **Reusable Patterns from `piCore` & `myMPDos`:**
  - Boot-partition declarative config (`bootstrap-simple.txt` / `maos-config.txt`) read into RAM at boot while keeping the FAT32 partition mounted `ro` (remounting `rw` only during one-time key export + `sync` + `umount`).
  - Warning lesson from `piCore` `mydata.tgz`: **Never** store Box A's mutable `collection.json` (favorites/history) in a shutdown-only tarball (`filetool.sh`), because audiophiles power off via rear rocker switches; Box A's mutable state belongs on an `fsync`-safe partition (`/mnt/music/.maos-state` or small `ext4` data partition with `ro` SquashFS/RAM OS!).

---

## 5. Measured vs Unknown Constraints

- **Verified (`D2`/`D3`):**
  - RC1 compressed `.img.xz` sizes: Pi5 `33,606,628 B`, Pi4 `34,850,020 B`, CM4 `41,891,652 B`.
  - Official `pCP 11.1.0` ARM64 image: `100,730,844 B` compressed (`226,492,416 B` expanded).
  - Historical `piCore-7.0.zip` (ARMv6): `36,034,980 B`.
  - Default `config_cm4io_64bit.txt` GPU carveout on 1 GiB CM4: `100 MiB` wasted.
- **Unknown (`BLOCKED: hardware / target boot`):**
  - Actual 60-second idle `MemAvailable`, kernel slab, and boot-to-ready wall time on physical Pi 4, Pi 5, and CM4 across Buildroot `cpio.xz`, Alpine `diskless`, and `piCore 17.0`.
  - Whether `piCore 17.0` ARM64 base + `net-modules` includes `r8169.ko` *and* `rtl_nic/rtl8168h-2.fw` out of the box without custom `.tcz` repacking.

---

## 6. Experiment & Reproducible Verification

- **Executed Host Verification (`D3`):**
  - Command: `python research/agy/verify_maos_architecture.py`
  - Observable: Verified `S05maos` default 50% `tmpfs` mount and `config_cm4io_64bit.txt` 100 MiB GPU carveout impacts across 1/2/4/8 GiB boards (`research/agy/results/verification_report.json`).
- **Next Target Spike (`D3`/`D4`, Blocked on Linux Build Host + Pi Hardware):**
  1. Build Box B `pi4`/`pi5` with `BR2_TARGET_ROOTFS_CPIO_XZ=y` + `gpu_mem=16` + `initramfs rootfs.cpio.xz followkernel`.
  2. Boot alongside bare `piCore 17.0` ARM64 and `Alpine 3.21 aarch64 diskless` on the same Pi 4.
  3. Record `cat /proc/mounts`, `MemAvailable` at `t=60s` idle, `systemd-analyze` / `printk` boot timestamp, and hard power-pull recovery over 10 cycles.

---

## 7. ADR-AGY-001 — OS, Rootfs & Persistence Architecture

- **Decision Recommendation:** **ADAPT Buildroot to `cpio.xz` `initramfs` RAM-Root for Box B (and RO SquashFS/initramfs + separate data mount for Box A)**; keep **Alpine `diskless` (`myMPDos` model)** as the #1 fallback if package-managed `MPD` is chosen; **DEFER/REJECT migrating to bare `piCore` `.tcz`** unless Claude's spike demonstrates a concrete measured advantage over Buildroot `cpio.xz` and Alpine `diskless`.
- **Rationale:** Buildroot `cpio.xz` delivers 100% RAM-resident execution, single-FAT32 read-only boot media, `make legal-info` license provenance (solving Issue `#11`), exact `r8169` + `rtl_nic` CM4 dual-LAN driver control, and unified ARM64 + x86-64 UEFI recipes **without abandoning the existing CI pipeline or adopting Tiny Core's manual `.tcz` packaging**.
- **Counterargument:** Buildroot compiles packages from source (~25–45 min cold CI build without ccache), whereas `piCore` or `Alpine diskless` assembles images from prebuilt binary packages in `<60 seconds`. *(Mitigation: Alpine `diskless` `mkimage` provides fast binary assembly WITH automated security repos and x86-64 parity if build speed outweighs custom Buildroot minimalism.)*
- **Next Validation Gate:** Same-board Pi 4 boot comparison (`Buildroot cpio.xz` vs `Alpine diskless` vs `piCore 17.0`): verify `rootfs` mount type, `MemAvailable`, `r8169` CM4 NIC probe, and power-cut survival.
