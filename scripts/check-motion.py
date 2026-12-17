"""Generate independent motion assets, audit a single-icon binary and replay Web traces."""
import base64
import gzip
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

root = Path(__file__).resolve().parents[1]
upstream = Path(sys.argv[1]).resolve()
os.chdir(root)
env = dict(os.environ, CGO_ENABLED="0", GOWORK="off", MOVO_TRACES=str(root / "kubai/testdata"))


def run(*args):
    subprocess.run(args, env=env, check=True)


with tempfile.TemporaryDirectory() as tmp:
    directory = Path(tmp)
    source = directory / "icons_gen.go"
    fixture = Path("kubai/internal/motiondata")
    run("node", "kubai/generate.mjs", upstream, "--motion", source, fixture / "names")
    if source.read_bytes() != (fixture / "icons_gen.go").read_bytes():
        raise ValueError("motion fixtures differ from this checkout")
    run("node", "kubai/generate.mjs", upstream, "--motion", source)
    code = source.read_text()
    programs = dict(re.findall(r'const (program\d+) = "(.*?)"', code))
    entries = re.findall(r'// (\w+) creates a pose for ([\w-]+)\.\nfunc \w+\(\) \*motion.Pose \{\s+return motion.NewV1\((\w+), (\w+|""), "(.*?)"\)', code)
    if len(entries) != 3166:
        raise ValueError(len(entries))
    blobs = set(programs.values())
    factories, elements = [], []
    for fn, name, base, badge, data in entries:
        blobs.add(data)
        if name == "search":
            expected = {programs[base], data}
        attrs = json.loads(gzip.decompress(base64.b64decode(data)))["attrs"]
        factories.append(f'"{name}":{fn},')
        elements.append(f'"{name}":{{' + ",".join(map(json.dumps, attrs)) + '},')
    # No test registry in the standalone application.
    main = directory / "main.go"
    main.write_text(code.replace("package motiondata", "package main", 1) +
                    '\nfunc main(){ p:=Search(); p.Begin(true,false); p.Sample(.5); println(p.Attr("lens","transform")) }')
    exe = directory / "probe"
    run("go", "build", "-o", exe, main)
    binary = exe.read_bytes()
    prefixes = {binary[m.start():m.start()+48] for m in re.finditer(b"H4sI", binary)}
    retained = {s for s in blobs if s[:48].encode() in prefixes and s.encode() in binary}
    if retained != expected or Path("kubai/catalog.bin").read_bytes() in binary:
        raise ValueError("unexpected embedded resources")
    print("Search retained only its program and pose data", flush=True)
    registry = directory / "registry_test.go"
    registry.write_text('package motiondata\nimport "github.com/SoaringLabs/movo/kubai/motion"\n' +
                        'var factories = map[string]func()*motion.Pose{\n' + '\n'.join(factories) +
                        '\n}\nvar elements = map[string][]string{\n' + '\n'.join(elements) + '\n}\n')
    hashes = directory / "hash_test.go"
    hashes.write_text(Path("kubai/hash_test.go").read_text().replace("package kubai", "package motiondata", 1))
    replay = directory / "replay_test.go"
    replay.write_bytes(Path("kubai/motion/testdata/replay_test.go").read_bytes())
    run("go", "test", "-count=1", "-timeout=15m", "-v", source, registry, hashes, replay)
