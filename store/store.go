package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// HealthCase represents a medical episode, illness, or check-up folder.
type HealthCase struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"` // active | resolved | archived
	StartedAt   string `json:"started_at"`
	EndedAt     string `json:"ended_at"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	DocCount    int    `json:"doc_count"`
	VoiceCount  int    `json:"voice_count"`
	ChatCount   int    `json:"chat_count"`
}

// ChatThread represents a named conversation thread optionally scoped to a HealthCase.
type ChatThread struct {
	ID                   int64  `json:"id"`
	CaseID               *int64 `json:"case_id"`
	CaseTitle            string `json:"case_title,omitempty"`
	Title                string `json:"title"`
	IncludeGlobalContext bool   `json:"include_global_context"`
	CreatedAt            string `json:"created_at"`
	UpdatedAt            string `json:"updated_at"`
	MessageCount         int    `json:"message_count"`
	LastMessagePreview   string `json:"last_message_preview,omitempty"`
}

// Document represents an imported medical report, lab result, prescription, or scan.
type Document struct {
	ID            int64       `json:"id"`
	CaseID        *int64      `json:"case_id"`
	CaseTitle     string      `json:"case_title,omitempty"`
	Title         string      `json:"title"`
	DocType       string      `json:"doc_type"` // lab | discharge | prescription | imaging | other
	DocDate       string      `json:"doc_date"` // YYYY-MM-DD
	SourcePath    string      `json:"source_path"`
	RawText       string      `json:"raw_text"`
	SummaryRU     string      `json:"summary_ru"`
	QuestionsJSON string      `json:"questions_json"`
	Questions     []string    `json:"questions"`
	ModelUsed     string      `json:"model_used"`
	CreatedAt     string      `json:"created_at"`
	Biomarkers    []Biomarker `json:"biomarkers,omitempty"`
}

// Biomarker represents a single lab parameter extracted from a document.
type Biomarker struct {
	ID            int64    `json:"id"`
	DocumentID    int64    `json:"document_id"`
	CanonicalName string   `json:"canonical_name"`
	DisplayName   string   `json:"display_name"`
	Value         float64  `json:"value"`
	Unit          string   `json:"unit"`
	RefMin        *float64 `json:"ref_min"`
	RefMax        *float64 `json:"ref_max"`
	RefText       string   `json:"ref_text"`
	Flag          string   `json:"flag"` // low | normal | high
	DocDate       string   `json:"doc_date,omitempty"`
	DocTitle      string   `json:"doc_title,omitempty"`
}

// BiomarkerSummary summarizes a tracked biomarker for the Trends sidebar.
type BiomarkerSummary struct {
	CanonicalName string   `json:"canonical_name"`
	DisplayName   string   `json:"display_name"`
	Unit          string   `json:"unit"`
	LatestValue   float64  `json:"latest_value"`
	LatestFlag    string   `json:"latest_flag"`
	LatestDate    string   `json:"latest_date"`
	RefMin        *float64 `json:"ref_min"`
	RefMax        *float64 `json:"ref_max"`
	Count         int      `json:"count"`
}

// VoiceNote represents a transcribed audio symptom diary entry.
type VoiceNote struct {
	ID         int64    `json:"id"`
	CaseID     *int64   `json:"case_id"`
	CaseTitle  string   `json:"case_title,omitempty"`
	RecordedAt string   `json:"recorded_at"`
	AudioPath  string   `json:"audio_path"`
	Transcript string   `json:"transcript"`
	Symptoms   []string `json:"symptoms"`
	Severity   string   `json:"severity"` // mild | moderate | severe
	SummaryRU  string   `json:"summary_ru"`
	ModelUsed  string   `json:"model_used"`
}

// ChatMessage represents a persisted message in a chat thread.
type ChatMessage struct {
	ID               int64  `json:"id"`
	ThreadID         int64  `json:"thread_id"`
	Role             string `json:"role"` // user | assistant
	Content          string `json:"content"`
	ReasoningContent string `json:"reasoning_content"`
	ModelUsed        string `json:"model_used"`
	CreatedAt        string `json:"created_at"`
}

// Settings stores user preferences.
type Settings struct {
	Theme          string `json:"theme"`            // system | light | dark
	DefaultParse   string `json:"default_parse"`    // medgemma-2-e4b | medgemma-2-26b-a4b
	DefaultAnalyze string `json:"default_analyze"`  // medgemma-2-26b-a4b | medgemma-2-e4b
	EnableThinking bool   `json:"enable_thinking"`
}

// OverviewStats aggregates top-level counts and abnormal items for Overview.
type OverviewStats struct {
	DocumentCount  int         `json:"document_count"`
	BiomarkerCount int         `json:"biomarker_count"`
	AbnormalCount  int         `json:"abnormal_count"`
	VoiceNoteCount int         `json:"voice_note_count"`
	AbnormalLatest []Biomarker `json:"abnormal_latest"`
	RecentDocs     []Document  `json:"recent_docs"`
}

// Store wraps SQLite persistence for Health Vault.
type Store struct {
	db      *sql.DB
	dataDir string
}

// DefaultDataDir resolves ~/Library/Application Support/HealthVault or HEALTH_VAULT_DATA_DIR.
func DefaultDataDir() (string, error) {
	if env := os.Getenv("HEALTH_VAULT_DATA_DIR"); env != "" {
		return env, nil
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	return filepath.Join(cfg, "HealthVault"), nil
}

// Open initializes SQLite under dataDir and runs schema migrations.
func Open(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	dbPath := filepath.Join(dataDir, "vault.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db, dataDir: dataDir}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database connection.
func (s *Store) Close() error { return s.db.Close() }

// DataDir returns the root directory for SQLite and media files.
func (s *Store) DataDir() string { return s.dataDir }

func (s *Store) migrate() error {
	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
	}
	for _, p := range pragmas {
		if _, err := s.db.Exec(p); err != nil {
			return fmt.Errorf("exec pragma %s: %w", p, err)
		}
	}

	schema := `
