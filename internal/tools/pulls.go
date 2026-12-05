package tools

import (
	"context"
	"fmt"
	"strings"

	gitea "gitea.dev/sdk"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type pullRef struct {
	Number    int64    `json:"number"`
	Title     string   `json:"title"`
	State     string   `json:"state"`
	URL       string   `json:"html_url"`
	Head      string   `json:"head"`
	Base      string   `json:"base"`
	Merged    bool     `json:"merged"`
	Labels    []string `json:"labels"`
	Assignees []string `json:"assignees"`
	Created   string   `json:"created_at"`
	Updated   string   `json:"updated_at"`
}

func summarizePull(p *gitea.PullRequest) pullRef {
	r := pullRef{
		Number:  p.Index,
		Title:   p.Title,
		URL:     p.HTMLURL,
		Merged:  p.HasMerged,
		Created: fmtTimePtr(p.Created),
		Updated: fmtTimePtr(p.Updated),
	}
	if p.State == gitea.StateOpen {
		r.State = "open"
	} else {
		r.State = "closed"
	}
	if p.Head != nil {
		r.Head = p.Head.Ref
	}
	if p.Base != nil {
		r.Base = p.Base.Ref
	}
	for _, l := range p.Labels {
		if l != nil {
			r.Labels = append(r.Labels, l.Name)
		}
	}
	for _, a := range p.Assignees {
		if a != nil {
			r.Assignees = append(r.Assignees, a.UserName)
		}
	}
	return r
}

type listPullsInput struct {
	Owner string  `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo  string  `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	State string  `json:"state,omitempty" jsonschema:"open (por defecto) | closed | all"`
	Limit float64 `json:"limit,omitempty" jsonschema:"Máximo de resultados (por defecto 30, tope 100)"`
}

type getPullInput struct {
	Owner       string  `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo        string  `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	Number      float64 `json:"number" jsonschema:"Número del PR"`
	IncludeBody bool    `json:"include_body,omitempty" jsonschema:"Incluir el cuerpo del PR"`
	IncludeDiff bool    `json:"include_diff,omitempty" jsonschema:"Incluir el diff (truncado a 64 KiB)"`
}

type createPullInput struct {
	Owner string `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo  string `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	Title string `json:"title" jsonschema:"Título del PR"`
	Head  string `json:"head" jsonschema:"Rama origen con los cambios"`
	Base  string `json:"base" jsonschema:"Rama destino (normalmente main)"`
	Body  string `json:"body,omitempty" jsonschema:"Descripción en Markdown"`
}

type updatePullInput struct {
	Owner  string  `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo   string  `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	Number float64 `json:"number" jsonschema:"Número del PR"`
	Title  string  `json:"title,omitempty" jsonschema:"Nuevo título (opcional)"`
	Body   string  `json:"body,omitempty" jsonschema:"Nueva descripción en Markdown (opcional)"`
	Base   string  `json:"base,omitempty" jsonschema:"Nueva rama destino (opcional)"`
	State  string  `json:"state,omitempty" jsonschema:"Nuevo estado: open | closed"`
}

type mergePullInput struct {
	Owner         string  `json:"owner,omitempty" jsonschema:"Propietario del repo. Vacío = el repo de esta carpeta"`
	Repo          string  `json:"repo,omitempty" jsonschema:"Nombre del repo. Vacío = el repo de esta carpeta"`
	Number        float64 `json:"number" jsonschema:"Número del PR"`
	Method        string  `json:"method,omitempty" jsonschema:"merge (por defecto) | rebase | rebase-merge | squash | fast-forward-only"`
	DeleteBranch  bool    `json:"delete_branch,omitempty" jsonschema:"Borrar la rama head tras fusionar"`
	CommitTitle   string  `json:"commit_title,omitempty" jsonschema:"Título del commit de fusión (opcional)"`
	CommitMessage string  `json:"commit_message,omitempty" jsonschema:"Mensaje del commit de fusión (opcional)"`
}

func handleListPulls(deps Deps) mcp.ToolHandlerFor[listPullsInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listPullsInput) (*mcp.CallToolResult, any, error) {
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
		pulls, err := deps.Client.ListPulls(ctx, owner, repo, gitea.ListPullRequestsOptions{
			ListOptions: gitea.ListOptions{Page: 1, PageSize: clampLimit(int(in.Limit))},
			State:       state,
		})
		if err != nil {
			return toolError(err)
		}
		out := make([]pullRef, 0, len(pulls))
		for _, p := range pulls {
			out = append(out, summarizePull(p))
		}
		return textResult(map[string]any{"repo": owner + "/" + repo, "state": string(state), "pulls": out, "count": len(out)})
	}
}

