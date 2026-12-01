BIN_DIR ?= $(HOME)/.local/bin

FONT_DIR ?= $(if $(filter Darwin,$(shell uname)),$(HOME)/Library/Fonts,$(HOME)/.local/share/fonts)
FONT_URL := https://github.com/ryanoasis/nerd-fonts/releases/latest/download/NerdFontsSymbolsOnly.tar.xz

.PHONY: install fonts demos
install: fonts
	GOBIN=$(BIN_DIR) go install ./cmd/tie

fonts:
	@if ls "$(FONT_DIR)"/SymbolsNerdFont*.ttf >/dev/null 2>&1; then echo "Nerd Font symbols already installed"; else \
		mkdir -p "$(FONT_DIR)" && curl -fsSL "$(FONT_URL)" | tar -xJ -C "$(FONT_DIR)" --include='*.ttf' && echo "Installed Nerd Font symbols to $(FONT_DIR)"; fi

TAPES := $(filter-out docs/tapes/shared.tape,$(wildcard docs/tapes/*.tape))

demos:
	go build -o tie ./cmd/tie
	for tape in $(TAPES); do perl -p docs/tapes/mouse.pl $$tape > /tmp/tie-demo.tape && vhs /tmp/tie-demo.tape; done
