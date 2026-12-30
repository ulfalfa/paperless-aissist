package rag

import (
	"strings"
	"testing"

	"github.com/ulf/paperless-aissist/internal/types"
)

func TestBuildRewriteMessages(t *testing.T) {
	var hist []types.ConversationMessage
	for i := 0; i < 10; i++ {
		hist = append(hist, types.ConversationMessage{Role: "user", Content: strings.Repeat("x", 600)})
	}
	msgs := buildRewriteMessages(hist, "und davor?", "Rechnung 2023")
	if len(msgs) != 2 || msgs[0].Role != "system" {
		t.Fatalf("unexpected messages: %+v", msgs)
	}
	body := msgs[1].Content
	if got := strings.Count(body, "user: "); got != rewriteHistoryMessages {
		t.Fatalf("want %d history lines, got %d", rewriteHistoryMessages, got)
	}
	if !strings.Contains(body, "Latest user question: und davor?") || !strings.Contains(body, "Draft search query: Rechnung 2023") {
		t.Fatalf("question/draft missing: %q", body)
	}
	if strings.Contains(body, strings.Repeat("x", 501)) {
		t.Fatal("history message not truncated")
	}
}

func TestCleanRewrittenQuery(t *testing.T) {
	cases := map[string]string{
		"  \"Stromrechnung 2022\"\n": "Stromrechnung 2022",
		"Query A\nExplanation":        "Query A",
		"   ":                         "",
		"„Versicherung Police“":       "Versicherung Police",
	}
	for in, want := range cases {
		if got := cleanRewrittenQuery(in); got != want {
			t.Errorf("cleanRewrittenQuery(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRewriteQueryWithoutHistory(t *testing.T) {
	got, err := rewriteQuery(nil, "m", nil, "frage", "draft")
	if err != nil || got != "draft" {
		t.Fatalf("got %q, %v", got, err)
	}
}
