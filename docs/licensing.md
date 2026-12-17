# Distribution inventory

- Movo source, tests, documentation and example code use the [MIT license](../LICENSE). The runtime imports only Go standard library packages.
- The generated Layered templates and programs in kubai/icons_gen.go, kubai/catalog.bin and kubai/internal/motiondata/icons_gen.go derive from Kubai icons, badges and core package code. Keep [LICENSE-ICONS](../LICENSE-ICONS) with distributions, including consumer binaries embedding resources. The notice matches licenses/LICENSE-ICONS at [the pinned revision](https://github.com/kubai087/kubai-icons/blob/e44579b67353ef8d2983b6e9e39457b53d5f9977/LICENSING.md). Test fixtures and palette hashes are derived validation data.
- The generator imports upstream tools from a separate trusted checkout. Keep upstream website, tools, skill and brand assets outside the distribution. Movo does not bundle the Kubai Go ports.
- Acorn and esbuild are development dependencies. The two examples resolve MyGo and NSGo in separate Go modules. No toolkit sources or binaries are bundled. Before distributing compiled examples, inventory the linked modules with go version -m and include applicable third-party notices.
- For each release, inspect the source archive and downloaded module for both license files and verify the tag and checksums. Recheck attribution when updating the upstream pin or adding generated sources.
