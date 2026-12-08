package totonoi

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestWriteOutputStdoutOnly(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteOutput(&buf, "整形結果", nil); err != nil {
		t.Fatal(err)
	}
	if got := buf.String(); got != "整形結果\n" {
		t.Fatalf("got %q", got)
	}
}

func TestWriteOutputClipboard(t *testing.T) {
	var buf bytes.Buffer
	var copied string
	clip := func(text string) error {
		copied = text
		return nil
	}
	if err := WriteOutput(&buf, "hello", clip); err != nil {
		t.Fatal(err)
	}
	if copied != "hello" {
		t.Fatalf("clipboard = %q", copied)
	}
	if buf.String() != "hello\n" {
		t.Fatalf("stdout = %q", buf.String())
	}
}

func TestWriteOutputClipboardError(t *testing.T) {
	clip := func(string) error { return errors.New("pbcopy missing") }
	err := WriteOutput(ioWriter{}, "x", clip)
	if err == nil || !strings.Contains(err.Error(), "pbcopy missing") {
		t.Fatalf("got %v", err)
	}
}

type ioWriter struct{}

func (ioWriter) Write(p []byte) (int, error) { return len(p), nil }
