package tools

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type getRepoInput struct {
	Owner string `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo  string `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
}

type listBranchesInput struct {
	Owner string  `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo  string  `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	Limit float64 `json:"limit,omitempty" jsonschema:"Máximo de ramas (por defecto 50, tope 100)"`
}

type getFileInput struct {
	Owner string `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo  string `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	Path  string `json:"path" jsonschema:"Ruta del fichero dentro del repo"`
	Ref   string `json:"ref,omitempty" jsonschema:"Rama, tag o SHA (por defecto la rama principal)"`
}

type listLabelsInput struct {
	Owner string  `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo  string  `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	Limit float64 `json:"limit,omitempty" jsonschema:"Máximo de labels (por defecto 50, tope 100)"`
}

func handleGetRepo(deps Deps) mcp.ToolHandlerFor[getRepoInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in getRepoInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		r, err := deps.Client.GetRepo(ctx, owner, repo)
		if err != nil {
			return toolError(err)
		}
		return textResult(map[string]any{
			"full_name":      r.FullName,
			"description":    r.Description,
			"default_branch": r.DefaultBranch,
			"html_url":       r.HTMLURL,
			"clone_url":      r.CloneURL,
			"ssh_url":        r.SSHURL,
			"private":        r.Private,
			"archived":       r.Archived,
			"empty":          r.Empty,
			"mirror":         r.Mirror,
			"mirror_source":  r.OriginalURL,
			"open_issues":    r.OpenIssues,
			"open_pulls":     r.OpenPulls,
			"releases":       r.Releases,
		})
	}
}

func handleListBranches(deps Deps) mcp.ToolHandlerFor[listBranchesInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listBranchesInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		branches, err := deps.Client.ListBranches(ctx, owner, repo, clampLimit(int(in.Limit)))
		if err != nil {
			return toolError(err)
		}
		out := make([]map[string]any, 0, len(branches))
		for _, b := range branches {
			item := map[string]any{"name": b.Name, "protected": b.Protected}
			if b.Commit != nil {
				item["sha"] = b.Commit.ID
			}
			out = append(out, item)
		}
		return textResult(map[string]any{"repo": owner + "/" + repo, "branches": out, "count": len(out)})
	}
}

func handleGetFile(deps Deps) mcp.ToolHandlerFor[getFileInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in getFileInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		if in.Path == "" {
			return toolError(fmt.Errorf("path es obligatorio"))
		}
		res, err := deps.Client.GetFile(ctx, owner, repo, in.Ref, in.Path)
		if err != nil {
			return toolError(err)
		}
		payload := map[string]any{
			"repo":     owner + "/" + repo,
			"path":     res.Path,
			"type":     res.Type,
			"size":     res.Size,
			"html_url": deref(res.HTMLURL),
			"sha":      res.SHA,
		}
		switch {
		case res.Type != "file":
			// directorio, symlink, submodule: no hay contenido base64.
			payload["encoding"] = res.Encoding
		case res.Content != nil && deref(res.Encoding) == "base64":
			data, err := base64.StdEncoding.DecodeString(*res.Content)
			if err != nil {
				return toolError(fmt.Errorf("contenido base64 inválido: %w", err))
			}
			text, truncated := truncate(data, maxBytes)
			payload["content"] = text
			payload["truncated"] = truncated
			payload["encoding"] = "utf-8"
		default:
			payload["content"] = deref(res.Content)
		}
		return textResult(payload)
	}
}

func handleListLabels(deps Deps) mcp.ToolHandlerFor[listLabelsInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listLabelsInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		labels, err := deps.Client.ListLabels(ctx, owner, repo, clampLimit(int(in.Limit)))
		if err != nil {
			return toolError(err)
		}
		out := make([]map[string]any, 0, len(labels))
		for _, l := range labels {
			out = append(out, map[string]any{"id": l.ID, "name": l.Name, "color": l.Color, "description": l.Description})
		}
		return textResult(map[string]any{"repo": owner + "/" + repo, "labels": out, "count": len(out)})
	}
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
