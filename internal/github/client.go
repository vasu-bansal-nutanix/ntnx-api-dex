package github

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v57/github"
	"golang.org/x/oauth2"
)

var sourceExtensions = []string{".go", ".java", ".py", ".js", ".ts", ".jsx", ".tsx"}

type Client struct {
	client *github.Client
	ctx    context.Context
}

func NewClient(token string) *Client {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	return &Client{
		client: client,
		ctx:    ctx,
	}
}

// ListOpenPullRequests returns open pull requests for the given repo.
func (c *Client) ListOpenPullRequests(owner, repo string) ([]*github.PullRequest, error) {
	opts := &github.PullRequestListOptions{State: "open", ListOptions: github.ListOptions{PerPage: 50}}
	prs, _, err := c.client.PullRequests.List(c.ctx, owner, repo, opts)
	if err != nil {
		return nil, err
	}
	return prs, nil
}

// GetPR returns a single pull request by number.
func (c *Client) GetPR(owner, repo string, prNumber int) (*github.PullRequest, error) {
	pr, _, err := c.client.PullRequests.Get(c.ctx, owner, repo, prNumber)
	if err != nil {
		return nil, err
	}
	return pr, nil
}

func (c *Client) GetPRDiff(owner, repo string, prNumber int) (string, error) {
	_, _, err := c.client.PullRequests.Get(c.ctx, owner, repo, prNumber)
	if err != nil {
		return "", fmt.Errorf("failed to get PR: %w", err)
	}

	// Get diff
	diff, _, err := c.client.PullRequests.GetRaw(c.ctx, owner, repo, prNumber, github.RawOptions{
		Type: github.Diff,
	})
	if err != nil {
		return "", fmt.Errorf("failed to get PR diff: %w", err)
	}

	return diff, nil
}

func (c *Client) GetPRFiles(owner, repo string, prNumber int) ([]*github.CommitFile, error) {
	files, _, err := c.client.PullRequests.ListFiles(c.ctx, owner, repo, prNumber, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list PR files: %w", err)
	}

	return files, nil
}

// GetRepository returns the GitHub repository metadata (including default branch).
func (c *Client) GetRepository(owner, repo string) (*github.Repository, error) {
	r, _, err := c.client.Repositories.Get(c.ctx, owner, repo)
	return r, err
}

// GetDefaultBranchSourcePaths returns file paths under the default branch that look like
// API source files (.go, .java, .py, .js, .ts, .jsx, .tsx), up to maxFiles.
// It also returns the default branch ref name (e.g. "main") so callers can fetch file content.
func (c *Client) GetDefaultBranchSourcePaths(owner, repo string, maxFiles int) (paths []string, defaultBranch string, err error) {
	r, err := c.GetRepository(owner, repo)
	if err != nil || r == nil || r.DefaultBranch == nil {
		return nil, "", fmt.Errorf("get repo: %w", err)
	}
	defaultBranch = *r.DefaultBranch
	ref, _, err := c.client.Git.GetRef(c.ctx, owner, repo, "refs/heads/"+defaultBranch)
	if err != nil || ref == nil || ref.Object == nil || ref.Object.SHA == nil {
		return nil, "", fmt.Errorf("get ref: %w", err)
	}
	tree, _, err := c.client.Git.GetTree(c.ctx, owner, repo, *ref.Object.SHA, true)
	if err != nil || tree == nil {
		return nil, "", fmt.Errorf("get tree: %w", err)
	}
	for _, e := range tree.Entries {
		if e.Path == nil {
			continue
		}
		p := *e.Path
		for _, ext := range sourceExtensions {
			if strings.HasSuffix(p, ext) {
				paths = append(paths, p)
				if len(paths) >= maxFiles {
					return paths, defaultBranch, nil
				}
				break
			}
		}
	}
	return paths, defaultBranch, nil
}

func (c *Client) GetFileContent(owner, repo, path, ref string) (string, error) {
	file, _, _, err := c.client.Repositories.GetContents(c.ctx, owner, repo, path, &github.RepositoryContentGetOptions{
		Ref: ref,
	})
	if err != nil {
		return "", fmt.Errorf("failed to get file content: %w", err)
	}

	content, err := file.GetContent()
	if err != nil {
		return "", fmt.Errorf("failed to decode file content: %w", err)
	}

	return content, nil
}

func (c *Client) CreatePR(owner, repo, title, body, head, base string) (*github.PullRequest, error) {
	newPR := &github.NewPullRequest{
		Title: github.String(title),
		Head:  github.String(head),
		Base:  github.String(base),
		Body:  github.String(body),
	}

	pr, _, err := c.client.PullRequests.Create(c.ctx, owner, repo, newPR)
	if err != nil {
		return nil, fmt.Errorf("failed to create PR: %w", err)
	}

	return pr, nil
}

func (c *Client) CreateBranch(owner, repo, branch, sha string) error {
	ref := fmt.Sprintf("refs/heads/%s", branch)
	newRef := &github.Reference{
		Ref: github.String(ref),
		Object: &github.GitObject{
			SHA: github.String(sha),
		},
	}

	_, _, err := c.client.Git.CreateRef(c.ctx, owner, repo, newRef)
	if err != nil {
		return fmt.Errorf("failed to create branch: %w", err)
	}

	return nil
}

func (c *Client) CreateOrUpdateFile(owner, repo, path, message, content, branch string) error {
	// Get file SHA if it exists
	var sha *string
	file, _, _, err := c.client.Repositories.GetContents(c.ctx, owner, repo, path, &github.RepositoryContentGetOptions{
		Ref: branch,
	})
	if err == nil && file != nil {
		sha = file.SHA
	}

	opts := &github.RepositoryContentFileOptions{
		Message: github.String(message),
		Content: []byte(content),
		Branch:  github.String(branch),
	}

	if sha != nil {
		opts.SHA = sha
	}

	_, _, err = c.client.Repositories.CreateFile(c.ctx, owner, repo, path, opts)
	if err != nil {
		return fmt.Errorf("failed to create/update file: %w", err)
	}

	return nil
}
