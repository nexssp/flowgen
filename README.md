# FlowGen

FlowGen is a small, standalone Go generator, invoked as `nflowgen`, that turns an explicit allowlist of package-level Go functions into a statically typed NFlow/Flow bundle. It inspects packages with `go/packages` and `go/types` at generation time, then emits ordinary Go calls wrapped with Kernel's typed `action.New[Req, Res]` API. Generated action execution uses no reflection, dynamic dispatch, or request-copy adapter.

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
go build -o ./nflowgen ./cmd/nflowgen
```

Run it with the canonical YAML definition:

```sh
nflowgen generate --manifest nflowgen.yaml
```

Install the released command with `go install github.com/nexssp/flowgen/cmd/nflowgen@v0.1.0`, or build it from this checkout. The command writes only the generated file; its default is `nexssflow/genlib_generated.go` in the consumer module.

`--func` is repeatable. If it is omitted, the action keys in `--manifest` are the explicit function allowlist; without either selector, generation fails. The generator never auto-exposes other exported functions. A manifest can also set `package`, `namespace`, `dir`, or `out`; corresponding command-line flags override those settings. With a manifest, the package defaults to `./library`, the namespace is inferred from the action names, and the directory defaults to the manifest's directory. The default output is `nexssflow/genlib_generated.go` within the selected directory. Relative `dir` and `out` values in YAML are resolved from the YAML file. By default, the generated `nexssflow` package contains a bundle factory and an `init` registration for NFlow consumers to load through Flow's ordinary `@require` path.

Use `--fragment` to add actions to an existing adapter without generating a second `Bundle` factory or `init` registration. It writes `nexssflow/genlib_<namespace>_actions.go` by default and exports a namespaced helper such as `GenlibRepoActions() []action.AnyAction`. Append its actions to the existing library:

```go
Actions: append(existingActions, GenlibRepoActions()...),
```

This keeps the existing adapter as the single owner of the bundle ID, library, and registration while letting FlowGen generate additional typed action bridges.

## Fresh typed target

`--target fresh` emits a typed bundle for the standalone `flow_fresh` module instead of a legacy `compiler.Bundle`. The output defaults to `freshflow/fresh_generated.go`. It imports `github.com/nexssp/kernel/action` directly and does not import `github.com/nexssp/flow/compiler` or generate `init` registration or `action.AnyAction`.

Each selected function produces a constructor such as `CalculateAction() *action.Builder[Req, Res]`, using the existing generated error mapping. Named request/result types from the wrapped library are re-exported as nominal type aliases so Flow Fresh bindings can use them without an `any` or map bridge. The generated `Bindings` Go manifest lists each canonical action name, constructor, request type, and response type. A deterministic `freshflow.json` sidecar is written next to the Go file for Flow Fresh's original `@require` directive; it also carries field descriptors for named request/response structs, allowing Flow Fresh to match original-style schema names structurally. Flow Fresh resolves the local Go package import path from the module's `go.mod` and binds the action automatically.

Example (from this checkout, generating into a sibling `flow_fresh` module):

```sh
go run ./cmd/nflowgen generate \
  --package github.com/nexssp/flow_fresh/libraries/fees \
  --namespace fees --func Calculate --target fresh \
  --dir ../flow_fresh \
  --out ../flow_fresh/bundles/fees/fresh_generated.go
