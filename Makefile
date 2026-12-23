.PHONY: check setup fmt lint test audit lock build

GOLANGCI_LINT_VERSION := v2.16.0
GOVULNCHECK_VERSION := v1.11.0

TOOLS := .tools/$(shell go env GOVERSION)
EXE := $(shell go env GOEXE)
GOLANGCI_LINT := $(TOOLS)/golangci-lint-$(GOLANGCI_LINT_VERSION)/golangci-lint$(EXE)
GOVULNCHECK := $(TOOLS)/govulncheck-$(GOVULNCHECK_VERSION)/govulncheck$(EXE)
OUT := dist

check: lint test audit

setup: $(GOLANGCI_LINT) $(GOVULNCHECK)

$(GOLANGCI_LINT):
	GOBIN="$(CURDIR)/$(@D)" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

$(GOVULNCHECK):
	GOBIN="$(CURDIR)/$(@D)" go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)

fmt: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) fmt

lint: $(GOLANGCI_LINT)
	go mod tidy -diff
	go vet ./...
	$(GOLANGCI_LINT) run

test:
	go test -race -shuffle=on -covermode=atomic -coverpkg=./... -coverprofile=coverage.txt ./...
	go tool cover -func=coverage.txt | awk '$$1 == "total:" { print; ok = $$3 + 0 >= 90 } END { if (!ok) { print "coverage is below 90 percent"; exit 1 } }'

audit: $(GOVULNCHECK)
	$(GOVULNCHECK) ./...

lock:
	go mod tidy

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$(OUT)/" ./cmd/...
