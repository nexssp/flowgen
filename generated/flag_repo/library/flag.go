package library

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

type ParseFlagsRequest struct {
	Args []string `json:"args"`
}

type ParseFlagsResponse struct {
	Name    string `json:"name"`
	Limit   int    `json:"limit"`
	Verbose bool   `json:"verbose"`
}

// ParseFlags uses an isolated FlagSet instead of mutating process-global flags.
func ParseFlags(request ParseFlagsRequest) (ParseFlagsResponse, error) {
	flags := flag.NewFlagSet("nflow-genlib-example", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	name := flags.String("name", "guest", "name to greet")
	limit := flags.Int("limit", 1, "example limit")
	verbose := flags.Bool("verbose", false, "enable verbose output")
	if err := flags.Parse(request.Args); err != nil {
		return ParseFlagsResponse{}, fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() != 0 {
		return ParseFlagsResponse{}, fmt.Errorf("unexpected positional arguments: %s", strings.Join(flags.Args(), " "))
	}
	return ParseFlagsResponse{Name: *name, Limit: *limit, Verbose: *verbose}, nil
}
