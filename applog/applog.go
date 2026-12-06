package applog

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Logger writes diagnostic events to <dataDir>/logs/app.log and generates compact error codes.
type Logger struct {
	mu      sync.Mutex
	logsDir string
	logPath string
	recent  []string
}

// New creates a Logger under dataDir/logs.
func New(dataDir string) (*Logger, error) {
	logsDir := filepath.Join(dataDir, "logs")
	if err := os.MkdirAll(logsDir, 0o755); err != nil {
		return nil, fmt.Errorf("create logs dir: %w", err)
	}
	return &Logger{
		logsDir: logsDir,
		logPath: filepath.Join(logsDir, "app.log"),
	}, nil
}

// LogsDir returns the directory containing log files.
func (l *Logger) LogsDir() string { return l.logsDir }

// LogPath returns the full path to app.log.
func (l *Logger) LogPath() string { return l.logPath }

// Info records an informational line.
func (l *Logger) Info(scope, msg string) {
	l.write("INFO", scope, "", msg)
}

// Error records an error with a generated ERR_XXXX code and returns that code.
func (l *Logger) Error(scope, msg string, err error) string {
	code := nextCode()
	detail := msg
	if err != nil {
		detail = fmt.Sprintf("%s: %v", msg, err)
	}
	l.write("ERROR", scope, code, detail)
	return code
}

// Summary returns recent log lines for clipboard diagnostics.
func (l *Logger) Summary() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.recent) == 0 {
		return "No recent log entries."
	}
	out := ""
	for _, line := range l.recent {
		out += line + "\n"
	}
	return out
}

func (l *Logger) write(level, scope, code, msg string) {
	ts := time.Now().Format(time.RFC3339)
	tag := level
	if code != "" {
		tag = level + " " + code
	}
	line := fmt.Sprintf("%s [%s] (%s) %s", ts, tag, scope, msg)

	l.mu.Lock()
	defer l.mu.Unlock()
	l.recent = append(l.recent, line)
	if len(l.recent) > 50 {
		l.recent = l.recent[len(l.recent)-50:]
	}
	f, err := os.OpenFile(l.logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line + "\n")
}

func nextCode() string {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "ERR_0000"
	}
	return "ERR_" + hex.EncodeToString(b[:])
}
