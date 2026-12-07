NFLOW ?= nflow

.PHONY: fmt test build generate-examples generate-example-catalog generate-example-io generate-example-flag generate-example-os generate-example-template generate-example-xxhash generate-example-textkit example-nflow example-catalog example-io example-flag example-os example-template example-xxhash example-textkit

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

test:
	go test ./...

generate-examples: generate-example-catalog generate-example-io generate-example-flag generate-example-os generate-example-template generate-example-xxhash generate-example-textkit

generate-example-catalog:
	go run ./cmd/nflow-genlib generate --manifest examples/catalog/nflow-genlib.yaml

generate-example-io:
	go run ./cmd/nflow-genlib generate --manifest examples/io/nflow-genlib.yaml

generate-example-flag:
	go run ./cmd/nflow-genlib generate --manifest examples/flag/nflow-genlib.yaml

generate-example-os:
	go run ./cmd/nflow-genlib generate --manifest examples/os/nflow-genlib.yaml

generate-example-template:
	go run ./cmd/nflow-genlib generate --manifest examples/template/nflow-genlib.yaml

generate-example-xxhash:
	go run ./cmd/nflow-genlib generate --manifest examples/xxhash/nflow-genlib.yaml

generate-example-textkit:
	go run ./cmd/nflow-genlib generate --manifest examples/textkit/nflow-genlib.yaml

example-nflow: example-catalog example-io example-flag example-os example-template example-xxhash example-textkit

example-catalog: generate-example-catalog
	$(NFLOW) run examples/catalog/main.nflow --json

example-io: generate-example-io
	$(NFLOW) run examples/io/main.nflow --json

example-flag: generate-example-flag
	$(NFLOW) run examples/flag/main.nflow --json

example-os: generate-example-os
	$(NFLOW) run examples/os/main.nflow --json

example-template: generate-example-template
	$(NFLOW) run examples/template/main.nflow --json

example-xxhash: generate-example-xxhash
	$(NFLOW) run examples/xxhash/main.nflow --json

example-textkit: generate-example-textkit
	$(NFLOW) run examples/textkit/normalize.nflow --json
	$(NFLOW) run examples/textkit/analyze.nflow --json

build:
	go build -o nflow-genlib ./cmd/nflow-genlib
