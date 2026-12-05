package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"forgejo_mcp/internal/config"
	"forgejo_mcp/internal/forgejo"
	"forgejo_mcp/internal/scoping"
	"forgejo_mcp/internal/tools"
)

const serverName = "forgejo-mcp"

var serverVersion = "0.1.0"

func main() {
	configPath := flag.String("config", config.DefaultPath(), "ruta al fichero TOML de configuración")
	check := flag.Bool("check", false, "comprueba conexión, scope y credenciales, y sale")
	version := flag.Bool("version", false, "muestra la versión y sale")
	flag.Parse()

	if *version {
		fmt.Printf("%s %s\n", serverName, serverVersion)
		return
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	scope, err := scoping.New(scoping.Mode(cfg.Scoping.Mode), cfg.Scoping.Allowed, cfg.Forgejo.Host, cwd)
	if err != nil {
		log.Fatal(err)
	}

	client, err := forgejo.Open(cfg.Forgejo.Host, cfg.Forgejo.Token, cfg.Forgejo.Timeout())
	if err != nil {
		log.Fatal(err)
	}

	if *check {
		me, err := client.Me(context.Background())
		if err != nil {
			log.Fatalf("conexión con %s: %v", cfg.Forgejo.Host, err)
		}
		fmt.Printf("host:      %s\n", cfg.Forgejo.Host)
		fmt.Printf("usuario:   %s\n", me.UserName)
		fmt.Printf("cwd:       %s\n", cwd)
		fmt.Printf("scoping:   %s\n", cfg.Scoping.Mode)
		if allowed := scope.Allowed(); len(allowed) > 0 {
			fmt.Printf("repos:     %s\n", join(allowed))
		}
		return
	}

	server := mcp.NewServer(
		&mcp.Implementation{Name: serverName, Version: serverVersion},
		nil,
	)
	tools.Register(server, tools.Deps{Client: client, Scope: scope})
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

func join(list []string) string {
	out := ""
	for i, s := range list {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}
