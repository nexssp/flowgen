# NFlow genlib handover

Snapshot: 21 November 2026

> Historical snapshot. For the current repository layout, verification status, and next steps, see the [current handover](docs/handover.md).

## Purpose and current state

`nflow-genlib` is a standalone Go generator intended to make Go packages usable from NFlow with as little repeated hand-wiring as practical. It inspects Go package types at generation time and emits ordinary, statically typed Flow bundles.

The current deliverable is a ZIP-only project. The user explicitly asked for complete ZIPs rather than source patches; no GitHub repository was created or published. The latest archive is [nflow-genlib Flow 0.94.0 2026-11-20-20-19.zip](</workspace/nflow-genlib Flow 0.94.0 2026-11-20-20-19.zip>). Its archive integrity was checked. The latest extracted working copy used for this handover is `/workspace/nflow-genlib-flow094-refresh/nflow-genlib`.

## Settled design decisions

1. Keep the generator in its own repository/project, separate from `nexssp/flow` and `nexssp/kernel`. It is an integration-time developer tool, not an NFlow language feature or Kernel runtime primitive. Flow and Kernel source changes are not part of the MVP.
2. Generate typed Go bundle code at build/generation time using `go/packages` and `go/types`. Generated actions use Kernel’s `action.New[Req, Res]` and Flow’s `compiler.Bundle` / registration contracts. Generated action calls are direct and statically typed: no runtime reflection, dynamic dispatch, arbitrary Go snippets in YAML, or extra request-copy adapter.
3. Expose functions deliberately. The manifest’s action entries are an explicit allowlist; do not automatically publish every exported function in a package. Unsupported functions should fail with useful diagnostics rather than be silently wrapped.
4. Preserve the exact `context.Context` passed to the action when a selected function accepts it. Do not replace it with `context.Background()` or clone it for synchronous work. Use Kernel `xctx` keys only if a later adapter actually needs typed context values.
5. Preserve an existing `*xerr.AppError`; support explicit typed/sentinel error mappings via `errors.Is` / `errors.As`, retaining the original cause; use Kernel `xerr.From` as the fallback. Do not classify by matching error text.
6. Output must be deterministic, formatted with `go/format`, and replaced atomically only after analysis and validation succeed. Re-running with unchanged inputs should produce byte-identical Go source.
7. Keep KISS/DRY and avoid unnecessary allocations/copies. The goal is a small direct typed wrapper; zero allocations are not promised for the whole Flow/Kernel execution path. Measure representative hot paths before making performance claims.

## Supported API boundary in the current MVP

A selected function is an exported, package-level, non-generic, non-variadic function with one named struct request value, optionally preceded by `context.Context`, and one result value, optionally followed by `error`:

```go
func F(Request) Response
func F(Request) (Response, error)
func F(context.Context, Request) Response
func F(context.Context, Request) (Response, error)
```

Supported payloads include JSON-compatible scalar and named scalar values, arrays/slices, string-keyed maps, and recursively composed structs. Pointers, interfaces/`any`, functions, channels, unsafe pointers, generics, streams, and lifecycle-managed handles/resources are outside this MVP. Methods, variadics, zero/multiple request parameters, and other result shapes are also rejected; callers provide a request DTO for a function that needs multiple logical inputs.

This boundary is intentionally narrower than “bind any Go API automatically.” Some packages need small Go adapter functions to convert stateful APIs or multi-argument APIs into the supported DTO shape. The example adapters demonstrate the generated-bundle workflow; they are not bindings to every function in the underlying packages.

## Project layout and integration workflow

Each integration has one authored NFlow example and one canonical YAML manifest. Each generated bundle project is a separate Go module under `generated/`, so it can be built and published independently. The examples do not contain per-library `main.go` hosts; NFlow loads each bundle through ordinary local `@require`, which can later be changed to a published module reference.

- `examples/io` → `generated/go_io`; actions `CopyText`, `ReadAllText`, `ReadLimitedText`.
- `examples/flag` → `generated/flag_repo`; action `ParseFlags`.
- `examples/os` → `generated/os_repo`; action `InspectFile`.
- `examples/template` → `generated/template_repo`; action `RenderTemplate`, using `valyala/fasttemplate`.
- `examples/xxhash` → `generated/xxhash_repo`; action `HashText`, using `cespare/xxhash/v2`.
- `examples/catalog` remains the original basic catalog example with its own small host; it is separate from the five `@require` integrations.

