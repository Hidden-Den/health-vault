package ingest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareTextDocument(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "sample.txt")
	if err := os.WriteFile(src, []byte("Гемоглобин 120 г/л"), 0o644); err != nil {
		t.Fatal(err)
	}

	prep, err := PrepareDocument(dir, src)
	if err != nil {
		t.Fatalf("PrepareDocument: %v", err)
	}
	if prep.ExtractedTxt != "Гемоглобин 120 г/л" {
		t.Fatalf("unexpected text: %q", prep.ExtractedTxt)
	}
	if _, err := os.Stat(prep.StoredPath); err != nil {
		t.Fatalf("stored file missing: %v", err)
	}
}

func TestBuildDocumentPreviewAndExtensions(t *testing.T) {
	if !IsAudioExt(".M4A") || IsAudioExt(".pdf") {
		t.Fatalf("unexpected IsAudioExt result")
	}
	if !IsDocumentExt(".PDF") || IsDocumentExt(".wav") {
		t.Fatalf("unexpected IsDocumentExt result")
	}

	dir := t.TempDir()
	src := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(src, []byte("Ферритин 42 нг/мл"), 0o644); err != nil {
		t.Fatal(err)
	}
	prep, err := PrepareDocument(dir, src)
	if err != nil {
		t.Fatal(err)
	}

	prev, err := BuildDocumentPreview(dir, prep.StoredPath, "")
	if err != nil {
		t.Fatalf("BuildDocumentPreview stored text: %v", err)
	}
	if prev.Kind != "text" || !prev.Exists || prev.Text != "Ферритин 42 нг/мл" {
		t.Fatalf("unexpected stored text preview: %+v", prev)
	}

	// Path outside <dataDir>/files must be rejected and fall back to rawText
	outside := filepath.Join(t.TempDir(), "secret.txt")
	_ = os.WriteFile(outside, []byte("secret"), 0o644)
	fallback, err := BuildDocumentPreview(dir, outside, "Текст из буфера")
	if err != nil {
		t.Fatalf("BuildDocumentPreview fallback: %v", err)
	}
	if fallback.Exists || fallback.Kind != "text" || fallback.Text != "Текст из буфера" {
		t.Fatalf("expected rawText fallback without Exists=true, got %+v", fallback)
	}
}
