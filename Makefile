BINARY := jira-thing
SOURCES := $(shell find . -name '*.go' -not -path './.git/*')
GOBIN   := $(shell go env GOPATH)/bin

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

INSTALL_DIR := $(HOME)/bin

# Validation tool versions, pinned deliberately. Bump by editing these and
# running `make tools` — never @latest: golangci-lint v2.15.0 is the release
# .golangci.yml (v2 schema) was verified against.
GOLANGCI_LINT_VERSION := v2.15.0
GOSEC_VERSION := v2.30.0
GOVULNCHECK_VERSION := v1.10.0

.PHONY: all build test lint lint-fix security tools clean install gen-docs

# --- Validation tools -------------------------------------------------------
# Each binary installs on demand: targets that need a tool depend on its path,
# so a fresh clone runs `make lint` straight through. After bumping a pin,
# run `make tools` to force the reinstall.
$(GOBIN)/golangci-lint:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

$(GOBIN)/gosec:
	go install github.com/securego/gosec/v2/cmd/gosec@$(GOSEC_VERSION)

$(GOBIN)/govulncheck:
	go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)

tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	go install github.com/securego/gosec/v2/cmd/gosec@$(GOSEC_VERSION)
	go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)

all: lint security test clean build

build: $(BINARY)

$(BINARY): $(SOURCES) go.mod go.sum
	go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BINARY) .

test:
	go test -v ./...

# Check-only: fails on lint findings and formatting diffs (golangci-lint runs
# gofumpt/goimports/gci as formatters). Never rewrites the tree. govet,
# staticcheck, gocyclo, gocognit, gosec and errcheck are all subsumed here.
lint: $(GOBIN)/golangci-lint
	$(GOBIN)/golangci-lint run ./...

# Auto-fix what golangci-lint can fix (formatters plus safe autofixers).
# Review the diff and re-run tests before committing.
lint-fix: $(GOBIN)/golangci-lint
	$(GOBIN)/golangci-lint run --fix ./...

security: $(GOBIN)/gosec $(GOBIN)/govulncheck
	$(GOBIN)/gosec -exclude-dir=.agents ./...
	$(GOBIN)/govulncheck ./...

install: $(BINARY)
	install -d $(INSTALL_DIR)
	install -m 755 $(BINARY) $(INSTALL_DIR)/$(BINARY)

clean:
	rm -f $(BINARY)

gen-docs:
	go run ./internal/mcpserver/gendocs
