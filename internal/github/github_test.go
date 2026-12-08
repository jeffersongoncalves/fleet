package github

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClassifyUpdate(t *testing.T) {
	cases := map[string]string{
		"Bump minijinja from 2.24.0 to 3.1.0 in the cargo-deps group": "major",
		"Bump quick-xml from 0.41.0 to 0.42.0":                        "major",
		"Bump samael from 0.0.21 to 0.0.22":                           "major",
		"Bump sha2 from 0.10.9 to 0.11.1 in the cargo-deps group":     "major",
		"Bump laravel/framework from 12.1.0 to 12.4.2":                "minor",
		"Bump axios from 1.14.0 to 1.14.1":                            "patch",
		"Bump actions/checkout from v4 to v5":                         "major",
		"Bump base64 from 0.22.1 to 0.22.3.":                          "patch",
		"Bump the cargo-deps group with 3 updates":                    "group",
		"Update CHANGELOG":                                            "unknown",
	}
	for title, want := range cases {
		if got := ClassifyUpdate(title); got != want {
			t.Errorf("%q: got %s, want %s", title, got, want)
		}
	}
}

// fake serves GraphQL with gql and records every REST call.
func fake(t *testing.T, gql string) (*Client, *[]string) {
	t.Helper()
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("missing token on %s", r.URL.Path)
		}
		if r.URL.Path == "/graphql" {
			_, _ = io.WriteString(w, gql)
			return
		}
		calls = append(calls, r.Method+" "+r.URL.Path+" "+string(body))
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	c := New("tok")
	c.API = srv.URL
	return c, &calls
}

func pr(state, mergeable, ci string, draft bool) string {
	rollup := "null"
	if ci != "" {
		rollup = `{"state":"` + ci + `"}`
	}
	b, _ := json.Marshal(draft)
	return `{"data":{"repository":{"pullRequest":{"state":"` + state + `","isDraft":` + string(b) +
		`,"mergeable":"` + mergeable + `","headRefOid":"abc123","commits":{"nodes":[{"commit":{"statusCheckRollup":` + rollup + `}}]}}}}}`
}

func TestSafeMergeMergesOnlyGreenConflictFree(t *testing.T) {
	c, calls := fake(t, pr("OPEN", "MERGEABLE", "SUCCESS", false))
	if err := c.SafeMerge(context.Background(), "o/r", 7); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 || !strings.HasPrefix((*calls)[0], "PUT /repos/o/r/pulls/7/merge") ||
		!strings.Contains((*calls)[0], `"sha":"abc123"`) || !strings.Contains((*calls)[0], `"merge_method":"squash"`) {
		t.Fatalf("unexpected calls: %v", *calls)
	}

	refused := []string{
		pr("OPEN", "MERGEABLE", "FAILURE", false),
		pr("OPEN", "MERGEABLE", "PENDING", false),
		pr("OPEN", "MERGEABLE", "", false), // no checks at all
		pr("OPEN", "CONFLICTING", "SUCCESS", false),
		pr("OPEN", "UNKNOWN", "SUCCESS", false),
		pr("OPEN", "MERGEABLE", "SUCCESS", true),
		pr("MERGED", "MERGEABLE", "SUCCESS", false),
	}
	for _, gql := range refused {
		c, calls := fake(t, gql)
		if err := c.SafeMerge(context.Background(), "o/r", 7); !errors.Is(err, ErrNotSafe) {
			t.Errorf("want ErrNotSafe for %s, got %v", gql, err)
		}
		if len(*calls) != 0 {
			t.Errorf("merged anyway: %v", *calls)
		}
	}
}

func TestSearchParsesPullRequestsAndIssues(t *testing.T) {
	c, _ := fake(t, `{"data":{"search":{"pageInfo":{"hasNextPage":false},"nodes":[
	  {"number":2,"title":"Bump sha2 from 0.10.9 to 0.11.1","url":"u","isDraft":false,"mergeable":"MERGEABLE",
	   "author":{"login":"dependabot"},"repository":{"nameWithOwner":"o/r"},"labels":{"nodes":[{"name":"deps"}]},
	   "comments":{"totalCount":1},"commits":{"nodes":[{"commit":{"statusCheckRollup":{"state":"SUCCESS"}}}]}},
	  {"number":5,"title":"Bug","url":"u2","author":null,"repository":{"nameWithOwner":"o/r"},
	   "labels":{"nodes":[]},"comments":{"totalCount":3}},
	  {}
	]}}}`)
	items, err := c.Search(context.Background(), "q")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items", len(items))
	}
	p, i := items[0], items[1]
	if !p.IsPR || p.CI != "SUCCESS" || p.Update != "major" || p.Author != "dependabot" || p.Labels[0] != "deps" {
		t.Errorf("bad PR: %+v", p)
	}
	if i.IsPR || i.Comments != 3 || i.Author != "" || i.Update != "" {
		t.Errorf("bad issue: %+v", i)
	}
}

func TestGraphQLErrorsFail(t *testing.T) {
	c, _ := fake(t, `{"data":null,"errors":[{"message":"rate limited"}]}`)
	if _, err := c.Viewer(context.Background()); err == nil || !strings.Contains(err.Error(), "rate limited") {
		t.Fatalf("want graphql error, got %v", err)
	}
}

func TestInvalidRepoRejected(t *testing.T) {
	c := New("tok")
	for _, repo := range []string{"", "noslash", "/x", "x/"} {
		if err := c.Close(context.Background(), repo, 1); err == nil {
			t.Errorf("%q accepted", repo)
		}
	}
}
