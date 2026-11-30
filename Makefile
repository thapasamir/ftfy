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
	@test -n "$(FTFY_UPSTREAM)" || { echo "set FTFY_UPSTREAM to a python-ftfy checkout"; exit 1; }
	go generate ./...

reference:
	.venv/bin/python scripts/gen_reference.py

parity:
	FTFY_PARITY=1 go test -run TestParity .
