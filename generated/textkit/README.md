# textkit

A standalone Flow bundle module used by the `examples/textkit` integration. The small Go library lives in `library/`; FlowGen emits the typed adapter under `nexssflow/` from the canonical manifest.

From the Flowgen checkout, regenerate the adapter and build this module:

```sh
make generate-example-textkit
cd generated/textkit
GOWORK=off go test ./...
```

The `.nflow` workflows and their assertions live in `../../examples/textkit`. They load this local bundle with ordinary `@require`; there is no app-specific Go host.
