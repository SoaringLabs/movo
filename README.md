# Layered Motion Lab

Experimental pure Go interpreter for trusted, generated Kubai Layered animation programs. Run with Go 1.27.3. No runtime JS engine, cgo or third-party Go dependency. The module path is local and provisional.

```sh
CGO_ENABLED=0 go test ./...
go run ./cmd/demo camera > camera.svg
```

New(name) creates a player. Frame(ms) returns an SVG. Call Hover(ms, on) and Active(ms, on) for input using the same monotonic millisecond clock. Deliver a frame before events with the same timestamp. Changes start at the last displayed pose. The player does not schedule or rasterize frames.

## Generation

The embedded snapshot is from kubai087/kubai-icons at 6a458629ecbef30958a041164f261dd5b009ceef. See LICENSE-ICONS. Use a trusted local upstream checkout with its dependencies installed. No upstream tooling is bundled.

```sh
npm ci
node generate.mjs /path/to/kubai-icons
CGO_ENABLED=0 go test ./...
```

The generator reads the registry, strips static svg functions, bundles definitions, lowers the supported syntax to instructions, and computes templates, event targets, badge and mask metadata. An optional third CLI argument after the upstream path selects the first N entries in names for benchmark generation. Generation replaces ir.gz. Unknown syntax, operators and method names stop the build. Semantic changes still require independent replay. fixtures.gz contains 3,118 reference frames for 30 icons. TestCatalog exercises all generated names. To replay a single independent newline JSON gzip shard, run REPLAY=/path/to/web0.gz go test -run TestReplay -v -count=1. The separate full lab also compares pixels.

## Scope

The shared evaluator serializes stepping across players. It models the operations used by the tested catalog, including specific numeric rounding and regex behavior. It cannot safely execute arbitrary scripts. Only use trusted generated data. This prototype loads the entire selected catalog at first use and assumes default color and size. It has no UI lifecycle, frame scheduler or production cache. Input timestamps, reduced motion, themes, repeated identical events, and real device behavior need further coverage. See REPORT.md for measured limits.
