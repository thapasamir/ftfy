.PHONY: build test race lint fuzz bench generate reference

build:
	go build -o bin/ftfy ./cmd/ftfy

test:
	go test ./...

race:
	go test -race -cover ./...

lint:
	golangci-lint run

fuzz:
	go test -run xxx -fuzz=FuzzFixText -fuzztime=30s .
	go test -run xxx -fuzz=FuzzFixEncoding -fuzztime=30s .

bench:
	go test -bench=. -benchmem ./...

generate:
	@test -n "$(FTFY_UPSTREAM)" || { echo "set FTFY_UPSTREAM to a python-ftfy checkout"; exit 1; }
	go generate ./...

reference:
	.venv/bin/python scripts/gen_reference.py
	@test -n "$(FTFY_UPSTREAM)" || { echo "set FTFY_UPSTREAM to a python-ftfy checkout"; exit 1; }
	.venv/bin/python scripts/gen_fixer_reference.py --upstream $(FTFY_UPSTREAM)

