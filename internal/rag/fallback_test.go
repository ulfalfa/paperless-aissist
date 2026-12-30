package rag

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ulf/paperless-aissist/internal/openai"
)

func chatServer(t *testing.T, content string, captured *map[string]any) *openai.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if captured != nil {
			_ = json.NewDecoder(r.Body).Decode(captured)
		}
		resp := map[string]any{"choices": []map[string]any{{"message": map[string]any{"role": "assistant", "content": content}}}}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)
	return openai.New(srv.URL, "m", "k")
}

func TestFinalAnswerSendsNoToolsAndAppendsPrompt(t *testing.T) {
	var req map[string]any
	oc := chatServer(t, "Antwort", &req)
	history := []openai.ChatMessage{{Role: "user", Content: "frage"}}

	got, _, err := finalAnswer(oc, "m", history)
	if err != nil || got != "Antwort" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, ok := req["tools"]; ok {
		t.Fatal("request must not offer tools")
	}
	msgs := req["messages"].([]any)
	last := msgs[len(msgs)-1].(map[string]any)["content"].(string)
	if len(msgs) != 2 || !strings.Contains(last, "Do not call any tools") {
		t.Fatalf("unexpected messages: %v", msgs)
	}
	if len(history) != 1 {
		t.Fatal("input slice must not be mutated")
	}
}

func TestFinalAnswerEmptyOutputIsError(t *testing.T) {
	oc := chatServer(t, "", nil)
	if _, _, err := finalAnswer(oc, "m", nil); err == nil {
		t.Fatal("want error on empty output")
	}
}
