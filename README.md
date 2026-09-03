# ojs-wit-codegen

![labs](https://img.shields.io/badge/OJS-Labs-blueviolet)

> **Part of [OJS Labs](https://github.com/openjobspec/openjobspec/blob/main/STABILITY.md#ojs-labs)** — forward-looking R&D, not part of the core release train.
>
> **Experimental support boundary:** the supported WIT grammar subset and
> generated Go output may change without notice. This is not a general-purpose
> WIT toolchain and has no release-support commitment. Maintenance is
> best-effort; report vulnerabilities privately as described in
> [SECURITY.md](SECURITY.md).

Hand-rolled WIT (Wasm Interface Type) parser and Go bindings
generator targeting `spec/wit/wasi-ojs-0.1.0.wit`. We emit idiomatic Go
interfaces for hosts to satisfy and guest stubs that match the world.

This is **not** a general WIT toolchain — `wasm-tools` and `wit-bindgen`
exist for that. We need a tiny, dependency-free parser so the WASI host
can validate the WIT file in CI without pulling Rust + cargo into the Go
build pipeline. Scope is pinned to the subset wasi-ojs uses:

- `package`, `interface`, `world` declarations
- `use ... { ... }` imports
- `type X = Y` aliases
- `record { ... }`, `variant { ... }` definitions (no nested records)
- `func(arg: T, ...) -> result<T, E>` signatures
- Built-in `string`, `u8/u16/u32/u64`, `bool`
- `list<T>`, `option<T>`, `tuple<...>`, `result<T, E>`

Anything outside that subset (resources, async, futures, streams) returns
"unsupported" and points the caller at `wit-bindgen`.

## Usage

    wit-go -in spec/wit/wasi-ojs-0.1.0.wit -out out/ -package wasiojs

Generates `out/types.go`, `out/lease.go`, `out/jobs.go`, `out/worker.go`.

## Status

Sliver. Covers the wasi-ojs 0.1.0 file end-to-end. Re-evaluate against
WASI 0.3 once that lands (probably 2026Q3).

## License

[Apache-2.0](LICENSE)
