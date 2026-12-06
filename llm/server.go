package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	ModelE4B = "medgemma-2-e4b"
	Model26B = "medgemma-2-26b-a4b"
)

// ServerStatus describes the live state of local llama-server.
type ServerStatus struct {
	Online       bool     `json:"online"`
	BaseURL      string   `json:"base_url"`
	LoadedModel  string   `json:"loaded_model"`
	Models       []string `json:"models"`
	ModelsIni    string   `json:"models_ini"`
	OwnedProcess bool     `json:"owned_process"`
}

// ServerManager manages attaching to or spawning local llama-server.
type ServerManager struct {
	mu        sync.Mutex
	cfgMu     sync.RWMutex
	baseURL   string
	modelsIni string
	cmd       *exec.Cmd
	owned     bool
	client    *http.Client
}

// NewServerManager creates a manager targeting http://127.0.0.1:8080.
func NewServerManager(baseURL string) *ServerManager {
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8080"
	}
	return &ServerManager{
		baseURL:   strings.TrimRight(baseURL, "/"),
		modelsIni: findModelsIni(),
		client:    &http.Client{Timeout: 5 * time.Minute},
	}
}

func findModelsIni() string {
	candidates := []string{
		os.Getenv("HEALTH_VAULT_MODELS_INI"),
		"models.ini",
		"../models.ini",
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "models.ini"),
			filepath.Join(dir, "../../../models.ini"),
			filepath.Join(dir, "../../../../models.ini"),
		)
	}
	for _, p := range candidates {
		if p == "" {
			continue
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			abs, err := filepath.Abs(p)
			if err == nil {
				return abs
			}
			return p
		}
	}
	return ""
}

// BaseURL returns the server base URL.
func (m *ServerManager) BaseURL() string { return m.baseURL }

// ModelsIni returns the discovered models.ini path.
func (m *ServerManager) ModelsIni() string {
	m.cfgMu.RLock()
	defer m.cfgMu.RUnlock()
	return m.modelsIni
}

// SetModelsIni sets the models.ini path used when starting llama-server.
func (m *ServerManager) SetModelsIni(path string) {
	m.cfgMu.Lock()
	m.modelsIni = path
	m.cfgMu.Unlock()
}

// EnsureRunning attaches to an existing llama-server or spawns one in router mode.
func (m *ServerManager) EnsureRunning(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.isAlive() {
		return nil
	}
	iniPath := m.ModelsIni()
	if iniPath == "" {
		return fmt.Errorf("models.ini not found; set HEALTH_VAULT_MODELS_INI")
	}

	llamaBin := findBinary("llama-server", "/opt/homebrew/bin/llama-server", "/usr/local/bin/llama-server")
	cmd := exec.Command(
		llamaBin,
		"--models-preset", iniPath,
		"--models-max", "1",
		"--jinja",
		"--host", "127.0.0.1",
		"--port", "8080",
	)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start llama-server: %w", err)
	}
	m.cmd = cmd
	m.owned = true

	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if m.isAlive() {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("llama-server did not become ready within 45s")
}

// Restart stops an owned llama-server (if any) and starts it cleanly.
func (m *ServerManager) Restart(ctx context.Context) error {
	m.Shutdown()
	return m.EnsureRunning(ctx)
}

// Shutdown terminates the spawned llama-server if owned by this process.
func (m *ServerManager) Shutdown() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.owned && m.cmd != nil && m.cmd.Process != nil {
		if runtime.GOOS == "windows" {
			_ = m.cmd.Process.Kill()
			_ = m.cmd.Wait()
		} else {
			_ = m.cmd.Process.Signal(os.Interrupt)
			done := make(chan error, 1)
			go func() { done <- m.cmd.Wait() }()
			select {
			case <-done:
			case <-time.After(4 * time.Second):
				_ = m.cmd.Process.Kill()
			}
		}
	}
	m.cmd = nil
	m.owned = false
}

// Status queries /v1/models to report server health and active model.
func (m *ServerManager) Status() ServerStatus {
	owned := false
	if m.mu.TryLock() {
		owned = m.owned
		m.mu.Unlock()
	}
	st := ServerStatus{
		BaseURL:      m.baseURL,
		Models:       []string{ModelE4B, Model26B},
		ModelsIni:    m.ModelsIni(),
		OwnedProcess: owned,
	}
	req, err := http.NewRequest(http.MethodGet, m.baseURL+"/v1/models", nil)
	if err != nil {
		return st
	}
	hc := &http.Client{Timeout: 2 * time.Second}
	resp, err := hc.Do(req)
	if err != nil {
		return st
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return st
	}

	var parsed struct {
		Data []struct {
			ID     string `json:"id"`
			Status struct {
				Value string `json:"value"`
			} `json:"status"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return st
	}
	st.Online = true
	models := make([]string, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		models = append(models, item.ID)
		if item.Status.Value == "loaded" {
			st.LoadedModel = item.ID
		}
	}
	if len(models) > 0 {
		st.Models = models
	}
	return st
}

func (m *ServerManager) isAlive() bool {
	hc := &http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := hc.Get(m.baseURL + "/v1/models")
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func findBinary(name string, fallbacks ...string) string {
	candidates := []string{name}
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(name), ".exe") {
		candidates = append([]string{name + ".exe"}, candidates...)
	}
	for _, c := range candidates {
		if p, err := exec.LookPath(c); err == nil {
			return p
		}
	}
	for _, fb := range fallbacks {
		if _, err := os.Stat(fb); err == nil {
			return fb
		}
	}
	return name
}
