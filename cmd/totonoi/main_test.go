package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/briandowns/spinner"
	"github.com/kelseyhightower/envconfig"

	totonoi "github.com/komapotter/totonoi"
	"github.com/komapotter/totonoi/internal/auth"
)

func TestPrintHelpDocumentsFlagsAndAuth(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf)
	out := buf.String()
	for _, needle := range []string{
		"--format", "plain", "structured",
		"--clipboard", "-c",
		"totonoi version",
		"auth register", "auth remove", "auth status",
		"OPENAI_API_KEY", "gpt-6-luna", "OPENAI_REASONING_EFFORT",
		"totonoi auth register",
	} {
		if !strings.Contains(out, needle) {
			t.Fatalf("help missing %q:\n%s", needle, out)
		}
	}
}

func TestOpenAIModelDefaultIsGPT6Luna(t *testing.T) {
	for _, key := range []string{"OPENAI_MODEL", "OPENAI_REASONING_EFFORT", "OPENAI_TEMPERATURE", "OPENAI_MAX_TOKENS"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}

	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		t.Fatalf("envconfig.Process: %v", err)
	}
	if err := validateOpenAIConfig(&cfg); err != nil {
		t.Fatalf("validateOpenAIConfig: %v", err)
	}
	if cfg.OpenAIModel != "gpt-6-luna" {
		t.Fatalf("OPENAI_MODEL default = %q, want gpt-6-luna", cfg.OpenAIModel)
	}
	if cfg.OpenAIReasoningEffort != "low" {
		t.Fatalf("OPENAI_REASONING_EFFORT default = %q, want low", cfg.OpenAIReasoningEffort)
	}
	if cfg.OpenAITemperature != 0.1 {
		t.Fatalf("OPENAI_TEMPERATURE default = %v, want 0.1", cfg.OpenAITemperature)
	}
	if cfg.OpenAIMaxTokens != 2048 {
		t.Fatalf("OPENAI_MAX_TOKENS default = %d, want 2048", cfg.OpenAIMaxTokens)
	}
}

func TestInvalidOpenAIReasoningEffort(t *testing.T) {
	t.Setenv("OPENAI_REASONING_EFFORT", "minimal")
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		t.Fatalf("envconfig.Process: %v", err)
	}
	err := validateOpenAIConfig(&cfg)
	if err == nil {
		t.Fatal("expected invalid OPENAI_REASONING_EFFORT to error")
	}
	if !strings.Contains(err.Error(), "OPENAI_REASONING_EFFORT") {
		t.Fatalf("error = %v, want mention of OPENAI_REASONING_EFFORT", err)
	}
}

func TestRegisterAppFlags(t *testing.T) {
	parse := func(args ...string) options {
		fs := flag.NewFlagSet("totonoi", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		var opt options
		registerAppFlags(fs, &opt)
		if err := fs.Parse(args); err != nil {
			t.Fatalf("Parse(%q) error: %v", args, err)
		}
		return opt
	}

	opt := parse("--format", "structured", "-c")
	if opt.format != "structured" || !opt.clipboard {
		t.Fatalf("got %+v", opt)
	}
	opt = parse("--clipboard")
	if !opt.clipboard {
		t.Fatal("--clipboard should set clipboard")
	}
	opt = parse("--model", "gpt-4o")
	if opt.model != "gpt-4o" {
		t.Fatalf("model = %q", opt.model)
	}
}

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"version"}, strings.NewReader(""), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(stdout.String()) == "" {
		t.Fatal("version output empty")
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunEmptyInput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run(nil, strings.NewReader("  \n"), &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "empty input") {
		t.Fatalf("got %v", err)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout should stay empty, got %q", stdout.String())
	}
}

func TestRunInvalidFormat(t *testing.T) {
	err := run([]string{"--format", "json", "hello"}, strings.NewReader(""), io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "--format") {
		t.Fatalf("got %v", err)
	}
}

func TestRunHelp(t *testing.T) {
	var stderr bytes.Buffer
	if err := run([]string{"-h"}, strings.NewReader(""), io.Discard, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Fatalf("help:\n%s", stderr.String())
	}
}

