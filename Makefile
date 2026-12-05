BINARY := forgejo-mcp

-include Makefile.local

.PHONY: help build test leaks install check release package

help:
	@echo "  make build    Compila ./$(BINARY)"
	@echo "  make test     go test ./..."
	@echo "  make leaks    Escanea secretos en el historial (gitleaks)"
	@echo "  make install  Instala en ~/.local/bin"
	@echo "  make check    Ejecuta -check con credentials.env de gitea-mcp"
	@echo "  make release  Crea tag vSEMVER y lo empuja (make release VERSION=0.1.0)"
	@echo "  make package  Sube fórmula brew + manifest scoop (make package VERSION=0.1.0)"

build:
	go build -o $(BINARY) .

test:
	go test ./...

leaks:
	@command -v gitleaks >/dev/null 2>&1 || { echo "ERROR: instala gitleaks (https://gitleaks.io)" >&2; exit 1; }
	gitleaks git .

install: build
	install -d $(HOME)/.local/bin
	install -m 0755 $(BINARY) $(HOME)/.local/bin/$(BINARY)

# Comprueba contra el mismo host/token que usa el launcher gitea-mcp.
# Requiere el fichero local ~/.config/gitea-mcp/credentials.env (no se sube).
check: build
	@test -f $(HOME)/.config/gitea-mcp/credentials.env || { echo "ERROR: no existe ~/.config/gitea-mcp/credentials.env" >&2; exit 1; }
	@bash -c 'source $(HOME)/.config/gitea-mcp/credentials.env && \
		GITEA_HOST=$(GITEA_HOST) GITEA_ACCESS_TOKEN=$(GITEA_ACCESS_TOKEN) \
		./$(BINARY) -check'

release:
	@test -n "$(VERSION)" || { echo "Uso: make release VERSION=0.1.0" >&2; exit 1; }
	./scripts/release.sh $(VERSION)

# Tras cada release: fórmula y manifest en homebrew-tap/scoop-bucket
# (patrón odoo_mcp). DRY_RUN=1 para ver los ficheros sin subirlos.
package:
	@test -n "$(VERSION)" || { echo "Uso: make package VERSION=0.1.0" >&2; exit 1; }
	./scripts/update-packaging.sh $(VERSION)
