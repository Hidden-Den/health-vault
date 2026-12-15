package store

import (
	"fmt"
	"strings"
)

// SearchResult holds matches across cases, chat threads, documents, biomarkers, and voice notes.
type SearchResult struct {
	Cases       []HealthCase `json:"cases"`
	ChatThreads []ChatThread `json:"chat_threads"`
	Documents   []Document   `json:"documents"`
	Biomarkers  []Biomarker  `json:"biomarkers"`
	VoiceNotes  []VoiceNote  `json:"voice_notes"`
}

// SearchArchive performs a Unicode-aware case-insensitive search across the vault.
// Filtering is done in Go because SQLite LOWER() is ASCII-only and misses Cyrillic.
func (s *Store) SearchArchive(query string) (SearchResult, error) {
	out := SearchResult{
		Cases:       []HealthCase{},
		ChatThreads: []ChatThread{},
		Documents:   []Document{},
		Biomarkers:  []Biomarker{},
		VoiceNotes:  []VoiceNote{},
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return out, nil
	}

	if cases, err := s.ListCases(); err == nil {
		for _, c := range cases {
			if containsFold(c.Title, q) || containsFold(c.Description, q) {
				out.Cases = append(out.Cases, c)
				if len(out.Cases) >= 10 {
					break
				}
			}
		}
	}

	if threads, err := s.ListChatThreads(nil, true); err == nil {
		for _, t := range threads {
			if containsFold(t.Title, q) || containsFold(t.CaseTitle, q) || containsFold(t.LastMessagePreview, q) {
				out.ChatThreads = append(out.ChatThreads, t)
				if len(out.ChatThreads) >= 10 {
					break
				}
			}
		}
	}

	docs, err := s.ListDocuments("all")
	if err != nil {
		return out, fmt.Errorf("search documents: %w", err)
	}
	for _, d := range docs {
		if containsFold(d.Title, q) || containsFold(d.SummaryRU, q) || containsFold(d.RawText, q) || containsFold(d.DocDate, q) {
			out.Documents = append(out.Documents, d)
			if len(out.Documents) >= 15 {
				break
			}
		}
	}

	rows, err := s.db.Query(`
		SELECT b.id, b.document_id, b.canonical_name, b.display_name, b.value, b.unit, b.ref_min, b.ref_max, b.ref_text, b.flag, d.doc_date, d.title
		FROM biomarkers b
		JOIN documents d ON d.id = b.document_id
		ORDER BY d.doc_date DESC, b.id DESC`)
	if err != nil {
		return out, fmt.Errorf("search biomarkers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var b Biomarker
		var rmin, rmax *float64
		var docDate, docTitle string
		if err := rows.Scan(&b.ID, &b.DocumentID, &b.CanonicalName, &b.DisplayName, &b.Value, &b.Unit, &rmin, &rmax, &b.RefText, &b.Flag, &docDate, &docTitle); err != nil {
			return out, err
		}
		b.RefMin = rmin
		b.RefMax = rmax
		b.DocDate = docDate
		b.DocTitle = docTitle
		if containsFold(b.DisplayName, q) || containsFold(b.CanonicalName, q) || containsFold(b.Unit, q) || containsFold(b.RefText, q) {
			out.Biomarkers = append(out.Biomarkers, b)
			if len(out.Biomarkers) >= 20 {
				break
			}
		}
	}
	if err := rows.Err(); err != nil {
		return out, err
	}

	notes, err := s.ListVoiceNotes()
	if err != nil {
		return out, fmt.Errorf("search voice notes: %w", err)
	}
	for _, n := range notes {
		sym := strings.Join(n.Symptoms, " ")
		if containsFold(n.Transcript, q) || containsFold(n.SummaryRU, q) || containsFold(sym, q) {
			out.VoiceNotes = append(out.VoiceNotes, n)
			if len(out.VoiceNotes) >= 10 {
				break
			}
		}
	}

	return out, nil
}

func containsFold(haystack, needleLower string) bool {
	if haystack == "" {
		return false
	}
	return strings.Contains(strings.ToLower(haystack), needleLower)
}
