# One command per gate. CI runs the same targets.
# Go targets do nothing until go.mod exists.

GO_MODULE := $(wildcard go.mod)

.PHONY: check go-check docs-check test e2e build

check: go-check docs-check

go-check:
ifneq ($(GO_MODULE),)
	@test -z "$$(gofmt -l .)" || { echo "gofmt: these files need formatting:"; gofmt -l .; exit 1; }
	go vet ./...
	go fix -diff ./...
	go test -race -count=1 ./...
else
	@echo "go-check: no go.mod yet, skipping"
endif

docs-check:
	bash scripts/adr.sh
	bash scripts/capability-map.sh

test:
ifneq ($(GO_MODULE),)
	go test -race -count=1 ./...
else
	@echo "test: no go.mod yet, skipping"
endif

# End-to-end tests build the real binary and run it. They carry the e2e build tag.
e2e:
ifneq ($(GO_MODULE),)
	go test -race -count=1 -tags e2e -run E2E ./...
else
	@echo "e2e: no go.mod yet, skipping"
endif

build:
	go build -o report ./cmd/report
