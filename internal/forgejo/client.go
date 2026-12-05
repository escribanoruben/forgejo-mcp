// Package forgejo envuelve gitea.dev/sdk con la firma que usan las tools:
// solo (ctx) → resultado simplificado, sin *Response.
package forgejo

import (
	"context"
	"net/http"
	"time"

	gitea "gitea.dev/sdk"
)

type Client struct {
	c *gitea.Client
}

// Open crea el cliente contra host con token (PAT).
func Open(host, token string, timeout time.Duration) (*Client, error) {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	c, err := gitea.NewClient(host,
		gitea.SetToken(token),
		gitea.SetHTTPClient(&http.Client{Timeout: timeout}),
	)
	if err != nil {
		return nil, err
	}
	return &Client{c: c}, nil
}

// Me devuelve el usuario autenticado (para `-check`).
func (c *Client) Me(ctx context.Context) (*gitea.User, error) {
	u, _, err := c.c.GetMyUserInfo(ctx)
	return u, err
}

func (c *Client) GetRepo(ctx context.Context, owner, repo string) (*gitea.Repository, error) {
	r, _, err := c.c.GetRepo(ctx, owner, repo)
	return r, err
}

func (c *Client) ListBranches(ctx context.Context, owner, repo string, limit int) ([]*gitea.Branch, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	bs, _, err := c.c.ListRepoBranches(ctx, owner, repo, gitea.ListRepoBranchesOptions{
		ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
	})
	return bs, err
}

func (c *Client) GetFile(ctx context.Context, owner, repo, ref, path string) (*gitea.ContentsResponse, error) {
	res, _, err := c.c.GetContents(ctx, owner, repo, ref, path)
	return res, err
}

func (c *Client) ListLabels(ctx context.Context, owner, repo string, limit int) ([]*gitea.Label, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	ls, _, err := c.c.ListRepoLabels(ctx, owner, repo, gitea.ListLabelsOptions{
		ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
	})
	return ls, err
}

func (c *Client) ListIssues(ctx context.Context, owner, repo string, opt gitea.ListIssueOption) ([]*gitea.Issue, error) {
	is, _, err := c.c.ListRepoIssues(ctx, owner, repo, opt)
	return is, err
}

func (c *Client) GetIssue(ctx context.Context, owner, repo string, number int64) (*gitea.Issue, error) {
	i, _, err := c.c.GetIssue(ctx, owner, repo, number)
	return i, err
}

func (c *Client) CreateIssue(ctx context.Context, owner, repo string, opt gitea.CreateIssueOption) (*gitea.Issue, error) {
	i, _, err := c.c.CreateIssue(ctx, owner, repo, opt)
	return i, err
}

func (c *Client) EditIssue(ctx context.Context, owner, repo string, number int64, opt gitea.EditIssueOption) (*gitea.Issue, error) {
	i, _, err := c.c.EditIssue(ctx, owner, repo, number, opt)
	return i, err
}

func (c *Client) ListIssueComments(ctx context.Context, owner, repo string, number int64, limit int) ([]*gitea.Comment, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	cs, _, err := c.c.ListIssueComments(ctx, owner, repo, number, gitea.ListIssueCommentOptions{
		ListOptions: gitea.ListOptions{Page: 1, PageSize: limit},
	})
	return cs, err
}

func (c *Client) CreateIssueComment(ctx context.Context, owner, repo string, number int64, body string) (*gitea.Comment, error) {
	cm, _, err := c.c.CreateIssueComment(ctx, owner, repo, number, gitea.CreateIssueCommentOption{Body: body})
	return cm, err
}

func (c *Client) ListPulls(ctx context.Context, owner, repo string, opt gitea.ListPullRequestsOptions) ([]*gitea.PullRequest, error) {
	ps, _, err := c.c.ListRepoPullRequests(ctx, owner, repo, opt)
	return ps, err
}

func (c *Client) GetPull(ctx context.Context, owner, repo string, number int64) (*gitea.PullRequest, error) {
	p, _, err := c.c.GetPullRequest(ctx, owner, repo, number)
	return p, err
}

func (c *Client) CreatePull(ctx context.Context, owner, repo string, opt gitea.CreatePullRequestOption) (*gitea.PullRequest, error) {
	p, _, err := c.c.CreatePullRequest(ctx, owner, repo, opt)
	return p, err
}

func (c *Client) EditPull(ctx context.Context, owner, repo string, number int64, opt gitea.EditPullRequestOption) (*gitea.PullRequest, error) {
	p, _, err := c.c.EditPullRequest(ctx, owner, repo, number, opt)
	return p, err
}

func (c *Client) MergePull(ctx context.Context, owner, repo string, number int64, opt gitea.MergePullRequestOption) (bool, error) {
	ok, _, err := c.c.MergePullRequest(ctx, owner, repo, number, opt)
	return ok, err
}

func (c *Client) GetPullDiff(ctx context.Context, owner, repo string, number int64) ([]byte, error) {
	b, _, err := c.c.GetPullRequestDiff(ctx, owner, repo, number, gitea.PullRequestDiffOptions{})
	return b, err
}
