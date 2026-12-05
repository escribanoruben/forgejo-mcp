package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/pelletier/go-toml/v2"
)

const defaultTimeoutSecs = 30

type Config struct {
	Forgejo ForgejoConfig `toml:"forgejo"`
	Scoping ScopingConfig `toml:"scoping"`
}

type ForgejoConfig struct {
	Host        string `toml:"host"`
	Token       string `toml:"token"`
	TimeoutSecs int    `toml:"timeout_secs"`
}

type ScopingConfig struct {
	Mode    string   `toml:"mode"`
	Allowed []string `toml:"allowed"`
}

// DefaultPath devuelve la ruta de configuración: $FORGEJO_MCP_CONFIG o
// ~/.config/forgejo-mcp/config.toml. El fichero puede no existir si el
// entorno aporta host y token.
func DefaultPath() string {
	if p := os.Getenv("FORGEJO_MCP_CONFIG"); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "forgejo-mcp.toml"
	}
	return filepath.Join(home, ".config", "forgejo-mcp", "config.toml")
}

func Load(path string) (*Config, error) {
	cfg := &Config{}
	if path != "" && path != "-" {
		if data, err := os.ReadFile(path); err == nil {
			if err := toml.Unmarshal(data, cfg); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	cfg.applyEnv()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) applyEnv() {
	if v := os.Getenv("FORGEJO_MCP_HOST"); v != "" {
		c.Forgejo.Host = v
	}
	// Compatibilidad con credentials.env del launcher gitea-mcp.
	if c.Forgejo.Host == "" {
		if v := os.Getenv("GITEA_HOST"); v != "" {
			c.Forgejo.Host = v
		}
	}
	if v := os.Getenv("FORGEJO_MCP_TOKEN"); v != "" {
		c.Forgejo.Token = v
	}
	if c.Forgejo.Token == "" {
		if v := os.Getenv("GITEA_ACCESS_TOKEN"); v != "" {
			c.Forgejo.Token = v
		}
	}
	if c.Forgejo.TimeoutSecs <= 0 {
		c.Forgejo.TimeoutSecs = defaultTimeoutSecs
	}
}

func (c *Config) validate() error {
	if c.Forgejo.Host == "" {
		return fmt.Errorf("forgejo.host es obligatorio (config.toml o FORGEJO_MCP_HOST / GITEA_HOST)")
	}
	if c.Forgejo.Token == "" {
		return fmt.Errorf("forgejo.token es obligatorio (config.toml o FORGEJO_MCP_TOKEN / GITEA_ACCESS_TOKEN)")
	}
	if c.Scoping.Mode == "" {
		c.Scoping.Mode = "origin"
	}
	switch c.Scoping.Mode {
	case "origin", "fixed", "all":
	default:
		return fmt.Errorf("scoping.mode inválido: %q (origin | fixed | all)", c.Scoping.Mode)
	}
	if c.Scoping.Mode == "fixed" && len(c.Scoping.Allowed) == 0 {
		return fmt.Errorf("scoping.mode=fixed exige scoping.allowed (owner/repo)")
	}
	return nil
}

func (c *ForgejoConfig) Timeout() time.Duration {
	return time.Duration(c.TimeoutSecs) * time.Second
}
