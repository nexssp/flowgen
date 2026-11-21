package main

import (
	"context"
	"embed"
	"os"

	flowcli "github.com/nexssp/flow/cli"
	"github.com/nexssp/flow/compiler"
	"github.com/nexssp/nflow-genlib/examples/catalog/nexssflow"
)

//go:embed main.nflow
var source embed.FS

func main() {
	program, err := source.ReadFile("main.nflow")
	if err != nil {
		_, _ = os.Stderr.WriteString("read main.nflow: " + err.Error() + "\n")
		os.Exit(1)
	}
	os.Exit(flowcli.RunEmbeddedWithBundles(
		context.Background(),
		string(program),
		os.Args[1:],
		[]compiler.Bundle{nexssflow.Bundle(nil)},
	))
}
