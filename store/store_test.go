package store

import (
	"testing"
)

func TestStoreCRUDAndTrends(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	if err := st.LoadDemoData(); err != nil {
		t.Fatalf("load demo: %v", err)
	}

	overview, err := st.GetOverview()
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if overview.DocumentCount != 3 {
		t.Fatalf("expected 3 docs, got %d", overview.DocumentCount)
	}
	if overview.AbnormalCount != 1 {
		t.Fatalf("expected 1 latest abnormal (cholesterol), got %d", overview.AbnormalCount)
	}

	trend, err := st.GetBiomarkerTrend("ferritin")
	if err != nil {
		t.Fatalf("trend: %v", err)
	}
	if len(trend) != 3 || trend[0].Value != 7 || trend[2].Value != 34 {
		t.Fatalf("unexpected ferritin trend: %+v", trend)
	}

	// Test inline update
	updated, err := st.UpsertBiomarker(Biomarker{
		ID:            trend[2].ID,
		DocumentID:    trend[2].DocumentID,
		CanonicalName: "ferritin",
		DisplayName:   "Ферритин",
		Value:         40,
		Unit:          "нг/мл",
		RefMin:        ptrF(15),
		RefMax:        ptrF(150),
		RefText:       "15–150",
		Flag:          "normal",
	})
	if err != nil || updated.Value != 40 {
		t.Fatalf("upsert failed: %v", err)
	}

	// Voice note & chat
	vn, err := st.AddVoiceNote(VoiceNote{
		Transcript: "Усталость по утрам",
		Symptoms:   []string{"усталость"},
		Severity:   "mild",
		SummaryRU:  "Лёгкая утренняя утомляемость.",
		ModelUsed:  "medgemma-2-e4b",
	})
	if err != nil || vn.ID == 0 {
		t.Fatalf("add voice note: %v", err)
	}

	if _, err := st.AddChatMessage(ChatMessage{Role: "user", Content: "Что с ферритином?"}); err != nil {
		t.Fatalf("add chat: %v", err)
	}
	msgs, err := st.ListChatMessages()
	if err != nil || len(msgs) != 1 {
		t.Fatalf("list chat: %v len=%d", err, len(msgs))
	}
}

func TestSearchArchiveCyrillicAndLockConfig(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer st.Close()

	if err := st.LoadDemoData(); err != nil {
		t.Fatalf("LoadDemoData: %v", err)
	}
	if _, err := st.AddVoiceNote(VoiceNote{
		Transcript: "Утром болела голова и была усталость",
		Symptoms:   []string{"Головная боль", "Усталость"},
		Severity:   "mild",
		SummaryRU:  "Утренняя головная боль",
		ModelUsed:  "medgemma-2-e4b",
	}); err != nil {
		t.Fatalf("AddVoiceNote: %v", err)
	}

	res, err := st.SearchArchive("холестерин")
	if err != nil {
		t.Fatalf("SearchArchive: %v", err)
	}
	if len(res.Biomarkers) == 0 {
		t.Fatalf("expected Cyrillic biomarker match for холестерин")
	}

	resVoice, err := st.SearchArchive("головная")
	if err != nil {
		t.Fatalf("SearchArchive voice: %v", err)
	}
	if len(resVoice.VoiceNotes) == 0 {
		t.Fatalf("expected Cyrillic voice note match")
	}

	cfg := LockConfig{Enabled: true, Salt: "abc", Hash: "def", Biometric: true, TimeoutMin: 15}
	if err := st.SaveLockConfig(cfg); err != nil {
		t.Fatalf("SaveLockConfig: %v", err)
	}
	got := st.GetLockConfig()
	if !got.Enabled || got.Salt != "abc" || got.Hash != "def" || !got.Biometric || got.TimeoutMin != 15 {
		t.Fatalf("LockConfig round-trip mismatch: %+v", got)
	}
}