For I/O, the generated bundle imports the ordinary Go `io` package. It exposes value-backed operations; raw `io.Reader` / `io.Writer` handles do not cross the NFlow boundary. Each `examples/<name>` folder contains its `.nflow` source and `nflow-genlib.yaml`; each generated module contains its wrapper library, its own `go.mod`, and `nexssflow/genlib_generated.go`. YAML is not copied into generated modules.

The generator command writes the selected generated Go file (default `nexssflow/genlib_generated.go`) into the consumer module; generation does not rewrite the library, Flow, Kernel, or module files. Generated bundle modules have `example.com/...` placeholders for their module paths. Before publication, choose real module paths, update the paths, and regenerate; local `@require` paths can then be switched to the published module references. The eventual per-module repository destinations are not yet decided.

## Manifest and Makefile decisions

Every manifest is the single source of truth (SSOT) for the action allowlist and metadata, plus any non-default generation settings it needs. Make must not duplicate package, namespace, output, or action settings, and must not copy manifests. Ordinary Make targets pass only the manifest path; the CLI’s other flags remain optional overrides for genuine exceptions. Defaults handle package/namespace/output inference. A manifest entry may define the action name, description, and safe error mappings.

The latest Makefile provides separate targets such as `generate-example-io` and `example-io`, plus `generate-examples` and `example-nflow`. The generated bundle file is checked in for each of the five independent integration modules. `.gitignore` ignores the built `nflow-genlib` executable, temporary `*.tmp` files, and only the on-demand generated catalog bundle; authored `.nflow` examples are tracked.

## NFlow style decisions for the examples

- Use the latest compatible Flow; the final archive targets Flow `v0.94.0` throughout and Kernel `v0.40.3`.
- Keep schemas and named pipeline inputs in lowercase `snake_case`; do not add JSON tags by default.
- Use typed `@schema` and typed `@pipeline` contracts, then direct named pipeline calls such as `pipeline.exercise(text: "...", limit: 10)` rather than object-building syntax when supported.
- Prefer same-name projection shorthand (`{ limit }`) and `.field`/path projection forms instead of repeating a key and identical source path.
- Keep examples runnable and assert meaningful outputs. Field markers such as `field!` were not required for v0.94 compatibility; their availability is a separate syntax choice, not a reason to keep Flow pinned to v0.93.

## Version and verification record

- Latest archive: Flow `v0.94.0` in the root module, catalog example, and all five generated modules; Kernel `v0.40.3`. The root `go.mod` declares Go `1.27.4` or newer.
- Earlier Flow `v0.93.0` snapshot: root tests, generation of all six bundles, all six NFlow example runs, and builds of the five standalone generated modules were reported passing.
- Final Flow `v0.94.0` snapshot: root tests/build, five generated-module builds, dependency checksum verification, and ZIP integrity were reported passing. The final v0.94 CLI/catalog and local `@require` end-to-end runs were not completed because the available CLI was not v0.94 and a build attempt hit disk pressure. The later syntax cleanup to use `{ limit }` was not rerun in a v0.94 CLI.
- The current Sandbox check on 21 November showed 98% disk use with 1.9 GB available; avoid claiming the final v0.94 runtime suite passed until it is rerun successfully.
- An early benchmark compared generated and handwritten action wrappers at 40 B/op and 2 allocs/op in that sample. Treat that only as a comparison, not a universal or whole-runtime zero-allocation claim.

## Open items for the next owner/agent

1. Decide whether the MVP’s one-DTO request contract is sufficient for the “almost no manual work” goal, or whether to design a small, explicit extension for common direct signatures such as `func(string) uint64` and selected multi-argument functions. Keep stateful/resource APIs separate until ownership, cancellation, release, limits, and shutdown semantics are designed.
2. Choose real module/repository paths for the five generated bundles, replace `example.com/...`, and regenerate before publication. No remote project/repository has been created yet.
3. Once enough disk is available and Flow `v0.94.0` is usable, rerun focused tests and the full set of six example targets (`make example-nflow`), plus generated-module builds and `go mod verify`. Keep checks focused first; do not run broad checks unnecessarily.
4. Keep the ZIP as the delivery format unless the owner changes that decision. Do not send project patches for this ZIP-only project.
