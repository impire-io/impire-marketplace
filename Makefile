.PHONY: fmt tidy build test lint manifests check

# Format all Go source; golangci-lint's formatters also cover goimports.
fmt:
	gofmt -w .

# Keep go.mod/go.sum honest.
tidy:
	go mod tidy

build:
	go build ./...

# The check's own tests, then the check over this repository's list.
test:
	go test -race ./...
	$(MAKE) manifests

lint:
	golangci-lint run

# The library's manifest check, at the version go.mod pins, over every
# manifest marketplace.json lists: the job `manifests` of check.yml.
manifests:
	go run ./cmd/manifests .

# The one gate to run before every commit: everything green.
check: fmt tidy build test lint
