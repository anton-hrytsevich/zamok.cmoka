# zamok.cmoka — local dev tasks
# Run on Windows (PowerShell) or Linux.

GO     = go
GOFMT  = gofmt
GOSEC  = gosec

.PHONY: all build test vet lint fmt tidy sec clean

all: fmt vet lint build test sec

build:
	$(GO) build ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test -v -count=1 -race -shuffle=on ./...

tidy:
	$(GO) mod tidy
	$(GO) mod verify

fmt:
	$(GOFMT) -l -w .

lint:
	golangci-lint run ./...

sec:
	$(GOSEC) -no-fail ./...

# ---------- githooks ----------

hooks:
	git config core.hooksPath .githooks

.PHONY: all build test vet lint fmt tidy sec hooks