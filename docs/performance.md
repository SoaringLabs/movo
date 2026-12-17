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

## Phase 2C.3 · Host-driven sampling

Baseline v0.2.1 (`08eb432`), candidate with inline local bindings, Apple M2 Max, Go 1.27.3 darwin/arm64. The interpreter keeps up to three bindings in each lexical scope and moves them to a map on the fourth declaration. Closures keep the same scope. Argument lists and interpolation maps reserve capacity from the program and target shape. Each interpolation still owns its result so a reversal can read the previous pose.

The host benchmark constructs a pose before timing and alternates hover direction every 20 samples, before reaching the endpoint. Run the same benchmark file in both checkouts. The table reports medians from five alternating process pairs. These timings exclude SVG assembly, parsing and drawing.

```sh
go test -run '^$' -bench SampleEased -benchmem -benchtime=250ms ./kubai/motion
```

| Pose | µs/sample | Bytes/sample | Allocations/sample |
| --- | ---: | ---: | ---: |
| Search | 2.604 → 1.777 | 4,111 → 2,607 | 58 → 43 |
| BellPlus | 6.484 → 4.116 | 8,968 → 5,992 | 124 → 88 |
| Shuffle | 352.483 → 239.388 | 255,222 → 169,290 | 6,094 → 5,219 |

The standalone probe above also measured the full SVG path. All four idle loops had zero allocations. The stripped static and dynamic probes each grew by 48 bytes in these builds.

| Consumer | Moving µs/frame | Bytes/frame |
| --- | ---: | ---: |
| Static Camera | 8.363 → 4.983 | 11,040 → 6,352 |
| Dynamic Camera | 9.754 → 6.067 | 11,040 → 6,352 |
| Static Shuffle | 340.482 → 231.468 | 255,265 → 169,168 |
| Dynamic Shuffle | 408.583 → 273.142 | 255,266 → 169,169 |

### Native integration

Both sides used the local Kubai 2C.2 experiment at `022323c`. The baseline used published v0.2.1. Only temporary copies of the MyGo and NSGo modules used a local Go module replacement for the candidate. The pilot compare.py harness measures 96 × 96 unshadowed SVG rendering, including sampling, paint, parsing and rasterization. Medians of three runs of 130 frames follow. Small timing differences may reflect host load.

| Toolkit | Folder µs | BellPlus µs | Mail µs | SpellCheck µs |
| --- | ---: | ---: | ---: | ---: |
| MyGo | 759.2 → 733.1 | 810.5 → 806.9 | 658.2 → 636.1 | 500.6 → 464.0 |
| NSGo | 511.8 → 502.7 | 517.8 → 510.9 | 484.3 → 460.3 | 284.6 → 277.5 |

Folder sampling plus layout projection fell from 92.5 to 68.7 µs on MyGo and 85.2 to 68.7 µs on NSGo. Parsing and drawing still dominate total frame time. Each toolkit matched all 144 sampled whole images against the baseline and 531 individual layer images against full SVG definitions.

Both Movo APIs passed the 30 and 47 Hz Web timelines across 3,166 icons. Each toolkit passed 44,324 catalog pose checks, 32,400 interrupted Web frames and 5,637 controller frames. These headless checks leave foreground pointer interactions unverified.
