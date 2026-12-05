# Checklist antes de publicar en GitHub

## No subir nunca

- `config.toml` (token Forgejo) — en `.gitignore`
- `Makefile.local` (token para `make check`) — en `.gitignore`
- `.cursor/mcp.json`, `opencode.json(c)` de clientes — en `.gitignore`
- Binario `forgejo-mcp`

## Datos sensibles ya saneados en ficheros compartidos

- `config.example.toml`: host de ejemplo genérico (`https://forgejo.ejemplo.com`),
  sin el hostname real de Tailscale.
- `README.md`: sin rutas locales (`/home/ruben/...`) ni nombres de repos
  privados; los ejemplos usan `~/.local/bin/forgejo-mcp` y `usuario/otro-repo`.
- `Makefile`: `make check` lee credenciales de `~/.config/gitea-mcp/credentials.env`
  (fichero local, nunca se sube).

## Historial git

Antes del primer push, verificar que no hay secretos en la historia (el commit
inicial debe hacerse sobre este checklist ya aplicado):

```bash
make leaks   # o gitleaks git .
```

Si algún commit tuviera secretos, purgar con:

```bash
git filter-repo --path <fichero> --invert-paths --force
git push --force --all origin
git push --force --tags origin
```

## Metadatos de commits

Los commits incluyen autor/nombre/email de `git config`. Usa un email público
o el de GitHub (`noreply@users.noreply.github.com`) si no quieres exponer tu
correo personal.

## CI (GitHub Actions)

- `ci.yml`: `go test`, `go mod tidy` verificado, **gitleaks** sobre el
  historial completo, build y build Docker — en cada push/PR a `main`.
- `release.yml` (tags `v*`): GoReleaser (binarios linux/darwin/windows,
  amd64/arm64) + imagen multiarch en `ghcr.io/escribanoruben/forgejo-mcp`
  + actualización automática de fórmula Homebrew y manifest Scoop.

## Distribución

- **Binarios**: GitHub Releases (GoReleaser en cada tag).
- **Homebrew**: `brew install escribanoruben/tap/forgejo-mcp` (tap `homebrew-tap`, pipe `homebrews` de GoReleaser).
- **Scoop**: `scoop bucket add escribanoruben https://github.com/escribanoruben/scoop-bucket && scoop install forgejo-mcp` (bucket `scoop-bucket`, pipe `scoops`).
- **Script**: `curl -fsSL .../scripts/install-binary.sh | sh` (ver README).
- **Docker**: `ghcr.io/escribanoruben/forgejo-mcp`.

Requisitos previos del release automatizado (crear antes del primer tag):

1. Repo `escribanoruben/homebrew-tap` con carpeta `Formula/`.
2. Repo `escribanoruben/scoop-bucket` con carpeta `bucket/`.
3. Secrets en GitHub: `HOMEBREW_TAP_TOKEN` y `SCOOP_BUCKET_TOKEN`
   (fine-grained, `contents: write` sobre el repo correspondiente).
   Si faltan, GoReleaser salta esos pipes sin romper el release.

## Tras publicar

- Rota el **PAT de Forgejo** si crees que pudo filtrarse.
- No pegues tokens en issues ni en configs de cliente en el repo.
