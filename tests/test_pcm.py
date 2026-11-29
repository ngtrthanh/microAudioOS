#!/usr/bin/env python3
"""Strict PCM parser acceptance; does not access a DAC."""
import os
import pathlib
import struct
import subprocess
import sys
import tempfile

binary = str(pathlib.Path(sys.argv[1]).resolve())

def chunk(kind, data):
    return kind + struct.pack('<I', len(data)) + data + b'\0' * (len(data) % 2)

def riff(*chunks):
    body = b'WAVE' + b''.join(chunks)
    return b'RIFF' + struct.pack('<I', len(body)) + body

def fmt(bits=16, rate=44100, channels=2, kind=1):
    align = channels * (bits // 8)
    return struct.pack('<HHIIHH', kind, channels, rate, rate * align, align, bits)

with tempfile.TemporaryDirectory() as temp:
    p = pathlib.Path(temp) / 'input.wav'
    passed = 0
    def check(label, blob, expected, output=None):
        global passed
        p.write_bytes(blob)
        result = subprocess.run([binary, '--inspect', str(p)], capture_output=True, text=True, timeout=5)
        assert (result.returncode == 0) == expected, (label, result.stdout, result.stderr)
        if output is not None:
            assert output in result.stdout, (label, result.stdout)
        passed += 1
        print(label, 'PASS')

    for bits in (16, 24, 32):
        for rate in (44100, 48000, 96000, 192000, 384000):
            check(f'{bits}/{rate}', riff(chunk(b'fmt ', fmt(bits, rate)), chunk(b'data', bytes(bits // 8 * 2 * 5))), True, f'rate={rate} channels=2 bits={bits} valid={bits} frames=5')
    good = riff(chunk(b'fmt ', fmt()), chunk(b'data', b'\0' * 4))
    check('truncated', good[:-1], False)
    check('trailing', good + b'x', False)
    check('duplicate data', riff(chunk(b'fmt ', fmt()), chunk(b'data', b'\0' * 4), chunk(b'data', b'\0' * 4)), False)
    check('float rejected', riff(chunk(b'fmt ', fmt(32, kind=3)), chunk(b'data', b'\0' * 8)), False)
    check('mono rejected', riff(chunk(b'fmt ', fmt(channels=1)), chunk(b'data', b'\0' * 4)), False)
    check('partial frame', riff(chunk(b'fmt ', fmt()), chunk(b'data', b'\0' * 3)), False)
    check('odd ancillary chunk', riff(chunk(b'JUNK', b'x'), chunk(b'fmt ', fmt()), chunk(b'data', b'\0' * 4)), True)
    guid = bytes([1, 0, 0, 0, 0, 0, 16, 0, 128, 0, 0, 170, 0, 56, 155, 113])
    ext = fmt(32, 96000, kind=65534) + struct.pack('<HHI', 22, 24, 3) + guid
    check('24-in-32 extensible', riff(chunk(b'fmt ', ext), chunk(b'data', b'\0' * 8)), True, 'bits=32 valid=24')
    check('nonzero padding', riff(chunk(b'fmt ', ext), chunk(b'data', b'\1' + b'\0' * 7)), False)
    for bits in (16, 24, 32):
        # Real nonzero integer samples, not silence. Compare sample bytes after FLAC decoding.
        data = b''.join(i.to_bytes(bits // 8, 'little', signed=True) for i in (-2, -1, 0, 1, 2, 3))
        p.write_bytes(riff(chunk(b'fmt ', fmt(bits, 96000)), chunk(b'data', data)))
        encoded = pathlib.Path(temp) / f'{bits}.flac'
        decoded = pathlib.Path(temp) / f'{bits}.wav'
        subprocess.run(['flac', '-s', '-o', str(encoded), str(p)], check=True, timeout=10)
        subprocess.run(['flac', '-d', '-s', '-o', str(decoded), str(encoded)], check=True, timeout=10)
        blob = decoded.read_bytes()
        pos = 12
        while pos + 8 <= len(blob):
            n = struct.unpack_from('<I', blob, pos + 4)[0]
            if blob[pos:pos+4] == b'data':
                assert blob[pos+8:pos+8+n] == data, 'sample bytes changed'
                break
            pos += 8 + n + n % 2
        else:
            raise AssertionError('missing decoded data')
        check(f'FLAC {bits}-bit roundtrip', blob, True, f'bits={bits} valid={bits} frames=3')
    print(f'{passed} PCM cases passed; no ALSA hardware exercised')

# Profile policy validation without opening ALSA.
for name,period,buffer in (("balanced",125000,500000),("quiet",250000,1000000)):
    r=subprocess.run([binary,"--profile-info",name],capture_output=True,text=True,timeout=5)
    assert r.returncode==0 and f"period_us={period} buffer_us={buffer} candidate_cpu=-1" in r.stdout,r
    print("profile",name,"PASS")
r=subprocess.run([binary,"--profile-info","invalid"],capture_output=True,timeout=5)
assert r.returncode!=0
r=subprocess.run([binary,"--profile-info","pinned"],capture_output=True,text=True,timeout=5)
allowed=os.sched_getaffinity(0)
if len(allowed)>=2:
    assert r.returncode==0 and f"candidate_cpu={max(allowed)}" in r.stdout,r
else:
    assert r.returncode!=0,r
print("profile pinned policy PASS (no affinity applied to audio hardware)")
