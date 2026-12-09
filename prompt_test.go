package totonoi

import (
	"strings"
	"testing"
)

func TestParseFormat(t *testing.T) {
	got, err := ParseFormat("")
	if err != nil || got != FormatPlain {
		t.Fatalf("empty = %q %v, want plain", got, err)
	}
	got, err = ParseFormat("PLAIN")
	if err != nil || got != FormatPlain {
		t.Fatalf("PLAIN = %q %v", got, err)
	}
	got, err = ParseFormat("structured")
	if err != nil || got != FormatStructured {
		t.Fatalf("structured = %q %v", got, err)
	}
	if _, err := ParseFormat("json"); err == nil {
		t.Fatal("expected error for json")
	}
}

func TestSystemPromptContainsRules(t *testing.T) {
	plain := SystemPrompt(FormatPlain)
	for _, needle := range []string{"フィラー", "言い直し", "固有名詞", "前置き", "言語"} {
		if !strings.Contains(plain, needle) && !strings.Contains(plain, "fillers") && !strings.Contains(plain, "language") {
			t.Fatalf("plain prompt missing %q:\n%s", needle, plain)
		}
	}
	if !strings.Contains(plain, "あー") || !strings.Contains(plain, "えーと") {
		t.Fatalf("plain prompt should mention Japanese fillers:\n%s", plain)
	}
	structured := SystemPrompt(FormatStructured)
	for _, h := range []string{"目的", "背景", "要件", "期待する出力"} {
		if !strings.Contains(structured, h) {
			t.Fatalf("structured prompt missing heading %q:\n%s", h, structured)
		}
	}
}
