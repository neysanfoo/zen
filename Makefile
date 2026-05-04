BINARY := zen
PREFIX ?= $(HOME)/.local

.PHONY: build install clean

build:
	go build -o $(BINARY) .

install: build
	mkdir -p $(PREFIX)/bin
	cp $(BINARY) $(PREFIX)/bin/$(BINARY)
	@echo ""
	@echo "Installed to $(PREFIX)/bin/$(BINARY)"
	@echo ""
	@echo "Add to your shell config:"
	@echo '  eval "$$(zen init zsh)"'
	@echo ""

clean:
	rm -f $(BINARY)
