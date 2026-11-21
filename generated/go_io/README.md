# go_io

A standalone Go bundle project for the `io` integration example in `nflow-genlib`. The wrapper implementation lives in `library/`; `nexssflow/genlib_generated.go` exposes three typed Flow actions: `CopyText`, `ReadAllText`, and `ReadLimitedText`. Their inputs and outputs are ordinary values; no `io.Reader` or `io.Writer` handles cross the Flow boundary. This project has its own `go.mod` and can be copied or pushed independently.

The canonical generation definition is `../../examples/io/nflow-genlib.yaml` in the parent checkout; it is not copied into this module. The module path `example.com/go_io` is a placeholder. To change it and regenerate the bundle from the parent checkout:

```sh
go mod edit -module github.com/<your-org>/go_io
cd ../..
make generate-example-io
cd generated/go_io
go mod tidy
go test ./...
```

The source example and runnable Flow assertions are in `../../examples/io` in the parent checkout.
