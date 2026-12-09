package totonoi

import "strings"

// Completer is the polish-step LLM. Tests mock it; production uses AskOpenAI.
type Completer func(system, user string) (string, error)

// Polish sends input through the formatter (OpenAI Chat Completions today).
func Polish(complete Completer, in Input, format Format) (string, error) {
	text, err := in.TextForPolish()
	if err != nil {
		return "", err
	}
	if complete == nil {
		return "", ErrEmptyInput
	}
	out, err := complete(SystemPrompt(format), text)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// OpenAICompleter binds AskOpenAI to Completer.
func OpenAICompleter(openAIURL, apiKey, model, reasoningEffort string, temperature float64, maxTokens int, verbose bool) Completer {
	return func(system, user string) (string, error) {
		return AskOpenAI(openAIURL, apiKey, model, reasoningEffort, temperature, maxTokens, system, user, verbose)
	}
}
