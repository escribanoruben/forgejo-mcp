#!/usr/bin/env bash
# Crea tag semver y lo empuja. El tag en GitHub dispara .github/workflows/release.yml
# (GoReleaser: binarios + fórmula Homebrew + manifest Scoop) y el job Docker.
#
# Si origin es Forgejo con espejo a GitHub basta con push origin; si hay remote
# "github" explícito, también se empuja ahí.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

VERSION="${1:-}"
ORIGIN_REMOTE="${ORIGIN_REMOTE:-origin}"

if [[ -z "$VERSION" ]]; then
	echo "Uso: release.sh VERSION   (ej. 0.1.0, sin prefijo v)" >&2
	exit 1
fi

if [[ ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.]+)?$ ]]; then
	echo "VERSION debe ser semver (ej. 0.1.0)" >&2
	exit 1
fi

TAG="v${VERSION}"

if git rev-parse -q --verify "refs/tags/${TAG}" >/dev/null 2>&1; then
	echo "ERROR: el tag ${TAG} ya existe" >&2
	exit 1
fi

git tag -a "${TAG}" -m "forgejo-mcp ${TAG}"
git push "${ORIGIN_REMOTE}" "${TAG}"

if git remote get-url github >/dev/null 2>&1; then
	git push github "${TAG}"
fi

echo "==> Tag ${TAG} empujado. El release se genera en GitHub Actions."
echo "    Sigue el progreso: https://github.com/escribanoruben/forgejo-mcp/actions"
