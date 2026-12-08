package main

import (
	"context"
	"errors"
	"os"
	"sync"

	"github.com/jeffersongoncalves/fleet/internal/auth"
	"github.com/jeffersongoncalves/fleet/internal/github"
)

// githubClientID is the client ID of Fleet's GitHub OAuth App (device flow enabled).
// It is public by design: the device flow uses no client secret. FLEET_GITHUB_CLIENT_ID
// overrides it, for forks that register their own app.
var githubClientID = "Ov23li8F8YbHufnENoAH"

func clientID() string {
	if id := os.Getenv("FLEET_GITHUB_CLIENT_ID"); id != "" {
		return id
	}
	return githubClientID
}

// Fleet is the service the UI calls. Every method talks to GitHub directly; the UI
// keeps the lists, so there is no cache to go stale here.
type Fleet struct {
	mu     sync.Mutex
	client *github.Client
	viewer github.Viewer
	device auth.DeviceCode
}

// Session tells the UI whether someone is signed in.
type Session struct {
	LoggedIn         bool     `json:"loggedIn"`
	Login            string   `json:"login"`
	Owners           []string `json:"owners"`
	ClientConfigured bool     `json:"clientConfigured"`
}

var errLoggedOut = errors.New("not signed in")

// Session restores a saved token (FLEET_GITHUB_TOKEN wins, for development) and checks it.
func (f *Fleet) Session(ctx context.Context) (Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := Session{ClientConfigured: clientID() != ""}
	if f.client == nil {
		token := os.Getenv("FLEET_GITHUB_TOKEN")
		if token == "" {
			var err error
			if token, err = auth.Load(); err != nil {
				return s, err
			}
		}
		if token == "" {
			return s, nil
		}
		if err := f.use(ctx, token); err != nil {
			return s, err
		}
	}
	s.LoggedIn, s.Login, s.Owners = true, f.viewer.Login, f.viewer.Owners()
	return s, nil
}

func (f *Fleet) use(ctx context.Context, token string) error {
	client := github.New(token)
	viewer, err := client.Viewer(ctx)
	if err != nil {
		return err
	}
	f.client, f.viewer = client, viewer
	return nil
}

// StartLogin begins the device flow; the UI shows the code and opens the URL.
func (f *Fleet) StartLogin(ctx context.Context) (auth.DeviceCode, error) {
	dc, err := auth.Start(ctx, clientID())
	if err != nil {
		return auth.DeviceCode{}, err
	}
	f.mu.Lock()
	f.device = dc
	f.mu.Unlock()
	return dc, nil
}

// FinishLogin waits for the user to authorize in the browser, then saves the token.
func (f *Fleet) FinishLogin(ctx context.Context) (Session, error) {
	f.mu.Lock()
	dc := f.device
	f.mu.Unlock()
	token, err := auth.Poll(ctx, clientID(), dc)
	if err != nil {
		return Session{}, err
	}
	if err := auth.Save(token); err != nil {
		return Session{}, err
	}
	f.mu.Lock()
	err = f.use(ctx, token)
	f.mu.Unlock()
	if err != nil {
		return Session{}, err
	}
	return f.Session(ctx)
}

// Logout forgets the token.
func (f *Fleet) Logout() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.client, f.viewer = nil, github.Viewer{}
	return auth.Forget()
}

func (f *Fleet) gh() (*github.Client, github.Viewer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.client == nil {
		return nil, github.Viewer{}, errLoggedOut
	}
	return f.client, f.viewer, nil
}

// Repos lists every repository the user can reach, with CI state of the default branch.
func (f *Fleet) Repos(ctx context.Context) ([]github.Repo, error) {
	c, _, err := f.gh()
	if err != nil {
		return nil, err
	}
	return c.Repos(ctx)
}

// DependabotPRs lists open Dependabot pull requests across every owner.
func (f *Fleet) DependabotPRs(ctx context.Context) ([]github.Item, error) {
	return f.search(ctx, "is:pr is:open archived:false author:app/dependabot")
}

// PullRequests lists open pull requests that aren't Dependabot's.
func (f *Fleet) PullRequests(ctx context.Context) ([]github.Item, error) {
	return f.search(ctx, "is:pr is:open archived:false -author:app/dependabot")
}

// Issues lists open issues.
func (f *Fleet) Issues(ctx context.Context) ([]github.Item, error) {
	return f.search(ctx, "is:issue is:open archived:false")
}

func (f *Fleet) search(ctx context.Context, q string) ([]github.Item, error) {
	c, v, err := f.gh()
	if err != nil {
		return nil, err
	}
	return c.Search(ctx, q+" "+github.OwnerQualifiers(v.Owners()))
}

// Merge squash-merges a pull request if, right now, it is green and conflict-free.
func (f *Fleet) Merge(ctx context.Context, repo string, number int) error {
	c, _, err := f.gh()
	if err != nil {
		return err
	}
	return c.SafeMerge(ctx, repo, number)
}

// Comment posts a comment, e.g. "@dependabot rebase".
func (f *Fleet) Comment(ctx context.Context, repo string, number int, body string) error {
	c, _, err := f.gh()
	if err != nil {
		return err
	}
	return c.Comment(ctx, repo, number, body)
}

// Close closes an issue or pull request.
func (f *Fleet) Close(ctx context.Context, repo string, number int) error {
	c, _, err := f.gh()
	if err != nil {
		return err
	}
	return c.Close(ctx, repo, number)
}
