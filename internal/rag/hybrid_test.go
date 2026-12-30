package rag

import (
	"strings"
	"testing"
)

func TestFilterBySimilarity(t *testing.T) {
	in := []hit{{ID: 1, Similarity: 0.5}, {ID: 2, Similarity: 0.2}, {ID: 3, Similarity: 0.35}}
	out := filterBySimilarity(in, 0.35)
	if len(out) != 2 || out[0].ID != 1 || out[1].ID != 3 {
		t.Fatalf("unexpected result: %+v", out)
	}
}

func TestFuseRRF(t *testing.T) {
	vec := []hit{{ID: 1, Similarity: 0.9}, {ID: 2, Similarity: 0.8}}
	kw := []hit{{ID: 3}, {ID: 2, Created: "2024-01-01"}}
	out := fuseRRF(10, vec, kw)
	if len(out) != 3 {
		t.Fatalf("want 3 unique hits, got %d", len(out))
	}
	// ID 2 appears in both lists and must rank first.
	if out[0].ID != 2 {
		t.Fatalf("want ID 2 first, got %d", out[0].ID)
	}
	if out[0].Similarity != 0.8 || out[0].Created != "2024-01-01" {
		t.Fatalf("merge lost data: %+v", out[0])
	}
	if got := fuseRRF(2, vec, kw); len(got) != 2 {
		t.Fatalf("limit not applied: %d", len(got))
	}
}

func TestSortByCreatedDesc(t *testing.T) {
	h := []hit{{ID: 1, Created: "2023-01-01"}, {ID: 2}, {ID: 3, Created: "2024-05-01"}}
	sortByCreatedDesc(h)
	if h[0].ID != 3 || h[1].ID != 1 || h[2].ID != 2 {
		t.Fatalf("unexpected order: %+v", h)
	}
}

func TestBuildSnippet(t *testing.T) {
	if got := buildSnippet("kurz", "x", 100); got != "kurz" {
		t.Fatalf("short content must be unchanged, got %q", got)
	}
	long := strings.Repeat("a", 500) + " Müller " + strings.Repeat("b", 500)
	got := buildSnippet(long, "müller", 200)
	if !strings.Contains(got, "Müller") {
		t.Fatalf("snippet must contain the match window: %q", got)
	}
	if n := len([]rune(got)); n > 210 {
		t.Fatalf("snippet too long: %d runes", n)
	}
	noMatch := buildSnippet(long, "zzzz", 200)
	if !strings.HasSuffix(noMatch, "…") || len([]rune(noMatch)) > 202 {
		t.Fatalf("unexpected no-match snippet: %q", noMatch)
	}
}

func TestHitsToResults(t *testing.T) {
	hits := []hit{
		{ID: 7, Title: "A", Created: "2024-02-01", Content: "kurzer Text", Similarity: 0.8},
		{ID: 9, Title: "B", Content: "nur Keyword"},
	}
	got := hitsToResults(hits, "text")
	if len(got) != 2 {
		t.Fatalf("want 2 results, got %d", len(got))
	}
	if got[0].DocID != 7 || got[0].Snippet != "kurzer Text" || got[0].Created != "2024-02-01" {
		t.Fatalf("unexpected first result: %+v", got[0])
	}
	if got[1].Score != 0 {
		t.Fatalf("keyword-only hit must have score 0, got %v", got[1].Score)
	}
	if out := hitsToResults(nil, "x"); out == nil || len(out) != 0 {
		t.Fatalf("empty input must give empty non-nil slice, got %#v", out)
	}
}
