# FlowGen

FlowGen is a small, standalone Go generator, invoked as `nflow-genlib`, that turns an explicit allowlist of package-level Go functions into a statically typed NFlow/Flow bundle. It inspects packages with `go/packages` and `go/types` at generation time, then emits ordinary Go calls wrapped with Kernel's typed `action.New[Req, Res]` API. Generated action execution uses no reflection, dynamic dispatch, or request-copy adapter.

See the [generic Go-to-Flow bridge design](docs/generic-bridge-design.md) for the recommended cross-project scope and staged roadmap.

## Repository placement

Keep this tool separate from both `nexssp/flow` and `nexssp/kernel`. It is an integration-time developer tool, not a Flow language feature or a Kernel runtime primitive. That keeps the two core projects unchanged and lets library owners adopt the generator independently. The Go module path is `github.com/nexssp/flowgen`.

## Requirements

- Go 1.27.4 or newer.
- Run the command from the consumer module or workspace that can load the library package.
- A compatible Flow CLI (`nflow`) for running the integration examples through `@require`.

Flowgen and its generated example bundles use Flow `v0.117.1` and Kernel `v1.0.0`. The generated bundles use the stable `compiler.Bundle` / `compiler.Register` and typed `action.New` contracts. No Flow or Kernel source changes are required.

## Build and test

```sh
go test ./...
go test -bench=BenchmarkActionWrapperComparison -benchmem ./internal/generatedfixture
```

Build the command from this checkout:

```sh
go build -o ./nflow-genlib ./cmd/nflow-genlib
```

Run it with the canonical YAML definition:

```sh
nflow-genlib generate --manifest nflow-genlib.yaml
```

Install the released command with `go install github.com/nexssp/flowgen/cmd/nflow-genlib@v0.1.0`, or build it from this checkout. The command writes only the generated file; its default is `nexssflow/genlib_generated.go` in the consumer module.

`--func` is repeatable. If it is omitted, the action keys in `--manifest` are the explicit function allowlist; without either selector, generation fails. The generator never auto-exposes other exported functions. A manifest can also set `package`, `namespace`, `dir`, or `out`; corresponding command-line flags override those settings. With a manifest, the package defaults to `./library`, the namespace is inferred from the action names, and the directory defaults to the manifest's directory. The default output is `nexssflow/genlib_generated.go` within the selected directory. Relative `dir` and `out` values in YAML are resolved from the YAML file. By default, the generated `nexssflow` package contains a bundle factory and an `init` registration for NFlow consumers to load through Flow's ordinary `@require` path.

Use `--fragment` to add actions to an existing adapter without generating a second `Bundle` factory or `init` registration. It writes `nexssflow/genlib_<namespace>_actions.go` by default and exports a namespaced helper such as `GenlibRepoActions() []action.AnyAction`. Append its actions to the existing library:

```go
Actions: append(existingActions, GenlibRepoActions()...),
```

This keeps the existing adapter as the single owner of the bundle ID, library, and registration while letting FlowGen generate additional typed action bridges.

## Flow examples through `@require`

All eight integrations have plain `.nflow` examples, manifests, and generated standalone bundle modules. Each `.nflow` source loads its local generated module through Flow's ordinary `@require` directive; no app-specific Go host is needed. The examples target Flow `v0.117.1`. That CLI can misidentify this repository as the Flow source tree when launched from this checkout because `github.com/nexssp/flowgen` shares a prefix with Flow's module path; run it from the Flow source root with absolute example paths. See the [current handover](docs/handover.md) for verified commands and results.

| Example | Generated project | Selected functions | Manifest | Generated bundle |
| --- | --- | --- | --- | --- |
| `examples/catalog` | `generated/catalog` | `FindUser` | `examples/catalog/nflow-genlib.yaml` | `generated/catalog/nexssflow/genlib_generated.go` |
| `examples/io` | `generated/go_io` | `CopyText`, `ReadAllText`, `ReadLimitedText` | `examples/io/nflow-genlib.yaml` | `generated/go_io/nexssflow/genlib_generated.go` |
| `examples/flag` | `generated/flag_repo` | `ParseFlags` | `examples/flag/nflow-genlib.yaml` | `generated/flag_repo/nexssflow/genlib_generated.go` |
| `examples/os` | `generated/os_repo` | `InspectFile` | `examples/os/nflow-genlib.yaml` | `generated/os_repo/nexssflow/genlib_generated.go` |
| `examples/template` | `generated/template_repo` | `RenderTemplate` | `examples/template/nflow-genlib.yaml` | `generated/template_repo/nexssflow/genlib_generated.go` |
| `examples/xxhash` | `generated/xxhash_repo` | `HashText` | `examples/xxhash/nflow-genlib.yaml` | `generated/xxhash_repo/nexssflow/genlib_generated.go` |
| `examples/textkit` | `generated/textkit` | `Normalize`, `CountWords` | `examples/textkit/nflow-genlib.yaml` | `generated/textkit/nexssflow/genlib_generated.go` |
| `examples/money` | `generated/money` | `BuildOrderReport` | `examples/money/nflow-genlib.yaml` | `generated/money/nexssflow/genlib_generated.go` |

