# Movo

A pure-Go runtime for animated vector icons. Movo currently plays Kubai Icons Layered animations and returns SVG frames. It has no runtime JavaScript engine, cgo requirement or third-party Go dependencies.

**Experimental.** The catalog currently targets default size and colors. The host application supplies input events, timing and rendering.

```go
import "github.com/SoaringLabs/movo"
```

```go
p := movo.Camera()
p.Hover(0, true)
svg := p.Frame(150) // SVG string, 150 milliseconds after hover began
```

Use a monotonic millisecond clock for Frame, Hover and Active. Deliver a frame before events sharing its timestamp. An interruption starts at the last displayed pose. Keep event ordering consistent within a player.

## Automatic pruning

Call named constructors such as `movo.Camera()`, `movo.Folder()`, `movo.CameraPlus()` and `movo.WifiOff()` for icons known at build time. The Go linker keeps the referenced templates and their drawing programs. Each call creates an independent player. Base and badge code is shared in the binary. No build flags or generation steps are needed by consumers.

For names supplied at runtime, `p, err := movo.New(name)` accepts any catalog entry. A reachable call to New, even with a literal string, retains the full dynamic catalog. Mixing both styles adds the referenced static assets on top of that catalog. For a short dynamic menu use an application-owned map of constructor functions.

## Run locally

```sh
CGO_ENABLED=0 go test ./...
go run ./cmd/demo camera > camera.svg
go test -race ./...
MOVO_FULL=1 CGO_ENABLED=0 go test -run TestFull -v -count=1 .
```

The full check compares 819,180 frame hashes per API across 3,160 icons at 30 and 47 Hz. See [validation and measurements](docs/phase-one.md).

## Regenerate the embedded catalog

The committed catalog uses [Kubai Icons](https://github.com/kubai087/kubai-icons) at 6a458629ecbef30958a041164f261dd5b009ceef. See [icon license](LICENSE-ICONS). For generation only, install Node.js and prepare a trusted upstream checkout with its dependencies.

```sh
npm ci
node generate.mjs /path/to/kubai-icons
```

In a separate checkout, pass a file of comma- or whitespace-separated icon names to build a smaller catalog. The included names file selects 30 examples.

```sh
node generate.mjs /path/to/kubai-icons names
go run ./cmd/demo camera > camera.svg
```

This replaces catalog.bin, icons_gen.go and icons_gen_test.go. Restore the full catalog before running the reference suite. Run `python3 scripts/check-link.py` to verify resource retention in compiled executables.

The generator executes upstream code and compiles a restricted set of operations. Use trusted sources only. New syntax or helper semantics can require runtime updates. Validate against independent Web captures before updating the snapshot.
