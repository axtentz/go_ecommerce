.PHONY: run build test vet clean

run:
	go run ./cmd/server

build:
	go build -o bin/ecommerce ./cmd/server

test:
	go test -v ./...

vet:
	go vet ./...

clean:
	rm -rf bin/ data/*.db*

