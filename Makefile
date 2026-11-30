BIN_DIR ?= $(HOME)/.local/bin

.PHONY: install demos
install:
	GOBIN=$(BIN_DIR) go install ./cmd/ide

TAPES := $(filter-out docs/tapes/shared.tape,$(wildcard docs/tapes/*.tape))

demos:
	go build -o ide ./cmd/ide
	for tape in $(TAPES); do vhs $$tape; done
