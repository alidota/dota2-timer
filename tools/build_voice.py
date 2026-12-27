"""Build a local Windows audition EXE without staging recordings in Git."""
import hashlib
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import wave
import struct

ROOT = Path(__file__).resolve().parents[1]
CLIPS = {"lotus.prepare": 3, "wisdom.execute": 6, "tormentor.execute": 6, "pull.execute": 6,
         "rune.power.prepare": 6, "rune.water.prepare": 6,
         "day.execute": 6, "night.execute": 6}


def write_pcm(source, dest, seconds):
    # Normalize both PCM and Core Audio's WAVE_FORMAT_EXTENSIBLE to plain PCM.
    raw = source.read_bytes()
    if raw[:4] != b"RIFF" or raw[8:12] != b"WAVE":
        sys.exit("Invalid WAV")
    chunks = {}
    pos = 12
    while pos + 8 <= len(raw):
        kind, size = struct.unpack_from("<4sI", raw, pos)
        pos += 8
        if pos + size > len(raw):
            sys.exit("Truncated WAV")
        chunks[kind] = raw[pos:pos + size]
        pos += size + size % 2
    fmt, pcm = chunks[b"fmt "], chunks[b"data"]
    tag, channels, rate, _, align, bits = struct.unpack_from("<HHIIHH", fmt)
    pcm_guid = bytes.fromhex("0100000000001000800000aa00389b71")
    if tag != 1 and not (tag == 65534 and fmt[24:40] == pcm_guid):
        sys.exit("Expected PCM audio")
    if (channels, rate, align, bits) != (1, 24000, 2, 16):
        sys.exit("Expected mono 24 kHz 16-bit WAV")
    if not 0 < len(pcm) <= seconds * 48000 or len(pcm) % 2:
        sys.exit("Invalid clip duration")
    with wave.open(str(dest), "wb") as wav:
        wav.setparams((1, 2, 24000, 0, "NONE", ""))
        wav.writeframes(pcm)


def build(source, additions):
    if os.environ.get("CI"):
        sys.exit("Private voice builds are local only")
    with tempfile.TemporaryDirectory() as tmp:
        stage = Path(tmp)
        for pattern in ("*.go", "go.mod", "go.sum", "rsrc_windows_amd64.syso",
                        "internal/*/*.go", "internal/reminder/defaults.json",
                        "frontend/public/timer.png", "frontend/dist/**/*", "testdata/match.replay"):
            for path in ROOT.glob(pattern):
                if path.is_file() and not path.name.endswith("_test.go"):
                    dest = stage / path.relative_to(ROOT)
                    dest.parent.mkdir(parents=True, exist_ok=True)
                    shutil.copyfile(path, dest)
        for required in ("frontend/dist/index.html", "rsrc_windows_amd64.syso"):
            if not (stage / required).is_file():
                sys.exit(f"Missing {required}")
        (stage / "voice").mkdir()
        for name, seconds in CLIPS.items():
            filename = name + ".wav"
            dest = stage / "voice" / filename
            src = source / filename
            if name in additions:
                src = stage / filename
                result = subprocess.run(["afconvert", "-f", "WAVE", "-d", "LEI16@24000",
                                         "-c", "1", additions[name], src], capture_output=True)
                if result.returncode:
                    sys.exit(f"Conversion failed: {name}")
            write_pcm(src, dest, seconds)
        env = dict(os.environ, GOOS="windows", GOARCH="amd64", CGO_ENABLED="0",
                   GOCACHE=str(stage / "cache"), GOWORK="off")
        exe = stage / "DotaTimer-Voice.exe"
        subprocess.run(["go", "build", "-trimpath", "-tags", "production,privatevoice",
                        "-ldflags=-H windowsgui", "-o", str(exe), "."], cwd=stage, env=env, check=True)
        data = exe.read_bytes()
        for name in CLIPS:
            if (stage / "voice" / (name + ".wav")).read_bytes() not in data:
                sys.exit(f"Missing embedded clip: {name}")
        for name in ("mono-regular.woff2", "ui-light.woff2", "JetBrainsMono-LICENSE.txt",
                     "Sarasa-LICENSE.txt"):
            font = ROOT / "frontend/public/fonts" / name
            if font.read_bytes() not in data:
                sys.exit(f"Missing embedded font resource: {name}")
        (ROOT / "bin").mkdir(exist_ok=True)
        output = ROOT / "bin" / exe.name
        shutil.copyfile(exe, output)
        output.with_suffix(".exe.sha256").write_text(
            f"{hashlib.sha256(data).hexdigest()}  {exe.name}\n", encoding="ascii")


if __name__ == "__main__":
    if len(sys.argv) not in (2, 6):
        sys.exit("Expected WAV directory and optionally four audio files: power water day night")
    build(Path(sys.argv[1]), dict(zip(("rune.power.prepare", "rune.water.prepare",
                                      "day.execute", "night.execute"), sys.argv[2:])))
