# Contributing to Movo

Start with the [roadmap](ROADMAP.md) and the [open issues](https://github.com/SoaringLabs/movo/issues). Describe the behavior you want to change and how a consumer can verify it. For visual bugs include the icon name, timestamps and input events, renderer version, output dimensions and an expected frame.

## Local development

Use the Go version in [go.mod](go.mod) or newer. The committed catalog is ready to use. Node.js is only needed to regenerate assets.

```sh
CGO_ENABLED=0 go test ./...
go vet ./...
go test -race ./...
```

Run the race detector separately on a supported host with cgo available. Keep the playback runtime buildable with cgo disabled. Format edited Go sources with gofmt.

## What to include with a change

- **Playback** — add a regression case for the event sequence. Cover interruption and reset where relevant.
- **Catalog or interpreter** — identify the upstream commit and run [full replay](docs/validation.md). Change the generator and regenerate its outputs together. Keep raw upstream scripts out of the module.
- **Performance** — provide a [repeatable comparison](docs/performance.md) with the same toolchain, workload and host.
- **Public API** — show a minimal consumer, describe compatibility and update the README.

Link the tracking issue, list the checks run and call out any unverified renderer or platform. Keep unrelated changes separate. Preserve [upstream notices](LICENSE-ICONS) and record the origin of new assets. Movo code uses [MIT](LICENSE). Review the [distribution inventory](docs/licensing.md) when adding dependencies.
