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

## Reviewing a Kubai update

Use a clean Git checkout with the pinned commit and candidate history available locally. The first command reads Git metadata only. Review shared helpers as well as individual icons. After reviewing the source, install the upstream development dependencies in that checkout and run `npm ci` in Movo.

```sh
python3 scripts/check-upstream.py /path/to/kubai-icons
python3 scripts/check-upstream.py /path/to/kubai-icons --generate
```

The second command runs trusted upstream JavaScript twice in separate temporary output directories. It reports added and removed names, checks determinism and fails on differences from the three local catalog files. Unsupported syntax or calls stop generation. A changed catalog is a review request. Inspect the failing operation, add a minimal interpreter test and compare with independent Web output before accepting a new pin. A reproducible build alone cannot detect changed semantics.

For a new reference, exercise the upstream Web controller with a controlled animation clock. Record one JSON line per frame with icon `n`, scenario `s`, zero-based frame `k`, milliseconds `t`, motion hash `h` and optional event `kind` (hover or state) and boolean `on`. Sample before applying the event. Preserve the full SVG separately for pixel tests. Use the existing 30 and 47 Hz input schedules and shard by icon. Run the following from the repository root using Bash, Node 24 and the upstream jsdom dependency. Add --svg after the shard number to retain full frames for offline pixel checks. Keep raw files outside the repository.

```bash
set -eo pipefail
upstream=/path/to/kubai-icons
raw=$(mktemp -d)
mkdir -p "$raw/experiments" "$raw/B"
for i in 0 1 2 3 4 5; do
  node scripts/capture-web.mjs "$upstream" 30 "$i" | gzip > "$raw/experiments/web$i.gz"
  node scripts/capture-web.mjs "$upstream" 47 "$i" | gzip > "$raw/B/h$i.gz"
done
(cd kubai && python3 pack-reference.py "$raw")
MOVO_FULL=1 CGO_ENABLED=0 go test -count=1 -timeout=15m ./...
```

Review counts in both the packer and TestFull and rerun both APIs. Update the pin, theme reference and inventory checks together.

## Color regression

The checked-in `kubai/testdata/themes.sha256` contains SHA-256 hashes of upstream fillTemplate output at size 36. Each icon has four consecutive entries in generator order (default, violet, soft cyan with orange badge, pink with semantic badge). Follow the [README](../README.md) to reproduce them. Missing or extra entries, unknown names and digest differences fail ordinary tests. These are initial SVG byte comparisons. Validate transitions and final painting separately.
