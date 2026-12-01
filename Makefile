BIN_DIR ?= $(HOME)/.local/bin

FONT_DIR ?= $(if $(filter Darwin,$(shell uname)),$(HOME)/Library/Fonts,$(HOME)/.local/share/fonts)
FONT_URL := https://github.com/ryanoasis/nerd-fonts/releases/latest/download/NerdFontsSymbolsOnly.tar.xz

.PHONY: install fonts demos
install: fonts
	GOBIN=$(BIN_DIR) go install -ldflags "-X main.version=$(shell git describe --tags --abbrev=0 2>/dev/null)" ./cmd/tie

fonts:
	@if ls "$(FONT_DIR)"/SymbolsNerdFont*.ttf >/dev/null 2>&1; then echo "Nerd Font symbols already installed"; else \
		mkdir -p "$(FONT_DIR)" && curl -fsSL "$(FONT_URL)" | tar -xJ -C "$(FONT_DIR)" --include='*.ttf' && echo "Installed Nerd Font symbols to $(FONT_DIR)"; fi

DEMOS := $(wildcard docs/demos/*.demo)

demos:
	go build -o tie ./cmd/tie
	swiftc -O -o /tmp/tie-demo-drive docs/demos/drive.swift
	for demo in $(DEMOS); do /tmp/tie-demo-drive $$demo || exit 1; done
	go run ./docs/demos/shrink docs/media/*.gif
