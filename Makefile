BIN = getimapunread
PREFIX ?= $(HOME)/.local

.PHONY: dev prod install install-globally clean

dev:
	go build -o $(BIN) .

prod:
	go build -ldflags="-s -w" -o $(BIN) .

install: prod
	install -m 755 $(BIN) $(PREFIX)/bin/$(BIN)
	@mkdir -p $(HOME)/.config/getimapunread
	@[ -f $(HOME)/.config/getimapunread/config.toml ] || cp config-example.toml $(HOME)/.config/getimapunread/config.toml

install-globally: prod
	sudo install -m 755 $(BIN) /usr/local/bin/$(BIN)
	@mkdir -p $(HOME)/.config/getimapunread
	@[ -f $(HOME)/.config/getimapunread/config.toml ] || cp config-example.toml $(HOME)/.config/getimapunread/config.toml

clean:
	rm -f $(BIN)
