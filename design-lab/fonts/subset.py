"""Build preview WOFF2 files from the two extracted v1.0.44 Light TTFs.
Run with Python, fonttools and brotli. Argument: extracted font directory.
"""
from pathlib import Path
import sys

from fontTools import subset

out = Path(__file__).resolve().parent
text = (out.parent / "index.html").read_text(encoding="utf-8")
mono = set(range(32, 127)) | {0x283F}
ui = {ord(c) for c in text if c.isprintable()} - mono
for family, chars in [("Ui", ui), ("Mono", mono)]:
    source = Path(sys.argv[1]) / f"Sarasa{family}SC-Light.ttf"
    target = out / f"{family.lower()}-light.woff2"
    subset.main([str(source), "--flavor=woff2", "--no-ignore-missing-unicodes",
                 "--name-IDs=*", "--output-file=" + str(target),
                 "--unicodes=" + ",".join(f"{c:X}" for c in sorted(chars))])