func handleGetPull(deps Deps) mcp.ToolHandlerFor[getPullInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in getPullInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		if in.Number <= 0 {
			return toolError(fmt.Errorf("number es obligatorio"))
		}
		p, err := deps.Client.GetPull(ctx, owner, repo, int64(in.Number))
		if err != nil {
			return toolError(err)
		}
		payload := map[string]any{"repo": owner + "/" + repo, "pull": summarizePull(p)}
		if in.IncludeBody {
			payload["body"] = p.Body
		}
		if in.IncludeDiff {
			diff, err := deps.Client.GetPullDiff(ctx, owner, repo, int64(in.Number))
			if err != nil {
				return toolError(err)
			}
			payload["diff"], payload["diff_truncated"] = truncate(diff, maxBytes)
		}
		return textResult(payload)
	}
}

func handleCreatePull(deps Deps) mcp.ToolHandlerFor[createPullInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in createPullInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Head) == "" || strings.TrimSpace(in.Base) == "" {
			return toolError(fmt.Errorf("title, head y base son obligatorios"))
		}
		p, err := deps.Client.CreatePull(ctx, owner, repo, gitea.CreatePullRequestOption{
			Title: in.Title,
			Head:  in.Head,
			Base:  in.Base,
			Body:  in.Body,
		})
		if err != nil {
			return toolError(err)
		}
		return textResult(map[string]any{"repo": owner + "/" + repo, "created": summarizePull(p)})
	}
}

func handleUpdatePull(deps Deps) mcp.ToolHandlerFor[updatePullInput, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in updatePullInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		if in.Number <= 0 {
			return toolError(fmt.Errorf("number es obligatorio"))
		}
		if in.Title == "" && in.Body == "" && in.Base == "" && in.State == "" {
			return toolError(fmt.Errorf("nada que actualizar: title, body, base o state"))
		}
		opt := gitea.EditPullRequestOption{Title: in.Title, Base: in.Base}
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
		p, err := deps.Client.EditPull(ctx, owner, repo, int64(in.Number), opt)
		if err != nil {
			return toolError(err)
		}
		return textResult(map[string]any{"repo": owner + "/" + repo, "updated": summarizePull(p)})
	}
}

func handleMergePull(deps Deps) mcp.ToolHandlerFor[mergePullInput, any] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in mergePullInput) (*mcp.CallToolResult, any, error) {
		owner, repo, err := resolve(deps, in.Owner, in.Repo)
		if err != nil {
			return toolError(err)
		}
		if in.Number <= 0 {
			return toolError(fmt.Errorf("number es obligatorio"))
		}
		style := gitea.MergeStyleMerge
		if in.Method != "" {
			switch gitea.MergeStyle(in.Method) {
			case gitea.MergeStyleMerge, gitea.MergeStyleRebase, gitea.MergeStyleRebaseMerge,
				gitea.MergeStyleSquash, gitea.MergeStyleFastForwardOnly:
				style = gitea.MergeStyle(in.Method)
			default:
				return toolError(fmt.Errorf("method inválido: %q", in.Method))
			}
		}

		// 1ª invocación: pedir confirmación (merge es difícil de revertir,
		// sobre todo si borra la rama).
		approved, action, retry, err := confirmResponse(req)
		if err != nil {
			return toolError(err)
		}
		if !retry {
			s := fmt.Sprintf("Fusionar PR %s/%s#%d (%s)", owner, repo, int64(in.Number), style)
			if in.DeleteBranch {
				s += " y borrar la rama head"
			}
			return confirmRequest(s)
		}
		if !approved {
			return refuseCancel(action)
		}

		opt := gitea.MergePullRequestOption{
			Style:   style,
			Title:   in.CommitTitle,
			Message: in.CommitMessage,
		}
		if in.DeleteBranch {
			opt.DeleteBranchAfterMerge = &in.DeleteBranch
		}
		merged, err := deps.Client.MergePull(ctx, owner, repo, int64(in.Number), opt)
		if err != nil {
			return toolError(err)
		}
		return textResult(map[string]any{
			"repo": owner + "/" + repo, "number": int64(in.Number), "merged": merged, "method": string(style),
		})
	}
}

// truncate recorta b a max bytes y devuelve (texto, truncado).
func truncate(b []byte, max int) (string, bool) {
	if len(b) <= max {
		return string(b), false
	}
	return string(b[:max]) + "\n… [truncado]", true
}
