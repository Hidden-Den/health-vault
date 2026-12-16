package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// CreateDocument inserts a document and its extracted biomarkers inside a transaction.
func (s *Store) CreateDocument(doc Document) (Document, error) {
	if doc.CreatedAt == "" {
		doc.CreatedAt = nowISO()
	}
	if doc.DocType == "" {
		doc.DocType = "lab"
	}
	qJSON := encodeStringSlice(doc.Questions)

	tx, err := s.db.Begin()
	if err != nil {
		return Document{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		INSERT INTO documents (case_id, title, doc_type, doc_date, source_path, raw_text, summary_ru, questions_json, model_used, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		doc.CaseID, doc.Title, doc.DocType, doc.DocDate, doc.SourcePath, doc.RawText, doc.SummaryRU, qJSON, doc.ModelUsed, doc.CreatedAt,
	)
	if err != nil {
		return Document{}, fmt.Errorf("insert document: %w", err)
	}
	docID, err := res.LastInsertId()
	if err != nil {
		return Document{}, fmt.Errorf("last insert id: %w", err)
	}

	for _, b := range doc.Biomarkers {
		canon := strings.TrimSpace(b.CanonicalName)
		if canon == "" {
			canon = strings.ToLower(strings.TrimSpace(b.DisplayName))
		}
		if _, err := tx.Exec(`
			INSERT INTO biomarkers (document_id, canonical_name, display_name, value, unit, ref_min, ref_max, ref_text, flag)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			docID, canon, b.DisplayName, b.Value, b.Unit, b.RefMin, b.RefMax, b.RefText, NormalizeFlag(b.Flag),
		); err != nil {
			return Document{}, fmt.Errorf("insert biomarker %s: %w", b.DisplayName, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return Document{}, fmt.Errorf("commit document: %w", err)
	}
	return s.GetDocument(docID)
}

// ListDocuments returns documents ordered by doc_date DESC, optionally filtered by doc_type.
func (s *Store) ListDocuments(docType string) ([]Document, error) {
	return s.listDocumentsFiltered(nil, docType)
}

// ListDocumentsByCase returns documents belonging to a specific HealthCase.
func (s *Store) ListDocumentsByCase(caseID int64, docType string) ([]Document, error) {
	return s.listDocumentsFiltered(&caseID, docType)
}

func (s *Store) listDocumentsFiltered(caseID *int64, docType string) ([]Document, error) {
	query := `SELECT d.id, d.case_id, COALESCE(c.title, ''), d.title, d.doc_type, d.doc_date, d.source_path, d.raw_text, d.summary_ru, d.questions_json, d.model_used, d.created_at
	          FROM documents d
	          LEFT JOIN cases c ON c.id = d.case_id`
	var conds []string
	var args []any
	if caseID != nil {
		conds = append(conds, `d.case_id = ?`)
		args = append(args, *caseID)
	}
	if docType != "" && docType != "all" {
		conds = append(conds, `d.doc_type = ?`)
		args = append(args, docType)
	}
	if len(conds) > 0 {
		query += ` WHERE ` + strings.Join(conds, ` AND `)
	}
	query += ` ORDER BY d.doc_date DESC, d.id DESC`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()

	docs := []Document{}
	for rows.Next() {
		d, err := scanDoc(rows)
		if err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}

// GetDocument returns a document with all its biomarkers.
func (s *Store) GetDocument(id int64) (Document, error) {
	row := s.db.QueryRow(`
		SELECT d.id, d.case_id, COALESCE(c.title, ''), d.title, d.doc_type, d.doc_date, d.source_path, d.raw_text, d.summary_ru, d.questions_json, d.model_used, d.created_at
		FROM documents d
		LEFT JOIN cases c ON c.id = d.case_id
		WHERE d.id = ?`, id)
	doc, err := scanDoc(row)
	if err != nil {
		return Document{}, fmt.Errorf("get document %d: %w", id, err)
	}

	rows, err := s.db.Query(`
		SELECT id, document_id, canonical_name, display_name, value, unit, ref_min, ref_max, ref_text, flag
		FROM biomarkers WHERE document_id = ? ORDER BY id ASC`, id)
	if err != nil {
		return Document{}, fmt.Errorf("list doc biomarkers: %w", err)
	}
	defer rows.Close()

	doc.Biomarkers = []Biomarker{}
	for rows.Next() {
		b, err := scanBiomarker(rows)
		if err != nil {
			return Document{}, err
		}
		doc.Biomarkers = append(doc.Biomarkers, b)
	}
	return doc, rows.Err()
}

// UpdateDocumentSummary updates summary_ru, questions, and model_used after deep analysis.
func (s *Store) UpdateDocumentSummary(id int64, summaryRU string, questions []string, modelUsed string) error {
	_, err := s.db.Exec(`
		UPDATE documents SET summary_ru = ?, questions_json = ?, model_used = ? WHERE id = ?`,
		summaryRU, encodeStringSlice(questions), modelUsed, id,
	)
	return err
}

// DeleteDocument removes a document and cascades to its biomarkers.
func (s *Store) DeleteDocument(id int64) error {
	_, err := s.db.Exec(`DELETE FROM documents WHERE id = ?`, id)
	return err
}

// UpsertBiomarker inserts or updates a single biomarker row.
func (s *Store) UpsertBiomarker(b Biomarker) (Biomarker, error) {
	canon := strings.TrimSpace(b.CanonicalName)
	if canon == "" {
		canon = strings.ToLower(strings.TrimSpace(b.DisplayName))
	}
	flag := NormalizeFlag(b.Flag)
	if b.ID > 0 {
		_, err := s.db.Exec(`
			UPDATE biomarkers SET canonical_name=?, display_name=?, value=?, unit=?, ref_min=?, ref_max=?, ref_text=?, flag=?
			WHERE id=?`,
			canon, b.DisplayName, b.Value, b.Unit, b.RefMin, b.RefMax, b.RefText, flag, b.ID,
		)
		if err != nil {
			return Biomarker{}, err
		}
		b.CanonicalName = canon
		b.Flag = flag
		return b, nil
	}

	res, err := s.db.Exec(`
		INSERT INTO biomarkers (document_id, canonical_name, display_name, value, unit, ref_min, ref_max, ref_text, flag)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.DocumentID, canon, b.DisplayName, b.Value, b.Unit, b.RefMin, b.RefMax, b.RefText, flag,
	)
	if err != nil {
		return Biomarker{}, err
	}
	id, _ := res.LastInsertId()
	b.ID = id
	b.CanonicalName = canon
	b.Flag = flag
	return b, nil
}

// DeleteBiomarker removes a single biomarker row.
func (s *Store) DeleteBiomarker(id int64) error {
	_, err := s.db.Exec(`DELETE FROM biomarkers WHERE id = ?`, id)
	return err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanDoc(sc scanner) (Document, error) {
	var d Document
	var cid sql.NullInt64
	err := sc.Scan(&d.ID, &cid, &d.CaseTitle, &d.Title, &d.DocType, &d.DocDate, &d.SourcePath, &d.RawText, &d.SummaryRU, &d.QuestionsJSON, &d.ModelUsed, &d.CreatedAt)
	if err != nil {
		return Document{}, err
	}
	if cid.Valid {
		v := cid.Int64
		d.CaseID = &v
	}
	d.Questions = decodeStringSlice(d.QuestionsJSON)
	return d, nil
}

func scanBiomarker(sc scanner) (Biomarker, error) {
	var b Biomarker
	var rmin, rmax sql.NullFloat64
	err := sc.Scan(&b.ID, &b.DocumentID, &b.CanonicalName, &b.DisplayName, &b.Value, &b.Unit, &rmin, &rmax, &b.RefText, &b.Flag)
	if err != nil {
		return Biomarker{}, err
	}
	if rmin.Valid {
		v := rmin.Float64
		b.RefMin = &v
	}
	if rmax.Valid {
		v := rmax.Float64
		b.RefMax = &v
	}
	return b, nil
}

// ExportJSON dumps the entire Health Vault archive to pretty JSON.
func (s *Store) ExportJSON() ([]byte, error) {
	docs, err := s.ListDocuments("all")
	if err != nil {
		return nil, err
	}
	for i := range docs {
		full, err := s.GetDocument(docs[i].ID)
		if err == nil {
			docs[i] = full
		}
	}
	notes, err := s.ListVoiceNotes()
	if err != nil {
		return nil, err
	}
	cases, err := s.ListCases()
	if err != nil {
		return nil, err
	}
	threads, err := s.ListChatThreads(nil, true)
	if err != nil {
		return nil, err
	}
	allMsgs := []ChatMessage{}
	for _, th := range threads {
		msgs, err := s.ListThreadMessages(th.ID)
		if err == nil {
			allMsgs = append(allMsgs, msgs...)
		}
	}
	payload := map[string]any{
		"version":       2,
		"exported_at":   nowISO(),
		"cases":         cases,
		"chat_threads":  threads,
		"chat_messages": allMsgs,
		"documents":     docs,
		"voice_notes":   notes,
	}
	return json.MarshalIndent(payload, "", "  ")
}
