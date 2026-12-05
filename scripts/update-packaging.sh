#!/usr/bin/env bash
# Actualiza la fórmula Homebrew y el manifest Scoop de forgejo-mcp en
# escribanoruben/homebrew-tap y escribanoruben/scoop-bucket (patrón odoo_mcp).
#
#   ./scripts/update-packaging.sh 0.1.0      # sube los cambios
#   DRY_RUN=1 ./scripts/update-packaging.sh 0.1.0   # solo genera y muestra
#
# Requiere el release vVERSION publicado (con checksums-VERSION.txt) y gh
# autenticado (gh auth status). Empuja vía API: no necesita git remotes.
set -euo pipefail

REPO_BIN="escribanoruben/forgejo-mcp"
REPO_TAP="escribanoruben/homebrew-tap"
REPO_BUCKET="escribanoruben/scoop-bucket"

VERSION="${1:-}"
DRY_RUN="${DRY_RUN:-0}"

if [[ -z "$VERSION" ]]; then
	echo "Uso: update-packaging.sh VERSION   (ej. 0.1.0, sin prefijo v)" >&2
	exit 1
fi
if [[ ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.]+)?$ ]]; then
	echo "VERSION debe ser semver (ej. 0.1.0)" >&2
	exit 1
fi
command -v gh >/dev/null 2>&1 || { echo "ERROR: gh no está instalado" >&2; exit 1; }
command -v base64 >/dev/null 2>&1 || { echo "ERROR: base64 no está disponible" >&2; exit 1; }

TAG="v${VERSION}"
BASEURL="https://github.com/${REPO_BIN}/releases/download/${TAG}"

# ---- checksums del release ------------------------------------------------
echo "==> Descargando checksums-${VERSION}.txt de ${REPO_BIN} ${TAG}"
checksums="$(mktemp)"
trap 'rm -f "$checksums"' EXIT
asset_url="$(gh api "repos/${REPO_BIN}/releases/tags/${TAG}" \
	--jq ".assets[] | select(.name==\"checksums-${VERSION}.txt\") | .browser_download_url")"
[[ -n "$asset_url" ]] || { echo "ERROR: no encuentro checksums-${VERSION}.txt en el release ${TAG}" >&2; exit 1; }
curl -fsSL "$asset_url" -o "$checksums"

sha_of() {
	local f="$1" s
	s="$(awk -v f="$f" '$2==f{print $1}' "$checksums")"
	[[ -n "$s" ]] || { echo "ERROR: falta el checksum de $f" >&2; exit 1; }
	echo "$s"
}

sha_linux_amd64="$(sha_of "forgejo-mcp_${VERSION}_linux_amd64.tar.gz")"
sha_linux_arm64="$(sha_of "forgejo-mcp_${VERSION}_linux_arm64.tar.gz")"
sha_darwin_amd64="$(sha_of "forgejo-mcp_${VERSION}_darwin_amd64.tar.gz")"
sha_darwin_arm64="$(sha_of "forgejo-mcp_${VERSION}_darwin_arm64.tar.gz")"
sha_windows_amd64="$(sha_of "forgejo-mcp_${VERSION}_windows_amd64.zip")"

# ---- fórmula Homebrew (mismo formato que odoo-mcp.rb) ----------------------
formula="$(mktemp)"
cat > "$formula" <<EOF
# typed: false
# frozen_string_literal: true

class ForgejoMcp < Formula
  desc "MCP server for Forgejo/Gitea: issues, PRs, repo and labels with repo scoping"
  homepage "https://github.com/${REPO_BIN}"
  version "${VERSION}"
  license "MIT"

  on_macos do
    on_intel do
      url "${BASEURL}/forgejo-mcp_${VERSION}_darwin_amd64.tar.gz"
      sha256 "${sha_darwin_amd64}"
    end
    on_arm do
      url "${BASEURL}/forgejo-mcp_${VERSION}_darwin_arm64.tar.gz"
      sha256 "${sha_darwin_arm64}"
    end
  end

  on_linux do
    on_intel do
      url "${BASEURL}/forgejo-mcp_${VERSION}_linux_amd64.tar.gz"
      sha256 "${sha_linux_amd64}"
    end
    on_arm do
      url "${BASEURL}/forgejo-mcp_${VERSION}_linux_arm64.tar.gz"
      sha256 "${sha_linux_arm64}"
    end
  end

  def install
    bin.install "forgejo-mcp"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/forgejo-mcp -version")
  end
end
EOF

# ---- manifest Scoop (mismo formato que odoo-mcp.json, con autoupdate) ------
manifest="$(mktemp)"
cat > "$manifest" <<EOF
{
    "version": "${VERSION}",
    "description": "MCP server for Forgejo/Gitea: issues, PRs, repo and labels with repo scoping.",
    "homepage": "https://github.com/${REPO_BIN}",
    "license": "MIT",
    "notes": "Register in your MCP client and set the Forgejo host/token; see README in the upstream repo.",
    "architecture": {
        "64bit": {
            "url": "${BASEURL}/forgejo-mcp_${VERSION}_windows_amd64.zip",
            "hash": "${sha_windows_amd64}"
        }
    },
    "bin": "forgejo-mcp.exe",
    "checkver": {
        "github": "https://github.com/${REPO_BIN}"
    },
    "autoupdate": {
        "architecture": {
            "64bit": {
                "url": "https://github.com/${REPO_BIN}/releases/download/v\$version/forgejo-mcp_\$version_windows_amd64.zip"
            }
        },
        "hash": {
            "url": "\$baseurl/checksums-\$version.txt",
            "regex": "(?m)^\$sha256\\\\s+\$basename\$"
        }
    }
}
EOF

if [[ "$DRY_RUN" == "1" ]]; then
	echo "---- Formula/forgejo-mcp.rb ----"
	cat "$formula"
	echo "---- bucket/forgejo-mcp.json ----"
	cat "$manifest"
	exit 0
fi

# ---- subida vía Contents API (sin git remote ni clone) ----------------------
gh_upsert() {
	local repo="$1" path="$2" msg="$3" file="$4" b64 sha arg
	b64="$(base64 -w0 "$file")"
	sha="$(gh api "repos/${repo}/contents/${path}" --jq '.sha' 2>/dev/null || true)"
	arg=()
	if [[ -n "$sha" ]]; then
		arg=(-f "sha=${sha}")
	fi
	gh api -X PUT "repos/${repo}/contents/${path}" \
		-f "message=${msg}" -f "content=${b64}" "${arg[@]+"${arg[@]}"}" >/dev/null
}

msg="forgejo-mcp ${TAG}"
echo "==> Actualizando ${REPO_TAP}:Formula/forgejo-mcp.rb"
gh_upsert "$REPO_TAP" "Formula/forgejo-mcp.rb" "$msg" "$formula"
echo "==> Actualizando ${REPO_BUCKET}:bucket/forgejo-mcp.json"
gh_upsert "$REPO_BUCKET" "bucket/forgejo-mcp.json" "$msg" "$manifest"

echo "==> Hecho. Verifica con:"
echo "    brew install --dry-run escribanoruben/tap/forgejo-mcp"
echo "    scoop info escribanoruben/forgejo-mcp"
