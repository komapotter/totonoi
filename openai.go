package totonoi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"unicode"
)

// DefaultOpenAIReasoningEffort is the Chat Completions default for totonoi
// (speech cleanup). gpt-6-luna accepts temperature only when
// reasoning_effort is "none". Issue #1 asks for a low effort; "low"
// is the default. See https://developers.openai.com/api/docs/models/gpt-6-luna
const DefaultOpenAIReasoningEffort = "low"

// DefaultOpenAIURL is the Chat Completions endpoint.
const DefaultOpenAIURL = "https://api.openai.com/v1/chat/completions"

type OpenAIRequest struct {
	Model               string          `json:"model"`
	Messages            []OpenAIMessage `json:"messages"`
	MaxCompletionTokens int             `json:"max_completion_tokens"`
	ReasoningEffort     string          `json:"reasoning_effort,omitempty"`
	Temperature         *float64        `json:"temperature,omitempty"`
}

type OpenAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIResponse struct {
	Choices []struct {
		Index        int           `json:"index"`
		Message      OpenAIMessage `json:"message"`
		LogProbs     interface{}   `json:"logprobs"`
		FinishReason string        `json:"finish_reason"`
	} `json:"choices"`
}

// HTTPClient is used for OpenAI requests. Tests replace it.
var HTTPClient = http.DefaultClient

// NormalizeOpenAIReasoningEffort lowercases and validates OPENAI_REASONING_EFFORT.
func NormalizeOpenAIReasoningEffort(s string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(s))
	if v == "" {
		v = DefaultOpenAIReasoningEffort
	}
	switch v {
	case "none", "low", "medium", "high", "xhigh", "max":
		return v, nil
	default:
		return "", fmt.Errorf("invalid OPENAI_REASONING_EFFORT %q (allowed: none, low, medium, high, xhigh, max)", s)
	}
}

// isReasoningModel reports whether model needs Chat Completions reasoning_effort
// (gpt-6*, gpt-5*, and o-series such as o1 / o3 / o4-mini).
func isReasoningModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	if strings.HasPrefix(m, "gpt-6") || strings.HasPrefix(m, "gpt-5") {
		return true
	}
	if len(m) >= 2 && m[0] == 'o' && unicode.IsDigit(rune(m[1])) {
		return true
	}
	return false
}

func buildOpenAIRequest(model, system, question, reasoningEffort string, temperature float64, maxTokens int) OpenAIRequest {
	messages := make([]OpenAIMessage, 0, 2)
	if strings.TrimSpace(system) != "" {
		messages = append(messages, OpenAIMessage{Role: "system", Content: system})
	}
	messages = append(messages, OpenAIMessage{Role: "user", Content: question})

	req := OpenAIRequest{
		Messages:            messages,
		Model:               model,
		MaxCompletionTokens: maxTokens,
	}
	if isReasoningModel(model) {
		req.ReasoningEffort = reasoningEffort
	}
	if !isReasoningModel(model) || reasoningEffort == "none" {
		t := temperature
		req.Temperature = &t
	}
	return req
}

// AskOpenAI sends a Chat Completions request. verbose logs the raw body to stderr.
func AskOpenAI(openAIURL, openAIKey, openAIModel, reasoningEffort string, openAITemperature float64, openAIMaxTokens int, system, question string, verbose bool) (string, error) {
	data := buildOpenAIRequest(openAIModel, system, question, reasoningEffort, openAITemperature, openAIMaxTokens)
	payloadBytes, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", openAIURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+openAIKey)

	client := HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("received non-OK HTTP status from OpenAI: %s, response body: %s", resp.Status, string(respBody))
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Raw response from OpenAI: %s\n", string(respBody))
	}

	var apiResp OpenAIResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return "", err
	}

	if len(apiResp.Choices) > 0 && apiResp.Choices[0].Message.Role == "assistant" {
		return strings.TrimSpace(apiResp.Choices[0].Message.Content), nil
	}

	return "", fmt.Errorf("no response from OpenAI")
}
