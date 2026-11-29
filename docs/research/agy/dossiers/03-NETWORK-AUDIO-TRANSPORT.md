# Subsystem Dossier 03 — Network Audio Transport & Endpoint Control

- **Subsystem:** Box A (Server) ↔ Box B (Endpoint) Audio Data Transport, Clock Domain Ownership, Cancellation & Interoperability
- **Evidence Depth:** `D2` (Source inspection of `scripts/play.sh`, `scripts/receive.sh`, `docs/STOP-DESIGN.md`, `buildroot/netsetup.sh` + protocol teardowns of RAAT, NAA, Diretta, SlimProto, MPD, Snapcast, OpenHome) + `D3` (`verify_maos_architecture.py`); `D4` (`BLOCKED: physical CM4 ↔ Pi4/Pi5 10.77.0.0/24 link & DS-10 EVO UPnP/USB measurement`)
- **Primary References Inspected (Pinned):**
  - mAOS `scripts/play.sh`, `scripts/receive.sh`, `docs/STOP-DESIGN.md`, `buildroot/netsetup.sh` (`a611f38`)
  - Diretta Protocol (`diretta.link`, Host/Target IPv6 Link-Local UDP / `CycleTime` / Diretta Alta DPDK)
  - Signalyst HQPlayer NAA (`signalyst.com/network-audio-adapter/`, `networkaudiod` v5/v6)
  - Roon `RAAT` (`help.roonlabs.com`, TCP stream/control + UDP `:9003` discovery, endpoint clock master)
  - Lyrion `SlimProto` (`TCP :3483` + HTTP audio pull), `MPD` (`TCP :6600` + HTTP pull / `proxy` plugin)
  - `upmpdcli` + OpenHome `ohNet` (`lesbonscomptes.com/upmpdcli/`, BSD/GPLv2+), `Snapcast` (`github.com/badaix/snapcast`, GPLv3), `JPLAY FEMTO`, `Antipodes AMSv5`, `Taiko XDMS`, `Melco PLAYER` port

---

## 1. Component Boundaries & Transport Paradigms

There are **three fundamentally different physics/engineering hypotheses** across the 26 surveyed products for minimizing network-related disturbance at the DAC endpoint:

```mermaid
flowchart TD
  subgraph P1["Paradigm 1: Pre-Play Bulk RAM Stage (mAOS, Euphony Album-RAM)"]
    A1["Box A Server"] -- "Burst transfer BEFORE play (0 audio packets during track)" --> B1["Box B RAM Arena"]
    B1 --> DAC1["Async USB DAC (Local Crystal Master)"]
  end

  subgraph P2["Paradigm 2: Endpoint-Clocked Async Pull / Ring Buffer (RAAT, NAA, MPD HTTP, OpenHome, SlimProto)"]
    A2["Box A HTTP/TCP Media Store"] <-- "Steady small TCP pulls paced by DAC consumption" --> B2["Box B Ring Buffer (2-32 MiB)"]
    B2 --> DAC2["Async USB DAC (Local Crystal Master)"]
  end

  subgraph P3["Paradigm 3: Constant Microsecond Packet Cadence (Diretta IPv6 UDP / DPDK)"]
    A3["Host Pacer"] -- "Fixed high-rate micro-packets (constant NIC/CPU current)" --> B3["Target Minimal Buffer"]
    B3 --> DAC3["Async USB / I2S DAC"]
  end
```

---

## 2. Mechanism-Level Comparison of Transport Protocols

