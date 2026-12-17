# Movo roadmap

Movo aims to make high-fidelity vector animation practical in Go applications. Kubai Layered is the first supported icon family. Keep the runtime pure Go, preserve link-time pruning and verify behavior against independent source output.

**Current release** · [v0.1.0](CHANGELOG.md) plays 3,166 Layered icons from Kubai Icons v0.28.0. Named constructors and dynamic lookup both run with cgo disabled. Custom colors and ribbon optimizations have landed on main for v0.2.0.

**Planning** · [Milestones](https://github.com/SoaringLabs/movo/milestones) group the work by release. Track progress and acceptance evidence in the linked issues. The [changelog](CHANGELOG.md) records shipped changes. Later milestones are proposals without release dates.

## [v0.2.0](https://github.com/SoaringLabs/movo/milestone/1) · Release readiness

A Go developer should be able to install a tagged module, choose a palette and integrate an animated icon without maintaining a local fork. A maintainer should be able to assess the next Kubai update without manually checking thousands of icons.

| Work | Acceptance evidence |
| --- | --- |
| [Playback and color integration](https://github.com/SoaringLabs/movo/issues/1) | Existing constructors retain their defaults. Themed static and dynamic playback agree. Complex ribbons use less work per frame and unused assets remain pruned. |
| [Color verification](https://github.com/SoaringLabs/movo/issues/2) | CI checks the full catalog against four independently generated palettes, including soft fills and badge overrides. |
| [Upstream update detection](https://github.com/SoaringLabs/movo/issues/3) | A version change produces a reviewable inventory diff. Regeneration is reproducible, unsupported operations are reported and independent Web captures validate the update. |
| [Performance regression checks](https://github.com/SoaringLabs/movo/issues/4) | Repeated measurements establish budgets for frame time, allocations, memory and binary size on a documented host. |
| [Error handling](https://github.com/SoaringLabs/movo/issues/5) | Tests cover invalid names, colors and timing inputs. Public errors and trusted generator assumptions are documented. |
| [MyGo and NSGo examples](https://github.com/SoaringLabs/movo/issues/6) | Both examples build independently. Show color, hover reversal and reduced motion. Record visual verification separately from parsing. |
| [Consumer and contributor guides](https://github.com/SoaringLabs/movo/issues/7) | A clean module can follow the documented setup without a local replace directive. Contributors can reproduce the relevant checks. |
| [Licensing and attribution](https://github.com/SoaringLabs/movo/issues/8) | Record the maintainer's code license decision and audit notices for icons, generated assets and examples before public distribution. |

### Delivery order and Kubai integration

1. With #1 complete, finish color CI (#2), reproducible upstream updates (#3) and performance budgets (#4). Compare v0.1.0 with the candidate on the same host. Start licensing review (#8) in parallel.
2. Reproduce the Layered comparison against the current Kubai Go implementation and independent Web output. Share the results and proposed dependency and update process with Kubai maintainers for feedback.
3. Complete input handling (#5), exercise both toolkits (#6) and finalize the guides (#7). Verify licensing and public access to the pinned Movo version before asking upstream to depend on it.
4. **In the second half of v0.2.0, open a Kubai PR to replace Layered playback inside the existing MyGo and NSGo packages.** Preserve public constructors, styling, event behavior and asset pruning. Leave Line and Duotone untouched. Test existing callers without source changes and document how to revert the integration. Post the [comparison comment](docs/kubai-pr-comparison.md) on the PR with fresh results and reproducible evidence.

Track submission and maintainer feedback separately from the Movo release. Upstream approval and merge are independent decisions.

**Release check** · Review all eight issues and record any scope changes here. Require passing native replay on Linux, macOS and Windows for both APIs, verified asset pruning and a clean consumer build. Preserve the [validation evidence](docs/validation.md) for the exact release commit.

## v0.3.0 · Developer experience

- Design pause, resume, replay, speed and reduced-motion controls that preserve the last displayed pose across interruptions.
- Explore icon metadata and search with an explicit binary-size cost. Keep static consumers free of the full registry.
- Build an interactive gallery that demonstrates controls, palettes and integration pitfalls.

## v0.4.0 · Runtime efficiency

Use [measurements](docs/performance.md) to prioritize allocation hotspots, cold start, cache retention and concurrent playback. Prototype a more compact instruction format and a way to avoid reparsing unchanged SVG. Adopt changes only when the workload improves and reference playback remains accurate.

## v1.0.0 · Stable public contract

Define API compatibility, migration and deprecation rules. Document supported platforms and the versioning boundary for generated data. Validate a second animation source through the [Program interface](docs/architecture.md) before committing to a general abstraction.

## Scope boundaries

Movo focuses on animation playback. The host remains responsible for windowing and rendering. A general JavaScript engine, a custom SVG renderer, full Lottie support, a new authoring language and complete UI component libraries are outside this plan.
