# v0.2.2

Runtime performance improvements for the SVG player and host-driven motion API. Existing callers need no code changes.

- Reduce temporary allocations during variable binding, argument evaluation and interpolation.
- Preserve closure behavior and the current pose when reversing an animation.
- Add benchmarks for host-driven sampling. On an Apple M2 Max with Go 1.27.3, Search, BellPlus and Shuffle took 32–37% less time per sample and allocated 33–37% fewer bytes than v0.2.1. These measurements exclude SVG parsing and drawing. See the [performance report](docs/performance.md) for end-to-end results.

```sh
go get github.com/SoaringLabs/movo/kubai@v0.2.2
```

# v0.2.1

Native Motion Integration lets toolkits drive Layered animations while keeping their own rendering pipeline.

- Generate standalone Layered motion programs from a trusted Kubai checkout with `--motion`.
- Read named attributes and numeric geometry directly with the experimental [motion API](docs/native-motion.md). Drive transitions with Kubai easing or a host curve.
- Check the generated programs against independent Web motion traces and verify single-icon pruning. Existing SVG constructors and timing remain unchanged.

```sh
go get github.com/SoaringLabs/movo/kubai@v0.2.1
```

# v0.2.0

Movo now supports custom colors for all 3,166 Kubai Layered icons. Existing constructors keep their default appearance.

- Choose an accent, soften fills or override badge colors with immutable themes. Validate user input with `kubai.ParseTheme`.
- Reduce repeated geometry calculations for complex ribbons such as Shuffle and Mop.
- Run standalone MyGo and NSGo examples with hover reversal and reduced motion.
- Verify four palettes per icon against 12,664 upstream SVG digests. Reproduce Web motion captures and compare catalog updates with the new development tools.

The runtime remains pure Go with no external Go dependencies. Go 1.27.3 or newer is required. Movo code and Kubai assets have separate MIT notices in LICENSE and LICENSE-ICONS.

```sh
go get github.com/SoaringLabs/movo/kubai@v0.2.0
```

# v0.1.0

First preview of the pure Go player and Kubai Layered adapter.

- Play 3,166 icons from Kubai Icons v0.28.0 with hover, toggle, interruption and reset.
- Use named constructors for automatic pruning or dynamic lookup for the full catalog. Pre-release users should change icon imports to `github.com/SoaringLabs/movo/kubai`.
- Drive custom programs with the standalone player in `github.com/SoaringLabs/movo`.
- Verify 323,222 frames at 30 Hz and 497,512 at 47 Hz for each API against recorded Web motion attributes.
- Run without cgo, a JavaScript runtime or third-party Go dependencies.

This preview returns default SVG frames. Host rendering and native input integration require separate validation. Line and Duotone are outside this adapter's scope.
