.DEFAULT_GOAL := default

GO_MOD := $(shell go list -m)

.PHONY: default test lint fmt validate link clean

default: validate

test:
	go test ./...

lint:
	# Select the tools module's Go version while keeping lint in the library root.
	toolchain=$$(go -C tools env GOVERSION) && GOTOOLCHAIN="$$toolchain" go tool -modfile=tools/go.mod golangci-lint run

fmt:
	find "$(CURDIR)" -type f -name '*.go' -exec go -C tools tool goimports -local $(GO_MOD) -w {} +

img/hit-fan-example.png: Makefile etc/generate-readme-image go.mod go.sum tools/go.mod tools/go.sum $(wildcard *.go examples/readme-image/*.go)
	CHROME="$(CHROME)" ./etc/generate-readme-image "$@"

validate: test lint fmt

clean:
	rm -rf bin
