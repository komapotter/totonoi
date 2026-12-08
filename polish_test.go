package totonoi

import (
	"errors"
	"strings"
	"testing"
)

func TestPolishUsesSystemPromptAndInput(t *testing.T) {
	var gotSystem, gotUser string
	complete := func(system, user string) (string, error) {
		gotSystem, gotUser = system, user
		return "  サインアップ画面のバグを直してください  \n", nil
	}
	out, err := Polish(complete, Input{Text: "えーと、ログイン…あ、違う、サインアップ画面のバグ"}, FormatPlain)
	if err != nil {
		t.Fatal(err)
	}
	if out != "サインアップ画面のバグを直してください" {
		t.Fatalf("out = %q", out)
	}
	if gotUser != "えーと、ログイン…あ、違う、サインアップ画面のバグ" {
		t.Fatalf("user = %q", gotUser)
	}
	if !strings.Contains(gotSystem, "fillers") && !strings.Contains(gotSystem, "フィラー") {
		t.Fatalf("system prompt unexpected:\n%s", gotSystem)
	}
}

func TestPolishStructuredPrompt(t *testing.T) {
	complete := func(system, user string) (string, error) {
		if !strings.Contains(system, "目的") {
			t.Fatalf("structured system missing 目的:\n%s", system)
		}
		return "## 目的\nテスト", nil
	}
	out, err := Polish(complete, Input{Text: "テストして"}, FormatStructured)
	if err != nil {
		t.Fatal(err)
	}
	if out != "## 目的\nテスト" {
		t.Fatalf("out = %q", out)
	}
}

func TestPolishEmptyInput(t *testing.T) {
	_, err := Polish(func(string, string) (string, error) { return "nope", nil }, Input{Text: "  "}, FormatPlain)
	if !errors.Is(err, ErrEmptyInput) {
		t.Fatalf("got %v", err)
	}
}

func TestPolishCompleterError(t *testing.T) {
	_, err := Polish(func(string, string) (string, error) { return "", errors.New("boom") }, Input{Text: "hi"}, FormatPlain)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("got %v", err)
	}
}
