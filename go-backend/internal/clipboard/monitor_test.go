package clipboard

import (
	"clippy-backend/internal/db"
	"path/filepath"
	"testing"
)

func TestBestClipboardTextPrefersCleanPlainText(t *testing.T) {
	text := bestClipboardText([]clipboardTextCandidate{
		{Text: "AI ����", Source: "pbpaste"},
		{Text: "AI icon", Source: "public.utf8-plain-text"},
	})

	if text != "AI icon" {
		t.Fatalf("expected clean UTF-8 plain text, got %q", text)
	}
}

func TestBestClipboardTextRejectsReplacementCharacterNoise(t *testing.T) {
	text := bestClipboardText([]clipboardTextCandidate{
		{Text: "����������icon��Ö��", Source: "pbpaste"},
	})

	if text != "" {
		t.Fatalf("expected replacement-character noise to be rejected, got %q", text)
	}
}

func TestBestClipboardTextPreservesOriginalWhitespace(t *testing.T) {
	original := "  func example() {\n\treturn 1\n  }\n\n"
	if got := bestClipboardText([]clipboardTextCandidate{{Text: original, Source: "pbpaste"}}); got != original {
		t.Fatalf("clipboard whitespace changed: got %q, want %q", got, original)
	}
}

func TestSaveTextDoesNotAcknowledgeFailedWrite(t *testing.T) {
	store, err := db.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	store.Close()
	monitor := New(store, t.TempDir())
	if err := monitor.saveText("keep for retry"); err == nil {
		t.Fatal("expected persistence failure")
	}
	if monitor.lastTextHash != "" {
		t.Fatal("failed write must remain eligible for retry")
	}
}
