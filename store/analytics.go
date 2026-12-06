package store

import (
	"database/sql"
	"fmt"
	"strings"
)

// ListBiomarkerCatalog returns distinct tracked biomarkers with their latest values and point counts.
func (s *Store) ListBiomarkerCatalog() ([]BiomarkerSummary, error) {
	rows, err := s.db.Query(`
		SELECT b.canonical_name, b.display_name, b.unit, b.value, b.flag, d.doc_date, b.ref_min, b.ref_max
		FROM biomarkers b
		JOIN documents d ON d.id = b.document_id
		ORDER BY d.doc_date DESC, b.id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list biomarker catalog: %w", err)
	}
	defer rows.Close()

	byCanon := map[string]*BiomarkerSummary{}
	order := []string{}
	for rows.Next() {
		var canon, disp, unit, flag, docDate string
		var val float64
		var rmin, rmax sql.NullFloat64
		if err := rows.Scan(&canon, &disp, &unit, &val, &flag, &docDate, &rmin, &rmax); err != nil {
			return nil, err
		}
		if cur, ok := byCanon[canon]; ok {
			cur.Count++
			continue
		}
		sum := &BiomarkerSummary{
			CanonicalName: canon,
			DisplayName:   disp,
			Unit:          unit,
			LatestValue:   val,
			LatestFlag:    flag,
			LatestDate:    docDate,
			Count:         1,
		}
		if rmin.Valid {
			v := rmin.Float64
			sum.RefMin = &v
		}
		if rmax.Valid {
			v := rmax.Float64
			sum.RefMax = &v
		}
		byCanon[canon] = sum
		order = append(order, canon)
	}
	out := make([]BiomarkerSummary, 0, len(order))
	for _, k := range order {
		out = append(out, *byCanon[k])
	}
	return out, rows.Err()
}

// GetBiomarkerTrend returns all measurements for a canonical_name ordered chronologically.
func (s *Store) GetBiomarkerTrend(canonicalName string) ([]Biomarker, error) {
	rows, err := s.db.Query(`
		SELECT b.id, b.document_id, b.canonical_name, b.display_name, b.value, b.unit, b.ref_min, b.ref_max, b.ref_text, b.flag, d.doc_date, d.title
		FROM biomarkers b
		JOIN documents d ON d.id = b.document_id
		WHERE b.canonical_name = ?
		ORDER BY d.doc_date ASC, b.id ASC`, canonicalName)
	if err != nil {
		return nil, fmt.Errorf("get biomarker trend: %w", err)
	}
	defer rows.Close()

	out := []Biomarker{}
	for rows.Next() {
		var b Biomarker
		var rmin, rmax sql.NullFloat64
		if err := rows.Scan(&b.ID, &b.DocumentID, &b.CanonicalName, &b.DisplayName, &b.Value, &b.Unit, &rmin, &rmax, &b.RefText, &b.Flag, &b.DocDate, &b.DocTitle); err != nil {
			return nil, err
		}
		if rmin.Valid {
			v := rmin.Float64
			b.RefMin = &v
		}
		if rmax.Valid {
			v := rmax.Float64
			b.RefMax = &v
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// GetOverview returns aggregated counts, latest abnormal biomarkers, and recent documents.
func (s *Store) GetOverview() (OverviewStats, error) {
	var stats OverviewStats
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM documents`).Scan(&stats.DocumentCount)
	_ = s.db.QueryRow(`SELECT COUNT(DISTINCT canonical_name) FROM biomarkers`).Scan(&stats.BiomarkerCount)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM voice_notes`).Scan(&stats.VoiceNoteCount)

	catalog, err := s.ListBiomarkerCatalog()
	if err != nil {
		return stats, err
	}
	stats.AbnormalLatest = []Biomarker{}
	for _, c := range catalog {
		if c.LatestFlag != "normal" {
			stats.AbnormalCount++
			stats.AbnormalLatest = append(stats.AbnormalLatest, Biomarker{
				CanonicalName: c.CanonicalName,
				DisplayName:   c.DisplayName,
				Value:         c.LatestValue,
				Unit:          c.Unit,
				RefMin:        c.RefMin,
				RefMax:        c.RefMax,
				Flag:          c.LatestFlag,
				DocDate:       c.LatestDate,
			})
		}
	}

	docs, err := s.ListDocuments("all")
	if err != nil {
		return stats, err
	}
	if len(docs) > 5 {
		docs = docs[:5]
	}
	stats.RecentDocs = docs
	return stats, nil
}

// AddVoiceNote inserts a new voice symptom note.
func (s *Store) AddVoiceNote(n VoiceNote) (VoiceNote, error) {
	if n.RecordedAt == "" {
		n.RecordedAt = nowISO()
	}
	res, err := s.db.Exec(`
		INSERT INTO voice_notes (recorded_at, audio_path, transcript, symptoms_json, severity, summary_ru, model_used)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		n.RecordedAt, n.AudioPath, n.Transcript, encodeStringSlice(n.Symptoms), n.Severity, n.SummaryRU, n.ModelUsed,
	)
	if err != nil {
		return VoiceNote{}, err
	}
	n.ID, _ = res.LastInsertId()
	return n, nil
}

