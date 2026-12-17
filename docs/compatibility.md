# Compatibility

## Released baseline

| Surface | v0.2.1 coverage |
| --- | --- |
| Go | 1.27.3 minimum, pure Go runtime |
| Kubai | [v0.28.0 snapshot](https://github.com/kubai087/kubai-icons/tree/e44579b67353ef8d2983b6e9e39457b53d5f9977), 3,166 Layered icons, default colors and custom themes |
| Native CI | Linux, Windows and macOS run static and dynamic replay |
| Additional builds | Linux arm64, Windows amd64, macOS arm64 and js/wasm cross-compilation |
| SVG player | Host supplies monotonic milliseconds, input and SVG rendering |
| [Native motion](native-motion.md) | Experimental. Host supplies normalized progress, input and painting. Linux CI replays generated programs against both Web timelines. |

Line and Duotone are outside this adapter's current scope. Pre-1.0 APIs may change. Check the [changelog](../CHANGELOG.md) for releases and the [roadmap](../ROADMAP.md) for plans.

## Renderer checks

Test at the actual display size and scale. Check gradients, filters, masks, badges and rapid hover reversals in the target toolkit. A parser accepting SVG only establishes that it can load the document.

For MyGo, use `ui.Image` for full-color Layered artwork. The monochrome `ui.Icon` path can collapse the lens and body of Camera into one silhouette. For NSGo, verify the rendered result separately from parsing. Keep toolkit dependencies in consumers or standalone examples.

## Input contract

- Use exact, case-sensitive catalog names. Unknown names return a nil player and an error from New or Theme.New. Check errors before using a player.
- ParseTheme accepts a six-digit hexadecimal accent prefixed with #. The optional badge accepts the same format, an empty string or lowercase semantic. Use ParseTheme for external values. Accent and BadgeColor panic on invalid literals.
- Supply a non-nil Program and a finite, nonnegative duration to NewPlayer. A nil interface or invalid duration panics. A typed nil implementation is invalid too and may fail in its Reset method. Zero duration settles on the next Frame.
- Frame, Hover and Active share one clock starting at zero. Earlier, negative and nonfinite times reuse the previous timestamp. Events still update their flags. Reset clears time and state. Keep rendering while Running is true.
- The generator imports and executes trusted upstream modules. Catalog bytes and programs are internal build products. Never accept arbitrary catalogs or JavaScript from application input.
