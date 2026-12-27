"""Generate offline UI subsets with fonttools and brotli. See README."""
from pathlib import Path
import sys
from fontTools import subset

root = Path(__file__).resolve().parents[1]
out = root / "frontend/public/fonts"
text = ""
for pattern in ("frontend/*.tsx", "frontend/*.ts", "*.go", "internal/*/*.go",
                "internal/reminder/defaults.json"):
    for file in root.glob(pattern):
        if not file.name.endswith("_test.go"):
            text += file.read_text(encoding="utf-8")
for source, target, chars in [
    (sys.argv[1], "ui-light", {ord(c) for c in text if c.isprintable() and ord(c)>127}),
    (sys.argv[2], "mono-regular", set(range(32, 127))),
]:
    subset.main([source, "--flavor=woff2", "--no-ignore-missing-unicodes",
                 "--name-IDs=*", "--output-file=" + str(out / (target+".woff2")),
                 "--unicodes=" + ",".join(f"{c:X}" for c in sorted(chars))])
