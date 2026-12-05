// Package tools registra las herramientas MCP del servidor forgejo-mcp.
//
// Principios:
//   - Listado pequeño y curado: issues, PRs, repo, branches, fichero y labels.
//     Lo demás (wiki, actions, packages...) queda fuera; se puede añadir más
//     tarde sin tocar el contrato del scope.
//   - Todo repo se valida contra internal/scoping: si el cliente pide otro
//     repo, se rechaza sin tocar la API.
//   - Operaciones irreversibles (merge_pr) exigen elicitation de confirmación
//     (SEP-2322: 1ª llamada devuelve InputRequests; el cliente reinvoca con
//     InputResponses["confirm"]).
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	gitea "gitea.dev/sdk"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"forgejo_mcp/internal/scoping"
)

// Forgejo es la porción del cliente que usan las tools (mockable en tests).
type Forgejo interface {
	GetRepo(ctx context.Context, owner, repo string) (*gitea.Repository, error)
	ListBranches(ctx context.Context, owner, repo string, limit int) ([]*gitea.Branch, error)
	GetFile(ctx context.Context, owner, repo, ref, path string) (*gitea.ContentsResponse, error)
	ListLabels(ctx context.Context, owner, repo string, limit int) ([]*gitea.Label, error)
	ListIssues(ctx context.Context, owner, repo string, opt gitea.ListIssueOption) ([]*gitea.Issue, error)
	GetIssue(ctx context.Context, owner, repo string, number int64) (*gitea.Issue, error)
	CreateIssue(ctx context.Context, owner, repo string, opt gitea.CreateIssueOption) (*gitea.Issue, error)
	EditIssue(ctx context.Context, owner, repo string, number int64, opt gitea.EditIssueOption) (*gitea.Issue, error)
	ListIssueComments(ctx context.Context, owner, repo string, number int64, limit int) ([]*gitea.Comment, error)
	CreateIssueComment(ctx context.Context, owner, repo string, number int64, body string) (*gitea.Comment, error)
	ListPulls(ctx context.Context, owner, repo string, opt gitea.ListPullRequestsOptions) ([]*gitea.PullRequest, error)
	GetPull(ctx context.Context, owner, repo string, number int64) (*gitea.PullRequest, error)
	CreatePull(ctx context.Context, owner, repo string, opt gitea.CreatePullRequestOption) (*gitea.PullRequest, error)
	EditPull(ctx context.Context, owner, repo string, number int64, opt gitea.EditPullRequestOption) (*gitea.PullRequest, error)
	MergePull(ctx context.Context, owner, repo string, number int64, opt gitea.MergePullRequestOption) (bool, error)
	GetPullDiff(ctx context.Context, owner, repo string, number int64) ([]byte, error)
}

type Deps struct {
	Client Forgejo
	Scope  *scoping.Scope
}

// Constantes compartidas.
const (
	defaultList = 30
	maxList     = 100
	maxBytes    = 64 * 1024 // tope de diff / fichero devueltos
)

func Register(server *mcp.Server, deps Deps) {
	// repo
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_repo",
		Description: "Metadatos del repo (default branch, mirror, contadores de issues/PRs, URL clone).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleGetRepo(deps))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_branches",
		Description: "Lista ramas del repo (nombre, protected, SHA del head).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListBranches(deps))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_file",
		Description: "Lee un fichero del repo en una ref (por defecto la rama por defecto). Trunca a 64 KiB.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleGetFile(deps))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_labels",
		Description: "Lista labels del repo (id, name, color) para usarlas en create_issue.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListLabels(deps))

	// issues
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_issues",
		Description: "Lista issues del repo con filtros (estado, labels, texto).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListIssues(deps))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_issue",
		Description: "Lee una issue por número, con cuerpo y comentarios opcionales.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleGetIssue(deps))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_issue",
		Description: "Crea una issue (title, body, labels por id, assignees).",
	}, handleCreateIssue(deps))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_issue",
		Description: "Edita una issue: title, body y/o estado (open|closed).",
	}, handleUpdateIssue(deps))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "add_comment",
		Description: "Añade un comentario a una issue o PR.",
	}, handleAddComment(deps))

	// pulls
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_pulls",
		Description: "Lista PRs del repo (estado, rama base opcional).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleListPulls(deps))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_pull",
		Description: "Lee un PR por número (head/base, estado, diff opcional hasta 64 KiB).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, handleGetPull(deps))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_pull",
		Description: "Abre un PR (title, head, base, body).",
	}, handleCreatePull(deps))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_pull",
		Description: "Edita un PR: title, body, base y/o estado (open|closed).",
	}, handleUpdatePull(deps))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "merge_pr",
		Description: "Fusiona un PR. Operación difícil de revertir: pide confirmación (elicitation).",
	}, handleMergePull(deps))
}

// resolve completa owner/repo vacíos con el repo por defecto del scope y
// valida el resultado. Devuelve error de tool si no pasa.
func resolve(deps Deps, owner, repo string) (string, string, error) {
	if owner == "" && repo == "" {
		full, err := deps.Scope.Default()
		if err != nil {
			return "", "", err
		}
		parts := strings.SplitN(full, "/", 2)
		owner, repo = parts[0], parts[1]
	} else if owner == "" || repo == "" {
		return "", "", fmt.Errorf("owner y repo deben ir juntos")
	} else if err := deps.Scope.Check(owner, repo); err != nil {
		return "", "", err
	}
	return owner, repo, nil
}

func textResult(payload any) (*mcp.CallToolResult, any, error) {
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
	}, payload, nil
}

func toolError(err error) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
		IsError: true,
	}, nil, nil
}
