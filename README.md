# forgejo-mcp

Servidor MCP stdio propio para Forgejo, optimizado para el flujo diario:
**issues, PRs, repo, ramas, fichero y labels**. Sin wiki, sin Actions, sin
packages. 14 herramientas, resúmenes recortados para ahorrar contexto.

Basado en [`gitea.dev/sdk`](https://gitea.com/gitea/sdk) (el mismo SDK que usa
el `gitea-mcp` oficial) y en el SDK oficial
[`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk)
v1.8.0 — con **elicitation** de confirmación (SEP-2322) en las operaciones
difíciles de revertir.

| Pieza | Ruta |
|-------|------|
| Binario | `./forgejo-mcp` (o `~/.local/bin` con `make install`) |
| Config | `~/.config/forgejo-mcp/config.toml` (o `$FORGEJO_MCP_CONFIG`) |
| Plantilla | `config.example.toml` |
| Credenciales | TOML o entorno (`FORGEJO_MCP_TOKEN`, compatible con `GITEA_ACCESS_TOKEN`/`GITEA_HOST` de `~/.config/gitea-mcp/credentials.env`) |

## Restricción por repo (el objetivo principal)

`[scoping] mode = "origin"` (por defecto): al arrancar, el servidor lee
`git remote get-url origin` de su directorio de trabajo y solo permite ese
`owner/repo`. Como OpenCode y otros clientes lanzan los servidores MCP
locales con el `cwd` del workspace, **cada sesión queda ligada al repo de su
carpeta**: una sesión abierta en `~/prj/mcps/jellyfin-mcp` no puede crear
issues en `usuario/otro-repo` — el intento se rechaza en local, sin tocar la API.

Si el `origin` no apunta al host configurado (p. ej. es GitHub) o la carpeta
no es un repo, el servidor **no arranca** y el error lo dice claramente.
Alternativas: `mode = "fixed"` con lista en `allowed`, o `mode = "all"`.

El binario expone el diagnóstico con:

```bash
make check   # usa GITEA_HOST/GITEA_ACCESS_TOKEN de ~/.config/gitea-mcp
```

## Herramientas

| Tool | Notas |
|------|-------|
| `get_repo` | metadatos, incl. `mirror`/`mirror_source` (útil para tu flujo Forgejo→GitHub) |
| `list_branches`, `get_file` | `get_file` trunca a 64 KiB |
| `list_labels` | ids/nombres para `create_issue` |
| `list_issues`, `get_issue`, `create_issue`, `update_issue` | `get_issue` puede traer cuerpo y comentarios |
| `add_comment` | vale para issues y PRs |
| `list_pulls`, `get_pull`, `create_pull`, `update_pull` | `get_pull` admite `include_diff` (truncado) |
| `merge_pr` | **pide confirmación por elicitation** (merge + borrado opcional de rama) |

`owner`/`repo` son opcionales en todas: vacíos → el repo del scope. Si se
pasan, deben coincidir con el repo permitido.

## Elicitation (SEP-2322)

1ª invocación de `merge_pr` sin `InputResponses` → resultado `input_required`
con un formulario `confirm: yes|no`. El cliente lo muestra y **reinvoca** la
tool con la respuesta; solo entonces se fusiona. OpenCode soporta elicitation
form nativamente; clientes sin soporte son gestionados por el middleware del
SDK.

## Instalación

```bash
# macOS (Homebrew, tap actualizado por GoReleaser en cada release)
brew install escribanoruben/tap/forgejo-mcp

# Windows (Scoop, bucket actualizado por GoReleaser en cada release)
scoop bucket add escribanoruben https://github.com/escribanoruben/scoop-bucket
scoop install forgejo-mcp

# Linux/macOS: script que descarga el binario de GitHub Releases a ~/.local/bin
curl -fsSL https://raw.githubusercontent.com/escribanoruben/forgejo-mcp/main/scripts/install-binary.sh | sh
```

También hay binarios directos en
[GitHub Releases](https://github.com/escribanoruben/forgejo-mcp/releases)
(linux/darwin/windows, amd64/arm64) e imagen Docker:
`ghcr.io/escribanoruben/forgejo-mcp`.

## Registro en clientes

### OpenCode (`~/.config/opencode/opencode.jsonc` o el opencode.json del repo)

```jsonc
{
  "mcp": {
    "servers": {
      "forgejo": {
        "type": "local",
        "command": ["forgejo-mcp"]
        // o la ruta absoluta donde lo hayas instalado, p. ej. "~/.local/bin/forgejo-mcp"
        // "environment": {"GITEA_HOST": "...", "GITEA_ACCESS_TOKEN": "..."}
      }
    }
  }
}
```

`cwd` es opcional: por defecto el proceso hereda el directorio del workspace,
que es justo lo que quiere el scoping `origin`. Añade
`"environment": {...}` o deja que `config.toml` aporte host/token.

### Cursor (`~/.cursor/mcp.json`)

```json
{
  "mcpServers": {
    "forgejo": {
      "command": "~/.local/bin/forgejo-mcp"
    }
  }
}
```

Nota: Cursor lanza los servidores MCP por workspace (misma base que OpenCode),
así que el scoping `origin` también aplica.

## Contexto del cliente

En OpenCode V2 los servidores MCP van por defecto en **Code Mode**
(`codemode: true`): las tools no se cargan en el prompt del modelo, se agrupan
en un namespace y el agente las descubre con `search()` a demanda. Con este
servidor de 14 herramientas el coste en contexto es mínimo de por sí; para
curarlo aún más se puede negar herramientas con `permissions`:

```jsonc
{
  "permissions": [
    { "action": "forgejo_list_labels", "resource": "*", "effect": "deny" }
  ]
}
```

En Cursor las tools se cargan como tools nativas del modelo; ahí el ahorro
viene de tener pocas herramientas (este servidor) y de poder desactivar
herramientas concretas en la UI de MCP.

## Desarrollo

```bash
make build && make test && make leaks && make check
make install   # ~/.local/bin/forgejo-mcp
```

Para ampliar (releases, milestones, projects...): el SDK ya está en
`go.mod`; el patrón es un `handle*` en un fichero nuevo + registro en
`tools.Register`. Cualquier tool nueva pasa por `resolve()` y hereda el
scoping gratis.

## CI y releases

- CI en cada push/PR: tests, `go mod tidy`, escaneo de secretos con
  **gitleaks** (historial completo) y build.
- Release en cada tag `v*` con GoReleaser: binarios multiplataforma e
  imagen Docker multiarch en `ghcr.io`. Tras el release,
  `make package VERSION=x.y.z` actualiza el tap de Homebrew y el bucket de
  Scoop (mismo flujo manual que `odoo_mcp`).
- Para publicar: `make release VERSION=0.1.0` (o `./scripts/release.sh`).
- Checklist pre-publicación: [docs/PUBLIC-REPO-CHECKLIST.md](docs/PUBLIC-REPO-CHECKLIST.md).
