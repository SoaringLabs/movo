# Measuring performance

Compare a baseline and candidate on the same machine using identical build flags. Record both commits, Go version, OS, architecture, CPU and the icon selection. The [phase one report](phase-one.md) describes earlier snapshots.

```sh
CGO_ENABLED=0 go test -run '^$' -bench Camera -benchmem -count=5 ./kubai
python3 scripts/check-link.py
```

The benchmark measures warm SVG generation. The linker check builds and executes seven stripped consumer binaries and verifies retained assets. Report whole executable sizes separately from the incremental cost relative to an equivalent empty host.

For a release comparison, also measure a geometry-heavy icon such as Shuffle, first use in fresh processes, settled frames and multiple live players. Report median frame time, allocated bytes and allocations per frame. Record peak process RSS separately from the live Go heap after GC. Include renderer parsing and rasterization in a separate end-to-end measurement.

Keep reference inputs unchanged when optimizing. Run [replay](validation.md) before accepting a speedup. Establish repeatable baselines and variance before enforcing latency thresholds in CI.

## v0.2.0 candidate measurements

Run `python3 scripts/check-performance.py --check` from the repository root. Pass `--root /path/to/baseline` without --check to measure another checkout with the same driver. Each row is the median of five fresh processes, GOMAXPROCS=2, CGO_ENABLED=0, stripped and trimmed. Each process draws an initial SVG, reads 400 idle frames and runs 400 moving frames at 16 ms intervals, reversing every 20 frames. Cold time includes construction and the first SVG. Heap samples follow GC immediately after each loop. They exclude peak RSS. The probe excludes toolkit rendering.

Apple M2 Max, macOS 27.2.1 arm64, Go 1.27.3. Baseline 46b4281 (v0.1.0), candidate runtime e152703. Each cell gives baseline → candidate.

| Consumer | Moving µs/frame | Bytes/frame | Executable bytes |
| --- | ---: | ---: | ---: |
| Static Camera | 7.68 → 8.42 | 11,040 → 11,040 | 2,901,954 → 2,918,482 |
| Dynamic Camera | 9.21 → 9.04 | 11,040 → 11,040 | 4,272,482 → 4,107,362 |
| Static Shuffle | 2,858.56 → 343.58 | 1,893,431 → 255,265 | 2,901,954 → 2,918,482 |
| Dynamic Shuffle | 3,268.45 → 376.89 | 1,893,440 → 255,266 | 4,272,482 → 4,107,362 |

Idle frames allocated zero objects in all cases. CI checks idle allocation, active bytes and objects, live heap and binary size. The budgets allow toolchain variation while detecting a retained full catalog in a static build or a return to quadratic ribbon work. Compare timing on the same dedicated host. Shared-runner latency is reported only.
