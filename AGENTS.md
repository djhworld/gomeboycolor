# Repository Guidelines

## Project Structure

The root Go module contains the Game Boy Color emulator. `gbc/` coordinates the emulator, while `cpu/`, `gpu/`, `apu/`, `mmu/`, `dma/`, `timer/`, and `cartridge/` implement hardware subsystems. `inputoutput/` and `saves/` define interfaces for frontends. Tests live alongside the packages they exercise.

The terminal, GLFW, and WebAssembly frontends under `frontends/` are separate Go modules that use the local core checkout via `replace` directives. Edit browser assets under `frontends/wasm/static/gomeboycolor/`. Build output goes in the ignored `dist/` directory.

## Build and Run

- Use the Go version declared in the relevant `go.mod`. Run `make` from the root to build all frontends, or use `make terminal`, `make glfw`, or `make wasm` to build one. GLFW requires a C toolchain and the platform dependencies in its README.
- Run `./dist/gomeboycolor-terminal path/to/game.gb` to try a local ROM. Terminal audio uses `ffplay`. Pass `-nosound` to disable audio.
- Run `./dist/gomeboycolor-wasm-server` and open `http://localhost:8080` to try the browser frontend.

## Go Style and Testing

Format changed Go files with `gofmt`, which uses tabs for indentation. Use lowercase package names and MixedCaps identifiers. Follow existing hardware names such as `VRAM`, `DMA`, and `VBlank`.

Run `go test ./...` and `go vet ./...` from the root for the core. Run checks separately in affected frontend modules, for example `(cd frontends/terminal && go test ./...)`. Verify browser changes with `make wasm` and a browser smoke test. Use `*_test.go` files and descriptive `TestXxx` functions. For timing and rendering fixes, assert the affected boundary or pixel behavior with a minimal fixture.

Use the terminal frontend for quick manual checks with a local ROM. Build it with `make terminal`, then play through the affected scene to check rendering, input, or audio in the running emulator.

## Commits and Pull Requests

Use short, imperative subjects, such as “Decode only the affected GPU tile row on VRAM writes.” Describe the behavior change and verification in the pull request, link the related issue, and attach screenshots for visible changes when helpful. Keep local ROMs and saves out of commits.

