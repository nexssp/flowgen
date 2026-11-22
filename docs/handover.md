# FlowGen handover

## Current state

The generator and its existing uncommitted implementation are preserved. All six examples now follow the same layout: `examples/<name>` contains a `.nflow` source and canonical manifest, while `generated/<module>` is a standalone Go module with the library wrapper and generated Flow bundle. Catalog was migrated to `generated/catalog`; its `.nflow` now loads that module through `@require`. There are no example-specific `main.go` hosts, and `make example-catalog` now runs the Flow source.

The catalog bundle is generated from `examples/catalog/nflow-genlib.yaml` into `generated/catalog/nexssflow/genlib_generated.go`. Generated module paths remain `example.com/...` placeholders until real publication paths are chosen. The work is on `main` and intentionally uncommitted for coordinator review; no commit, push, or tag was made.

## Verification

- `go test ./...` from the repository root: passed.
- `go run ./cmd/nflow-genlib generate --manifest examples/catalog/nflow-genlib.yaml`: passed; generated one action.
- `go mod tidy && go test ./...` from `generated/catalog`: passed.
- `go vet ./...` and `gofmt` checks for the catalog module: passed.
- The catalog workflow body passes the Flow formatter in stdin mode when the `@require` line and its separating blank line are excluded. A full `nflow fmt --check` cannot complete for the same harness-build blocker described below.

**End-to-end acceptance is still open:** successful execution of a generated library through stock Flow `@require` has not been demonstrated. Module discovery alone does not pass this check.

Exact command tested:

```sh
/home/ubuntu/go/bin/nflow run examples/catalog/main.nflow --json
```

With stock Flow CLI `v0.96.0`, it exited `2`. The CLI discovered `example.com/catalog` at `/workspace/flowgen-current/generated/catalog`, then failed compiling the runner. It selected `/workspace/flowgen-current` as the replacement for `github.com/nexssp/flow` and reported that this module does not contain `github.com/nexssp/flow/compiler`, `github.com/nexssp/flow/cli`, and related Flow packages. The `github.com/nexssp/flowgen` module path is being mistaken for the `github.com/nexssp/flow` root. The earlier I/O check, `/home/ubuntu/go/bin/nflow run examples/io/main.nflow --json`, likewise discovered `../../generated/go_io` but exited `2` on the same incorrect root selection.

The candidate fix is outside this repository at `/workspace/Flow Root Match 2026-11-22-1229.patch`; it changes Flow's root detection to compare the parsed module path exactly and adds a regression test. It was inspected but not applied here.

## Practical next steps

1. Review and land the Flow root-detection fix in the Flow repository, with its exact-module-path regression test; rebuild or install the corrected stock `nflow`.
2. Rerun the catalog command above and confirm the generated action executes and its assertion passes. Then run `make example-nflow` with the corrected CLI. Treat the check as incomplete until execution—not just `@require` discovery—succeeds.
3. Recheck all standalone generated modules with `go test ./...` and `go mod verify`, and confirm generation remains deterministic.
4. Choose real module/repository paths for the generated libraries before publication, update their module paths and local `@require` selectors, and regenerate.
5. Have the coordinator review the uncommitted changes before any release commit, push, or tag.
