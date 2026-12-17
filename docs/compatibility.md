# Compatibility

## Released baseline

| Surface | v0.1.0 coverage |
| --- | --- |
| Go | 1.27.3 minimum, pure Go runtime |
| Kubai | [v0.28.0 snapshot](https://github.com/kubai087/kubai-icons/tree/e44579b67353ef8d2983b6e9e39457b53d5f9977), 3,166 Layered icons, default colors |
| Native CI | Linux, Windows and macOS run static and dynamic replay |
| Additional builds | Linux arm64, Windows amd64, macOS arm64 and js/wasm cross-compilation |
| Host | Supplies monotonic milliseconds, input and SVG rendering |

Line and Duotone are outside this adapter's current scope. Pre-1.0 APIs may change. Check the [changelog](../CHANGELOG.md) for releases and the [roadmap](../ROADMAP.md) for plans.

## Renderer checks

Test at the actual display size and scale. Check gradients, filters, masks, badges and rapid hover reversals in the target toolkit. A parser accepting SVG only establishes that it can load the document.

For MyGo, use `ui.Image` for full-color Layered artwork. The monochrome `ui.Icon` path can collapse the lens and body of Camera into one silhouette. For NSGo, verify the rendered result separately from parsing. Keep toolkit dependencies in consumers or standalone examples.
