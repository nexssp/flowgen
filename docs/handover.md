# FlowGen handover

## Current state

FlowGen now has eight plain `.nflow` integrations, each with a manifest and a standalone generated bundle module. The new `money` example wraps `shopspring/decimal` in a small Go library, generates a typed `money.build_order_report` action, and calls it from a typed NFlow pipeline. NFlow owns the input/output contract, the non-empty-order guard, and output assertions; the wrapper owns exact per-line VAT calculations and summation.

The seven earlier integrations and the root generator had already passed their documented baseline checks. The new money module is independent, so the root `go test ./...` does not descend into it.

## Verification

- New bundle generation via `make generate-example-money`: passed.
- In `generated/money`, `GOWORK=off go test ./...`, `GOWORK=off go vet ./...`, and `GOWORK=off go mod verify`: passed. The selected dependency resolved to `github.com/shopspring/decimal v1.6.0`.
- Flow v0.117.1 `nflow fmt --check` and `nflow lint` for `examples/money/order_report.nflow`: passed.
- The money NFlow workflow ran successfully with `--json`; its assertions passed. It returned line amounts `59.97 / 13.79 / 73.76` and `5.00 / 0.40 / 5.40`, with order totals `64.97` net, `14.19` VAT, and `79.16` gross.

## CLI working-directory caveat

Flow v0.117.1 identifies its source root by matching a `go.mod` line containing `module github.com/nexssp/flow`. When launched with this repository as its working directory, that substring also matches Flowgen's `module github.com/nexssp/flowgen`; the external-module harness can then mistake this checkout for Flow and fail to find Flow packages. This is an upstream CLI detection issue, not a Flowgen dependency or syntax failure.

For NFlow validation, build/use the CLI from the Flow v0.117.1 source checkout and keep the working directory at that Flow source root while passing absolute paths to Flowgen's `.nflow` files. For example:

```sh
cd /path/to/flow-v0.117.1
GOWORK=off go build -o /tmp/nflow-v0.117.1 ./cmd/nflow
/tmp/nflow-v0.117.1 fmt --check /path/to/flowgen/examples/money/order_report.nflow
/tmp/nflow-v0.117.1 lint /path/to/flowgen/examples/money/order_report.nflow
/tmp/nflow-v0.117.1 run /path/to/flowgen/examples/money/order_report.nflow --json
```

`make example-money` invokes the CLI from the Flowgen checkout and is subject to the same upstream issue; use the absolute-path commands above until that detection issue is fixed.
