#!/usr/bin/env python3
"""
AGY Independent Verification Suite for microAudioOS (Gate 0B - Issue #19, Rev 2)
License: MIT-0

Addresses peer-review feedback (#19 comment 7253131885):
1. Pins exact RC1 commit (a611f38d869c948990b530cdcbf76241ce1f7090) via git blob extraction
   and records SHA-256 digests of every audited source file.
2. Separates evidence depth explicitly into:
   - D3-executed: compiles/runs actual unmodified RC1 Go code (ui/flac.go, ui/ cross-OS vet)
     and, on POSIX hosts with a C compiler, compiles/runs actual RC1 engine/pcm.c.
   - D2-source: exact AST/pattern and kernel-source verification (including corrected F04).
   - D2-model: parameterized integer arithmetic model of play.sh/receive.sh (conditional on
     runtime MemAvailable, tmpfs mount options, GPU/kernel reservations, and page rounding).
3. Enforces strict assertions: exits non-zero if any verification assertion fails.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import pathlib
import re
import shutil
import struct
import subprocess
import sys
import tempfile
from dataclasses import asdict, dataclass


REPO_ROOT = pathlib.Path(__file__).resolve().parents[2]
DEFAULT_RC1_COMMIT = "a611f38d869c948990b530cdcbf76241ce1f7090"


def git_read_blob(commit: str, rel_path: str) -> bytes:
    proc = subprocess.run(
        ["git", "-C", str(REPO_ROOT), "show", f"{commit}:{rel_path}"],
        capture_output=True,
        check=True,
        timeout=15,
    )
    return proc.stdout


def git_list_tree(commit: str, subdir: str) -> list[str]:
    proc = subprocess.run(
        ["git", "-C", str(REPO_ROOT), "ls-tree", "-r", "--name-only", commit, subdir],
        capture_output=True,
        text=True,
        check=True,
        timeout=15,
    )
    return [line.strip() for line in proc.stdout.splitlines() if line.strip()]


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


@dataclass
class BoardMemoryModelRow:
    scenario_label: str
    assumed_physical_ram_mib: int
    assumed_gpu_carveout_mib: int
    assumed_kernel_reserved_mib: int
    modeled_visible_ram_kib: int
    modeled_default_dev_shm_kib: int
    modeled_local_flac_max_wav_mib: float
    modeled_box_a_decode_max_wav_mib: float
    modeled_max_duration_24_96_local_min: float
    modeled_max_duration_24_192_local_min: float
    modeled_plays_25min_24_96_local: bool


def verify_f01_memory_model() -> dict:
    """
    D2-model: Exact shell integer arithmetic from RC1 scripts/play.sh (lines 26-34)
    and scripts/receive.sh (lines 26-32) under S05maos default tmpfs mount (50% visible RAM).
    Conditional on actual runtime MemAvailable, tmpfs size, GPU/kernel reservations, and rounding.
    """
    rows: list[BoardMemoryModelRow] = []
    configs = [
        ("CM4 1 GiB (modeled with config_cm4io_64bit.txt gpu_mem_1024=100)", 1024, 100, 36),
        ("CM4 2 GiB (modeled illustrative baseline)", 2048, 76, 44),
        ("CM4/Pi4 4 GiB (modeled illustrative baseline)", 4096, 76, 56),
        ("Pi4/Pi5 8 GiB (modeled illustrative baseline)", 8192, 76, 72),
    ]
    rate_24_96_bps = 96000 * 2 * 3
    rate_24_192_bps = 192000 * 2 * 3
    symphony_25min_24_96_mib = (25 * 60 * rate_24_96_bps + 44) / (1024 * 1024)

    for label, phys_mib, gpu_mib, kern_mib in configs:
        visible_kib = (phys_mib - gpu_mib - kern_mib) * 1024
        shm_kib = visible_kib // 2
        local_limit_kib = min((shm_kib - 131072) // 2, 2097151)
        local_limit_bytes = max(0, local_limit_kib * 1024)
        box_a_remote_decode_kib = min(max(0, shm_kib - 131072), 2097151)
        box_a_remote_decode_bytes = box_a_remote_decode_kib * 1024

        rows.append(
            BoardMemoryModelRow(
                scenario_label=label,
                assumed_physical_ram_mib=phys_mib,
                assumed_gpu_carveout_mib=gpu_mib,
                assumed_kernel_reserved_mib=kern_mib,
                modeled_visible_ram_kib=visible_kib,
                modeled_default_dev_shm_kib=shm_kib,
                modeled_local_flac_max_wav_mib=round(local_limit_bytes / (1024 * 1024), 2),
                modeled_box_a_decode_max_wav_mib=round(box_a_remote_decode_bytes / (1024 * 1024), 2),
                modeled_max_duration_24_96_local_min=round(local_limit_bytes / rate_24_96_bps / 60.0, 2),
                modeled_max_duration_24_192_local_min=round(local_limit_bytes / rate_24_192_bps / 60.0, 2),
                modeled_plays_25min_24_96_local=(local_limit_bytes / (1024 * 1024)) >= symphony_25min_24_96_mib,
            )
        )

    # Boundary contradiction proof in local mode:
    free0_kib = 399360
    play_limit_kib = (free0_kib - 131072) // 2
    wav_size_bytes = play_limit_kib * 1024
    shm_after_decode_kib = free0_kib - play_limit_kib - 4
    receive_limit_bytes = (shm_after_decode_kib - 131072) * 1024

    play_ok = wav_size_bytes <= play_limit_kib * 1024
    recv_ok = wav_size_bytes <= receive_limit_bytes
    assert play_ok and not recv_ok, "Expected local-mode double-staging boundary failure"
    assert not rows[0].modeled_plays_25min_24_96_local, "1 GiB model should not fit 824 MiB WAV twice in 50% tmpfs"

    return {
        "evidence_level": "D2-model (conditional on runtime MemAvailable, tmpfs options, GPU/kernel carveout, and rounding)",
        "reference_25min_24_96_wav_mib": round(symphony_25min_24_96_mib, 2),
        "modeled_scenarios": [asdict(r) for r in rows],
        "local_double_staging_boundary_proof": {
            "initial_shm_free_kib": free0_kib,
            "play_sh_limit_bytes": wav_size_bytes,
            "play_sh_allows_decode": play_ok,
            "shm_free_after_copy1_and_4k_dentry_kib": shm_after_decode_kib,
            "receive_sh_limit_bytes": receive_limit_bytes,
            "receive_sh_accepts_copy2": recv_ok,
            "assertion_passed": True,
        },
    }


def build_minimal_flac_with_vorbis_tags(tags: list[str]) -> bytes:
    """Constructs a spec-valid binary FLAC stream with STREAMINFO + VORBIS_COMMENT."""
    # Block 0: STREAMINFO (not last block -> header byte 0x00, length 34)
    # 44100 Hz, 2ch, 16-bit, 44100 samples
    sr = 44100
    ch_minus_1 = 1
    bps_minus_1 = 15
    total_samples = 44100
    packed = (sr << 44) | (ch_minus_1 << 41) | (bps_minus_1 << 36) | total_samples
    streaminfo = struct.pack(">HH", 4096, 4096) + b"\x00" * 6 + struct.pack(">Q", packed) + b"\x00" * 16
    assert len(streaminfo) == 34
    b0 = bytes([0x00, 0x00, 0x00, 34]) + streaminfo

    # Block 4: VORBIS_COMMENT (last metadata block -> 0x80 | 4 = 0x84)
    vendor = b"AGY-Verify"
    vc = bytearray()
    vc += struct.pack("<I", len(vendor)) + vendor
    vc += struct.pack("<I", len(tags))
    for t in tags:
        raw = t.encode("utf-8")
        vc += struct.pack("<I", len(raw)) + raw
    n = len(vc)
    b4 = bytes([0x84, (n >> 16) & 0xFF, (n >> 8) & 0xFF, n & 0xFF]) + bytes(vc)
    return b"fLaC" + b0 + b4


def execute_d3_go_checks(rc1_commit: str) -> dict:
    """
    D3-executed: Extracts actual unmodified RC1 ui/flac.go and ui/ package from git
    and executes real Go compiler & test binaries.
    """
    go_bin = shutil.which("go")
    if not go_bin:
        return {"evidence_level": "NOT_RUN", "reason": "go toolchain not installed on host"}

    ver = subprocess.run([go_bin, "version"], capture_output=True, text=True, check=True, timeout=10).stdout.strip()
    flac_go_bytes = git_read_blob(rc1_commit, "ui/flac.go")

    # 1. Execute unmodified RC1 ui/flac.go enrichFLAC() on a binary multi-tag FLAC
    with tempfile.TemporaryDirectory() as tmp:
        tdir = pathlib.Path(tmp)
        (tdir / "go.mod").write_text("module agyverify\n\ngo 1.22\n", encoding="utf-8")
        (tdir / "flac.go").write_bytes(flac_go_bytes)

        sample_flac = build_minimal_flac_with_vorbis_tags(
            [
                "TITLE=Symphony No. 5",
                "COMPOSER=Gustav Mahler",
                "ARTIST=Wiener Philharmoniker",
                "ARTIST=Leonard Bernstein",
                "GENRE=Classical",
                "GENRE=Symphony",
            ]
        )
        (tdir / "sample.flac").write_bytes(sample_flac)

        harness = """package main

