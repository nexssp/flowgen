# nflow-genlib

`nflow-genlib` is a small, standalone Go command that turns an explicit allowlist of package-level Go functions into a statically typed NFlow/Flow bundle. It inspects packages with `go/packages` and `go/types` at generation time, then emits ordinary Go calls wrapped with Kernel's typed `action.New[Req, Res]` API. Generated action execution uses no reflection, dynamic dispatch, or request-copy adapter.

## Repository placement

Keep this tool in its own repository, separate from both `nexssp/flow` and `nexssp/kernel`. It is an integration-time developer tool, not a Flow language feature or a Kernel runtime primitive. That keeps the two core projects unchanged and lets library owners adopt the generator independently. This source project is not published remotely; creating a repository is a separate decision.

## Requirements

- Go 1.27.4 or newer.
- Run the command from the consumer module or workspace that can load the library package.
- A compatible Flow CLI (`nflow`) for running the integration examples through `@require`.

The generator itself uses Flow `v0.94.0` for the existing `extensions/template.Render` helper and Kernel `v0.40.3`, the versions required by that Flow release. The generated bundle uses the stable `compiler.Bundle` / `compiler.Register` and typed `action.New` contracts, tested against Kernel `v0.40.3` in the example modules. No Flow or Kernel source changes are required.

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

Until the source is published, use the built binary from this checkout. After a repository is created and a release is published, the usual `go install <module>/cmd/nflow-genlib@<version>` workflow can be added. The command writes only the generated file; its default is `nexssflow/genlib_generated.go` in the consumer module.

`--func` is repeatable. If it is omitted, the action keys in `--manifest` are the explicit function allowlist; without either selector, generation fails. The generator never auto-exposes other exported functions. A manifest can also set `package`, `namespace`, `dir`, or `out`; corresponding command-line flags override those settings. With a manifest, the package defaults to `./library`, the namespace is inferred from the action names, and the directory defaults to the manifest's directory. The default output is `nexssflow/genlib_generated.go` within the selected directory. Relative `dir` and `out` values in YAML are resolved from the YAML file. The generated package is named `nexssflow`; it has a bundle ID equal to the selected namespace, a `Bundle` factory, an `init` registration, and one typed action per selected function. NFlow consumers load the bundle through Flow's ordinary `@require` path; the integration examples do not embed a custom Go host.

## Runnable NFlow examples

Each integration has a plain `.nflow` example, manifest, and generated bundle project. The `.nflow` source uses Flow's normal `@require` directive to load its local generated module—for example, the I/O source requires `../../generated/go_io`. Run it with the Flow CLI; there is no per-example Go host. The existing `catalog` example remains a separate basic library example.

| Example | Generated project | Selected functions | Manifest | Generated bundle |
| --- | --- | --- | --- | --- |
| `examples/catalog` | stays in the example module | `FindUser` | `examples/catalog/nflow-genlib.yaml` | `examples/catalog/nexssflow/genlib_generated.go` |
| `examples/io` | `generated/go_io` | `CopyText`, `ReadAllText`, `ReadLimitedText` | `examples/io/nflow-genlib.yaml` | `generated/go_io/nexssflow/genlib_generated.go` |
| `examples/flag` | `generated/flag_repo` | `ParseFlags` | `examples/flag/nflow-genlib.yaml` | `generated/flag_repo/nexssflow/genlib_generated.go` |
| `examples/os` | `generated/os_repo` | `InspectFile` | `examples/os/nflow-genlib.yaml` | `generated/os_repo/nexssflow/genlib_generated.go` |
| `examples/template` | `generated/template_repo` | `RenderTemplate` | `examples/template/nflow-genlib.yaml` | `generated/template_repo/nexssflow/genlib_generated.go` |
| `examples/xxhash` | `generated/xxhash_repo` | `HashText` | `examples/xxhash/nflow-genlib.yaml` | `generated/xxhash_repo/nexssflow/genlib_generated.go` |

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

The other integrations follow the same layout: each `examples/<name>` directory contains the NFlow source and the one canonical YAML definition; each `generated/*` project contains its wrapper package, standalone Go module, and generated bundle. The YAML is not copied into generated modules. Those modules can still be built and published independently. The I/O project is named `generated/go_io`; the other projects use names such as `generated/flag_repo`. Their checked-in module paths use `example.com/...` placeholders; change the module path to the intended repository path and regenerate before publishing. Local `@require` paths can then be replaced with the published module selector.

Every manifest is keyed by the selected exported wrapper function. Its keys are an explicit allowlist, and its entries can also provide action names, descriptions, or safe error mappings. `make generate-example-<name>` reads that definition directly, selects the listed functions, and loads the package from the configured consumer module; other exported functions remain unavailable. No settings or YAML files are copied by Make.

From the project root, generate one integration bundle without running its example, or generate and run that `.nflow` end to end. Each generation target passes only its YAML definition; package selection, action metadata, and consumer-module location come from the definition, with the standard output path supplied by the generator. The example targets use `nflow` from `PATH`; set `NFLOW` to another compatible CLI command if needed.

```sh
make generate-example-io     # or: generate-example-flag, -os, -template, -xxhash
make example-io              # or: example-flag, -os, -template, -xxhash
make generate-examples       # generate all six bundles; do not run examples
make example-nflow           # run catalog and all five @require-based integrations
```

The catalog remains a separate example with its own small host. The five integration examples are source-only NFlow folders, and each generated bundle project is a separate Go module; the root `go test ./...` does not descend into those generated modules. The five generated integration bundle files are checked in so those folders are complete and independently buildable. The catalog bundle remains on-demand and gitignored, as before.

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
