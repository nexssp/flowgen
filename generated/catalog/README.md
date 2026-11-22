# catalog

A standalone Go bundle project for the `catalog` integration example in `nflow-genlib`. The wrapper implementation lives in `library/`; `nexssflow/genlib_generated.go` is generated from the canonical manifest and exposes the typed `catalog.find_user` Flow action. This project has its own `go.mod` and can be copied or published independently.

The canonical generation definition is `../../examples/catalog/nflow-genlib.yaml` in the parent checkout; it is not copied into this module. The module path `example.com/catalog` is a placeholder. To change it and regenerate the bundle from the parent checkout:

```sh
go mod edit -module github.com/<your-org>/catalog
cd ../..
make generate-example-catalog
cd generated/catalog
go mod tidy
go test ./...
```

The Flow source and assertions are in `../../examples/catalog` in the parent checkout. The `.nflow` file loads this module through its ordinary local `@require` directive; no app-specific Go host is needed.
