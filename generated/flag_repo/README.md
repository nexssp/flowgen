# flag_repo

A standalone Go bundle project for the `flag` integration example in `nflow-genlib`. The wrapper implementation lives in `library/`; `nexssflow/genlib_generated.go` exposes the typed Flow bundle. This project has its own `go.mod` and can be copied or pushed independently.

The canonical generation definition is `../../examples/flag/nflow-genlib.yaml` in the parent checkout; it is not copied into this module. The module path `example.com/flag_repo` is a placeholder. To change it and regenerate the bundle from the parent checkout:

```sh
go mod edit -module github.com/<your-org>/flag_repo
cd ../..
make generate-example-flag
cd generated/flag_repo
go mod tidy
go test ./...
```

The source example and runnable Flow assertions are in `../../examples/flag` in the parent checkout.
