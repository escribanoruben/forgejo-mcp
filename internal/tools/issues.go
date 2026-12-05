package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	gitea "gitea.dev/sdk"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---- resúmenes (recortados del struct del SDK para ahorrar contexto) ----

type issueRef struct {
	Number    int64    `json:"number"`
	Title     string   `json:"title"`
	State     string   `json:"state"`
	URL       string   `json:"html_url"`
	Labels    []string `json:"labels"`
	Assignees []string `json:"assignees"`
	Created   string   `json:"created_at"`
	Updated   string   `json:"updated_at"`
}

func summarizeIssue(i *gitea.Issue) issueRef {
	r := issueRef{
		Number:  i.Index,
		Title:   i.Title,
		URL:     i.HTMLURL,
		Created: fmtTime(i.Created),
		Updated: fmtTime(i.Updated),
	}
	if i.State == gitea.StateOpen {
		r.State = "open"
	} else {
		r.State = "closed"
	}
	for _, l := range i.Labels {
		if l != nil {
			r.Labels = append(r.Labels, l.Name)
		}
	}
	for _, a := range i.Assignees {
		if a != nil {
			r.Assignees = append(r.Assignees, a.UserName)
		}
	}
	return r
}

type commentRef struct {
	User    string `json:"user"`
	Body    string `json:"body"`
	Created string `json:"created_at"`
	Updated string `json:"updated_at"`
}

func summarizeComment(c *gitea.Comment) commentRef {
	r := commentRef{Body: c.Body, Created: fmtTime(c.Created), Updated: fmtTime(c.Updated)}
	if c.Poster != nil {
		r.User = c.Poster.UserName
	}
	return r
}

// ---- inputs ----

type listIssuesInput struct {
	Owner  string   `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo   string   `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	State  string   `json:"state,omitempty" jsonschema:"open (por defecto) | closed | all"`
	Labels []string `json:"labels,omitempty" jsonschema:"Filtrar por nombres de label"`
	Query  string   `json:"query,omitempty" jsonschema:"Texto a buscar en el asunto"`
	Limit  float64  `json:"limit,omitempty" jsonschema:"Máximo de resultados (por defecto 30, tope 100)"`
}

type getIssueInput struct {
	Owner           string  `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo            string  `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	Number          float64 `json:"number" jsonschema:"Número de la issue"`
	IncludeBody     bool    `json:"include_body,omitempty" jsonschema:"Incluir el cuerpo de la issue"`
	IncludeComments bool    `json:"include_comments,omitempty" jsonschema:"Incluir los comentarios"`
	MaxComments     float64 `json:"max_comments,omitempty" jsonschema:"Tope de comentarios (por defecto 30)"`
}

type createIssueInput struct {
	Owner     string    `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo      string    `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	Title     string    `json:"title" jsonschema:"Título de la issue"`
	Body      string    `json:"body,omitempty" jsonschema:"Cuerpo en Markdown"`
	Labels    []float64 `json:"labels,omitempty" jsonschema:"IDs de label (ver list_labels)"`
	Assignees []string  `json:"assignees,omitempty" jsonschema:"Usuarios asignados"`
}

type updateIssueInput struct {
	Owner  string  `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo   string  `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	Number float64 `json:"number" jsonschema:"Número de la issue"`
	Title  string  `json:"title,omitempty" jsonschema:"Nuevo título (opcional)"`
	Body   string  `json:"body,omitempty" jsonschema:"Nuevo cuerpo en Markdown (opcional)"`
	State  string  `json:"state,omitempty" jsonschema:"Nuevo estado: open | closed"`
}

type addCommentInput struct {
	Owner  string  `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo   string  `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	Number float64 `json:"number" jsonschema:"Número de la issue o PR"`
	Body   string  `json:"body" jsonschema:"Comentario en Markdown"`
}

// ---- handlers ----

func handleListIssues(deps Deps) mcp.ToolHandlerFor[listIssuesInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listIssuesInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		state := gitea.StateOpen
		switch strings.ToLower(in.State) {
		case "", "open":
		case "closed":
			state = gitea.StateClosed
		case "all":
			state = gitea.StateAll
		default:
			return toolError(fmt.Errorf("state inválido: %q (open | closed | all)", in.State))
		}
		limit := clampLimit(int(in.Limit))
		issues, err := deps.Client.ListIssues(ctx, owner, repo, gitea.ListIssueOption{
			ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
			State:       state,
			Labels:      in.Labels,
			KeyWord:     in.Query,
			Type:        gitea.IssueTypeIssue,
		})
		if err != nil {
			return toolError(err)
		}
		out := make([]issueRef, 0, len(issues))
		for _, i := range issues {
			out = append(out, summarizeIssue(i))
		}
		return textResult(map[string]any{"repo": owner + "/" + repo, "state": string(state), "issues": out, "count": len(out)})
	}
}