| Protocol / System | Wire Layer & Ports | Who Owns Sample Clock? | Network Traffic *During* Track | Gapless & Instant Stop (`<50 ms`) | License & Openness | Fatal / Practical Constraint for mAOS |
|---|---|---|---|---|---|---|
| **mAOS RC1 `SSH + stdin`** (`a611f38`) | `ssh -T` (`chacha20`/`aes`) → `receive.sh` (`head -c` + `sha256sum`) | DAC USB UAC2 async clock | `0` audio bytes during track, **100% burst between tracks** | **BROKEN:** No gapless; killing `ssh` orphans `maos-pcm`; `STOP-DESIGN.md` needs 2nd SSH login | `MIT-0` + OpenSSH (`BSD`) + Dropbear (`MIT`) | Per-track process teardown destroys gapless, DAC lock, and stop responsiveness; encrypts PCM over an already physically isolated 30 cm Ethernet cable! |
| **Persistent Pull + Double-Slot RAM Prefetch** *(AGY Proposal)* | Persistent TCP control socket (`10.77.0.2:7700`) + HTTP/raw pull on `10.77.0.1` | DAC USB UAC2 async clock | **`0` bytes during track in Full-Album RAM mode**; nonzero background I/O during prefetch window in Double-Slot mode | **Design Target:** fast socket `STOP`/`PAUSE`/`SEEK` + continuous ALSA `hw:` (`D4` verify) | `MIT-0` (or `MPD` HTTP pull `GPLv2+` separate binary) | Must benchmark Full-Album vs Double-Slot vs Ring separately on hardware. |
| **MPD on B + HTTP Stream from A** | Control: `TCP :6600` (A→B); Audio: `HTTP GET` (B pulls FLAC/WAV from A) | DAC USB UAC2 async clock | Paced TCP reads (or pre-staged `/dev/shm` URL on B) | **Documented:** socket control + gapless (`D4` verify) | `GPLv2+` (`mpd` binary on B), `MIT-0` Go client on A | Zero SSH overhead; B decodes FLAC in C (`libFLAC`), cutting network bytes vs uncompressed WAV. |
| **HQPlayer NAA (`networkaudiod`)** | Proprietary binary over TCP/UDP | DAC local clock | Continuous low-overhead packet stream | **Documented** | **Proprietary** (requires paid HQPlayer license) | Unusable as standalone mAOS transport without Signalyst license. |
| **Diretta (`Host` → `Target`)** | Link-Local **IPv6 UDP** (or `DPDK` poll-mode L2) at constant `CycleTime` | Target DAC clock feedback to Host | **Intentionally continuous** micro-packets to flatten Target `dI/dt` power draw | **Documented** | **Proprietary SDK** (commercial manufacturer license required) | Closed proprietary protocol; represents an opposing continuous-cadence hypothesis vs pre-play RAM staging. |
| **Roon `RAAT`** | `TCP` control+audio + `UDP :9003` discovery | Endpoint DAC clock pulls via flow control | Paced TCP chunks | **Documented** | **Proprietary** (`Roon Bridge` binary / SDK partner only) | Closed proprietary ecosystem. |
| **UPnP/OpenHome Media Server + Control Point** *(vs `upmpdcli` Renderer)* | HTTP PCM/FLAC pull + SOAP/UPnP eventing | Renderer / DAC local clock | Paced HTTP GET | **Documented** (OpenHome stores gapless queue on renderer) | `MinimServer`/`Gerbera`/`ohNet` (`BSD`/`GPL`) | **Peer-review correction:** Driving DS-10 EVO's native Ethernet input requires a **Media Server + Control Point** on A (`upmpdcli` is a renderer frontend for MPD on B, not an external control point!). |
| **Snapcast (`badaix`)** | Custom binary framing over TCP (`:1704`/`:1705`) with FLAC/PCM | Server clock! Clients drop/insert samples to match server time | Continuous timestamped chunks | **YES** | `GPLv3` | **Violates mAOS Invariant #1** for single-DAC listening if clock-drift sample drop/duplication triggers. Defer to multiroom only. |

### Key Technical Insight: Why Encrypting Uncompressed WAV Over `10.77.0.0/24` SSH Hurts mAOS Twice
1. **Uncompressed WAV vs Native FLAC Transfer:** Decoding FLAC on Box A (`CM4`) turns a `300 MiB` FLAC album movement into an `824 MiB` WAV *before* network transfer—forcing Box A's `50%` `/dev/shm` ceiling to choke (Defect `AGY-F01`) and transferring **2.5×–3× more bytes** across Ethernet than transferring verified FLAC (which already contains an embedded `STREAMINFO` MD5 of raw uncompressed audio samples!).
2. **Per-Track SSH Handshake + Cipher Burn:** On an isolated point-to-point cable (`10.77.0.1 ↔ 10.77.0.2` with no router switch in between), running `ssh` stream encryption + two full-file `sha256sum` passes burns hundreds of milliseconds of CPU/memory bandwidth between movements, whereas a **persistent mutually authenticated socket** (e.g., Ed25519 or PSK HMAC/TLS session established *once* at boot, or WireGuard kernel link if encryption is desired) has **zero per-track handshake latency** and instant `<5 ms` out-of-band `STOP` cancellation.

