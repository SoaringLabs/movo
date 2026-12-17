# Measuring performance

Compare a baseline and candidate on the same machine using identical build flags. Record both commits, Go version, OS, architecture, CPU and the icon selection. The [phase one report](phase-one.md) describes earlier snapshots.

```sh
CGO_ENABLED=0 go test -run '^$' -bench Camera -benchmem -count=5 ./kubai
python3 scripts/check-link.py
```

The benchmark measures warm SVG generation. The linker check builds and executes seven stripped consumer binaries and verifies retained assets. Report whole executable sizes separately from the incremental cost relative to an equivalent empty host.

For a release comparison, also measure a geometry-heavy icon such as Shuffle, first use in fresh processes, settled frames and multiple live players. Report median frame time, allocated bytes and allocations per frame. Record peak process RSS separately from the live Go heap after GC. Include renderer parsing and rasterization in a separate end-to-end measurement.

Keep reference inputs unchanged when optimizing. Run [replay](validation.md) before accepting a speedup. Establish repeatable baselines and variance before enforcing latency thresholds in CI.
