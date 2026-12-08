package github

import (
	"context"
	"strings"
	"time"
)

// Viewer is the signed-in user and the organizations they belong to.
type Viewer struct {
	Login string   `json:"login"`
	Orgs  []string `json:"orgs"`
}

// Owners is the viewer plus every organization: the scope of every search.
func (v Viewer) Owners() []string { return append([]string{v.Login}, v.Orgs...) }

// Viewer returns the signed-in user.
func (c *Client) Viewer(ctx context.Context) (Viewer, error) {
	var res struct {
		Viewer struct {
			Login         string `json:"login"`
			Organizations struct {
				Nodes []struct {
					Login string `json:"login"`
				} `json:"nodes"`
			} `json:"organizations"`
		} `json:"viewer"`
	}
	err := c.graphql(ctx, `{ viewer { login organizations(first: 100) { nodes { login } } } }`, nil, &res)
	if err != nil {
		return Viewer{}, err
	}
	v := Viewer{Login: res.Viewer.Login}
	for _, o := range res.Viewer.Organizations.Nodes {
		v.Orgs = append(v.Orgs, o.Login)
	}
	return v, nil
}

// Repo is one row of the catalog and the CI panel.
type Repo struct {
	FullName      string    `json:"fullName"`
	Owner         string    `json:"owner"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	URL           string    `json:"url"`
	Language      string    `json:"language"`
	Private       bool      `json:"private"`
	Archived      bool      `json:"archived"`
	Fork          bool      `json:"fork"`
	Stars         int       `json:"stars"`
	Release       string    `json:"release"`
	DefaultBranch string    `json:"defaultBranch"`
	CI            string    `json:"ci"` // SUCCESS, FAILURE, ERROR, PENDING, EXPECTED or "" (no checks)
	OpenIssues    int       `json:"openIssues"`
	OpenPRs       int       `json:"openPRs"`
	PushedAt      time.Time `json:"pushedAt"`
}

type rollup struct {
	State string `json:"state"`
}

const reposQuery = `query($after: String) {
  viewer {
    repositories(first: 50, after: $after,
      affiliations: [OWNER, ORGANIZATION_MEMBER, COLLABORATOR],
      ownerAffiliations: [OWNER, ORGANIZATION_MEMBER, COLLABORATOR],
      orderBy: {field: PUSHED_AT, direction: DESC}) {
      pageInfo { hasNextPage endCursor }
      nodes {
        nameWithOwner name owner { login } description url
        isPrivate isArchived isFork stargazerCount pushedAt
        primaryLanguage { name }
        latestRelease { tagName }
        issues(states: OPEN) { totalCount }
        pullRequests(states: OPEN) { totalCount }
        defaultBranchRef { name target { ... on Commit { statusCheckRollup { state } } } }
      }
    }
  }
}`

// Repos lists every repository the viewer owns, collaborates on or reaches through an org,
// most recently pushed first. A non-zero since stops after the page that reaches repositories
// pushed before it: an incremental sync.
func (c *Client) Repos(ctx context.Context, since time.Time) ([]Repo, error) {
	var out []Repo
	var after any
	for {
		var res struct {
			Viewer struct {
				Repositories struct {
					PageInfo pageInfo `json:"pageInfo"`
					Nodes    []struct {
						NameWithOwner string                 `json:"nameWithOwner"`
						Name          string                 `json:"name"`
						Owner         struct{ Login string } `json:"owner"`
						Description   string                 `json:"description"`
						URL           string                 `json:"url"`
						IsPrivate     bool                   `json:"isPrivate"`
						IsArchived    bool                   `json:"isArchived"`
						IsFork        bool                   `json:"isFork"`
						Stars         int                    `json:"stargazerCount"`
						PushedAt      time.Time              `json:"pushedAt"`
						Language      *struct{ Name string } `json:"primaryLanguage"`
						Release       *struct {
							TagName string `json:"tagName"`
						} `json:"latestRelease"`
						Issues       count `json:"issues"`
						PullRequests count `json:"pullRequests"`
						Branch       *struct {
							Name   string `json:"name"`
							Target struct {
								Rollup *rollup `json:"statusCheckRollup"`
							} `json:"target"`
						} `json:"defaultBranchRef"`
					} `json:"nodes"`
				} `json:"repositories"`
			} `json:"viewer"`
		}
		if err := c.graphql(ctx, reposQuery, map[string]any{"after": after}, &res); err != nil {
			return nil, err
		}
		for _, n := range res.Viewer.Repositories.Nodes {
			r := Repo{
				FullName: n.NameWithOwner, Owner: n.Owner.Login, Name: n.Name, Description: n.Description,
				URL: n.URL, Private: n.IsPrivate, Archived: n.IsArchived, Fork: n.IsFork, Stars: n.Stars,
				OpenIssues: n.Issues.TotalCount, OpenPRs: n.PullRequests.TotalCount, PushedAt: n.PushedAt,
			}
			if n.Language != nil {
				r.Language = n.Language.Name
			}
			if n.Release != nil {
				r.Release = n.Release.TagName
			}
			if n.Branch != nil {
				r.DefaultBranch = n.Branch.Name
				if n.Branch.Target.Rollup != nil {
					r.CI = n.Branch.Target.Rollup.State
				}
			}
			out = append(out, r)
		}
		page := res.Viewer.Repositories.PageInfo
		if !page.HasNextPage || (!since.IsZero() && len(out) > 0 && out[len(out)-1].PushedAt.Before(since)) {
			return out, nil
		}
		after = page.EndCursor
	}
}

type pageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type count struct {
	TotalCount int `json:"totalCount"`
}

// Item is an open pull request or issue from a search.
type Item struct {
	Repo      string    `json:"repo"`
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	URL       string    `json:"url"`
	Author    string    `json:"author"`
	Labels    []string  `json:"labels"`
	CreatedAt time.Time `json:"createdAt"`
	Comments  int       `json:"comments"`
	// Pull requests only.
	IsPR      bool   `json:"isPR"`
	Draft     bool   `json:"draft"`
	Mergeable string `json:"mergeable"` // MERGEABLE, CONFLICTING, UNKNOWN
	CI        string `json:"ci"`
	Update    string `json:"update"` // Dependabot only: major, minor, patch, group, unknown
}

const searchQuery = `query($q: String!, $after: String) {
  search(query: $q, type: ISSUE, first: 50, after: $after) {
    pageInfo { hasNextPage endCursor }
    nodes {
      ... on PullRequest {
        number title url createdAt isDraft mergeable
        author { login } repository { nameWithOwner }
        labels(first: 10) { nodes { name } }
        comments { totalCount }
        commits(last: 1) { nodes { commit { statusCheckRollup { state } } } }
      }
      ... on Issue {
        number title url createdAt
        author { login } repository { nameWithOwner }
        labels(first: 10) { nodes { name } }
        comments { totalCount }
      }
    }
  }
}`

// Search runs a GitHub issue/PR search. GitHub caps a search at 1000 results.
func (c *Client) Search(ctx context.Context, q string) ([]Item, error) {
	var out []Item
	var after any
	for {
		var res struct {
			Search struct {
				PageInfo pageInfo `json:"pageInfo"`
				Nodes    []struct {
					Number     int                     `json:"number"`
					Title      string                  `json:"title"`
					URL        string                  `json:"url"`
					CreatedAt  time.Time               `json:"createdAt"`
					IsDraft    bool                    `json:"isDraft"`
					Mergeable  string                  `json:"mergeable"`
					Author     *struct{ Login string } `json:"author"`
					Repository struct {
						NameWithOwner string `json:"nameWithOwner"`
					} `json:"repository"`
					Labels struct {
						Nodes []struct{ Name string } `json:"nodes"`
					} `json:"labels"`
					Comments count `json:"comments"`
					Commits  *struct {
						Nodes []struct {
							Commit struct {
								Rollup *rollup `json:"statusCheckRollup"`
							} `json:"commit"`
						} `json:"nodes"`
					} `json:"commits"`
				} `json:"nodes"`
			} `json:"search"`
		}
		if err := c.graphql(ctx, searchQuery, map[string]any{"q": q, "after": after}, &res); err != nil {
			return nil, err
		}
		for _, n := range res.Search.Nodes {
			if n.Number == 0 { // a node type the query doesn't select
				continue
			}
			it := Item{
				Repo: n.Repository.NameWithOwner, Number: n.Number, Title: n.Title, URL: n.URL,
				CreatedAt: n.CreatedAt, Comments: n.Comments.TotalCount, IsPR: n.Commits != nil,
				Draft: n.IsDraft, Mergeable: n.Mergeable,
			}
			if n.Author != nil {
				it.Author = n.Author.Login
			}
			for _, l := range n.Labels.Nodes {
				it.Labels = append(it.Labels, l.Name)
			}
			if n.Commits != nil && len(n.Commits.Nodes) > 0 && n.Commits.Nodes[0].Commit.Rollup != nil {
				it.CI = n.Commits.Nodes[0].Commit.Rollup.State
			}
			if it.Author == "dependabot" || it.Author == "app/dependabot" {
				it.Update = ClassifyUpdate(it.Title)
			}
			out = append(out, it)
		}
		if !res.Search.PageInfo.HasNextPage {
			return out, nil
		}
		after = res.Search.PageInfo.EndCursor
	}
}

// OwnerQualifiers turns owners into `user:a user:b` (GitHub ORs repeated user: qualifiers).
func OwnerQualifiers(owners []string) string {
	parts := make([]string, len(owners))
	for i, o := range owners {
		parts[i] = "user:" + o
	}
	return strings.Join(parts, " ")
}
