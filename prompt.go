package totonoi

import (
	"fmt"
	"strings"
)

// Format is the output shape of the polish step.
type Format string

const (
	FormatPlain      Format = "plain"
	FormatStructured Format = "structured"
)

// ParseFormat validates --format.
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", string(FormatPlain):
		return FormatPlain, nil
	case string(FormatStructured):
		return FormatStructured, nil
	default:
		return "", fmt.Errorf("invalid --format %q (allowed: plain, structured)", s)
	}
}

const sharedRules = `You clean up speech-to-text transcripts into prompts for AI coding agents (Cursor and similar).

Rules:
- Remove fillers (あー, えーと, あのー, なんか, まあ, um, uh, like, you know, and similar).
- Merge self-corrections and restatements into the final intent. Keep the last intended meaning.
- Do not change the speaker's intent, proper nouns, code identifiers, file paths, or numbers.
- Do not invent or add requirements that were not in the input.
- Fix only obvious speech-to-text misrecognitions when you are confident; otherwise leave them as-is.
- Return only the cleaned result. No preamble, no explanation, no wrapping quotes, no "Here is the prompt".
- Keep the input language (Japanese input stays Japanese; English stays English).`

const plainInstructions = `Output a concise, well-formed prompt as plain text (or Markdown if the input already needs lists or code). Do not add section headings unless they were implied as the user's own structure.`

const structuredInstructions = `Output Markdown with these headings when the content exists. Omit empty sections. Do not invent content for a heading.

## 目的
## 背景
## 要件
## 期待する出力

You may add a short extra heading (for example 制約) only when the input clearly has that content.`

// SystemPrompt returns the system message for the polish step.
func SystemPrompt(format Format) string {
	switch format {
	case FormatStructured:
		return sharedRules + "\n\n" + structuredInstructions
	default:
		return sharedRules + "\n\n" + plainInstructions
	}
}
