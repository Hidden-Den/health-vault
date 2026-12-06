//go:build integration

package llm

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"health-vault/store"
)

func TestLiveMedGemma2EndToEnd(t *testing.T) {
	srv := NewServerManager("http://127.0.0.1:8080")
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()

	if err := srv.EnsureRunning(ctx); err != nil {
		t.Fatalf("EnsureRunning: %v", err)
	}
	defer srv.Shutdown()

	cl := NewClient(srv)

	// 1. Parse Russian lab text with E4B
	parsed, err := cl.ParseDocument(ctx, ModelE4B, "Анализ крови от 2026-11-18: Гемоглобин 112 г/л (норма 120-150), Ферритин 9 нг/мл (норма 15-150), ТТГ 5.8 мЕд/л (норма 0.4-4.0).", nil)
	if err != nil {
		t.Fatalf("ParseDocument: %v", err)
	}
	if len(parsed.Biomarkers) < 3 {
		t.Fatalf("expected >=3 biomarkers, got %d (%+v)", len(parsed.Biomarkers), parsed)
	}
	t.Logf("Parsed title=%q biomarkers=%d summary=%q", parsed.Title, len(parsed.Biomarkers), parsed.SummaryRU)

	// 2. Transcribe sample audio with E4B (server or llama-mtmd-cli fallback)
	wavPath, _ := filepath.Abs("../../samples/dictation.wav")
	vn, err := cl.TranscribeVoiceNote(ctx, wavPath)
	if err != nil {
		t.Fatalf("TranscribeVoiceNote: %v", err)
	}
	if vn.Transcript == "" {
		t.Fatalf("empty voice transcript")
	}
	t.Logf("Voice transcript=%q summary=%q", vn.Transcript, vn.SummaryRU)

	// 3. Grounded Chat with 26B-A4B
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.LoadDemoData(); err != nil {
		t.Fatal(err)
	}
	vCtx, _ := st.BuildVaultContext()
	reply, err := cl.ChatWithVault(ctx, Model26B, false, nil, vCtx, "Как изменился ферритин и что сейчас выше нормы?")
	if err != nil {
		t.Fatalf("ChatWithVault: %v", err)
	}
	if reply.Content == "" {
		t.Fatalf("empty chat reply")
	}
	t.Logf("26B Chat reply=%q", reply.Content)
}