For example, the I/O integration contains:

```text
examples/io/
├── main.nflow                      # workflow, assertions, and local @require
└── nflow-genlib.yaml               # canonical selection and action metadata

generated/go_io/
├── library/io.go                   # Go wrapper; uses the standard library io package
├── go.mod                          # standalone module
└── nexssflow/genlib_generated.go   # generated typed bundle
```

Every integration follows the same layout: each `examples/<name>` directory contains the NFlow source and its canonical YAML definition; each `generated/*` project contains its wrapper package, standalone Go module, and generated bundle. The YAML is not copied into generated modules. Their module paths use the canonical Flowgen namespace, `github.com/nexssp/flowgen/generated/<name>`. If a bundle is moved to another repository, update its module path and regenerate before publishing; local `@require` paths can then be replaced with the published module selector.

Every manifest is keyed by the selected exported wrapper function. Its keys are an explicit allowlist, and its entries can also provide action names, descriptions, or safe error mappings. `make generate-example-<name>` reads that definition directly, selects the listed functions, and loads the package from the configured consumer module; other exported functions remain unavailable. No settings or YAML files are copied by Make.

From the project root, generate one integration bundle without running its example, or generate and run that `.nflow` end to end. Each generation target passes only its YAML definition; package selection, action metadata, and consumer-module location come from the definition, with the standard output path supplied by the generator. The example targets use `nflow` from `PATH`; set `NFLOW` to another compatible CLI command if needed. Flow v0.117.1 can misidentify this checkout when running the examples; see the [handover](docs/handover.md) for the verified workaround.

```sh
make generate-example-catalog # or: generate-example-io, -flag, -os, -template, -xxhash, -textkit, -money
make example-catalog          # or: example-io, -flag, -os, -template, -xxhash, -textkit, -money
make generate-examples       # generate all eight bundles; do not run examples
make example-nflow           # run all eight @require-based integrations
```

All seven examples are source-only NFlow folders, and each generated bundle project is a separate Go module; the root `go test ./...` does not descend into those generated modules. Their generated bundle files are checked in so each project is complete and independently buildable. There are no app-specific `main.go` hosts: Flow loads every generated library through `@require`.

## Supported functions and payloads

A selected function must be exported, package-level, non-generic, and non-variadic. It must have a named struct request value, optionally preceded by exactly `context.Context`, and return one response value, optionally followed by exactly `error`:

```go
func Find(Request) Response
func Find(Request) (Response, error)
func Find(context.Context, Request) Response
func Find(context.Context, Request) (Response, error)
```

Request and response payloads may use JSON-compatible scalar and named scalar values, arrays/slices, string-keyed maps, and structs recursively composed from those types. JSON-ignored fields (`json:"-"`) are not checked. Pointers, interfaces/`any`, functions, channels, unsafe pointers, generic types, streams, and lifecycle-managed handles/resources are rejected. Methods, zero or multiple request parameters, and other return shapes are intentionally out of scope; callers should define a request DTO.

When a library function takes a context, the generated wrapper passes the exact action context through. It does not replace, derive, or clone the context.

## Optional manifest

The YAML definition is the single source for action selection and metadata. Its optional top-level `package`, `namespace`, `dir`, and `out` fields adjust generation settings; ordinary examples need only `dir` when the consumer module is not next to the definition. By default, the package is `./library`, the namespace comes from the action-name prefixes, the consumer directory is the definition's directory, and output is `nexssflow/genlib_generated.go` inside that directory. CLI flags are available as explicit overrides. The action entries provide names, descriptions, and fixed, safe error mappings. References are resolved through the loaded Go package and type information; free-form code is not accepted.

```yaml
dir: ../../generated/go_io
actions:
  CopyText:
    name: go_io.copy_text
    description: Copy text through io.Copy
```

Each error rule must have exactly one of `is` or `as`. Rules are checked in manifest order using `errors.Is` or `errors.As`; the original error is retained as the cause. A non-nil existing `*xerr.AppError` is preserved before rules are considered. Unmapped errors use `xerr.From`. No error text matching or function-name inference is performed.

Manifest entries must correspond to selected functions. Action names must be unique canonical `<namespace>.<lower_snake_case_verb>` names. Invalid packages, signatures, references, kinds, or output source are rejected before the existing output file is replaced.

## Determinism and output safety

- Selected functions, imports, and action declarations are sorted deterministically.
- Generated source is formatted with `go/format`; it contains no timestamps, absolute paths, or machine-specific data.
- The output file is replaced atomically after analysis, validation, and rendering succeed.
- Re-running with unchanged inputs produces byte-identical source.

The generator's work is generation-time analysis only. There is no runtime reflection added by generated wrappers. Kernel and Flow retain their own runtime costs; zero allocations for the full action/Flow path are not promised.

## Error diagnostics and limits

Diagnostics identify the package, function, and unsupported signature or manifest reference where applicable. This MVP deliberately does not generate support for methods, generics, variadics, multiple logical request arguments, arbitrary conversion expressions, streams, handles, or resource lifecycle management. It does not rewrite the library, `go.mod`, Flow, or Kernel.
