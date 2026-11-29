# Subsystem Dossier 05 — Scheduling, CPU Isolation, IRQ Routing & Power Policy

- **Subsystem:** Kernel Preemption, CPU Topology & Affinity (`cpuset`), Hardware Interrupt (`IRQ`) Steering, `cpufreq` Governors & Thermal Safety
- **Evidence Depth:** `D2` (Source inspection of `engine/pcm.c`, `docs/AUDIO-PROFILES.md`, Linux ARM64 topology/IRQ docs, and mechanism teardowns of AudioLinux, Snakeoil OS, GentooPlayer, Euphony, RuneAudio/`rAudio`, Process Lasso, Fidelizer, AudiophileOptimizer); `D4` (`BLOCKED: physical Pi4/Pi5/CM4 `/proc/interrupts`, wakeup, thermal & analog noise measurement`)
- **Primary References Inspected (Pinned):**
  - mAOS `engine/pcm.c` (lines 52–71), `docs/AUDIO-PROFILES.md`, `docs/INDUSTRY-ROADMAP.md` (line 13) at RC1 `a611f38`
  - Linux Kernel Admin Guide: `docs.kernel.org/admin-guide/cpu-isolation.html`, `cgroup-v2` `cpuset`, `PREEMPT_DYNAMIC` / `PREEMPT_RT` (mainlined in Linux `6.12` LTS!)
  - AudioLinux (`rtirq`, `isolcpus`, `PREEMPT_RT`), GentooPlayer, Snakeoil OS (`cset shield`), Euphony (`Expert Settings` `cpuset`/`cpufreq`/`ethtool`), `rAudio` (`github.com/rern/rAudio` latency profiles)
  - Windows policy comparators: Process Lasso (`ProBalance`, `CPU Sets`, `Watchdog`, hybrid E-core rules), Fidelizer Pro (`MMCSS`), AudiophileOptimizer (`Server Core` stripping)

---

## 1. Component Boundaries & Linux Audio Execution Contention

```mermaid
flowchart TD
  subgraph Naive_RC1["mAOS RC1 'pinned' Profile (Incomplete Process-Only Affinity)"]
    CPU0_A["CPU 0: GIC Default IRQs (USB xHCI/dwc2 + Ethernet + Timer)"]
    CPU3_A["CPU 3: maos-pcm pinned here, BUT OS scheduler still places kworkers/dropbear/tasks on CPU 3!"]
    CPU0_A <-- "Cross-core cache/URB wakeup traffic" --> CPU3_A
  end

  subgraph Proper_Cpuset["Evidence-Based Cpuset + IRQ Partitioning (Linux cgroup v2 cpuset)"]
    HOUSE["Housekeeping Cores (CPU 0-1): NIC IRQs, SSH/Control, Kernel Workqueues"]
    USB_CORE["CPU 2: Dedicated USB xHCI IRQ Thread (if supported by GIC)"]
    AUD_CORE["CPU 3 (cpuset.cpus.exclusive): Audio Output Thread ONLY"]
    USB_CORE --> AUD_CORE
  end
```

---

## 2. Actual Mechanisms Used Across Surveyed Optimizers & Audio OSes

