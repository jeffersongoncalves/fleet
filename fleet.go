package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/jeffersongoncalves/fleet/internal/auth"
	"github.com/jeffersongoncalves/fleet/internal/github"
	"github.com/jeffersongoncalves/fleet/internal/store"
	"github.com/jeffersongoncalves/fleet/internal/update"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// version.txt holds "dev"; the release workflow writes the tag into it before building.
//
//go:embed version.txt
var versionFile string

var version = strings.TrimSpace(versionFile)

// fullSyncEvery bounds how stale an incremental repository sync can leave stars, counts
// and CI of repositories nobody pushed to, and how long a deleted repository lingers.
const fullSyncEvery = 6 * time.Hour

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

// Fleet is the service the UI calls. Lists are synced from GitHub into a local SQLite
// store, so the UI shows the last sync at once (Cached) and refreshes in the background.
type Fleet struct {
	mu     sync.Mutex
	client *github.Client
	viewer github.Viewer
	device auth.DeviceCode
	store  *store.Store
}

// ServiceStartup opens the local store; if the cache folder is unusable Fleet still works,
// with a store that lasts until it quits.
func (f *Fleet) ServiceStartup(context.Context, application.ServiceOptions) error {
	path, err := store.DefaultPath()
	if err == nil {
		f.store, err = store.Open(path)
	}
	if err != nil {
		log.Printf("local store unavailable, keeping lists in memory: %v", err)
		f.store, err = store.Open(":memory:")
	}
	return err
}

// ServiceShutdown closes the local store.
func (f *Fleet) ServiceShutdown() error { return f.store.Close() }

// Snapshot is a list as last synced: Repos for "repos", Items for the other kinds.
// SyncedAt is null when the list was never synced.
type Snapshot struct {
	Repos    []github.Repo `json:"repos"`
	Items    []github.Item `json:"items"`
	SyncedAt *time.Time    `json:"syncedAt"`
}

// Cached returns a list from the local store, without calling GitHub.
func (f *Fleet) Cached(kind string) (Snapshot, error) {
	_, v, err := f.gh()
	if err != nil {
		return Snapshot{}, err
	}
	var snap Snapshot
	var out any = &snap.Items
	if kind == "repos" {
		out = &snap.Repos
	}
	sync, err := f.store.Load(v.Login, kind, out)
	if !sync.At.IsZero() {
		snap.SyncedAt = &sync.At
	}
	return snap, err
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

// Repos syncs every repository the user can reach, with CI state of the default branch,
// and returns the stored list. Only repositories pushed since the last sync are fetched,
// except every fullSyncEvery, when the whole list is fetched again.
func (f *Fleet) Repos(ctx context.Context) ([]github.Repo, error) {
	c, v, err := f.gh()
	if err != nil {
		return nil, err
	}
	var repos []github.Repo
	last, err := f.store.Load(v.Login, "repos", &repos)
	if err != nil {
		return nil, err
	}
	full := time.Since(last.FullAt) > fullSyncEvery
	var since time.Time
	if !full {
		since = last.At.Add(-time.Hour) // margin for clock skew and slow pushes
	}
	fetched, err := c.Repos(ctx, since)
	if err != nil {
		return nil, err
	}
	rows := make([]store.Row, len(fetched))
	for i, r := range fetched {
		rows[i] = store.Row{Key: r.FullName, Sort: r.PushedAt, Data: r}
	}
	if err := f.store.Save(v.Login, "repos", rows, full); err != nil {
		return nil, err
	}
	repos = nil
	_, err = f.store.Load(v.Login, "repos", &repos)
	return repos, err
}

// DependabotPRs syncs open Dependabot pull requests across every owner.
func (f *Fleet) DependabotPRs(ctx context.Context) ([]github.Item, error) {
	return f.search(ctx, "deps", "is:pr is:open archived:false author:app/dependabot")
}

// PullRequests syncs open pull requests that aren't Dependabot's.
func (f *Fleet) PullRequests(ctx context.Context) ([]github.Item, error) {
	return f.search(ctx, "prs", "is:pr is:open archived:false -author:app/dependabot")
}

// Issues syncs open issues.
func (f *Fleet) Issues(ctx context.Context) ([]github.Item, error) {
	return f.search(ctx, "issues", "is:issue is:open archived:false")
}

// search lists are small (GitHub caps a search at 1000), so each sync replaces the list.
func (f *Fleet) search(ctx context.Context, kind, q string) ([]github.Item, error) {
	c, v, err := f.gh()
	if err != nil {
		return nil, err
	}
	items, err := c.Search(ctx, q+" "+github.OwnerQualifiers(v.Owners()))
	if err != nil {
		return nil, err
	}
	rows := make([]store.Row, len(items))
	for i, it := range items {
		rows[i] = store.Row{Key: itemKey(it.Repo, it.Number), Sort: it.CreatedAt, Data: it}
	}
	return items, f.store.Save(v.Login, kind, rows, true)
}

func itemKey(repo string, number int) string { return fmt.Sprintf("%s#%d", repo, number) }

// forget drops a merged or closed pull request or issue from the stored lists.
func (f *Fleet) forget(login, repo string, number int) {
	if err := f.store.Delete(login, itemKey(repo, number)); err != nil {
		log.Printf("forget %s#%d: %v", repo, number, err)
	}
}

// Version is the running version ("dev" for local builds).
func (f *Fleet) Version() string { return version }

// CheckUpdate looks for a newer release on GitHub.
func (f *Fleet) CheckUpdate(ctx context.Context) (update.Info, error) {
	return update.Check(ctx, version)
}

// ApplyUpdate installs the latest release over the running binary and restarts Fleet.
func (f *Fleet) ApplyUpdate(ctx context.Context) error {
	exe, err := update.Apply(ctx)
	if err != nil {
		return err
	}
	if err := exec.Command(exe).Start(); err != nil {
		return fmt.Errorf("updated; restart Fleet to use the new version (%w)", err)
	}
	application.Get().Quit()
	return nil
}

// Merge squash-merges a pull request if, right now, it is green and conflict-free.
func (f *Fleet) Merge(ctx context.Context, repo string, number int) error {
	c, v, err := f.gh()
	if err != nil {
		return err
	}
	if err := c.SafeMerge(ctx, repo, number); err != nil {
		return err
	}
	f.forget(v.Login, repo, number)
	return nil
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
	c, v, err := f.gh()
	if err != nil {
		return err
	}
	if err := c.Close(ctx, repo, number); err != nil {
		return err
	}
	f.forget(v.Login, repo, number)
	return nil
}