func handleGetIssue(deps Deps) mcp.ToolHandlerFor[getIssueInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in getIssueInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		if in.Number <= 0 {
			return toolError(fmt.Errorf("number es obligatorio"))
		}
		issue, err := deps.Client.GetIssue(ctx, owner, repo, int64(in.Number))
		if err != nil {
			return toolError(err)
		}
		payload := map[string]any{"repo": owner + "/" + repo, "issue": summarizeIssue(issue)}
		if in.IncludeBody {
			payload["body"] = issue.Body
		}
		if in.IncludeComments {
			max := int(in.MaxComments)
			comments, err := deps.Client.ListIssueComments(ctx, owner, repo, int64(in.Number), max)
			if err != nil {
				return toolError(err)
			}
			out := make([]commentRef, 0, len(comments))
			for _, c := range comments {
				out = append(out, summarizeComment(c))
			}
			payload["comments"] = out
			payload["comments_count"] = len(out)
		}
		return textResult(payload)
	}
}

func handleCreateIssue(deps Deps) mcp.ToolHandlerFor[createIssueInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in createIssueInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		if strings.TrimSpace(in.Title) == "" {
			return toolError(fmt.Errorf("title es obligatorio"))
		}
		issue, err := deps.Client.CreateIssue(ctx, owner, repo, gitea.CreateIssueOption{
			Title:     in.Title,
			Body:      in.Body,
			Labels:    ints64(in.Labels),
			Assignees: in.Assignees,
		})
		if err != nil {
			return toolError(err)
		}
		return textResult(map[string]any{"repo": owner + "/" + repo, "created": summarizeIssue(issue)})
	}
}

func handleUpdateIssue(deps Deps) mcp.ToolHandlerFor[updateIssueInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in updateIssueInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		if in.Number <= 0 {
			return toolError(fmt.Errorf("number es obligatorio"))
		}
		if in.Title == "" && in.Body == "" && in.State == "" {
			return toolError(fmt.Errorf("nada que actualizar: title, body o state"))
		}
		opt := gitea.EditIssueOption{Title: in.Title}
		if in.Body != "" {
			opt.Body = &in.Body
		}
		if in.State != "" {
			st, err := parseState(in.State)
			if err != nil {
				return toolError(err)
			}
			opt.State = &st
		}
		issue, err := deps.Client.EditIssue(ctx, owner, repo, int64(in.Number), opt)
		if err != nil {
			return toolError(err)
		}
		return textResult(map[string]any{"repo": owner + "/" + repo, "updated": summarizeIssue(issue)})
	}
}

func handleAddComment(deps Deps) mcp.ToolHandlerFor[addCommentInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in addCommentInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		if in.Number <= 0 {
			return toolError(fmt.Errorf("number es obligatorio"))
		}
		if strings.TrimSpace(in.Body) == "" {
			return toolError(fmt.Errorf("body es obligatorio"))
		}
		c, err := deps.Client.CreateIssueComment(ctx, owner, repo, int64(in.Number), in.Body)
		if err != nil {
			return toolError(err)
		}
		return textResult(map[string]any{"repo": owner + "/" + repo, "comment": summarizeComment(c)})
	}
}

// ---- helpers ----

func clampLimit(n int) int {
	if n <= 0 {
		return defaultList
	}
	if n > maxList {
		return maxList
	}
	return n
}

func ints64(in []float64) []int64 {
	out := make([]int64, 0, len(in))
	for _, v := range in {
		out = append(out, int64(v))
	}
	return out
}

func parseState(s string) (gitea.StateType, error) {
	switch strings.ToLower(s) {
	case "open":
		return gitea.StateOpen, nil
	case "closed":
		return gitea.StateClosed, nil
	default:
		return "", fmt.Errorf("state inválido: %q (open | closed)", s)
	}
}

func fmtTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04")
}

func fmtTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return fmtTime(*t)
}