| Product / Tool | OS | Exact Kernel / Userspace Knobs Manipulated | Safety / Reversibility | Real Engineering Effect vs Marketing Risk |
|---|---|---|---|---|
| **AudioLinux** | Arch Linux | `PREEMPT_RT` (`CONFIG_PREEMPT_RT=y` — note: **mainlined in Linux 6.12 LTS!**), `isolcpus=`, `nohz_full=`, `rcu_nocbs=`, Rui Nuno Capela's **`rtirq`** (`SCHED_FIFO` prio 85–90 on `xhci_hcd` threaded IRQ) | Bootloader cmdline + menu rollback | **Genuine worst-case latency reduction** (`cyclictest` `<10 µs` max wakeup latency), crucial for low-buffer (`<5 ms`) DSP/Diretta; unmeasured acoustic effect on `500 ms` buffered async USB DACs. |
| **Snakeoil OS** | Ubuntu/Debian | Linux `cpuset` (`cset shield --cpu=3 --kthread=on`) moving movable userspace + unbound kernel threads to `system` cpuset | Live reversible without reboot! | **Superior to boot-time `isolcpus`** for A/B testing because `cgroup v2` `cpuset` (`cpuset.cpus.exclusive` / `partition=root`) can be toggled **between tracks without rebooting**! |
| **Euphony Stylus** | Custom Linux | `cpuset` isolation + `cpufreq` `scaling_min_freq` / `scaling_max_freq` clamping + `ethtool` EEE/coalesce/speed (`100 Mbps` vs `1 Gbps`) | Web UI `Expert Settings` + safe defaults | Clamping `scaling_min_freq == scaling_max_freq` (e.g., constant low/mid clock `1.0 GHz` vs turbo jumping `600 MHz ↔ 2.4 GHz`) reduces VRM load-step transients (`dI/dt`), *measurable on board power rails*, while staying thermally cool! |
| **`rAudio` (ex-RuneAudio)** | Arch ARM | Named `sysctl` presets (`vm.swappiness`, `kernel.sched_autogroup_enabled`, dirty writeback centisecs) + `cpufreq` governor | Instant preset switch | Note: legacy Linux CFS `sched_latency_ns` sysctls in old 2014 RuneAudio docs **were removed in Linux 6.6+ when `EEVDF` replaced `CFS`!** Any copy-paste of RuneAudio sysctls silently fails on modern `6.12` kernels! |
| **Process Lasso** | Windows | `ProBalance` dynamic background priority lowering, `CPU Sets` / persistent `SetProcessAffinityMask`, Intel P-core/E-core rules, **`Watchdog` auto-revert rules** | Rule engine with instant revert | **Best conceptual model for `μBrain`:** topology-aware core selection + automated Watchdog rollback if temperature or CPU threshold trips! |
| **Fidelizer / AudiophileOptimizer** | Windows | `MMCSS` priority, `NtSetTimerResolution`, stripping 50+ Windows GUI/telemetry services | Reversible (Fidelizer) / Destructive (AO) | Solves Windows-specific DPC/GUI bloat that **already does not exist** on a headless Buildroot/Alpine Linux image with 12 processes. **Warning lesson from AO:** never strip thermal, watchdog, or security drivers. |
| **mAOS RC1 (`a611f38`)** | Buildroot Linux | `Balanced` (500/125 ms), `Quiet` (1000/250 ms), `Pinned` (`sched_setaffinity` to highest CPU ID) | Per-track CLI flag | **Three flaws:** (1) `1000 ms` clamps at 192/384 kHz (`AGY-F04`); (2) `highest CPU ID` is blind to big.LITTLE / Intel hybrid E-cores (`AGY-F05`) and doesn't evacuate other tasks from that core; (3) ignores `/proc/irq/*/smp_affinity`. |

### Critical Technical Discovery: Linux 6.6+ `EEVDF` Scheduler & Linux 6.12 Mainline `PREEMPT_RT`
1. **Linux 6.6+ Replaced CFS with EEVDF (`Earliest Eligible Virtual Deadline First`):** Half the audiophile Linux scripts on the internet (including legacy RuneAudio and forum guides) tune `/proc/sys/kernel/sched_latency_ns` and `sched_min_granularity_ns`—**files that no longer exist in Linux `6.12` LTS**! Modern tuning uses `sched_setattr()` (`SCHED_FIFO` bounded priority or `EEVDF` latency-nice) and `cgroup v2` `cpuset` partitions.
2. **Linux 6.12 LTS Completed Mainline `PREEMPT_RT` + `PREEMPT_DYNAMIC`:** With `CONFIG_PREEMPT_DYNAMIC=y` (standard on modern x86_64 and ARM64), a *single* kernel binary can switch between `preempt=none`, `preempt=voluntary`, and `preempt=full` via boot parameter—eliminating the need to maintain separate kernel trees like legacy AudioLinux/GentooPlayer!
3. **ARM64 Pi 4 vs Pi 5 vs x86 Hybrid Topology Reality:**
   - **Pi 4 / CM4 (`BCM2711`):** Symmetric 4× Cortex-A72; `GIC-400` supports `/proc/irq/<N>/smp_affinity` routing of `xhci_hcd` (Pi 4 PCIe MSI) and `bcmgenet` IRQs across `CPU0–CPU3`. (Note: CM4 `dwc2` is an internal SoC SPI IRQ.)
   - **Pi 5 (`BCM2712` + `RP1`):** Symmetric 4× Cortex-A76; `RP1` southbridge delivers PCIe MSI-X interrupts for `macb` Ethernet and dual `xhci-hcd` controllers.
   - **RK3588 (P2) & Intel NUC 14/16 / Panther Lake (P2):** Asymmetric topologies! On Intel hybrid CPUs, **the highest logical CPU numbers are typically Gracemont/Skymont E-cores or LP-E cores**, whereas on RK3588 CPUs `0–3` are Cortex-A55 (`little`) and `4–7` are Cortex-A76 (`big`). Reading `/sys/devices/system/cpu/cpu*/cpu_capacity` and `topology/core_cpus_list` (SMT siblings) is mandatory!

