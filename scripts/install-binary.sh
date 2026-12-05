#!/usr/bin/env bash
# Instala o actualiza el binario forgejo-mcp desde GitHub Releases (artefactos de GoReleaser).
#
#   curl -fsSL https://raw.githubusercontent.com/escribanoruben/forgejo-mcp/main/scripts/install-binary.sh | sh
#
# Variables opcionales:
#   FORGEJO_MCP_GITHUB_REPO  (por defecto escribanoruben/forgejo-mcp)
#   FORGEJO_MCP_VERSION      latest | v1.2.3 | 1.2.3
#   INSTALL_DIR              (por defecto ~/.local/bin)
set -euo pipefail

REPO="${FORGEJO_MCP_GITHUB_REPO:-escribanoruben/forgejo-mcp}"
VERSION="${FORGEJO_MCP_VERSION:-latest}"
INSTALL_DIR="${INSTALL_DIR:-${HOME}/.local/bin}"
API="https://api.github.com/repos/${REPO}/releases"

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"
case "$arch" in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*)
		echo "ERROR: arquitectura no soportada: $(uname -m)" >&2
		exit 1
		;;
esac
case "$os" in
	linux) ;;
	darwin) ;;
	*)
		echo "ERROR: sistema no soportado por este script: $os (usa GitHub Releases para Windows: scoop/winget)" >&2
		exit 1
		;;
esac

if [ "$VERSION" = "latest" ]; then
	asset_url="$(curl -fsSL "${API}/latest" | grep -Eo "\"browser_download_url\": \"[^\"]+forgejo-mcp_[^\"]+_${os}_${arch}\\.tar\\.gz\"" | head -1 | sed 's/"browser_download_url": "//; s/"$//')"
else
	ver="${VERSION#v}"
	tag="v${ver}"
	asset_url="$(curl -fsSL "${API}/tags/${tag}" | grep -Eo "\"browser_download_url\": \"[^\"]+forgejo-mcp_${ver}_${os}_${arch}\\.tar\\.gz\"" | head -1 | sed 's/"browser_download_url": "//; s/"$//')"
fi

if [ -z "${asset_url:-}" ]; then
	echo "ERROR: no encontré release para ${os}/${arch} (repo=${REPO}, version=${VERSION})." >&2
	exit 1
fi

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

echo "==> Descargando ${asset_url}"
curl -fsSL "$asset_url" -o "$tmpdir/archive.tar.gz"
tar -xzf "$tmpdir/archive.tar.gz" -C "$tmpdir"
mkdir -p "$INSTALL_DIR"
install -m 0755 "$tmpdir/forgejo-mcp" "$INSTALL_DIR/forgejo-mcp"

echo "==> Instalado: $INSTALL_DIR/forgejo-mcp"
"$INSTALL_DIR/forgejo-mcp" -version

if ! echo ":$PATH:" | grep -q ":${INSTALL_DIR}:"; then
	echo ""
	echo "Añade ${INSTALL_DIR} al PATH (p. ej. en ~/.bashrc):"
	echo "  export PATH=\"\${PATH}:${INSTALL_DIR}\""
fi
