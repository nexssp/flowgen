# FlowGen handover

## Current state

The root generator module and all six standalone generated modules use Flow `v0.102.0` and Kernel `v1.0.0`. The six `.nflow` examples use lowercase `snake_case` schema names, typed pipeline contracts, direct named calls, and current expression syntax. Generated bundles remain deterministic and are still produced from their canonical manifests.

## Verification

- `go test ./...` at the repository root: passed.
- `make generate-examples`: passed; all six generated bundles were regenerated.
- In each generated module, `go test ./...`, `go vet ./...`, and `go mod verify`: passed.
- Flow v0.102.0 `nflow fmt --write`, `nflow fmt --check`, and `nflow lint` across all six examples: passed.
- All six examples ran successfully with `--json`; each workflow's `@assert` checks passed.

### CLI working-directory caveat

Flow v0.102.0 currently identifies its own source root by searching for a `go.mod` line containing `module github.com/nexssp/flow`. When the CLI is launched with this repository as its working directory, that substring also matches FlowGen's `module github.com/nexssp/flowgen`, causing the external-module harness to replace Flow with the FlowGen checkout and fail to find Flow packages. This is an upstream Flow CLI issue, not a FlowGen dependency or syntax failure.

For validation, build the CLI from the Flow `v0.102.0` tag and invoke it with the working directory set to that Flow source root, passing absolute paths to the `.nflow` files. Formatting, lint, and all runtime examples passed in that setup. Do not change Flow's separate repository as part of FlowGen work; fix the detection upstream before expecting the example targets to work when invoked from the FlowGen checkout itself.
