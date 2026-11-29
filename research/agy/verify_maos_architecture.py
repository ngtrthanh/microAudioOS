#!/usr/bin/env python3
"""
AGY Independent Verification Suite for microAudioOS (Gate 0B - Issue #19)
License: MIT-0

Reproducibly audits source-level mathematical, protocol, parser, and metadata
invariants in mAOS without requiring physical target hardware or fabricating
acoustic/timing measurements.
"""

from __future__ import annotations

import json
import pathlib
import re
import struct
import sys
from dataclasses import asdict, dataclass


REPO_ROOT = pathlib.Path(__file__).resolve().parents[2]


@dataclass
class BoardMemoryScenario:
    board: str
    physical_ram_mib: int
    gpu_carveout_mib: int
    kernel_reserved_est_mib: int
    visible_ram_kib: int
    default_dev_shm_kib: int
    local_flac_max_wav_mib: float
    remote_b_max_wav_mib: float
    max_duration_24_96_min: float
    max_duration_24_192_min: float
    max_duration_32_384_sec: float
    can_play_25min_24_96_local: bool


def simulate_memory_budgets() -> dict:
    """
    Exact integer math from scripts/play.sh (lines 26-34), scripts/receive.sh
    (lines 26-32), and buildroot/build-image.sh S05maos (default tmpfs = 50% visible RAM).
    """
    scenarios: list[BoardMemoryScenario] = []
    # Note: board/raspberrypi/config_cm4io_64bit.txt sets gpu_mem_1024=100 on 1 GiB CM4;
    # larger boards default to 76 MiB/64 MiB VC4 carveout + ~36-48 MiB kernel text/slab.
    configs = [
        ("CM4 1 GiB (Box A default config_cm4io_64bit.txt)", 1024, 100, 36),
        ("CM4 2 GiB (Box A)", 2048, 76, 44),
        ("CM4/Pi4 4 GiB", 4096, 76, 56),
        ("Pi4/Pi5 8 GiB", 8192, 76, 72),
    ]
    rate_24_96_bps = 96000 * 2 * 3       # 576,000 bytes/sec
    rate_24_192_bps = 192000 * 2 * 3     # 1,152,000 bytes/sec
    rate_32_384_bps = 384000 * 2 * 4     # 3,072,000 bytes/sec
    symphony_25min_24_96_mib = (25 * 60 * rate_24_96_bps + 44) / (1024 * 1024)

    for name, phys_mib, gpu_mib, kern_mib in configs:
        visible_mib = phys_mib - gpu_mib - kern_mib
        visible_kib = visible_mib * 1024
        # Linux mm/shmem.c default tmpfs mount without size= option is 50% of visible RAM
        shm_kib = visible_kib // 2

        # play.sh lines 29-32 (local mode): free = shm_kib < MemAvailable, limit = (free - 131072) // 2
        local_limit_kib = min((shm_kib - 131072) // 2, 2097151)
        local_limit_bytes = max(0, local_limit_kib * 1024)

        # receive.sh lines 30-31 (Box B remote mode): limit = (shm_kib - 131072) * 1024, capped at 2 GiB - 1
        remote_limit_bytes = min(max(0, (shm_kib - 131072) * 1024), 2147483647)

        scenarios.append(
            BoardMemoryScenario(
                board=name,
                physical_ram_mib=phys_mib,
                gpu_carveout_mib=gpu_mib,
                kernel_reserved_est_mib=kern_mib,
                visible_ram_kib=visible_kib,
                default_dev_shm_kib=shm_kib,
                local_flac_max_wav_mib=round(local_limit_bytes / (1024 * 1024), 2),
                remote_b_max_wav_mib=round(remote_limit_bytes / (1024 * 1024), 2),
                max_duration_24_96_min=round(local_limit_bytes / rate_24_96_bps / 60.0, 2),
                max_duration_24_192_min=round(local_limit_bytes / rate_24_192_bps / 60.0, 2),
                max_duration_32_384_sec=round(local_limit_bytes / rate_32_384_bps, 1),
                can_play_25min_24_96_local=(local_limit_bytes / (1024 * 1024)) >= symphony_25min_24_96_mib,
            )
        )

    # Boundary contradiction proof between play.sh and receive.sh in local mode:
    # Suppose /dev/shm has 399,360 KiB (390 MiB) free and MemAvailable is 700,000 KiB.
    free0_kib = 399360
    play_limit_kib = (free0_kib - 131072) // 2  # 134,144 KiB
    wav_size_bytes = play_limit_kib * 1024      # 137,363,456 bytes (passes play.sh ulimit -f)
    # After play.sh writes track.wav + 4 KiB tmpfs dentry/metadata overhead:
    shm_after_decode_kib = free0_kib - play_limit_kib - 4  # 265,212 KiB
    receive_limit_bytes = (shm_after_decode_kib - 131072) * 1024  # 137,359,360 bytes

    return {
        "reference_25min_24_96_wav_mib": round(symphony_25min_24_96_mib, 2),
        "board_scenarios": [asdict(s) for s in scenarios],
        "local_mode_double_copy_boundary_bug": {
            "initial_shm_free_kib": free0_kib,
            "play_sh_limit_bytes": wav_size_bytes,
            "wav_size_bytes": wav_size_bytes,
            "play_sh_allows_decode": wav_size_bytes <= play_limit_kib * 1024,
            "shm_free_after_decode_kib": shm_after_decode_kib,
            "receive_sh_limit_bytes": receive_limit_bytes,
            "receive_sh_accepts_staged_wav": wav_size_bytes <= receive_limit_bytes,
            "defect_confirmed": (wav_size_bytes <= play_limit_kib * 1024) and (wav_size_bytes > receive_limit_bytes),
        },
    }


def maos_parse_wave(blob: bytes) -> tuple[bool, str]:
    """Exact port of engine/pcm.c parse() (lines 23-51)."""
    limit = 0x7FFFFFFF
    pcm_guid = bytes([1, 0, 0, 0, 0, 0, 16, 0, 128, 0, 0, 170, 0, 56, 155, 113])
    n = len(blob)
    if n < 12 or n > limit or blob[:4] != b"RIFF" or blob[8:12] != b"WAVE":
        return False, "invalid RIFF size or type"
    riff_len = struct.unpack_from("<I", blob, 4)[0]
    if riff_len + 8 != n:
        return False, "invalid RIFF size or type"

    pos = 12
    fmt_count = 0
    data_count = 0
    channels = rate = align = bits = valid = 0
    data = b""

    while pos < n:
        if n - pos < 8:
            return False, "truncated chunk header"
        cid = blob[pos : pos + 4]
        clen = struct.unpack_from("<I", blob, pos + 4)[0]
        pos += 8
        if clen > n - pos or ((clen & 1) and clen == n - pos):
            return False, "truncated chunk or padding"
        body = blob[pos : pos + clen]
        if cid == b"fmt ":
            if fmt_count > 0 or clen < 16:
                return False, "invalid fmt chunk"
            fmt_count += 1
            wtype, channels, rate, byte_rate, align, bits = struct.unpack_from("<HHIIHH", body, 0)
            valid = bits
            if wtype == 0xFFFE:
                if clen < 40:
                    return False, "unsupported extensible format"
                cb_size = struct.unpack_from("<H", body, 16)[0]
                if cb_size < 22 or cb_size + 18 > clen or body[24:40] != pcm_guid:
                    return False, "unsupported extensible format"
                valid, mask = struct.unpack_from("<HI", body, 18)
                if mask not in (0, 3):
                    return False, "unsupported stereo channel map"
            elif wtype != 1:
                return False, "not integer PCM"
            if (
                channels != 2
                or rate < 8000
                or rate > 384000
                or bits not in (16, 24, 32)
                or align != 2 * bits // 8
                or byte_rate != rate * align
                or not (valid == bits or (bits == 32 and valid == 24))
            ):
                return False, "unsupported or inconsistent PCM parameters"
        elif cid == b"data":
            if data_count > 0:
                return False, "duplicate data chunk"
            data_count += 1
            data = body
        pos += clen + (clen & 1)

    if not fmt_count or not data_count or len(data) == 0 or len(data) % align != 0:
        return False, "missing or incomplete PCM frames"
    if bits == 32 and valid == 24:
        for i in range(0, len(data), 4):
            if data[i] != 0:
                return False, "nonzero padding in 24-in-32 PCM"
    return True, f"OK rate={rate} ch={channels} bits={bits} valid={valid}"


def make_chunk(cid: bytes, payload: bytes) -> bytes:
    return cid + struct.pack("<I", len(payload)) + payload + (b"\x00" if len(payload) % 2 else b"")


def make_riff(*chunks: bytes) -> bytes:
    inner = b"WAVE" + b"".join(chunks)
    return b"RIFF" + struct.pack("<I", len(inner)) + inner


def audit_pcm_parser_edge_cases() -> list[dict]:
    pcm_guid = bytes([1, 0, 0, 0, 0, 0, 16, 0, 128, 0, 0, 170, 0, 56, 155, 113])

    # 1. Valid 1-channel Mono 24/96 remaster (e.g., Blue Note / Callas / Gould 1955 mono FLAC decoded by flac -d)
    mono_fmt = struct.pack("<HHIIHH", 1, 1, 96000, 96000 * 3, 3, 24)
    mono_wav = make_riff(make_chunk(b"fmt ", mono_fmt), make_chunk(b"data", b"\x00" * 12))

    # 2. Valid 2-channel WAVEFORMATEXTENSIBLE with SPEAKER_SIDE_LEFT|SPEAKER_SIDE_RIGHT (0x600) from DAW export
    ext_side_fmt = struct.pack("<HHIIHH", 0xFFFE, 2, 96000, 96000 * 6, 6, 24) + struct.pack("<HHI", 22, 24, 0x600) + pcm_guid
    ext_side_wav = make_riff(make_chunk(b"fmt ", ext_side_fmt), make_chunk(b"data", b"\x00" * 12))

    # 3. Valid 24-in-32 extensible with studio LSB dither/provenance bit in byte 0
    ext_24in32 = struct.pack("<HHIIHH", 0xFFFE, 2, 96000, 96000 * 8, 8, 32) + struct.pack("<HHI", 22, 24, 3) + pcm_guid
    dither_lsb_wav = make_riff(make_chunk(b"fmt ", ext_24in32), make_chunk(b"data", b"\x01\x00\x00\x00" * 2))

    # 4. Standard FFmpeg Lavf 18-byte fmt chunk (cbSize=0) WAVE_FORMAT_PCM 24/96 stereo
    ffmpeg_fmt18 = struct.pack("<HHIIHHH", 1, 2, 96000, 96000 * 6, 6, 24, 0)
    ffmpeg_wav = make_riff(make_chunk(b"fmt ", ffmpeg_fmt18), make_chunk(b"data", b"\x00" * 12))

    cases = [
        ("Mono 24/96 FLAC->WAV (1ch historical jazz/classical master)", mono_wav),
        ("Stereo 24/96 WAVEFORMATEXTENSIBLE mask=0x600", ext_side_wav),
        ("Stereo 24-in-32 with nonzero LSB dither/flag byte", dither_lsb_wav),
        ("FFmpeg 18-byte fmt chunk (cbSize=0) 24/96 stereo", ffmpeg_wav),
    ]
    results = []
    for label, wav in cases:
        ok, msg = maos_parse_wave(wav)
        results.append({"case": label, "accepted_by_maos_pcm": ok, "parser_response": msg})
    return results


def audit_usb_alsa_buffer_clamping() -> list[dict]:
    """
    Linux sound/usb/pcm.c preallocates 64 KiB default up to 1024 KiB max ring buffer
    unless enlarged. Computes maximum achievable ALSA buffer_time_us for S32_LE stereo.
    """
    max_ring_bytes = 1024 * 1024  # 1 MiB standard ALSA prealloc ceiling
    rows = []
    for rate in (44100, 96000, 192000, 384000):
        bytes_per_sec = rate * 2 * 4  # stereo S32_LE (4 bytes/sample)
        max_buffer_us = int((max_ring_bytes / bytes_per_sec) * 1_000_000)
        rows.append(
            {
                "rate_hz": rate,
                "s32_le_stereo_bytes_per_sec": bytes_per_sec,
                "max_1mib_ring_buffer_us": max_buffer_us,
                "balanced_500ms_honored": max_buffer_us >= 500_000,
                "quiet_pinned_1000ms_honored": max_buffer_us >= 1_000_000,
            }
        )
    return rows


def audit_flac_vorbis_multi_tag_loss() -> dict:
    """
    Verifies ui/flac.go line 55 behavior (`if v!=""&&tags[k]==""{tags[k]=v}`):
    standard classical Vorbis comments store multiple ARTIST or COMPOSER or GENRE fields;
    mAOS silently drops all occurrences after the first.
    """
    flac_go = (REPO_ROOT / "ui" / "flac.go").read_text(encoding="utf-8")
    drops_subsequent_tags = 'tags[k]==""' in flac_go
    sample_vorbis_fields = [
        "TITLE=Symphony No. 5 in C-sharp minor: I. Trauermarsch",
        "COMPOSER=Gustav Mahler",
        "ARTIST=Wiener Philharmoniker",
        "ARTIST=Leonard Bernstein",
        "GENRE=Classical",
        "GENRE=Symphony",
    ]
    parsed_by_maos: dict[str, str] = {}
    for entry in sample_vorbis_fields:
        k, v = entry.split("=", 1)
        if v and k not in parsed_by_maos:
            parsed_by_maos[k] = v
    return {
        "ui_flac_go_first_tag_wins_pattern_present": drops_subsequent_tags,
        "input_vorbis_comments": sample_vorbis_fields,
        "retained_by_maos": parsed_by_maos,
        "dropped_values": ["ARTIST=Leonard Bernstein", "GENRE=Symphony"],
    }


def audit_source_files() -> dict:
    play_sh = (REPO_ROOT / "scripts" / "play.sh").read_text(encoding="utf-8")
    pcm_c = (REPO_ROOT / "engine" / "pcm.c").read_text(encoding="utf-8")
    main_go = (REPO_ROOT / "ui" / "main.go").read_text(encoding="utf-8")
    build_sh_path = REPO_ROOT / "buildroot" / "build-image.sh"
    build_sh = build_sh_path.read_text(encoding="utf-8") if build_sh_path.exists() else ""

    return {
        "pcm_c_hardcodes_stereo_only": "w->channels!=2" in pcm_c,
        "pcm_c_closes_alsa_every_track": "snd_pcm_drain(pcm)" in pcm_c and "snd_pcm_close(pcm)" in pcm_c,
        "pcm_c_lacks_signal_handler": "sigaction" not in pcm_c and "signal(" not in pcm_c,
        "main_go_wipes_entire_queue_on_single_track_error": bool(
            re.search(r'Phase="ERROR".*Queue=\[\]Track\{\}', main_go)
        ),
        "build_image_mounts_default_50pct_tmpfs": "mount -t tmpfs -o mode=1777,nosuid,nodev tmpfs /dev/shm" in build_sh,
        "play_sh_runs_per_track_ssh": "ssh -T" in play_sh,
    }


def main() -> int:
    report = {
        "suite": "AGY Gate 0B Source & Mathematical Verification",
        "python_version": sys.version.split()[0],
        "source_invariants": audit_source_files(),
        "memory_budget_analysis": simulate_memory_budgets(),
        "pcm_parser_edge_cases": audit_pcm_parser_edge_cases(),
        "usb_alsa_buffer_clamping": audit_usb_alsa_buffer_clamping(),
        "flac_vorbis_multi_tag_audit": audit_flac_vorbis_multi_tag_loss(),
    }
    out_dir = pathlib.Path(__file__).resolve().parent / "results"
    out_dir.mkdir(parents=True, exist_ok=True)
    out_file = out_dir / "verification_report.json"
    out_file.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    print(json.dumps(report, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
