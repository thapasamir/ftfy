.PHONY: build test race lint fuzz bench generate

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
