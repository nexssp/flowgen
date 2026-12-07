# money

A standalone Flow bundle module used by `examples/money/order_report.nflow`. Its small Go library uses `shopspring/decimal` for exact per-line VAT calculations and totals; FlowGen emits the typed Flow adapter under `nexssflow/` from the canonical manifest.

The NFlow pipeline validates that an order has lines, then invokes the generated `money.build_order_report` action. The Go wrapper calculates net per line to two decimal places, rounds VAT to two places, then calculates gross and sums those rounded amounts. Money crosses the Flow boundary as decimal strings, never as `float64` values.

From the Flowgen checkout, regenerate the adapter and build this module:

```sh
make generate-example-money
cd generated/money
GOWORK=off go test ./...
```

Run the NFlow workflow from a compatible Flow source root with:

```sh
nflow run /path/to/flowgen/examples/money/order_report.nflow --json
```
