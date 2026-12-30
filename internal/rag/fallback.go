package rag

import (
	"fmt"

	"github.com/ulf/paperless-aissist/internal/openai"
)

const finalAnswerPrompt = "Tool call limit reached. Answer the user's question now using only the information " +
	"gathered so far. Do not call any tools. If the information is insufficient, say so and state what is missing."

// finalAnswer asks the model for an answer without offering tools. It is used
// when the tool-call loop ends without one.
func finalAnswer(oc *openai.Client, model string, messages []openai.ChatMessage) (string, *openai.ChatRoundPerf, error) {
	msgs := append(append([]openai.ChatMessage{}, messages...), openai.ChatMessage{Role: "user", Content: finalAnswerPrompt})
	msg, rp, err := oc.Chat(model, msgs, nil, nil)
	if err != nil {
		return "", nil, fmt.Errorf("final answer: %w", err)
	}
	if msg.Content == "" {
		return "", rp, fmt.Errorf("final answer: empty LLM output")
	}
	return msg.Content, rp, nil
}
