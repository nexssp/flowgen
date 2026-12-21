# go_fileio

A standalone generated bundle for validated, atomic text-file writes. The
hand-written Go API lives in `library/fileio.go`; `nflowgen` generates the typed
`file_io.write_file` Flow action in `nexssflow/genlib_generated.go`.

The canonical definition is `examples/fileio/nflowgen.yaml`; the runnable
example is `examples/fileio/main.nflow`.

```sh
go test ./...
```