CREATE TABLE IF NOT EXISTS documents (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	doc_type TEXT NOT NULL DEFAULT 'lab',
	doc_date TEXT NOT NULL,
	source_path TEXT NOT NULL DEFAULT '',
	raw_text TEXT NOT NULL DEFAULT '',
	summary_ru TEXT NOT NULL DEFAULT '',
	questions_json TEXT NOT NULL DEFAULT '[]',
	model_used TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS biomarkers (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	document_id INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
	canonical_name TEXT NOT NULL,
	display_name TEXT NOT NULL,
	value REAL NOT NULL,
	unit TEXT NOT NULL DEFAULT '',
	ref_min REAL,
	ref_max REAL,
	ref_text TEXT NOT NULL DEFAULT '',
	flag TEXT NOT NULL DEFAULT 'normal'
);

CREATE INDEX IF NOT EXISTS idx_biomarkers_canon ON biomarkers(canonical_name);
CREATE INDEX IF NOT EXISTS idx_biomarkers_doc ON biomarkers(document_id);

CREATE TABLE IF NOT EXISTS voice_notes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	recorded_at TEXT NOT NULL,
	audio_path TEXT NOT NULL DEFAULT '',
	transcript TEXT NOT NULL DEFAULT '',
	symptoms_json TEXT NOT NULL DEFAULT '[]',
	severity TEXT NOT NULL DEFAULT 'mild',
	summary_ru TEXT NOT NULL DEFAULT '',
	model_used TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS chat_messages (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	role TEXT NOT NULL,
	content TEXT NOT NULL,
	reasoning_content TEXT NOT NULL DEFAULT '',
	model_used TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS cases (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'active',
	started_at TEXT NOT NULL DEFAULT '',
	ended_at TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS chat_threads (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	case_id INTEGER REFERENCES cases(id) ON DELETE CASCADE,
	title TEXT NOT NULL,
	include_global_context INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
`
	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}
	if err := s.ensureColumn("documents", "case_id", "INTEGER REFERENCES cases(id) ON DELETE SET NULL"); err != nil {
		return err
	}
	if err := s.ensureColumn("voice_notes", "case_id", "INTEGER REFERENCES cases(id) ON DELETE SET NULL"); err != nil {
		return err
	}
	if err := s.ensureColumn("chat_messages", "thread_id", "INTEGER REFERENCES chat_threads(id) ON DELETE CASCADE"); err != nil {
		return err
	}

	postIdx := `
CREATE INDEX IF NOT EXISTS idx_documents_case ON documents(case_id);
CREATE INDEX IF NOT EXISTS idx_voice_notes_case ON voice_notes(case_id);
CREATE INDEX IF NOT EXISTS idx_chat_threads_case ON chat_threads(case_id);
CREATE INDEX IF NOT EXISTS idx_chat_messages_thread ON chat_messages(thread_id);
`
	if _, err := s.db.Exec(postIdx); err != nil {
		return fmt.Errorf("create case indexes: %w", err)
	}
	if err := s.migrateLegacyChatMessages(); err != nil {
		return err
	}
	return nil
}

func (s *Store) ensureColumn(table, column, colDef string) error {
	rows, err := s.db.Query(fmt.Sprintf(`PRAGMA table_info(%s)`, table))
	if err != nil {
		return fmt.Errorf("table_info %s: %w", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if _, err := s.db.Exec(fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, table, column, colDef)); err != nil {
		return fmt.Errorf("add column %s.%s: %w", table, column, err)
	}
	return nil
}

func (s *Store) migrateLegacyChatMessages() error {
	var orphanCount int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM chat_messages WHERE thread_id IS NULL`).Scan(&orphanCount); err != nil {
		return fmt.Errorf("count legacy chat messages: %w", err)
	}
	if orphanCount == 0 {
		return nil
	}
	now := nowISO()
	res, err := s.db.Exec(`
		INSERT INTO chat_threads (case_id, title, include_global_context, created_at, updated_at)
		VALUES (NULL, 'Общий чат', 1, ?, ?)`, now, now)
	if err != nil {
		return fmt.Errorf("create legacy chat thread: %w", err)
	}
	tid, err := res.LastInsertId()
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(`UPDATE chat_messages SET thread_id = ? WHERE thread_id IS NULL`, tid); err != nil {
		return fmt.Errorf("assign legacy chat messages: %w", err)
	}
	return nil
}

func nowISO() string { return time.Now().Format(time.RFC3339) }

func decodeStringSlice(raw string) []string {
	var out []string
	if raw == "" {
		return []string{}
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func encodeStringSlice(items []string) string {
	if items == nil {
		items = []string{}
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// NormalizeFlag ensures flag is one of low, normal, high.
func NormalizeFlag(flag string) string {
	switch strings.ToLower(strings.TrimSpace(flag)) {
	case "low":
		return "low"
	case "high":
		return "high"
	default:
		return "normal"
	}
}