func TestRunPolishesViaHTTPTestAndClipboard(t *testing.T) {
	origStore := credentialStore
	origURL := openAIURL
	origClip := copyToClipboard
	t.Cleanup(func() {
		credentialStore = origStore
		openAIURL = origURL
		copyToClipboard = origClip
	})

	store := auth.NewMemoryStore()
	if err := store.Set(auth.ProviderOpenAI, "test-key"); err != nil {
		t.Fatal(err)
	}
	credentialStore = store
	t.Setenv("OPENAI_API_KEY", "")

	var sawFormat string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req totonoi.OpenAIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			http.Error(w, "bad json", 400)
			return
		}
		if len(req.Messages) < 2 {
			t.Errorf("expected system+user, got %#v", req.Messages)
		} else if strings.Contains(req.Messages[0].Content, "目的") {
			sawFormat = "structured"
		} else {
			sawFormat = "plain"
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"index":0,"message":{"role":"assistant","content":"サインアップ画面のバグを直してください"},"finish_reason":"stop"}]}`))
	}))
	defer server.Close()
	openAIURL = server.URL

	var copied string
	copyToClipboard = func(text string) error {
		copied = text
		return nil
	}

	var stdout, stderr bytes.Buffer
	err := run(
		[]string{"--format", "structured", "-c", "えーと、ログイン画面…あ、違う、サインアップ画面のバグ"},
		strings.NewReader(""),
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatal(err)
	}
	if sawFormat != "structured" {
		t.Fatalf("saw format %q", sawFormat)
	}
	got := strings.TrimSpace(stdout.String())
	if got != "サインアップ画面のバグを直してください" {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if copied != got {
		t.Fatalf("clipboard = %q", copied)
	}
}

func TestRunStdinPath(t *testing.T) {
	origStore := credentialStore
	origURL := openAIURL
	t.Cleanup(func() {
		credentialStore = origStore
		openAIURL = origURL
	})
	store := auth.NewMemoryStore()
	if err := store.Set(auth.ProviderOpenAI, "k"); err != nil {
		t.Fatal(err)
	}
	credentialStore = store
	t.Setenv("OPENAI_API_KEY", "")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"choices":[{"index":0,"message":{"role":"assistant","content":"テストです"},"finish_reason":"stop"}]}`))
	}))
	defer server.Close()
	openAIURL = server.URL

	var stdout bytes.Buffer
	err := run(nil, strings.NewReader("えーと、あのー、テストです"), &stdout, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(stdout.String()) != "テストです" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunMissingKey(t *testing.T) {
	orig := credentialStore
	t.Cleanup(func() { credentialStore = orig })
	credentialStore = auth.NewMemoryStore()
	t.Setenv("OPENAI_API_KEY", "")

	err := run([]string{"hello"}, strings.NewReader(""), io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "totonoi auth register") {
		t.Fatalf("got %v", err)
	}
}

func TestIsVersionCommand(t *testing.T) {
	if !isVersionCommand([]string{"version"}) {
		t.Fatal("expected version")
	}
	if isVersionCommand([]string{"--format", "plain"}) {
		t.Fatal("flags are not version")
	}
}

func TestSpinnerUsesBriandownsCharSet11(t *testing.T) {
	want := []string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"}
	if !equalSlices(spinner.CharSets[11], want) {
		t.Fatalf("spinner.CharSets[11] = %q, want %q", spinner.CharSets[11], want)
	}
	sp := newSpinner(io.Discard, true)
	if sp.inner.Delay != ghSpinnerInterval {
		t.Fatalf("Delay = %v, want %v", sp.inner.Delay, ghSpinnerInterval)
	}
	if !sp.inner.HideCursor {
		t.Fatal("HideCursor = false, want true")
	}
}

func TestSpinnerFixedWidthFrames(t *testing.T) {
	for i, frame := range spinner.CharSets[11] {
		if n := utf8.RuneCountInString(frame); n != 1 {
			t.Fatalf("CharSets[11][%d] = %q has width %d, want 1", i, frame, n)
		}
	}
}

func TestSpinnerLayoutIsFrameThenLabel(t *testing.T) {
	sp := newSpinner(io.Discard, true)
	if sp.inner.Prefix != "" {
		t.Fatalf("Prefix = %q, want empty so the braille glyph comes first", sp.inner.Prefix)
	}
	if sp.inner.Suffix != " "+spinnerLabel {
		t.Fatalf("Suffix = %q, want %q", sp.inner.Suffix, " "+spinnerLabel)
	}
}

func TestSpinnerStopIdempotent(t *testing.T) {
	sp := newSpinner(io.Discard, true)
	sp.start()
	time.Sleep(15 * time.Millisecond)
	sp.stop()
	sp.stop()

	idle := newSpinner(io.Discard, true)
	idle.stop()
}

func TestSpinnerNoAnimationWhenDisabled(t *testing.T) {
	var buf bytes.Buffer
	sp := newSpinner(&buf, false)
	sp.start()
	time.Sleep(20 * time.Millisecond)
	sp.stop()
	if buf.Len() != 0 {
		t.Fatalf("disabled spinner wrote %q", buf.String())
	}
}

func TestIsCharDevicePipe(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()
	if isCharDevice(w) || isCharDevice(r) {
		t.Fatal("pipe should not be treated as a TTY")
	}
}

func equalSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}
