# Validation

Run commands from the repository root. The [CI workflow](../.github/workflows/verify.yml) defines the platform matrix.

```sh
CGO_ENABLED=0 go test ./...
MOVO_FULL=1 CGO_ENABLED=0 go test -count=1 -run '^TestFull$' -v ./kubai
python3 scripts/check-link.py
```

## Interpreting results

For the v0.1.0 snapshot, each API replays 323,222 frames at 30 Hz and 497,512 at 47 Hz. The second timeline varies interruption and reentry timing. [TestFull](../kubai/full_test.go) checks counts, icon coverage and the [motion hash](../kubai/hash_test.go) for every sampled frame. The hash covers selected attributes of named elements with numbers rounded to two decimals.

Verify color separately against the upstream SVG generator. For pixel comparisons, rasterize the reference and candidate with identical settings and report renderer, dimensions, scale, colors and differing frames. Record real-window interactions separately. Matching motion hashes alone cannot establish correct paint or window behavior.

## Updating references

1. Record the old and new upstream commits. Review the added, changed and removed icons and drawing helpers.
2. Use the [regeneration instructions](../README.md#updating-the-catalog) on a trusted checkout. Repeat generation and compare the generated files.
3. Capture independent Web output for the target revision. Raw captures live outside the repository. With complete captures available, run `python3 pack-reference.py /path/to/web-captures` inside kubai. Reconcile any changed expected counts against the source inventory.
4. Replay both APIs, run the linker check and investigate differences by icon, scenario and frame. Preserve a minimal regression case. Never use Movo output as its own reference.
