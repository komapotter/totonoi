package totonoi

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestReadInputFromArgs(t *testing.T) {
	in, err := ReadInput([]string{"えーと、", "テストです"}, strings.NewReader("ignored"), false)
	if err != nil {
		t.Fatal(err)
	}
	text, err := in.TextForPolish()
	if err != nil {
		t.Fatal(err)
	}
	if text != "えーと、 テストです" {
		t.Fatalf("got %q", text)
	}
}

func TestReadInputFromStdin(t *testing.T) {
	in, err := ReadInput(nil, strings.NewReader("  えーと、あのー、テストです\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	text, err := in.TextForPolish()
	if err != nil {
		t.Fatal(err)
	}
	if text != "えーと、あのー、テストです" {
		t.Fatalf("got %q", text)
	}
}

func TestReadInputEmptyStdin(t *testing.T) {
	_, err := ReadInput(nil, strings.NewReader("   \n"), false)
	if !errors.Is(err, ErrEmptyInput) {
		t.Fatalf("got %v", err)
	}
}

func TestReadInputEmptyArgs(t *testing.T) {
	_, err := ReadInput([]string{"  ", "\n"}, strings.NewReader(""), false)
	if !errors.Is(err, ErrEmptyInput) {
		t.Fatalf("got %v", err)
	}
}

func TestReadInputTerminalWithoutArgs(t *testing.T) {
	_, err := ReadInput(nil, strings.NewReader("would block"), true)
	if !errors.Is(err, ErrEmptyInput) {
		t.Fatalf("got %v", err)
	}
}

func TestReadInputNilStdin(t *testing.T) {
	_, err := ReadInput(nil, nil, false)
	if !errors.Is(err, ErrEmptyInput) {
		t.Fatalf("got %v", err)
	}
}

func TestReadInputStdinError(t *testing.T) {
	_, err := ReadInput(nil, errReader{}, false)
	if err == nil || !strings.Contains(err.Error(), "reading stdin") {
		t.Fatalf("got %v", err)
	}
}

func TestAudioPathNotImplemented(t *testing.T) {
	in := Input{AudioPath: "clip.m4a"}
	if _, err := in.TextForPolish(); !errors.Is(err, ErrAudioNotImplemented) {
		t.Fatalf("got %v", err)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, io.ErrClosedPipe }