import (
	"encoding/json"
	"os"
	"testing"
)

type Track struct {
	ID, Title, Album, Artist, Format, AlbumArtist, Genre, Date, TrackNumber, DiscNumber, Composer string
	SampleRate, Channels, Bits                                                                    int
	Duration                                                                                      float64
	Bytes                                                                                         int64
	Cover                                                                                         bool
	path, cover                                                                                   string
}

func TestRC1FlacMultiValueDrop(t *testing.T) {
	tr := Track{path: "sample.flac"}
	enrichFLAC(&tr)
	if tr.SampleRate != 44100 || tr.Channels != 2 || tr.Bits != 16 {
		t.Fatalf("unexpected streaminfo: %+v", tr)
	}
	if tr.Artist != "Wiener Philharmoniker" {
		t.Fatalf("expected first ARTIST only, got %q", tr.Artist)
	}
	if tr.Genre != "Classical" {
		t.Fatalf("expected first GENRE only, got %q", tr.Genre)
	}
	b, _ := json.Marshal(map[string]any{
		"retained_artist": tr.Artist,
		"retained_genre":  tr.Genre,
		"composer":        tr.Composer,
		"sample_rate":     tr.SampleRate,
	})
	os.WriteFile("result.json", b, 0600)
}
"""
        (tdir / "flac_verify_test.go").write_text(harness, encoding="utf-8")
        run_test = subprocess.run([go_bin, "test", "-v"], cwd=tdir, capture_output=True, text=True, timeout=30)
        assert run_test.returncode == 0, f"D3 Go test failed:\n{run_test.stdout}\n{run_test.stderr}"
        parsed_result = json.loads((tdir / "result.json").read_text(encoding="utf-8"))

    # 2. Execute cross-OS go vet on complete unmodified RC1 ui/ directory
    with tempfile.TemporaryDirectory() as tmp_ui:
        uidir = pathlib.Path(tmp_ui)
        for rel in git_list_tree(rc1_commit, "ui"):
            sub = rel.removeprefix("ui/")
            dst = uidir / sub
            dst.parent.mkdir(parents=True, exist_ok=True)
            dst.write_bytes(git_read_blob(rc1_commit, rel))

        env_linux = {**os.environ, "CGO_ENABLED": "0", "GOOS": "linux", "GOARCH": "arm64"}
        vet_linux = subprocess.run([go_bin, "vet", "./..."], cwd=uidir, env=env_linux, capture_output=True, text=True, timeout=30)
        assert vet_linux.returncode == 0, f"Expected linux/arm64 go vet PASS, got:\n{vet_linux.stderr}"

        env_win = {**os.environ, "CGO_ENABLED": "0", "GOOS": "windows", "GOARCH": "amd64"}
        vet_win = subprocess.run([go_bin, "vet", "./..."], cwd=uidir, env=env_win, capture_output=True, text=True, timeout=30)
        assert vet_win.returncode != 0 and "import.go" in vet_win.stderr, "Expected windows/amd64 go vet FAIL in import.go"

    return {
        "evidence_level": "D3-executed (real unmodified RC1 Go code compiled and run)",
        "go_toolchain": ver,
        "f07_rc1_flac_go_executed": {
            "status": "CONFIRMED_DEFECT",
            "executed_output": parsed_result,
            "dropped_tags_verified": ["ARTIST=Leonard Bernstein", "GENRE=Symphony"],
        },
        "rc1_ui_cross_os_portability_executed": {
            "linux_arm64_go_vet_exit": vet_linux.returncode,
            "windows_amd64_go_vet_exit": vet_win.returncode,
            "unguarded_linux_syscalls_in_import_go_confirmed": True,
        },
    }


def make_chunk(cid: bytes, payload: bytes) -> bytes:
    return cid + struct.pack("<I", len(payload)) + payload + (b"\x00" if len(payload) % 2 else b"")


def make_riff(*chunks: bytes) -> bytes:
    inner = b"WAVE" + b"".join(chunks)
    return b"RIFF" + struct.pack("<I", len(inner)) + inner


def maos_parse_wave_model(blob: bytes) -> tuple[bool, str]:
    """D2-model port of RC1 engine/pcm.c parse() used when POSIX C compiler is unavailable."""
    limit = 0x7FFFFFFF
    pcm_guid = bytes([1, 0, 0, 0, 0, 0, 16, 0, 128, 0, 0, 170, 0, 56, 155, 113])
    n = len(blob)
    if n < 12 or n > limit or blob[:4] != b"RIFF" or blob[8:12] != b"WAVE":
        return False, "invalid RIFF size or type"
    if struct.unpack_from("<I", blob, 4)[0] + 8 != n:
        return False, "invalid RIFF size or type"
    pos = 12
    fmt_count = data_count = channels = rate = align = bits = valid = 0
    data = b""
    while pos < n:
        if n - pos < 8:
            return False, "truncated chunk header"
        cid, clen = blob[pos : pos + 4], struct.unpack_from("<I", blob, pos + 4)[0]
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
    return True, f"PCM rate={rate} channels={channels} bits={bits} valid={valid}"


def verify_pcm_cases(rc1_commit: str) -> dict:
    """
    Runs native C compilation (-DMAOS_INSPECT_ONLY) of RC1 engine/pcm.c on POSIX hosts
    (D3-executed), and verifies parity with the D2-model parser on all hosts.
    """
    pcm_guid = bytes([1, 0, 0, 0, 0, 0, 16, 0, 128, 0, 0, 170, 0, 56, 155, 113])
    mono_wav = make_riff(
        make_chunk(b"fmt ", struct.pack("<HHIIHH", 1, 1, 96000, 96000 * 3, 3, 24)),
        make_chunk(b"data", b"\x00" * 12),
    )
    ext_side_wav = make_riff(
        make_chunk(
            b"fmt ",
            struct.pack("<HHIIHH", 0xFFFE, 2, 96000, 96000 * 6, 6, 24) + struct.pack("<HHI", 22, 24, 0x600) + pcm_guid,
        ),
        make_chunk(b"data", b"\x00" * 12),
    )
    nonzero_lsb_wav = make_riff(
        make_chunk(
            b"fmt ",
            struct.pack("<HHIIHH", 0xFFFE, 2, 96000, 96000 * 8, 8, 32) + struct.pack("<HHI", 22, 24, 3) + pcm_guid,
        ),
        make_chunk(b"data", b"\x01\x00\x00\x00" * 2),
    )
    ffmpeg_fmt18_wav = make_riff(
        make_chunk(b"fmt ", struct.pack("<HHIIHHH", 1, 2, 96000, 96000 * 6, 6, 24, 0)),
        make_chunk(b"data", b"\x00" * 12),
    )

    test_vectors = [
        ("mono_24_96_rejected_f02", mono_wav, False, "defect: 1ch mono rejected; combined with main.go:243 wipes queue"),
        ("extensible_non_fl_fr_mask_rejected", ext_side_wav, False, "by-design strict FL|FR filter; UI should skip/refuse without wiping queue"),
        ("extensible_24in32_nonzero_lsb_rejected", nonzero_lsb_wav, False, "by-design per MS WAVEFORMATEXTENSIBLE ksmedia spec requiring zero LSB padding"),
        ("ffmpeg_18byte_fmt_accepted", ffmpeg_fmt18_wav, True, "valid 18-byte fmt chunk accepted"),
    ]

    model_rows = []
    for name, wav, expected_ok, classification in test_vectors:
        ok, msg = maos_parse_wave_model(wav)
        assert ok == expected_ok, f"Model assertion failed on {name}: got {ok} ({msg})"
        model_rows.append({"case": name, "accepted": ok, "message": msg, "classification": classification})

    native_c_result: dict = {
        "evidence_level": "NOT_RUN",
        "reason": "Windows host lacks POSIX <sys/mman.h> / O_NOFOLLOW; run on Linux host for D3 native C binary execution",
    }
    cc = shutil.which("cc") or shutil.which("gcc") or shutil.which("clang")
    if os.name == "posix" and cc:
        with tempfile.TemporaryDirectory() as tmp:
            tdir = pathlib.Path(tmp)
            c_path = tdir / "pcm.c"
            bin_path = tdir / "maos-pcm-inspect"
            c_path.write_bytes(git_read_blob(rc1_commit, "engine/pcm.c"))
            subprocess.run(
                [cc, "-std=c11", "-O2", "-Wall", "-Wextra", "-Werror", "-DMAOS_INSPECT_ONLY", str(c_path), "-o", str(bin_path)],
                check=True,
                timeout=20,
            )
            native_rows = []
            for name, wav, expected_ok, _ in test_vectors:
                wfile = tdir / f"{name}.wav"
                wfile.write_bytes(wav)
                r = subprocess.run([str(bin_path), "--inspect", str(wfile)], capture_output=True, text=True, timeout=5)
                assert (r.returncode == 0) == expected_ok, f"Native C assertion failed on {name}"
                native_rows.append({"case": name, "returncode": r.returncode, "stdout": r.stdout.strip(), "stderr": r.stderr.strip()})
            native_c_result = {"evidence_level": "D3-executed", "compiler": cc, "results": native_rows}

    return {
        "d2_model_verification": {"evidence_level": "D2-model", "results": model_rows},
        "d3_native_c_inspect": native_c_result,
    }


def verify_rc1_source_invariants(rc1_commit: str) -> dict:
    """D2-source inspection against exact pinned RC1 blobs with assertions."""
    tracked_files = [
        "engine/pcm.c",
        "scripts/play.sh",
        "scripts/receive.sh",
        "buildroot/build-image.sh",
        "ui/main.go",
        "ui/flac.go",
        "ui/import.go",
    ]
    blobs = {p: git_read_blob(rc1_commit, p) for p in tracked_files}
    digests = {p: sha256_hex(b) for p, b in blobs.items()}

    pcm_c = blobs["engine/pcm.c"].decode("utf-8")
    play_sh = blobs["scripts/play.sh"].decode("utf-8")
    build_sh = blobs["buildroot/build-image.sh"].decode("utf-8")
    main_go = blobs["ui/main.go"].decode("utf-8")
    flac_go = blobs["ui/flac.go"].decode("utf-8")

    invariants = {
        "f01_s05maos_default_tmpfs_without_size_opt": "mount -t tmpfs -o mode=1777,nosuid,nodev tmpfs /dev/shm" in build_sh,
        "f02_pcm_c_hardcodes_stereo_only": "w->channels!=2" in pcm_c,
        "f02_main_go_clears_entire_queue_on_any_error": bool(re.search(r'Phase="ERROR".*Queue=\[\]Track\{\}', main_go)),
        "f03_pcm_c_drains_and_closes_alsa_per_track": "snd_pcm_drain(pcm)" in pcm_c and "snd_pcm_close(pcm)" in pcm_c,
        "f03_play_sh_spawns_per_track_ssh": "ssh -T" in play_sh,
        "f04_note_pcm_c_logs_negotiated_buffer_and_period": (
            "snd_pcm_hw_params_get_period_time(hw,&period,&dir)" in pcm_c
            and "snd_pcm_hw_params_get_buffer_time(hw,&buffer,&dir)" in pcm_c
        ),
        "f05_pinned_selects_highest_cpu_index_only": "for(int i=CPU_SETSIZE-1;i>=0;i--)if(CPU_ISSET(i,&allowed)){p->cpu=i;break;}" in pcm_c,
        "f06_pcm_c_lacks_signal_handler": "sigaction" not in pcm_c and "signal(" not in pcm_c,
        "f07_flac_go_keeps_first_tag_value_only": 'tags[k]==""' in flac_go,
    }
    for key, val in invariants.items():
        assert val is True, f"Expected RC1 source invariant {key} to be True"

    return {
        "evidence_level": "D2-source (pinned RC1 git blobs)",
        "pinned_rc1_commit": rc1_commit,
        "file_sha256": digests,
        "verified_invariants": invariants,
        "f04_kernel_correction": {
            "status": "RETRACTED_1MIB_ASSUMPTION",
            "linux_6_12_behavior": (
                "Linux >=5.19 / 6.12 sound/usb/pcm.c sets buffer_bytes_max=INT_MAX with "
                "SNDRV_PCM_HW_PARAM_BUFFER_TIME <= 2,000,000 us and SNDRV_DMA_TYPE_VMALLOC "
                "(default snd_usb_use_vmalloc=true; 512 KiB cap only if use_vmalloc=0). "
                "pcm.c lines 96-99 already log negotiated period_us/buffer_us; actual target "
                "negotiation on DS-10 EVO remains UNKNOWN pending D4 hardware test."
            ),
        },
    }


def main() -> int:
    parser = argparse.ArgumentParser(description="AGY Gate 0B reproducible verification suite")
    parser.add_argument("--rc1-commit", default=DEFAULT_RC1_COMMIT, help="Pinned RC1 commit SHA to inspect")
    args = parser.parse_args()

    report = {
        "suite": "AGY Gate 0B Source, Model & Executed Verification (Rev 2)",
        "python_version": sys.version.split()[0],
        "host_os": sys.platform,
        "rc1_source_audit": verify_rc1_source_invariants(args.rc1_commit),
        "f01_memory_staging_model": verify_f01_memory_model(),
        "d3_go_executed_checks": execute_d3_go_checks(args.rc1_commit),
        "pcm_parser_verification": verify_pcm_cases(args.rc1_commit),
    }

    out_dir = pathlib.Path(__file__).resolve().parent / "results"
    out_dir.mkdir(parents=True, exist_ok=True)
    out_file = out_dir / "verification_report.json"
    out_file.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    print(json.dumps(report, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
