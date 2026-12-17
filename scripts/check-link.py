"""Build real consumers and check the exact compressed resources retained by Go."""
import os
from pathlib import Path
import re
import subprocess
import tempfile

source = Path("kubai/icons_gen.go").read_text()
programs = dict(re.findall(r'const (program\d+) = "(.*?)"', source))
icons = {name: (base, badge, data) for name, base, badge, data in re.findall(
    r'staticPlayer\("([^"]+)", (program\d+), (program\d+|""), "([^"]+)"\)', source)}
assert len(icons) == 3166, len(icons)
all_blobs = set(programs.values()) | {data for _, _, data in icons.values()}
catalog = Path("kubai/catalog.bin").read_bytes()
common = Path("kubai/names").read_text().strip().split(",")


def build(directory, label, selection):
    expected = set()
    lines = ['package main', 'import ("fmt";movo "github.com/SoaringLabs/movo/kubai")', 'func main(){']
    if selection is None:
        lines.append('p, err := movo.New("camera"); if err != nil {panic(err)}; fmt.Println(p.Frame(0))')
    else:
        for name in selection:
            base, badge, template = icons[name]
            expected.update([template, programs[base]])
            if badge in programs:
                expected.add(programs[badge])
            fn = "".join(part.capitalize() for part in name.split("-"))
            lines.append(f'fmt.Println(movo.{fn}().Frame(0))')
    lines.append("}")
    main = directory / "main.go"
    main.write_text("\n".join(lines))
    dest = directory / "test"
    subprocess.run(["go", "build", "-ldflags=-s -w", "-o", dest, main],
                   env=dict(os.environ, CGO_ENABLED="0"), check=True)
    binary = dest.read_bytes()
    assert (catalog in binary) == (selection is None), label
    # Match by prefix first so we only search for a handful of complete blobs.
    prefixes = {binary[m.start():m.start()+48] for m in re.finditer(b"H4sI", binary)}
    retained = {s for s in all_blobs if s[:48].encode() in prefixes and s.encode() in binary}
    assert retained == expected, (label, len(retained), len(expected))
    subprocess.run([dest], stdout=subprocess.DEVNULL, check=True)
    print(label, len(binary), "bytes,", len(retained), "static resources")


with tempfile.TemporaryDirectory() as tmp:
    for label, selection in [
        ("one", ["camera"]), ("two", ["camera", "folder"]),
        ("badge", ["camera-plus"]), ("shared", ["camera", "camera-plus"]),
        ("slash", ["wifi-off"]), ("30", common), ("dynamic", None),
    ]:
        build(Path(tmp), label, selection)
