BIN_DIR ?= $(HOME)/.local/bin

.PHONY: install
install:
	GOBIN=$(BIN_DIR) go install ./cmd/ide
