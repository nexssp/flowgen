# FlowGen handover

## Current state

The root generator module and all seven standalone generated modules use Flow `v0.117.1` and Kernel `v1.0.0`. The six original `.nflow` integrations plus `textkit` use typed NFlow workflows and canonical manifests. Their generated bundle modules use the canonical `github.com/nexssp/flowgen/generated/...` namespace rather than `example.com` placeholders.

## Verification

- `GOWORK=off go test ./...`, `GOWORK=off go vet ./...`, and `GOWORK=off go build -o /tmp/flowgen-nflow-genlib ./cmd/nflow-genlib` at the repository root: passed.
- `GOWORK=off make generate-examples`: passed; all seven generated bundles were regenerated from their manifests.
- In each of the seven generated modules, `GOWORK=off go test ./...`, `GOWORK=off go vet ./...`, and `GOWORK=off go mod verify`: passed.
- Flow v0.117.1 `nflow fmt --check` and `nflow lint` across all seven examples: passed.
- All seven examples ran successfully with `--json`; their `@assert` checks passed. Textkit returned `{"text":"hello, nflow!"}` and `{"text":"hello, nflow! flowgen makes go helpers callable.","words":7}`.

### CLI working-directory caveat

Flow v0.117.1 still identifies its source root by matching a `go.mod` line containing `module github.com/nexssp/flow`. When launched with this repository as its working directory, that substring also matches Flowgen's `module github.com/nexssp/flowgen`; the external-module harness then treats this checkout as Flow and fails to find Flow packages. This was reproduced from `/workspace/flowgen` and is an upstream CLI detection issue, not a Flowgen dependency or syntax failure.

For NFlow validation, build the CLI from the Flow `v0.117.1` source checkout and keep the working directory at that Flow source root while passing absolute paths to Flowgen's `.nflow` files. Formatting, lint, and all seven runtime examples passed in that setup. `make generate-examples` works from the Flowgen checkout; `make example-*` invokes the CLI there and is subject to this upstream issue. Do not change Flow's separate repository as part of Flowgen work; fix the detection upstream before expecting those run targets to work from the Flowgen checkout itself.

Example command pattern (replace both paths with the checkouts on your machine):

```sh
cd /path/to/flow-v0.117.1
GOWORK=off go build -o /tmp/nflow-v0.117.1 ./cmd/nflow
for file in /path/to/flowgen/examples/*/*.nflow; do
  /tmp/nflow-v0.117.1 fmt --check "$file"
  /tmp/nflow-v0.117.1 lint "$file"
  /tmp/nflow-v0.117.1 run "$file" --json
done
```
