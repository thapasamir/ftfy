.PHONY: build test race lint fuzz bench generate reference parity

build:
	go build -o bin/ftfy ./cmd/ftfy

test:
	go test ./...

race:
	go test -race -cover ./...

lint:
	golangci-lint run

fuzz:
	go test -fuzz=FuzzFixText -fuzztime=30s .

bench:
	go test -bench=. -benchmem ./...

generate:
	go generate ./...

reference:
	.venv/bin/python scripts/gen_reference.py

parity:
	FTFY_PARITY=1 go test -run TestParity .