---

## 3. Dependencies & Licensing

- **Native Persistent Daemon (`maos-engine`) or MPD Control Client:** `MIT-0` in Go (`net/http` + `net` standard library — zero external Go dependencies!).
- **UPnP AV / OpenHome Media Server + Control Point for DS-10 EVO Native Network Reference:** Serving FLAC/WAV from Box A via a UPnP Media Server (`MinimServer`, `Gerbera`, `MiniDLNA`, or Go HTTP DIDL-Lite feed) driven by an OpenHome/UPnP Control Point (`upplay`, `GN Control`, etc. — *not* `upmpdcli`, which is a renderer frontend) unlocks the separate **DS-10 EVO native Ethernet system reference** in `docs/DAC-DS10-EVO.md` line 5!

---

## 4. Measured vs Unknown Constraints

- **Verified (`D2`/`D3`):**
  - Claude's `STOP-DESIGN.md` x86 host test already proved `kill -TERM` on `ssh -T` leaves remote playback running on Dropbear.
  - `buildroot/netsetup.sh` correctly distinguishes `bcmgenet` (Pi4/CM4 onboard) and `macb` (Pi5 RP1 onboard) from PCIe `r8169` (`ETH1` on Waveshare CM4 carrier), waiting up to 15s for PCIe NIC enumeration.
- **Unknown (`BLOCKED: physical hardware & instrumentation`):**
  - Actual throughput (`MB/s`) and CPU/thermal cost of point-to-point `10.77.0.0/24` transfer on CM4 `RTL8111H` ↔ Pi4/Pi5.
  - Whether "0 packets during track (RAM pre-stage)" vs "steady HTTP pull" vs "DS-10 EVO native Ethernet input" produces any measurable difference above instrument noise floor (`THD+N`, jitter sidebands, USB common-mode current) on the Gold Note DS-10 EVO.

---

## 5. Experiment & Reproducible Verification

- **Executed (`D2`/`D3`):** Audited `play.sh`, `receive.sh`, `netsetup.sh`, and `STOP-DESIGN.md`; verified `/dev/shm` bottleneck in `verify_maos_architecture.py`.
- **Next Target Experiment (`D4`):**
  1. Measure `time-to-first-audio`, inter-track gap (`ms`), and `STOP` latency (`ms`) across:
     - Current RC1 `play.sh` (`SSH + WAV`),
     - Headless `MPD` on B pulling HTTP FLAC from A (`maos-ui` serving `/media/:id`),
     - Whole-Album / Double-Slot RAM pre-stage on B (`0` packets during track, gapless across tracks).
  2. Compare against **DS-10 EVO Native Ethernet UPnP** (`docs/DAC-DS10-EVO.md` mandatory baseline #1).

---

## 6. ADR-AGY-003 — Server-to-Endpoint Transport & Cancellation

- **Decision Recommendation:** **REPLACE one-shot `ssh -T` stdin pipes (`play.sh`/`receive.sh`/`STOP-DESIGN.md`) with a Persistent Control + Prefetch Channel** (either **MPD TCP `:6600` + HTTP media pull/RAM-preload** or **Persistent `maos-engine` TCP daemon on `10.77.0.2` with boot-provisioned token/mTLS**). Simultaneously **BUILD/ENABLE a lightweight read-only HTTP/UPnP media stream on Box A** so the Gold Note DS-10 EVO's native Ethernet streamer can be tested as Baseline Control 0.
- **Counterargument:** "SSH avoids writing network authentication code." *Rebuttal:* Box B sits on a dedicated point-to-point `10.77.0.0/24` cable (or can use `ssh -M` ControlMaster persistent multiplexing / kernel WireGuard / 32-byte HMAC bearer token over TLS from Go's stdlib `crypto/tls` in ~40 LoC), eliminating per-track process spawning and orphaned audio processes without sacrificing security.
- **Next Validation Gate:** Demonstrate `<20 ms` `STOP`/`PAUSE`, zero orphan processes on cable pull (`TCP_USER_TIMEOUT` / lease heartbeat), and `<1 ms` (0-sample) gapless transition over `10.77.0.0/24`.
