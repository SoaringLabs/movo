# v0.1.0

First preview of the pure Go player and Kubai Layered adapter.

- Play 3,166 icons from Kubai Icons v0.28.0 with hover, toggle, interruption and reset.
- Use named constructors for automatic pruning or dynamic lookup for the full catalog. Pre-release users should change icon imports to `github.com/SoaringLabs/movo/kubai`.
- Drive custom programs with the standalone player in `github.com/SoaringLabs/movo`.
- Verify 323,222 frames at 30 Hz and 497,512 at 47 Hz for each API against recorded Web motion attributes.
- Run without cgo, a JavaScript runtime or third-party Go dependencies.

This preview returns default SVG frames. Host rendering and native input integration require separate validation. Line and Duotone are outside this adapter's scope.
