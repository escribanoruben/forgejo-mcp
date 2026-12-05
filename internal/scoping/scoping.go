// Package scoping limita el MCP al repo asociado a la carpeta actual.
//
// Modo "origin" (por defecto): al arrancar se lee `git remote get-url origin`
// del directorio de trabajo del proceso. Los clientes (opencode, cursor-cli)
// lanzan los servidores MCP locales con el cwd del workspace, así que cada
// sesión queda ligada al repo de su carpeta: cualquier llamada a otro repo
// se rechaza sin llegar a la API.
package scoping

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

type Mode string

const (
	ModeOrigin Mode = "origin"
	ModeFixed  Mode = "fixed"
	ModeAll    Mode = "all"
)

// Scope es el conjunto de repos "owner/repo" permitidos.
type Scope struct {
	Mode    Mode
	allowed []string
}

// New construye el scope. cwd solo se usa en modo origin.
func New(mode Mode, allowed []string, host, cwd string) (*Scope, error) {
	switch mode {
	case ModeAll:
		return &Scope{Mode: ModeAll}, nil

	case ModeFixed:
		list := make([]string, 0, len(allowed))
		for _, a := range allowed {
			a = strings.TrimSpace(a)
			if !repoPattern.MatchString(a) {
				return nil, fmt.Errorf("scoping.allowed inválido: %q (esperado owner/repo)", a)
			}
			list = append(list, a)
		}
		return &Scope{Mode: ModeFixed, allowed: list}, nil

	case ModeOrigin, "":
		repo, err := repoFromOrigin(cwd, host)
		if err != nil {
			// Fallo duro: mejor un arranque con error claro que un servidor
			// sin repos permitidos.
			return nil, fmt.Errorf("scoping origin: %w", err)
		}
		return &Scope{Mode: ModeOrigin, allowed: []string{repo}}, nil

	default:
		return nil, fmt.Errorf("scoping.mode inválido: %q (origin | fixed | all)", mode)
	}
}

// Allowed devuelve la lista de repos permitidos (vacía en modo all).
func (s *Scope) Allowed() []string {
	return append([]string(nil), s.allowed...)
}

// Default devuelve el repo por defecto cuando hay exactamente uno.
func (s *Scope) Default() (string, error) {
	switch {
	case len(s.allowed) == 1:
		return s.allowed[0], nil
	case s.Mode == ModeAll:
		return "", fmt.Errorf("owner y repo son obligatorios (scoping.mode=all)")
	default:
		return "", fmt.Errorf("indica owner/repo (permitidos: %s)", strings.Join(s.allowed, ", "))
	}
}

// Check valida "owner/repo" contra el scope.
func (s *Scope) Check(owner, repo string) error {
	full := owner + "/" + repo
	if s.Mode == ModeAll {
		return nil
	}
	if len(s.allowed) == 0 {
		return fmt.Errorf("no hay repo permitido (scoping mal configurado)")
	}
	for _, a := range s.allowed {
		if strings.EqualFold(a, full) {
			return nil
		}
	}
	return fmt.Errorf("repo %s no permitido (permitidos: %s)", full, strings.Join(s.allowed, ", "))
}

var repoPattern = regexp.MustCompile(`^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$`)

// repoFromOrigin lee el origin de git en dir y lo convierte a owner/repo,
// exigiendo que el host del origin coincida con el host configurado.
func repoFromOrigin(dir, host string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "remote", "get-url", "origin").Output()
	if err != nil {
		return "", fmt.Errorf("git -C %q remote get-url origin: %v", dir, err)
	}
	raw := strings.TrimSpace(string(out))
	return ParseOriginURL(raw, host)
}

// ParseOriginURL convierte una URL de origin en "owner/repo" si apunta a
// host. Acepta https://host/owner/repo(.git), ssh://git@host[:puerto]/owner/repo(.git)
// y scp-style git@host:owner/repo(.git).
func ParseOriginURL(raw, host string) (string, error) {
	want := normalizeHost(host)
	if want == "" {
		return "", fmt.Errorf("host configurado vacío")
	}
	u := strings.TrimSpace(raw)
	u = strings.TrimSuffix(strings.TrimRight(u, "/"), ".git")

	var hostPort, path string
	if i := strings.Index(u, "://"); i >= 0 {
		rest := u[i+3:]
		if j := strings.Index(rest, "@"); j >= 0 { // userinfo
			rest = rest[j+1:]
		}
		k := strings.Index(rest, "/")
		if k < 0 {
			return "", fmt.Errorf("origin sin owner/repo: %q", raw)
		}
		hostPort, path = rest[:k], rest[k+1:]
	} else {
		// scp-style: [user@]host:owner/repo
		m := scpRe.FindStringSubmatch(u)
		if m == nil {
			return "", fmt.Errorf("origin irreconocible: %q", raw)
		}
		hostPort, path = m[2], m[3]
	}

	if normalizeHost(hostPort) != want {
		return "", fmt.Errorf("el origin (%s) no apunta a %s", normalizeHost(hostPort), want)
	}
	segs := strings.Split(strings.Trim(path, "/"), "/")
	if len(segs) < 2 || segs[0] == "" || segs[1] == "" {
		return "", fmt.Errorf("origin sin owner/repo: %q", raw)
	}
	owner, repo := segs[0], segs[1]
	if !repoPattern.MatchString(owner + "/" + repo) {
		return "", fmt.Errorf("origin con owner/repo inválido: %q", raw)
	}
	return owner + "/" + repo, nil
}

var scpRe = regexp.MustCompile(`^([^@/]+@)?([^:/]+):(.+)$`)

// normalizeHost extrae hostname de una URL o host (sin esquema, userinfo,
// puerto ni barras), en minúsculas.
func normalizeHost(v string) string {
	v = strings.TrimSpace(strings.ToLower(v))
	if i := strings.Index(v, "://"); i >= 0 {
		v = v[i+3:]
	}
	if i := strings.Index(v, "@"); i >= 0 {
		v = v[i+1:]
	}
	if i := strings.IndexAny(v, "/?#"); i >= 0 {
		v = v[:i]
	}
	// Puerto.
	if i := strings.LastIndex(v, ":"); i >= 0 && !strings.Contains(v, "]") {
		v = v[:i]
	}
	return v
}