// ListVoiceNotes returns voice notes newest first.
func (s *Store) ListVoiceNotes() ([]VoiceNote, error) {
	rows, err := s.db.Query(`
		SELECT id, recorded_at, audio_path, transcript, symptoms_json, severity, summary_ru, model_used
		FROM voice_notes ORDER BY recorded_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []VoiceNote{}
	for rows.Next() {
		var n VoiceNote
		var symJSON string
		if err := rows.Scan(&n.ID, &n.RecordedAt, &n.AudioPath, &n.Transcript, &symJSON, &n.Severity, &n.SummaryRU, &n.ModelUsed); err != nil {
			return nil, err
		}
		n.Symptoms = decodeStringSlice(symJSON)
		out = append(out, n)
	}
	return out, rows.Err()
}

// DeleteVoiceNote removes a voice note by ID.
func (s *Store) DeleteVoiceNote(id int64) error {
	_, err := s.db.Exec(`DELETE FROM voice_notes WHERE id = ?`, id)
	return err
}

// AddChatMessage persists a chat message.
func (s *Store) AddChatMessage(m ChatMessage) (ChatMessage, error) {
	if m.CreatedAt == "" {
		m.CreatedAt = nowISO()
	}
	res, err := s.db.Exec(`
		INSERT INTO chat_messages (role, content, reasoning_content, model_used, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		m.Role, m.Content, m.ReasoningContent, m.ModelUsed, m.CreatedAt,
	)
	if err != nil {
		return ChatMessage{}, err
	}
	m.ID, _ = res.LastInsertId()
	return m, nil
}

// ListChatMessages returns chat history in chronological order.
func (s *Store) ListChatMessages() ([]ChatMessage, error) {
	rows, err := s.db.Query(`SELECT id, role, content, reasoning_content, model_used, created_at FROM chat_messages ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ChatMessage{}
	for rows.Next() {
		var m ChatMessage
		if err := rows.Scan(&m.ID, &m.Role, &m.Content, &m.ReasoningContent, &m.ModelUsed, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ClearChat removes all chat messages.
func (s *Store) ClearChat() error {
	_, err := s.db.Exec(`DELETE FROM chat_messages`)
	return err
}

// GetSettings returns user settings with sensible defaults.
func (s *Store) GetSettings() Settings {
	st := Settings{
		Theme:          "system",
		DefaultParse:   "medgemma-2-e4b",
		DefaultAnalyze: "medgemma-2-26b-a4b",
		EnableThinking: true,
	}
	rows, err := s.db.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return st
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			continue
		}
		switch k {
		case "theme":
			st.Theme = v
		case "default_parse":
			st.DefaultParse = v
		case "default_analyze":
			st.DefaultAnalyze = v
		case "enable_thinking":
			st.EnableThinking = v == "true"
		}
	}
	return st
}

// SaveSettings persists user settings.
func (s *Store) SaveSettings(st Settings) error {
	pairs := map[string]string{
		"theme":           st.Theme,
		"default_parse":   st.DefaultParse,
		"default_analyze": st.DefaultAnalyze,
		"enable_thinking": fmt.Sprintf("%v", st.EnableThinking),
	}
	for k, v := range pairs {
		if _, err := s.db.Exec(`INSERT INTO settings(key, value) VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, k, v); err != nil {
			return err
		}
	}
	return nil
}

