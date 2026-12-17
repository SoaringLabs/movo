# Kubai Layered PR comparison

Working draft for a separate comment on the upstream PR. Lead with the new comparison once measured, then include the historical context below.

## Candidate investigation — keep separate from the historical table

On 2026-12-17 we compared the Kubai v0.28.0 MyGo package (e44579b) with the Movo dynamic API (runtime e152703). Kubai master 1ccdd28 changed only the website since that pin. Both used MyGo v0.11.1 to rasterize whole SVGs at 72×72 with black currentColor. The test replayed archived Web SVGs with replacement captures for changed icons, sampled before input. It used the upstream Go motion clock, step rounding and frame-key quantization in a diagnostic driver. Native layer shadows and window composition were excluded.

| Timeline | Web frames | Movo exact pixel matches | Kubai whole-SVG exact matches |
| --- | ---: | ---: | ---: |
| 30 Hz | 323,222 | 323,222 | 342 |
| 47 Hz | 497,512 | 497,512 | 538 |

**Do not present these whole-SVG counts as motion accuracy.** The current Go package emits different paint and mask markup even at rest (for example, circle-chat uses an extra outline mask and a different highlight representation). A single channel change anywhere fails this check. Separate paint from geometry, verify named motion attributes and quantify visible error before quoting the baseline in a public comment. The independent Web recapture reproduced both packed motion timelines exactly. See [capture instructions](validation.md).

## Before posting

- The archived counts here cover the interpreter prototype. The historical MyGo and refined keyframe figures come from earlier experiment summaries. Attach their original logs or label them as historical summaries. Convert relative report links to public commit permalinks.
- Pin the Kubai base, PR head, Movo version and independent Web capture revision. Run both Go implementations against the same icon inventory and event traces at 30 Hz and 47 Hz, including interrupted exits, reentry and clicks. Record exact frame counts and the strict matching rule.
- Report motion hashes, exact pixels and the fraction of frames with more than 1% significantly different pixels separately. Publish thresholds, rasterizer, scale, backgrounds, commands and per-icon results. Include synchronized Web, existing Go and candidate playback for representative failures and any regressions.
- Test MyGo and NSGo separately. Distinguish parsing, rasterization and real-window interaction. Verify existing callers, custom palettes, badge overrides and reduced motion.
- Compare cold start, warm SVG generation, complete drawing, allocations, peak RSS and stripped binary deltas for 1 and 100 named icons against identical empty hosts. Include hardware, build flags, repetitions and any trade-offs. Link the raw results and regeneration instructions.

## Draft comment — historical context

We investigated Layered playback because the first frame often looked correct even when motion diverged. In the historical MyGo run, 99.81% of initial frames passed the strict check, compared with 36.81% across the full 30 Hz timeline (118,737 of 322,610 frames).

These measurements cover **Kubai v0.26.0, 3,160 Layered icons**. The 47 Hz trace also changes interruption and reentry timing. Both SVG outputs were rasterized with MyGo against independently captured Web reference output.

| Timeline | Frames | Implementation | Strict match | Exact pixels | Frames with >1% significantly different pixels |
| --- | ---: | --- | ---: | ---: | ---: |
| 30 Hz | 322,610 | Kubai MyGo | 36.81% | 29.94% | 10.18% |
| 30 Hz | 322,610 | Refined keyframe prototype | 95.07% | 86.82% | 1.41% |
| 30 Hz | 322,610 | Movo interpreter prototype | 100% | 100% | 0% |
| 47 Hz | 496,570 | Kubai MyGo | 39.59% | 31.07% | 10.53% |
| 47 Hz | 496,570 | Refined keyframe prototype | 76.76% | 54.53% | 2.00% |
| 47 Hz | 496,570 | Movo interpreter prototype | 100% | 100% | 0% |

Removing both progress rounding steps raised the 30 Hz strict match rate to 71.26%. Further keyframe refinement reached 95.07%, but the changed event schedule exposed remaining differences. This motivated evaluating the animation logic directly in pure Go.

The interpreter prototype matched all 819,180 sampled frames in both motion hashes and pixels. Its [experiment report](prototype/REPORT.md) and [validation counts](prototype/validation.txt) document the 72×72 MyGo comparison. These results apply to the sampled traces and renderer. Native window composition and NSGo rendering require separate checks.

The later Movo v0.1.0 run covered Kubai v0.28.0 (3,166 icons). It matched 820,734 of 820,734 MyGo rasterized frames. NSGo parsed 9,498 of 9,498 SVG samples. The two catalog versions have different denominators and should be evaluated separately.
