# template_repo

A standalone Go bundle project for the `template` integration example in `nflow-genlib`. The wrapper implementation lives in `library/`; `nexssflow/genlib_generated.go` exposes the typed Flow bundle. This project has its own `go.mod` and can be copied or pushed independently.

The canonical generation definition is `../../examples/template/nflow-genlib.yaml` in the parent checkout; it is not copied into this module. The module path is `github.com/nexssp/flowgen/generated/template_repo`, under the canonical FlowGen module namespace. To publish this bundle from another repository, set its module path and regenerate:

```sh
go mod edit -module github.com/<your-org>/template_repo
cd ../..
make generate-example-template
cd generated/template_repo
go mod tidy
go test ./...
```

The source example and runnable Flow assertions are in `../../examples/template` in the parent checkout.
