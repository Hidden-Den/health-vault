package llm

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModelManagerDownloadResumeAndDelete(t *testing.T) {
	payloadA := bytes.Repeat([]byte("A"), 2048)
	payloadB := bytes.Repeat([]byte("B"), 1024)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data []byte
		switch r.URL.Path {
		case "/model.gguf":
			data = payloadA
		case "/mmproj.gguf":
			data = payloadB
		default:
			http.NotFound(w, r)
			return
		}
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
			w.WriteHeader(http.StatusOK)
			return
		}
		if rng := r.Header.Get("Range"); strings.HasPrefix(rng, "bytes=") {
			var start int
			_, _ = fmt.Sscanf(rng, "bytes=%d-", &start)
			if start >= 0 && start < len(data) {
				w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)-start))
				w.WriteHeader(http.StatusPartialContent)
				_, _ = w.Write(data[start:])
				return
			}
		}
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}))
	defer srv.Close()

	dataDir := t.TempDir()
	var events []ModelDownloadEvent
	mgr := NewModelManager(dataDir, func(ev ModelDownloadEvent) {
		events = append(events, ev)
	})
	mgr.SetSpecs([]ModelSpec{
		{
			ID:            ModelE4B,
			Name:          "MedGemma 2 E4B",
			Quant:         "UD-Q6_K_XL",
			Role:          "test",
			SizeLabel:     "3 KB",
			Subdir:        "e4b",
			CtxSize:       32768,
			LoadOnStartup: true,
			Files: []ModelFileSpec{
				{Name: "model.gguf", URL: srv.URL + "/model.gguf"},
				{Name: "mmproj.gguf", URL: srv.URL + "/mmproj.gguf"},
			},
		},
	})

	// Pre-seed partial file to exercise Range resume
	partDir := filepath.Join(dataDir, "models", "e4b")
	if err := os.MkdirAll(partDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(partDir, "model.gguf.part"), payloadA[:512], 0o644); err != nil {
		t.Fatal(err)
	}

	if err := mgr.DownloadModel(context.Background(), ModelE4B); err != nil {
		t.Fatalf("DownloadModel: %v", err)
	}

	gotA, err := os.ReadFile(filepath.Join(partDir, "model.gguf"))
	if err != nil || !bytes.Equal(gotA, payloadA) {
		t.Fatalf("model.gguf mismatch after resume (err=%v, len=%d)", err, len(gotA))
	}
	gotB, err := os.ReadFile(filepath.Join(partDir, "mmproj.gguf"))
	if err != nil || !bytes.Equal(gotB, payloadB) {
		t.Fatalf("mmproj.gguf mismatch (err=%v, len=%d)", err, len(gotB))
	}

	iniBytes, err := os.ReadFile(filepath.Join(dataDir, "models.ini"))
	if err != nil {
		t.Fatalf("models.ini missing: %v", err)
	}
	if !strings.Contains(string(iniBytes), "[medgemma-2-e4b]") {
		t.Fatalf("models.ini missing section: %s", string(iniBytes))
	}

	models := mgr.ListModels()
	if len(models) != 1 || !models[0].Installed || !models[0].Managed {
		t.Fatalf("expected installed managed model, got %+v", models)
	}

	if err := mgr.DeleteModel(ModelE4B); err != nil {
		t.Fatalf("DeleteModel: %v", err)
	}
	if mgr.ListModels()[0].Installed {
		t.Fatalf("expected model to be uninstalled after DeleteModel")
	}
}
