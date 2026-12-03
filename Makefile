.PHONY: build test vet

# Unix build: both names execute the same binary.
build:
	mkdir -p bin
	go build -o bin/id-utils ./cmd/id-utils
	ln -sfn id-utils bin/idu

test:
	go test -race ./...

vet:
	go vet ./...
