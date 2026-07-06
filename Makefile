BINARY := osc
BUILD_DIR := build
GO ?= go
GOFLAGS := -buildvcs=false

.PHONY: all build windows linux clean test

all: build

build:
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY) .

windows:
	GOOS=windows GOARCH=amd64 $(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY)-windows-amd64.exe .

linux:
	GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY)-linux-amd64 .

test:
	$(GO) test ./...

clean:
	$(GO) clean
	rm -rf $(BUILD_DIR)
