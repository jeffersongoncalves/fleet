package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// ErrNotSafe is returned when a pull request isn't green and conflict-free.
var ErrNotSafe = errors.New("not safe to merge")

// SafeMerge squash-merges a pull request, but only after re-reading it from GitHub:
// open, not a draft, no conflicts and every check passed. The UI state may be stale,
// so the decision is made here, right before the merge.
func (c *Client) SafeMerge(ctx context.Context, repo string, number int) error {
	owner, name, err := splitRepo(repo)
	if err != nil {
		return err
	}
	var res struct {
		Repository struct {
			PullRequest struct {
				State     string `json:"state"`
				IsDraft   bool   `json:"isDraft"`
				Mergeable string `json:"mergeable"`
				HeadOid   string `json:"headRefOid"`
				Commits   struct {
					Nodes []struct {
						Commit struct {
							Rollup *rollup `json:"statusCheckRollup"`
						} `json:"commit"`
					} `json:"nodes"`
				} `json:"commits"`
			} `json:"pullRequest"`
		} `json:"repository"`
	}
	err = c.graphql(ctx, `query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    pullRequest(number: $number) {
      state isDraft mergeable headRefOid
      commits(last: 1) { nodes { commit { statusCheckRollup { state } } } }
    }
  }
}`, map[string]any{"owner": owner, "name": name, "number": number}, &res)
	if err != nil {
		return err
	}
	pr := res.Repository.PullRequest
	ci := ""
	if n := pr.Commits.Nodes; len(n) > 0 && n[0].Commit.Rollup != nil {
		ci = n[0].Commit.Rollup.State
	}
	switch {
	case pr.State != "OPEN":
		return fmt.Errorf("%s#%d is %s: %w", repo, number, pr.State, ErrNotSafe)
	case pr.IsDraft:
		return fmt.Errorf("%s#%d is a draft: %w", repo, number, ErrNotSafe)
	case pr.Mergeable != "MERGEABLE":
		return fmt.Errorf("%s#%d mergeable=%s: %w", repo, number, pr.Mergeable, ErrNotSafe)
	case ci != "SUCCESS":
		return fmt.Errorf("%s#%d checks=%q: %w", repo, number, ci, ErrNotSafe)
	}
	// sha pins the merge to the commit whose checks we just read.
	return c.do(ctx, http.MethodPut, fmt.Sprintf("/repos/%s/pulls/%d/merge", repo, number),
		map[string]any{"merge_method": "squash", "sha": pr.HeadOid}, nil)
}

// Comment posts a comment on an issue or pull request (e.g. "@dependabot rebase").
func (c *Client) Comment(ctx context.Context, repo string, number int, body string) error {
	if _, _, err := splitRepo(repo); err != nil {
		return err
	}
	return c.do(ctx, http.MethodPost, fmt.Sprintf("/repos/%s/issues/%d/comments", repo, number),
		map[string]any{"body": body}, nil)
}

// Close closes an issue or pull request.
func (c *Client) Close(ctx context.Context, repo string, number int) error {
	if _, _, err := splitRepo(repo); err != nil {
		return err
	}
	return c.do(ctx, http.MethodPatch, fmt.Sprintf("/repos/%s/issues/%d", repo, number),
		map[string]any{"state": "closed"}, nil)
}
