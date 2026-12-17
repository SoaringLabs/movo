"""Compare a trusted Kubai checkout with the pinned source without editing Movo."""
import argparse
import json
from pathlib import Path
import struct
import subprocess
import tempfile

PIN = "e44579b67353ef8d2983b6e9e39457b53d5f9977"
ROOT = Path(__file__).resolve().parents[1]
ASSETS = ("catalog.bin", "icons_gen.go", "icons_gen_test.go")


def inventory(path):
    with path.open("rb") as f:
        if f.read(4) != b"MOV2":
            raise ValueError(f"Unexpected catalog format in {path}")
        return set(json.loads(f.read(struct.unpack("<I", f.read(4))[0])))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("checkout", type=Path)
    parser.add_argument("--generate", action="store_true", help="execute trusted source twice")
    args = parser.parse_args()
    checkout = args.checkout.resolve()

    def git(*argv):
        return subprocess.check_output(["git", "-C", checkout, *argv], text=True).strip()

    head = git("rev-parse", "HEAD")
    print(f"Kubai {PIN} -> {head}", flush=True)
    if git("status", "--porcelain", "--untracked-files=all"):
        raise SystemExit("Use a clean checkout for an attributable comparison")
    print(git("diff", "--name-status", "--no-renames", PIN, head, "--",
              "icons", "badges", "packages/core", "tools", "packages/go", "packages/mygo/kubai", "packages/nsgo/kubai",
              "package.json", "package-lock.json") or "No source changes", flush=True)
    if not args.generate:
        return

    with tempfile.TemporaryDirectory() as tmp:
        outputs = []
        for i in range(2):
            dest = Path(tmp) / str(i)
            dest.mkdir()
            subprocess.run(["node", ROOT / "kubai/generate.mjs", checkout], cwd=dest, check=True)
            outputs.append(dest)
        old = inventory(ROOT / "kubai/catalog.bin")
        new = inventory(outputs[0] / "catalog.bin")
        for label, names in [("added", new - old), ("removed", old - new)]:
            print(label, len(names), *sorted(names))
        changed = []
        for name in ASSETS:
            candidate = (outputs[0] / name).read_bytes()
            if candidate != (outputs[1] / name).read_bytes():
                raise SystemExit(f"Non-reproducible output: {name}")
            if candidate != (ROOT / "kubai" / name).read_bytes():
                changed.append(name)
        if changed:
            raise SystemExit("Review generated differences and replay Web captures: " + ", ".join(changed))
        print("Both generations match the committed assets")


if __name__ == "__main__":
    main()
