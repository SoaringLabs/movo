# How Movo plays an icon

The host owns the clock, events, accessibility preferences and rendering. The [root player](../player.go) owns transition timing and serializes calls. A stateful Program owns the pose and produces SVG. Importing only the root package keeps the Kubai assets out of the application.

## From source to frame

1. At generation time the [Kubai generator](../kubai/generate.mjs) loads a pinned, trusted source tree. It builds SVG templates, resolves named elements, computes targets and compiles drawing helpers into a restricted instruction set.
2. A named constructor such as `kubai.Camera()` loads the referenced template and drawing programs. `kubai.New(name)` looks up a compressed group in the embedded catalog. Both paths construct an independent player.
3. On input, Begin snapshots the most recently drawn pose. Frame advances linear progress and the adapter applies easing, interpolates targets and updates SVG attributes. Once settled, the player returns its cached SVG.
4. The application draws the SVG and requests another frame while Running is true. Use one monotonic clock and draw before sending events with the same timestamp.

## Ownership and extension points

Decoded resources can be shared. A live player retains its group after cache eviction. Drawing within one group is serialized because the interpreter uses shared evaluation state. Never share a stateful Program between players or call back into its Player.

Keep source-specific geometry and paint semantics in the adapter. A new source can first implement Program and demonstrate playback in an independent consumer. The internal catalog format is private to the generator and reader. Only load trusted generated programs.