// LockConfig stores passcode lock and biometric preferences in the settings table.
type LockConfig struct {
	Enabled    bool   `json:"enabled"`
	Salt       string `json:"salt"`
	Hash       string `json:"hash"`
	Biometric  bool   `json:"biometric"`
	TimeoutMin int    `json:"timeout_min"`
}

// GetLockConfig reads the vault lock configuration.
func (s *Store) GetLockConfig() LockConfig {
	cfg := LockConfig{TimeoutMin: 5}
	rows, err := s.db.Query(`SELECT key, value FROM settings WHERE key LIKE 'lock_%'`)
	if err != nil {
		return cfg
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			continue
		}
		switch k {
		case "lock_enabled":
			cfg.Enabled = v == "true"
		case "lock_salt":
			cfg.Salt = v
		case "lock_hash":
			cfg.Hash = v
		case "lock_biometric":
			cfg.Biometric = v == "true"
		case "lock_timeout_min":
			var m int
			if _, err := fmt.Sscanf(v, "%d", &m); err == nil && m >= 0 {
				cfg.TimeoutMin = m
			}
		}
	}
	return cfg
}

// SaveLockConfig persists the vault lock configuration.
func (s *Store) SaveLockConfig(cfg LockConfig) error {
	pairs := map[string]string{
		"lock_enabled":     fmt.Sprintf("%v", cfg.Enabled),
		"lock_salt":        cfg.Salt,
		"lock_hash":        cfg.Hash,
		"lock_biometric":   fmt.Sprintf("%v", cfg.Biometric),
		"lock_timeout_min": fmt.Sprintf("%d", cfg.TimeoutMin),
	}
	for k, v := range pairs {
		if _, err := s.db.Exec(`INSERT INTO settings(key, value) VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, k, v); err != nil {
			return err
		}
	}
	return nil
}

// BuildVaultContext formats a compact Russian context block of all records for grounded LLM chat.
func (s *Store) BuildVaultContext() (string, error) {
	docs, err := s.ListDocuments("all")
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	sb.WriteString("=== ДОКУМЕНТЫ И АНАЛИЗЫ ПОЛЬЗОВАТЕЛЯ ===\n")
	for _, d := range docs {
		full, err := s.GetDocument(d.ID)
		if err != nil {
			continue
		}
		sb.WriteString(fmt.Sprintf("\n[%s | %s | %s]\n", full.DocDate, full.DocType, full.Title))
		if full.SummaryRU != "" {
			sb.WriteString("Резюме: " + full.SummaryRU + "\n")
		}
		for _, b := range full.Biomarkers {
			sb.WriteString(fmt.Sprintf("- %s: %g %s (референс: %s, статус: %s)\n", b.DisplayName, b.Value, b.Unit, b.RefText, b.Flag))
		}
	}

	notes, err := s.ListVoiceNotes()
	if err == nil && len(notes) > 0 {
		sb.WriteString("\n=== ГОЛОСОВЫЕ ЗАМЕТКИ О СИМПТОМАХ ===\n")
		for i, n := range notes {
			if i >= 10 {
				break
			}
			sb.WriteString(fmt.Sprintf("- [%s | %s] %s (симптомы: %s)\n", n.RecordedAt, n.Severity, n.SummaryRU, strings.Join(n.Symptoms, ", ")))
		}
	}
	return sb.String(), nil
}
