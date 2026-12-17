"""Measure stripped standalone consumers with five fresh processes per API."""
import argparse
import json
import os
from pathlib import Path
import platform
import statistics
import subprocess
import tempfile

PROBE = """
package main
import ("fmt"; "runtime"; "time"; "github.com/SoaringLabs/movo/kubai")
func main() {
    start := time.Now()
    PLAYER
    svg := p.Frame(0)
    cold := time.Since(start)
    for _, moving := range []bool{false,true} {
        runtime.GC()
        var a,b runtime.MemStats
        runtime.ReadMemStats(&a)
        start = time.Now()
        const count = 400
        for i:=0;i<count;i++ {
            ms := float64(i*16)
            if moving && i%20==0 {p.Hover(ms,i%40==0)}
            svg = p.Frame(ms)
        }
        elapsed := time.Since(start)
        runtime.ReadMemStats(&b)
        runtime.GC()
        var live runtime.MemStats
        runtime.ReadMemStats(&live)
        fmt.Println(elapsed.Nanoseconds()/count, (b.TotalAlloc-a.TotalAlloc)/count,
                    float64(b.Mallocs-a.Mallocs)/count, live.HeapAlloc)
    }
    fmt.Println(cold.Nanoseconds(), len(svg))
    runtime.KeepAlive(p)
}
"""
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--root", type=Path, default=Path.cwd())
parser.add_argument("--check", action="store_true")
args = parser.parse_args()
env = dict(os.environ, CGO_ENABLED="0", GOWORK="off", GOMAXPROCS="2")
print(platform.platform(), subprocess.check_output(["go", "version"], env=env, text=True).strip())
failed = []
with tempfile.TemporaryDirectory() as tmp:
    src, exe = Path(tmp)/"main.go", Path(tmp)/"probe"
    for icon in ("Camera", "Shuffle"):
        for mode in ("static", "dynamic"):
            label = f"{mode}/{icon}"
            init = f"p := kubai.{icon}()" if mode == "static" else (
                f'p,err := kubai.New("{icon.lower()}"); if err != nil {{panic(err)}}')
            src.write_text(PROBE.replace("PLAYER", init))
            subprocess.run(["go", "build", "-trimpath", "-ldflags=-s -w", "-o", exe, src],
                           cwd=args.root, env=env, check=True)
            rows = [list(map(float, subprocess.check_output([exe], env=env).split())) for _ in range(5)]
            keys = "idle_ns idle_B idle_alloc idle_heap_B active_ns active_B active_alloc active_heap_B cold_ns svg_B".split()
            metrics = dict(zip(keys, map(statistics.median, zip(*rows))))
            metrics["binary_B"] = exe.stat().st_size
            print(label, json.dumps(metrics))
            if args.check:
                limits = {"binary_B": 3600000 if mode == "static" else 5200000,
                          "idle_alloc": 0, "active_B": 65536 if icon == "Camera" else 500000,
                          "active_alloc": 2500 if icon == "Camera" else 15000,
                          "idle_heap_B": 8000000, "active_heap_B": 8000000}
                for key, limit in limits.items():
                    if metrics[key] > limit:
                        failed.append(f"{label} {key}: {metrics[key]} > {limit}")
if failed:
    raise SystemExit("\n".join(failed))
