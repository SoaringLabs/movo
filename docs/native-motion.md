# Host-driven Kubai motion

This experimental API is available on the v0.2.1 development branch. For applications that display complete SVGs, keep using the [standard player](../README.md#quick-start).

Use this path when a toolkit already owns its paint templates, masks and scheduling. The host generates motion programs from the same Kubai checkout as its artwork. The resulting Go package imports only `github.com/SoaringLabs/movo/kubai/motion`. It has no dependency on the bundled icon catalog. A source change using supported instructions can ship with the host after regeneration and validation. New instructions may require a generator and runtime update.

## Generate a package

From the Movo checkout, install the locked build dependencies and supply a trusted Kubai tree. The generator executes code from that tree. Keep both revisions pinned in the host build.

```sh
npm ci --ignore-scripts
mkdir -p /path/to/host/internal/motiondata
printf 'search bell-plus wifi-off\n' > /path/to/host/motion-names
node kubai/generate.mjs /path/to/kubai-icons --motion \
  /path/to/host/internal/motiondata/icons_gen.go /path/to/host/motion-names
```

Omit the names file to generate the full set. Names are exact source IDs separated by spaces, commas or newlines. For generated bindings, match IDs before mapping to Go symbols. For example, the source ID `cpu` becomes `Cpu` here and may be spelled `CPU` by the toolkit. Reference individual constructors to allow Go to prune unused assets. Retain the [icon license](../LICENSE-ICONS) when distributing generated artwork and programs.

## Drive a view

Import the generated package using the host module path. Keep one pose per mounted view. Serialize its calls on the render thread.

```go
p := motiondata.BellPlus()
p.Begin(true, false) // hover, active
p.Sample(0.25)       // a quarter of the host duration has elapsed
transform, present := p.Attr("bell", "transform")
radius, numeric := p.Number("kbK", "r")
```

Use the returned values in the toolkit's native template. Attributes are keyed by the source element's `data-n` and attribute name. A missing attribute returns false. Clear removed attributes when painting. The host owns dependencies such as masks, derived clip paths, gradients, highlights, shadows and color overrides.

- Call `Begin` only when the target changes. It snapshots the last sampled pose. Reuse the displayed frame at the event timestamp, then advance on the next tick. Some paths depend on the direction of travel even at zero progress.
- Pass elapsed time divided by duration to `Sample` for the Kubai curve. The reference duration is 460 ms. For a custom curve, call `SampleEased` with its result instead. Both methods clamp finite input to [0, 1] and panic on NaN or infinity. Overshoot is unsupported.
- For reduced motion, call `SampleEased(1)` immediately after `Begin`. Stop scheduling frames at the endpoint. To reset to pristine state, construct a fresh pose.

## Generated format and verification

The generated code calls `motion.NewV1`. Its arguments are trusted build artifacts. Malformed data may panic. A future incompatible generator must use a new entry point. The runtime caches up to 32 decoded programs by content, so two source revisions can coexist. Each pose has independent mutable attributes. A shared interpreter serializes evaluation within a program.

Run `python3 scripts/check-motion.py /path/to/kubai-icons` on the [pinned source](https://github.com/kubai087/kubai-icons/tree/e44579b67353ef8d2983b6e9e39457b53d5f9977). It compares five regenerated fixtures, builds a Search consumer from all 3,166 constructors, checks retained resources, and replays 323,222 frames at 30 Hz plus 497,512 at 47 Hz. The test registry lives only in a temporary directory. The [Web reference hash](validation.md) covers selected named attributes rounded to two decimals. Verify toolkit-specific clipping, pixels, input and drawing cost separately.
