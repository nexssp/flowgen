NFLOW ?= nflow

.PHONY: fmt test build generate-examples generate-example-catalog generate-example-io generate-example-flag generate-example-os generate-example-template generate-example-xxhash generate-example-textkit generate-example-money example-nflow example-catalog example-io example-flag example-os example-template example-xxhash example-textkit example-money

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

test:
	go test ./...

generate-examples: generate-example-catalog generate-example-io generate-example-flag generate-example-os generate-example-template generate-example-xxhash generate-example-textkit generate-example-money

generate-example-catalog:
	go run ./cmd/nflowgen generate --manifest examples/catalog/nflowgen.yaml

generate-example-io:
	go run ./cmd/nflowgen generate --manifest examples/io/nflowgen.yaml

generate-example-flag:
	go run ./cmd/nflowgen generate --manifest examples/flag/nflowgen.yaml

generate-example-os:
	go run ./cmd/nflowgen generate --manifest examples/os/nflowgen.yaml

generate-example-template:
	go run ./cmd/nflowgen generate --manifest examples/template/nflowgen.yaml

generate-example-xxhash:
	go run ./cmd/nflowgen generate --manifest examples/xxhash/nflowgen.yaml

generate-example-textkit:
	go run ./cmd/nflowgen generate --manifest examples/textkit/nflowgen.yaml

generate-example-money:
	go run ./cmd/nflowgen generate --manifest examples/money/nflowgen.yaml

example-nflow: example-catalog example-io example-flag example-os example-template example-xxhash example-textkit example-money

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

example-money: generate-example-money
	$(NFLOW) run examples/money/order_report.nflow --json

build:
	go build -o nflowgen ./cmd/nflowgen
