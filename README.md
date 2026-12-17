# Movo

Movo is a pure Go animation player for vector icons. The first adapter plays all 3,166 Layered icons in [Kubai Icons v0.28.0](https://github.com/kubai087/kubai-icons/tree/e44579b67353ef8d2983b6e9e39457b53d5f9977). Applications supply events and a clock, then render the returned SVG. No JavaScript engine, cgo, Node.js or external Go module is required at runtime.

[Roadmap](ROADMAP.md) · [Contributing](CONTRIBUTING.md) · [Architecture](docs/architecture.md) · [Compatibility](docs/compatibility.md) · [Validation](docs/validation.md) · [Performance](docs/performance.md)

## Quick start

With access to this repository and Go 1.27.3 or newer, configure private module access for github.com/SoaringLabs and run `go get github.com/SoaringLabs/movo/kubai@v0.1.0`.

```go
import "github.com/SoaringLabs/movo/kubai"
```

```go
p := kubai.Camera()
initial := p.Frame(0)
p.Hover(0, true)
svg := p.Frame(150)
p.Hover(150, false) // reverse from the last drawn pose
```

Keep one player per control. Use monotonic milliseconds from a common origin. Draw before delivering events at the same timestamp. Call Active for toggle changes. While Running returns true, schedule another Frame on the host display clock. Each transition lasts 460 ms. Reset restores the initial SVG and clears the clock. Calls are serialized, but the host controls their order.

Use named constructors for automatic link-time pruning. A reachable `kubai.New(name)` retains the full catalog even for a literal name. It returns a player and an error for dynamic lookup. For a small menu, use a map of named constructors. Mixing both approaches retains both sets of resources.

The root package provides `movo.NewPlayer(program, durationMS)` for custom stateful renderers implementing Reset, Begin and Draw. Each player owns its program. Zero duration settles on the next frame. Importing the root alone brings in no Kubai assets.

## Layered colors (development branch)

For this preview, use `go get github.com/SoaringLabs/movo/kubai@e152703fb0ce` with private module access. The default constructors keep the original blue. Themed constructors keep link-time pruning too.

```go
violet := kubai.Accent("#8654EC")
camera := violet.Camera()
badge := violet.Soft().BadgeColor("#FF942E").CameraPlus()
icon, err := violet.BadgeColor("semantic").New("camera-plus")
```

Theme values are immutable. Soft lifts the fills and deepens the edges. Semantic badges use the icon's tone where available. Colors are resolved at construction and survive Reset. Use `kubai.ParseTheme(accent, badge)` for user input. Accent and BadgeColor panic on invalid literals. Use #RRGGBB and pass an empty badge for the default. Render as full-color SVG, e.g. MyGo ui.Image, since monochrome masks discard these colors.

Every ordinary Go test run compares 12,664 initial SVG digests against the checked-in Kubai v0.28.0 reference. To reproduce it from the pinned trusted checkout, run the following.

```sh
node scripts/theme-reference.mjs /path/to/kubai-icons > /tmp/movo-themes.txt
cmp kubai/testdata/themes.sha256 /tmp/movo-themes.txt
MOVO_THEME_REFERENCE=/tmp/movo-themes.txt go test -count=1 -run TestTheme ./kubai
```

## Scope and validation

Version 0.1.0 targets default Layered SVGs. Rendering, colors, clipping, input integration and accessibility are host responsibilities. Test masks and strokes in your target renderer. The internal MOV2 catalog and restricted animation interpreter are for trusted generated programs only. The API may evolve before 1.0.

```sh
CGO_ENABLED=0 go test ./...
go run ./cmd/demo camera > camera.svg
go test -race ./...
MOVO_FULL=1 CGO_ENABLED=0 go test -run TestFull -v -count=1 ./kubai
python3 scripts/check-link.py
go test -bench Camera -benchmem ./kubai
```

The full suite checks each API against 820,734 Web frames at 30 and 47 Hz. It compares selected motion attributes rounded to two decimals on named SVG elements, including interrupted transitions. CI replays these captures on Linux, Windows and macOS. Pixel rendering is a separate local check. See [historical measurements](docs/phase-one.md) and [release notes](CHANGELOG.md).

## Updating the catalog

Use a trusted checkout of the pinned upstream revision with its dependencies installed. The generator executes upstream code. See [icon license](LICENSE-ICONS).

```sh
npm ci
cd kubai
node generate.mjs /path/to/kubai-icons
```

An optional second argument, such as `names`, selects a subset and replaces all three generated files. Restore the full catalog before validation. New operations can require interpreter changes. Refresh testdata with `python3 pack-reference.py /path/to/web-captures` from kubai using independent Web captures in experiments/web0.gz through web5.gz and B/h0.gz through h5.gz. Raw captures are external. Never derive expected frames from the Go player.

## Host examples on main

Run `go run .` inside [MyGo](examples/mygo) or [NSGo](examples/nsgo) with repository access. The examples pin a pre-release Movo commit with color support. NSGo requires Go 1.27.5. Each is a separate module with its own toolkit dependencies. Move onto the violet camera and leave before it settles to reverse playback. With reduced motion enabled the examples show the rest pose.

Use one player per visible icon. Keep the same monotonic time origin across input and draws. Request a new frame only while Running returns true. Reuse unchanged SVGs where possible and stop scheduling on unmount. See [input behavior](docs/compatibility.md) and [host responsibilities](docs/architecture.md).

## Licensing

Movo uses [MIT](LICENSE). Retain the [Kubai notice](LICENSE-ICONS) for embedded icon resources. See the [distribution inventory](docs/licensing.md).
