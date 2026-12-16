# Phase one measurements

The generator groups up to 32 related base icons and their variants into each independently compressed program. First use decodes the index and one program. The cache retains four recent groups. Live players keep their group even after eviction. Each group serializes playback to protect its shared evaluation state. Catalog misses currently serialize during decoding.

## Profile

Apple M2 Max, macOS arm64, Go 1.27.3, CGO_ENABLED=0, stripped binaries. Median of five fresh processes comparing the prototype at 511a579 with the grouped catalog. Timings include New, Hover and Frame(150) returning SVG, excluding process startup and UI drawing. RSS is the entire process peak. The 30-player run keeps the players live and uses the order in names.

| Workload | Prototype | Grouped |
| --- | ---: | ---: |
| Camera first SVG | 170.33 ms | 9.56 ms |
| Camera peak RSS | 108.88 MiB | 12.95 MiB |
| 30 players first SVG each, total | 174.71 ms | 184.99 ms |
| 30 players peak RSS | 111.64 MiB | 65.39 MiB |
| Full measurement binary | 4,040,882 B | 4,371,442 B |

Splitting duplicates some helpers. The full catalog grew from 1,107,055 to 1,427,716 bytes. Generating just the 30 named icons reduced the measurement binary to 2,951,410 bytes. This requires build-time selection. Tune grouping and cache behavior for representative workloads before release.

## Validation

The checked-in fixtures.gz is a quick Web replay. TestFull reads testdata files packed by pack-reference.py from independent Web captures (experiments/web0.gz through web5.gz and B/h0.gz through h5.gz). Each scenario stores the reference timestamp, two-decimal motion-attribute hash and subsequent input event. The 47 Hz timeline also changes interruption and reentry timing. Repacking requires the original lab captures. Never regenerate expectations from the Go runtime.

CI checks the Go runtime, concurrent calls, cache eviction, replay and selected cross-compilation targets. It does not rerun pixel comparisons, regenerate the catalog or execute native windows. [Prototype measurements](prototype/REPORT.md) cover the preceding implementation.
