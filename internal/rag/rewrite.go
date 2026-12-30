package rag

import (
	"fmt"
	"strings"

	"github.com/ulf/paperless-aissist/internal/openai"
	"github.com/ulf/paperless-aissist/internal/types"
)

const (
	// rewriteHistoryMessages is how many trailing history messages the rewriter sees.
	rewriteHistoryMessages = 6
	// rewriteMessageRunes truncates each history message to keep the call cheap.
	rewriteMessageRunes = 500
)

const rewriteSystemPrompt = "You rewrite search queries for a document archive. " +
	"Given a conversation, the latest user question and a draft search query, output ONE standalone search query " +
	"that resolves pronouns and references (\"und im Jahr davor?\", \"die andere Rechnung\") using the conversation. " +
	"Keep names, document types, years and amounts. Use the language of the user. " +
	"Output only the query text, no quotes, no explanation."

// buildRewriteMessages builds the LLM input for query rewriting. Pure function.
func buildRewriteMessages(history []types.ConversationMessage, question, draftQuery string) []openai.ChatMessage {
	if len(history) > rewriteHistoryMessages {
		history = history[len(history)-rewriteHistoryMessages:]
	}
	var sb strings.Builder
	sb.WriteString("Conversation:\n")
	for _, h := range history {
		sb.WriteString(fmt.Sprintf("%s: %s\n", h.Role, truncateRunes(h.Content, rewriteMessageRunes)))
	}
	sb.WriteString("\nLatest user question: " + question)
	sb.WriteString("\nDraft search query: " + draftQuery)
	return []openai.ChatMessage{
		{Role: "system", Content: rewriteSystemPrompt},
		{Role: "user", Content: sb.String()},
	}
}

// cleanRewrittenQuery reduces the LLM output to a single-line query.
// Returns "" if nothing usable is left.
func cleanRewrittenQuery(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(strings.Trim(s, "\"'`“”„"))
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// rewriteQuery turns draftQuery into a standalone query using the conversation.
// Without history there is nothing to resolve, so draftQuery is returned as is.
// On LLM failure or empty output it returns draftQuery together with the error,
// so callers can log and continue.
func rewriteQuery(oc *openai.Client, model string, history []types.ConversationMessage, question, draftQuery string) (string, error) {
	if len(history) == 0 {
		return draftQuery, nil
	}
	msg, _, err := oc.Chat(model, buildRewriteMessages(history, question, draftQuery), nil, nil)
	if err != nil {
		return draftQuery, fmt.Errorf("rewrite query: %w", err)
	}
	q := cleanRewrittenQuery(msg.Content)
	if q == "" {
		return draftQuery, fmt.Errorf("rewrite query: empty LLM output")
	}
	return q, nil
}
