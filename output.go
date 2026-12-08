package totonoi

import (
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// ClipboardFunc copies text to the system clipboard. Tests replace it.
type ClipboardFunc func(text string) error

// CopyToClipboardPBCopy pipes text to pbcopy (macOS).
func CopyToClipboardPBCopy(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pbcopy: %w", err)
	}
	return nil
}

// WriteOutput prints the polished text to stdout (and nothing else).
// When clipboard is non-nil, it is also given the same text.
func WriteOutput(stdout io.Writer, text string, clipboard ClipboardFunc) error {
	if _, err := fmt.Fprintln(stdout, text); err != nil {
		return err
	}
	if clipboard == nil {
		return nil
	}
	return clipboard(text)
}
