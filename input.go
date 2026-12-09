package totonoi

import (
	"fmt"
	"io"
	"strings"
)

// Input is the unit of work for the pipeline:
//
//	input → (optional transcription) → polish → output
//
// Text is used today. AudioPath is reserved so a later release can accept
// a voice file and run OpenAI's transcription API before polishing.
// Transcription is out of scope for the first release.
type Input struct {
	Text      string
	AudioPath string
}

// ErrEmptyInput is returned when there is no text to polish.
var ErrEmptyInput = fmt.Errorf("empty input: provide text as arguments or via stdin")

// ErrAudioNotImplemented is returned when AudioPath is set.
var ErrAudioNotImplemented = fmt.Errorf("audio file input is not implemented yet")

// TextForPolish returns the text that should be sent to the polish step.
func (in Input) TextForPolish() (string, error) {
	if strings.TrimSpace(in.AudioPath) != "" {
		return "", ErrAudioNotImplemented
	}
	text := strings.TrimSpace(in.Text)
	if text == "" {
		return "", ErrEmptyInput
	}
	return text, nil
}

// ReadInput prefers non-flag arguments, otherwise stdin.
// stdinIsTerminal should be true when stdin is a TTY so we do not block
// waiting for the user to type when they forgot to pass text.
func ReadInput(args []string, stdin io.Reader, stdinIsTerminal bool) (Input, error) {
	if len(args) > 0 {
		in := Input{Text: strings.Join(args, " ")}
		if _, err := in.TextForPolish(); err != nil {
			return Input{}, err
		}
		return in, nil
	}
	if stdin == nil || stdinIsTerminal {
		return Input{}, ErrEmptyInput
	}
	b, err := io.ReadAll(stdin)
	if err != nil {
		return Input{}, fmt.Errorf("reading stdin: %w", err)
	}
	in := Input{Text: string(b)}
	if _, err := in.TextForPolish(); err != nil {
		return Input{}, err
	}
	return in, nil
}
