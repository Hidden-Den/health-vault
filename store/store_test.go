package store

import (
	"strings"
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

func TestCasesMultiChatIsolationAndLegacyMigration(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	// Simulate legacy chat_messages row without thread_id, then re-open to trigger migrateLegacyChatMessages.
	if _, err := st.db.Exec(`INSERT INTO chat_messages (thread_id, role, content, reasoning_content, model_used, created_at) VALUES (NULL, 'user', 'Старый вопрос', '', '', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("insert legacy msg: %v", err)
	}
	_ = st.Close()

	st, err = Open(dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer st.Close()

	globalThreads, err := st.ListChatThreads(nil, false)
	if err != nil || len(globalThreads) != 1 || globalThreads[0].Title != "Общий чат" {
		t.Fatalf("expected legacy Общий чат thread, got %+v err=%v", globalThreads, err)
	}
	msgs, err := st.ListThreadMessages(globalThreads[0].ID)
	if err != nil || len(msgs) != 1 || msgs[0].Content != "Старый вопрос" {
		t.Fatalf("expected migrated message, got %+v err=%v", msgs, err)
	}

	// Create two distinct cases
	c1, err := st.CreateCase(HealthCase{Title: "Гайморит", Description: "Декабрь", Status: "active", StartedAt: "2026-12-10"})
	if err != nil {
		t.Fatalf("create c1: %v", err)
	}
	c2, err := st.CreateCase(HealthCase{Title: "Чек-ап", Description: "Щитовидная железа", Status: "resolved", StartedAt: "2026-05-01"})
	if err != nil {
		t.Fatalf("create c2: %v", err)
	}

	doc1, err := st.CreateDocument(Document{CaseID: &c1.ID, Title: "КТ пазух", DocType: "imaging", DocDate: "2026-12-15", SummaryRU: "Отёк пазух"})
	if err != nil {
		t.Fatalf("create doc1: %v", err)
	}
	doc2, err := st.CreateDocument(Document{CaseID: &c2.ID, Title: "ТТГ панель", DocType: "lab", DocDate: "2026-05-02", SummaryRU: "ТТГ в норме"})
	if err != nil {
		t.Fatalf("create doc2: %v", err)
	}
	vn1, err := st.AddVoiceNote(VoiceNote{CaseID: &c1.ID, Transcript: "Заложен нос", Severity: "moderate", SummaryRU: "Боль в пазухах"})
	if err != nil || vn1.ID == 0 {
		t.Fatalf("add vn1: %v", err)
	}

	th1, err := st.CreateChatThread(&c1.ID, "", false)
	if err != nil {
		t.Fatalf("create thread: %v", err)
	}
	if _, err := st.AddThreadMessage(ChatMessage{ThreadID: th1.ID, Role: "user", Content: "Разбери симптомы пазух"}); err != nil {
		t.Fatalf("add thread msg: %v", err)
	}
	th1Updated, _ := st.GetChatThread(th1.ID)
	if th1Updated.Title != "Разбери симптомы пазух" {
		t.Fatalf("expected auto-titled thread, got %q", th1Updated.Title)
	}

	// Strict isolation: c1 context must NOT include doc2
	ctxIsolated, err := st.BuildThreadContext(th1.ID)
	if err != nil {
		t.Fatalf("BuildThreadContext: %v", err)
	}
	if !strings.Contains(ctxIsolated, "КТ пазух") || !strings.Contains(ctxIsolated, "Боль в пазухах") {
		t.Fatalf("expected c1 doc and voice note in context: %s", ctxIsolated)
	}
	if strings.Contains(ctxIsolated, "ТТГ панель") {
		t.Fatalf("unexpected c2 doc leaked into isolated context: %s", ctxIsolated)
	}

	// Enable global context toggle -> doc2 appears
	if _, err := st.UpdateChatThread(th1.ID, th1Updated.Title, true); err != nil {
		t.Fatalf("UpdateChatThread: %v", err)
	}
	ctxWithGlobal, err := st.BuildThreadContext(th1.ID)
	if err != nil || !strings.Contains(ctxWithGlobal, "ТТГ панель") {
		t.Fatalf("expected global doc when include_global_context=true: %v", err)
	}

	// SearchArchive finds Cyrillic case & thread
	sr, err := st.SearchArchive("гайморит")
	if err != nil || len(sr.Cases) != 1 || sr.Cases[0].ID != c1.ID {
		t.Fatalf("expected case match in SearchArchive, got %+v err=%v", sr.Cases, err)
	}

	// Safe delete case: docs survive with case_id=nil, threads cascade
	if err := st.DeleteCase(c1.ID); err != nil {
		t.Fatalf("DeleteCase: %v", err)
	}
	gotDoc1, err := st.GetDocument(doc1.ID)
	if err != nil || gotDoc1.CaseID != nil {
		t.Fatalf("expected doc1 preserved with CaseID=nil, got %+v err=%v", gotDoc1, err)
	}
	if _, err := st.GetChatThread(th1.ID); err == nil {
		t.Fatalf("expected case thread to cascade delete with case")
	}
	_ = doc2
}