---

## 3. Dependencies & Licensing

- Linux `cgroup v2` (`mount -t cgroup2 none /sys/fs/cgroup`), `/sys/devices/system/cpu/`, `/proc/interrupts`, `/sys/class/thermal/thermal_zone0/temp`: **100% native Linux kernel interfaces (`0` external packages, `MIT-0`)**.

---

## 4. Measured vs Unknown Constraints

- **Verified (`D2-source`):**
  - `engine/pcm.c` `pinned` profile is a process-only preset selecting `max(allowed_cpus)` without checking `cpu_capacity`, SMT siblings, or evacuating background threads.
  - `engine/pcm.c:96-99` logs negotiated `period_us`/`buffer_us`; actual Linux `6.12` USB buffer negotiation on target hardware is `Unknown` pending `D4`.
- **Unknown (`BLOCKED: hardware + APx555/oscilloscope`):**
  - Whether `cgroup v2` exclusive core partitioning, fixed steady `cpufreq`, or IRQ steering produces any statistically significant change in XRUN margin, board rail ripple, or Gold Note DS-10 EVO analog output spectrum.

---

## 5. ADR-AGY-005 — Resource, Scheduling, IRQ & Thermal Policy

- **Decision Recommendation:** **ADAPT mAOS Audio Profiles into Capability-Discovered, Cgroup-v2 Reversible Profiles with Hardware-Spec Thermal Guardrails (Tested After Baseline Playback Qualification):**
  1. **Keep `Balanced` (stock scheduler, stock IRQ, default governor) as Default.**
  2. **Upgrade Process-Only `max_cpu` to Optional `cgroup v2 cpuset` Partitioning:** Discover physical core topology via `/sys/devices/system/cpu/cpu*/topology/core_cpus_list` and `cpu_capacity`; in an experimental `Isolated Core` profile, place housekeeping/SSH/UI on housekeeping cores and give the audio output thread an exclusive physical core (`cpuset.cpus.partition = root`), reversible **between tracks without rebooting**.
  3. **Verify Requested vs Achieved `buffer_us`/`period_us` on Target (`D4`):** Log and flag any discrepancy between requested profile times and achieved `hw_params` on the target kernel + DAC so `μBrain` never compares two identically negotiated runs.
  4. **Add Euphony-Inspired Steady-Clock Candidate (Between-Track Experiment Only):** Test steady clock vs `schedutil`, governed by a **Process-Lasso-style Thermal Watchdog** using board-verified thermal/throttling thresholds (`vcgencmd get_throttled` / `/sys/class/thermal/` — calibrated from official Raspberry Pi specs rather than arbitrary magic numbers). Never disable kernel `thermal_zone` throttling.
- **Counterargument:** "On a 500 ms buffered async USB DAC, CPU affinity and governors cannot affect analog output unless XRUNs occur." *Rebuttal:* That is **precisely why mAOS frames these as falsifiable `μBrain` A/B experiments (`docs/INTELLIGENCE.md`) rather than audiophile dogma!** Making profiles genuinely distinct (fixing the 384 kHz clamping bug and using real `cgroup v2` isolation instead of fake one-way `sched_setaffinity`) ensures the experiment actually tests the hypothesis cleanly.
- **Next Validation Gate:** Verify `/sys/fs/cgroup/cpuset.*` exclusive partition creation & clean teardown on Linux `6.12`, plus `/proc/interrupts` delta verification on Pi 4 and Pi 5.
