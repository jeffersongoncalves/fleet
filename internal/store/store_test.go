package store

import (
	"testing"
	"time"
)

type item struct {
	Name string `json:"name"`
}

func TestSaveLoadMergeDelete(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	var got []item
	if sync, err := s.Load("me", "repos", &got); err != nil || len(got) != 0 || !sync.At.IsZero() {
		t.Fatalf("empty load: %v %v %v", got, sync, err)
	}

	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	row := func(name string, at time.Time) Row { return Row{Key: name, Sort: at, Data: item{name}} }
	if err := s.Save("me", "repos", []Row{row("a", t0), row("b", t0.Add(time.Hour))}, true); err != nil {
		t.Fatal(err)
	}
	full, _ := s.Load("me", "repos", &got)
	if len(got) != 2 || got[0].Name != "b" || full.FullAt.IsZero() {
		t.Fatalf("full save: %v %v", got, full)
	}

	// incremental: merges, keeps the last full sync time
	if err := s.Save("me", "repos", []Row{row("c", t0.Add(2*time.Hour)), row("a", t0.Add(3*time.Hour))}, false); err != nil {
		t.Fatal(err)
	}
	got = nil
	sync, _ := s.Load("me", "repos", &got)
	if names(got) != "acb" || !sync.FullAt.Equal(full.FullAt) || sync.At.Before(full.At) {
		t.Fatalf("merge: %v %v", names(got), sync)
	}

	// other accounts don't see it; delete drops one row
	var other []item
	if s.Load("you", "repos", &other); len(other) != 0 {
		t.Fatalf("leak: %v", other)
	}
	if err := s.Delete("me", "c"); err != nil {
		t.Fatal(err)
	}
	got = nil
	if s.Load("me", "repos", &got); names(got) != "ab" {
		t.Fatalf("delete: %v", names(got))
	}

	// full save drops rows no longer on GitHub
	if err := s.Save("me", "repos", []Row{row("b", t0)}, true); err != nil {
		t.Fatal(err)
	}
	got = nil
	if s.Load("me", "repos", &got); names(got) != "b" {
		t.Fatalf("replace: %v", names(got))
	}
}

func names(items []item) string {
	s := ""
	for _, i := range items {
		s += i.Name
	}
	return s
}
