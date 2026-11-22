package main

import (
	"context"
	"fmt"
	"os"

	"github.com/nexssp/flowgen/internal/cli"
)

func main() {
	if err := cli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "nflow-genlib:", err)
		os.Exit(2)
	}
}
