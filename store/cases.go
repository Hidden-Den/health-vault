package store

import (
	"database/sql"
	"fmt"
	"strings"
)

// NormalizeCaseStatus ensures status is one of active, resolved, archived.
func NormalizeCaseStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "resolved":
		return "resolved"
	case "archived":
		return "archived"
	default:
		return "active"
	}
}

// CreateCase inserts a new HealthCase folder.
func (s *Store) CreateCase(c HealthCase) (HealthCase, error) {
	title := strings.TrimSpace(c.Title)
	if title == "" {
		return HealthCase{}, fmt.Errorf("название истории не может быть пустым")
	}
	now := nowISO()
	if c.StartedAt == "" {
		c.StartedAt = now[:10]
	}
	status := NormalizeCaseStatus(c.Status)
	res, err := s.db.Exec(`
		INSERT INTO cases (title, description, status, started_at, ended_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		title, strings.TrimSpace(c.Description), status, c.StartedAt, c.EndedAt, now, now,
	)
	if err != nil {
		return HealthCase{}, fmt.Errorf("create case: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return HealthCase{}, err
	}
	return s.GetCase(id)
}

// UpdateCase updates metadata and status for an existing HealthCase.
func (s *Store) UpdateCase(c HealthCase) (HealthCase, error) {
	title := strings.TrimSpace(c.Title)
	if title == "" {
		return HealthCase{}, fmt.Errorf("название истории не может быть пустым")
	}
	status := NormalizeCaseStatus(c.Status)
	if _, err := s.db.Exec(`
		UPDATE cases SET title=?, description=?, status=?, started_at=?, ended_at=?, updated_at=?
		WHERE id=?`,
		title, strings.TrimSpace(c.Description), status, c.StartedAt, c.EndedAt, nowISO(), c.ID,
	); err != nil {
		return HealthCase{}, fmt.Errorf("update case: %w", err)
	}
	return s.GetCase(c.ID)
}

// DeleteCase removes a HealthCase while preserving documents and voice notes in the general archive.
func (s *Store) DeleteCase(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`UPDATE documents SET case_id = NULL WHERE case_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE voice_notes SET case_id = NULL WHERE case_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM cases WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// ListCases returns all HealthCases ordered with active first, then most recently updated.
func (s *Store) ListCases() ([]HealthCase, error) {
	rows, err := s.db.Query(`
		SELECT c.id, c.title, c.description, c.status, c.started_at, c.ended_at, c.created_at, c.updated_at,
		       (SELECT COUNT(*) FROM documents d WHERE d.case_id = c.id),
		       (SELECT COUNT(*) FROM voice_notes v WHERE v.case_id = c.id),
		       (SELECT COUNT(*) FROM chat_threads t WHERE t.case_id = c.id)
		FROM cases c
		ORDER BY CASE c.status WHEN 'active' THEN 0 WHEN 'resolved' THEN 1 ELSE 2 END ASC, c.updated_at DESC, c.id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list cases: %w", err)
	}
	defer rows.Close()

	out := []HealthCase{}
	for rows.Next() {
		var c HealthCase
		if err := rows.Scan(&c.ID, &c.Title, &c.Description, &c.Status, &c.StartedAt, &c.EndedAt, &c.CreatedAt, &c.UpdatedAt, &c.DocCount, &c.VoiceCount, &c.ChatCount); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetCase returns a single HealthCase with item counts.
func (s *Store) GetCase(id int64) (HealthCase, error) {
	var c HealthCase
	err := s.db.QueryRow(`
		SELECT c.id, c.title, c.description, c.status, c.started_at, c.ended_at, c.created_at, c.updated_at,
		       (SELECT COUNT(*) FROM documents d WHERE d.case_id = c.id),
		       (SELECT COUNT(*) FROM voice_notes v WHERE v.case_id = c.id),
		       (SELECT COUNT(*) FROM chat_threads t WHERE t.case_id = c.id)
		FROM cases c WHERE c.id = ?`, id).
		Scan(&c.ID, &c.Title, &c.Description, &c.Status, &c.StartedAt, &c.EndedAt, &c.CreatedAt, &c.UpdatedAt, &c.DocCount, &c.VoiceCount, &c.ChatCount)
	if err != nil {
		return HealthCase{}, fmt.Errorf("get case %d: %w", id, err)
	}
	return c, nil
}

// SetDocumentCase assigns or unassigns a document to a HealthCase.
func (s *Store) SetDocumentCase(docID int64, caseID *int64) error {
	if _, err := s.db.Exec(`UPDATE documents SET case_id = ? WHERE id = ?`, caseID, docID); err != nil {
		return fmt.Errorf("set document case: %w", err)
	}
	if caseID != nil {
		_, _ = s.db.Exec(`UPDATE cases SET updated_at = ? WHERE id = ?`, nowISO(), *caseID)
	}
	return nil
}

// SetVoiceNoteCase assigns or unassigns a voice note to a HealthCase.
func (s *Store) SetVoiceNoteCase(noteID int64, caseID *int64) error {
	if _, err := s.db.Exec(`UPDATE voice_notes SET case_id = ? WHERE id = ?`, caseID, noteID); err != nil {
		return fmt.Errorf("set voice note case: %w", err)
	}
	if caseID != nil {
		_, _ = s.db.Exec(`UPDATE cases SET updated_at = ? WHERE id = ?`, nowISO(), *caseID)
	}
	return nil
}

// CreateChatThread creates a new conversation thread (global if caseID is nil).
func (s *Store) CreateChatThread(caseID *int64, title string, includeGlobal bool) (ChatThread, error) {
	clean := strings.TrimSpace(title)
	if clean == "" {
		clean = "Новый чат"
	}
	now := nowISO()
	inc := 0
	if includeGlobal {
		inc = 1
	}
	res, err := s.db.Exec(`
		INSERT INTO chat_threads (case_id, title, include_global_context, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`,
		caseID, clean, inc, now, now,
	)
	if err != nil {
		return ChatThread{}, fmt.Errorf("create chat thread: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return ChatThread{}, err
	}
	if caseID != nil {
		_, _ = s.db.Exec(`UPDATE cases SET updated_at = ? WHERE id = ?`, now, *caseID)
	}
	return s.GetChatThread(id)
}

// UpdateChatThread renames a thread or toggles include_global_context.
func (s *Store) UpdateChatThread(id int64, title string, includeGlobal bool) (ChatThread, error) {
	clean := strings.TrimSpace(title)
	if clean == "" {
		clean = "Новый чат"
	}
	inc := 0
	if includeGlobal {
		inc = 1
	}
	if _, err := s.db.Exec(`
		UPDATE chat_threads SET title = ?, include_global_context = ?, updated_at = ? WHERE id = ?`,
		clean, inc, nowISO(), id,
	); err != nil {
		return ChatThread{}, fmt.Errorf("update chat thread: %w", err)
	}
	return s.GetChatThread(id)
}

// DeleteChatThread deletes a conversation thread and cascades to its messages.
func (s *Store) DeleteChatThread(id int64) error {
	_, err := s.db.Exec(`DELETE FROM chat_threads WHERE id = ?`, id)
	return err
}

// ListChatThreads returns threads scoped to caseID, only global threads (caseID==nil && !includeAll), or all threads.
func (s *Store) ListChatThreads(caseID *int64, includeAll bool) ([]ChatThread, error) {
	query := `
		SELECT t.id, t.case_id, COALESCE(c.title, ''), t.title, t.include_global_context, t.created_at, t.updated_at,
		       (SELECT COUNT(*) FROM chat_messages m WHERE m.thread_id = t.id),
		       COALESCE((SELECT m.content FROM chat_messages m WHERE m.thread_id = t.id ORDER BY m.id DESC LIMIT 1), '')
		FROM chat_threads t
		LEFT JOIN cases c ON c.id = t.case_id`
	var args []any
	if caseID != nil {
		query += ` WHERE t.case_id = ?`
		args = append(args, *caseID)
	} else if !includeAll {
		query += ` WHERE t.case_id IS NULL`
	}
	query += ` ORDER BY t.updated_at DESC, t.id DESC`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list chat threads: %w", err)
	}
	defer rows.Close()

	out := []ChatThread{}
	for rows.Next() {
		var th ChatThread
		var cid sql.NullInt64
		var inc int
		var preview string
		if err := rows.Scan(&th.ID, &cid, &th.CaseTitle, &th.Title, &inc, &th.CreatedAt, &th.UpdatedAt, &th.MessageCount, &preview); err != nil {
			return nil, err
		}
		if cid.Valid {
			v := cid.Int64
			th.CaseID = &v
		}
		th.IncludeGlobalContext = inc == 1
		th.LastMessagePreview = truncateRunes(preview, 80)
		out = append(out, th)
	}
	return out, rows.Err()
}

// GetChatThread returns a single ChatThread by ID.
func (s *Store) GetChatThread(id int64) (ChatThread, error) {
	var th ChatThread
	var cid sql.NullInt64
	var inc int
	var preview string
	err := s.db.QueryRow(`
		SELECT t.id, t.case_id, COALESCE(c.title, ''), t.title, t.include_global_context, t.created_at, t.updated_at,
		       (SELECT COUNT(*) FROM chat_messages m WHERE m.thread_id = t.id),
		       COALESCE((SELECT m.content FROM chat_messages m WHERE m.thread_id = t.id ORDER BY m.id DESC LIMIT 1), '')
		FROM chat_threads t
		LEFT JOIN cases c ON c.id = t.case_id
		WHERE t.id = ?`, id).
		Scan(&th.ID, &cid, &th.CaseTitle, &th.Title, &inc, &th.CreatedAt, &th.UpdatedAt, &th.MessageCount, &preview)
	if err != nil {
		return ChatThread{}, fmt.Errorf("get chat thread %d: %w", id, err)
	}
	if cid.Valid {
		v := cid.Int64
		th.CaseID = &v
	}
	th.IncludeGlobalContext = inc == 1
	th.LastMessagePreview = truncateRunes(preview, 80)
	return th, nil
}

// ListThreadMessages returns messages for a thread in chronological order.
func (s *Store) ListThreadMessages(threadID int64) ([]ChatMessage, error) {
	rows, err := s.db.Query(`
		SELECT id, COALESCE(thread_id, 0), role, content, reasoning_content, model_used, created_at
		FROM chat_messages WHERE thread_id = ? ORDER BY id ASC`, threadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []ChatMessage{}
	for rows.Next() {
		var m ChatMessage
		if err := rows.Scan(&m.ID, &m.ThreadID, &m.Role, &m.Content, &m.ReasoningContent, &m.ModelUsed, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// AddThreadMessage persists a message into threadID, updates timestamps, and auto-titles "Новый чат".
func (s *Store) AddThreadMessage(m ChatMessage) (ChatMessage, error) {
	if m.CreatedAt == "" {
		m.CreatedAt = nowISO()
	}
	res, err := s.db.Exec(`
		INSERT INTO chat_messages (thread_id, role, content, reasoning_content, model_used, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		m.ThreadID, m.Role, m.Content, m.ReasoningContent, m.ModelUsed, m.CreatedAt,
	)
	if err != nil {
		return ChatMessage{}, err
	}
	m.ID, _ = res.LastInsertId()

	if m.ThreadID > 0 {
		if th, err := s.GetChatThread(m.ThreadID); err == nil {
			if m.Role == "user" && (th.Title == "Новый чат" || strings.TrimSpace(th.Title) == "") {
				autoTitle := truncateRunes(m.Content, 48)
				if autoTitle != "" {
					_, _ = s.db.Exec(`UPDATE chat_threads SET title = ?, updated_at = ? WHERE id = ?`, autoTitle, m.CreatedAt, m.ThreadID)
				}
			} else {
				_, _ = s.db.Exec(`UPDATE chat_threads SET updated_at = ? WHERE id = ?`, m.CreatedAt, m.ThreadID)
			}
			if th.CaseID != nil {
				_, _ = s.db.Exec(`UPDATE cases SET updated_at = ? WHERE id = ?`, m.CreatedAt, *th.CaseID)
			}
		}
	}
	return m, nil
}

// ClearThreadMessages removes all messages from a single thread.
func (s *Store) ClearThreadMessages(threadID int64) error {
	_, err := s.db.Exec(`DELETE FROM chat_messages WHERE thread_id = ?`, threadID)
	return err
}

// BuildThreadContext builds LLM context scoped to a thread's Case (or the full archive for global threads).
func (s *Store) BuildThreadContext(threadID int64) (string, error) {
	th, err := s.GetChatThread(threadID)
	if err != nil {
		return "", err
	}
	if th.CaseID == nil {
		return s.BuildVaultContext()
	}

	c, err := s.GetCase(*th.CaseID)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("=== ИСТОРИЯ БОЛЕЗНИ: %s (статус: %s, начало: %s) ===\n", c.Title, c.Status, c.StartedAt))
	if c.Description != "" {
		sb.WriteString("Описание: " + c.Description + "\n")
	}

	docs, err := s.ListDocumentsByCase(c.ID, "all")
	if err != nil {
		return "", err
	}
	if len(docs) > 0 {
		sb.WriteString("\n=== ДОКУМЕНТЫ И АНАЛИЗЫ ЭТОЙ ИСТОРИИ ===\n")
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
	}

	notes, err := s.ListVoiceNotesByCase(c.ID)
	if err == nil && len(notes) > 0 {
		sb.WriteString("\n=== ГОЛОСОВЫЕ ДИКТОВКИ ЭТОЙ ИСТОРИИ ===\n")
		for i, n := range notes {
			if i >= 20 {
				break
			}
			sb.WriteString(fmt.Sprintf("- [%s | %s] %s", n.RecordedAt, n.Severity, n.SummaryRU))
			if len(n.Symptoms) > 0 {
				sb.WriteString(" (симптомы: " + strings.Join(n.Symptoms, ", ") + ")")
			}
			if n.Transcript != "" {
				sb.WriteString(" — «" + n.Transcript + "»")
			}
			sb.WriteString("\n")
		}
	}

	if th.IncludeGlobalContext {
		allDocs, err := s.ListDocuments("all")
		if err == nil {
			var extra strings.Builder
			for _, d := range allDocs {
				if d.CaseID != nil && *d.CaseID == c.ID {
					continue
				}
				full, err := s.GetDocument(d.ID)
				if err != nil {
					continue
				}
				extra.WriteString(fmt.Sprintf("\n[%s | %s | %s]\n", full.DocDate, full.DocType, full.Title))
				if full.SummaryRU != "" {
					extra.WriteString("Резюме: " + full.SummaryRU + "\n")
				}
				for _, b := range full.Biomarkers {
					extra.WriteString(fmt.Sprintf("- %s: %g %s (референс: %s, статус: %s)\n", b.DisplayName, b.Value, b.Unit, b.RefText, b.Flag))
				}
			}
			if extra.Len() > 0 {
				sb.WriteString("\n=== ДОПОЛНИТЕЛЬНЫЕ ЗАПИСИ ИЗ ОБЩЕГО АРХИВА ===\n")
				sb.WriteString(extra.String())
			}
		}
	}

	return sb.String(), nil
}

func truncateRunes(s string, maxRunes int) string {
	clean := strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	runes := []rune(clean)
	if len(runes) <= maxRunes {
		return clean
	}
	return string(runes[:maxRunes]) + "…"
}