```

`--target fresh` does not support `--fragment`; the legacy target remains the default. Flow Fresh binds the generated constructor through `@require <bundle-dir>` and its typed adapter performs the schema-to-bundle nominal conversion.

All 13 original `.nflow` example files have been generated and run unchanged through flow_fresh using fresh target bundles at `generated/*/freshflow` and generated runners at `generated/*/flowspec_*`.

## Flow examples through `@require`

All twelve integrations have plain `.nflow` examples, manifests, and generated standalone bundle modules. Each `.nflow` source loads its local generated module through Flow's ordinary `@require` directive; no app-specific Go host is needed. The examples target Flow `v0.117.1`. That CLI can misidentify this repository as the Flow source tree when launched from this checkout because `github.com/nexssp/flowgen` shares a prefix with Flow's module path; run it from the Flow source root with absolute example paths. See the [current handover](docs/handover.md) for verified commands and results.

| Example | Generated project | Selected functions | Manifest | Generated bundle |
| --- | --- | --- | --- | --- |
| `examples/catalog` | `generated/catalog` | `FindUser` | `examples/catalog/nflowgen.yaml` | `generated/catalog/nexssflow/genlib_generated.go` |
| `examples/io` | `generated/go_io` | `CopyText`, `ReadAllText`, `ReadLimitedText` | `examples/io/nflowgen.yaml` | `generated/go_io/nexssflow/genlib_generated.go` |
| `examples/fileio` | `generated/go_fileio` | `WriteFile` | `examples/fileio/nflowgen.yaml` | `generated/go_fileio/nexssflow/genlib_generated.go` |
| `examples/flag` | `generated/flag_repo` | `ParseFlags` | `examples/flag/nflowgen.yaml` | `generated/flag_repo/nexssflow/genlib_generated.go` |
| `examples/os` | `generated/os_repo` | `InspectFile` | `examples/os/nflowgen.yaml` | `generated/os_repo/nexssflow/genlib_generated.go` |
| `examples/template` | `generated/template_repo` | `RenderTemplate` | `examples/template/nflowgen.yaml` | `generated/template_repo/nexssflow/genlib_generated.go` |
| `examples/xxhash` | `generated/xxhash_repo` | `HashText` | `examples/xxhash/nflowgen.yaml` | `generated/xxhash_repo/nexssflow/genlib_generated.go` |
| `examples/textkit` | `generated/textkit` | `Normalize`, `CountWords` | `examples/textkit/nflowgen.yaml` | `generated/textkit/nexssflow/genlib_generated.go` |
| `examples/money` | `generated/money` | `BuildOrderReport` | `examples/money/nflowgen.yaml` | `generated/money/nexssflow/genlib_generated.go` |
| `examples/semver` | `generated/semver` | `Split`, `Bump` | `examples/semver/nflowgen.yaml` | `generated/semver/nexssflow/genlib_generated.go` |
| `examples/ids` | `generated/ids` | `NewToken`, `Hash`, `Fingerprint` | `examples/ids/nflowgen.yaml` | `generated/ids/nexssflow/genlib_generated.go` |
| `examples/profile` | `generated/profile` | `Normalize`, `Lookup` | `examples/profile/nflowgen.yaml` | `generated/profile/nexssflow/genlib_generated.go` |

For example, the I/O integration contains:

```text
examples/io/
├── main.nflow                      # workflow, assertions, and local @require
└── nflowgen.yaml               # canonical selection and action metadata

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
make generate-examples       # generate all twelve bundles; do not run examples
make example-nflow           # run all twelve @require-based integrations
```

All examples are source-only NFlow folders, and each generated bundle project is a separate Go module; the root `go test ./...` does not descend into those generated modules. Their generated bundle files are checked in so each project is complete and independently buildable. There are no app-specific `main.go` hosts: Flow loads every generated library through `@require`.

## Supported functions and payloads

A selected function must be exported and package-level. Generic and variadic functions are not supported. The remaining constraints are deliberately broad so that most ordinary Go functions work directly.

**Parameters.** A function may take:
- no request value (`func Now() T`),
- one request value (`func Find(req Request) T`),
- one request value plus a leading `context.Context` (`func Find(ctx context.Context, req Request) T`),
- or one request value plus a trailing `context.Context` (`func Find(req Request, ctx context.Context) T`).

More than one non-context parameter is not supported; for such APIs, wrap the inputs in a request DTO.

**Request and response types.** The request (when present) and the response may be any JSON-serializable type: scalars (`string`, `int`, `bool`, …), named scalar types, arrays/slices, string-keyed maps, structs, or a pointer to one of these. A top-level pointer mirrors the library signature exactly; nested pointers inside a struct remain rejected.

**Results.** A function must return at least one value, and its final result may be `error`. When it returns exactly one non-error value, that value is the action's typed response; when it returns several (`func Stat(path string) (int64, int64, error)`), nflowgen synthesizes a response struct with fields `Value0`, `Value1`, … so the action still exposes a single typed response.

Putting the parameters, payload types, and results together, the following signatures are supported (`Req`/`Res` stand for any allowed payload type — scalar, slice, map, struct, named type, or a pointer to one):

```go
// no request value
func Now() Res
func Now() (Res, error)

// single request value
func Find(Req) Res
func Find(Req) (Res, error)

// leading context.Context
func Find(ctx context.Context, Req) Res
func Find(ctx context.Context, Req) (Res, error)

// trailing context.Context
func Lookup(email string, ctx context.Context) (*Profile, error)

// pointer request/response
func Normalize(p *Profile) *Profile

// multiple non-error results -> synthesized response struct
func Split(v string) (major, minor, patch int, err error)
```

Methods, generic functions, variadic functions, and payloads containing interface/`any`, functions, channels, unsafe pointers, or lifecycle-managed handles/resources remain unsupported.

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
