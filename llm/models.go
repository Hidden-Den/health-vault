package llm

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ModelFileSpec describes a single downloadable GGUF artifact for a model pack.
type ModelFileSpec struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// ModelSpec defines a supported MedGemma 2 model pack.
type ModelSpec struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Quant         string          `json:"quant"`
	Role          string          `json:"role"`
	SizeLabel     string          `json:"size_label"`
	Subdir        string          `json:"subdir"`
	CtxSize       int             `json:"ctx_size"`
	LoadOnStartup bool            `json:"load_on_startup"`
	Files         []ModelFileSpec `json:"files"`
}

// ModelInfo describes installation and active download state for a model pack.
type ModelInfo struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Quant       string  `json:"quant"`
	Role        string  `json:"role"`
	SizeLabel   string  `json:"size_label"`
	Installed   bool    `json:"installed"`
	Managed     bool    `json:"managed"`
	Downloading bool    `json:"downloading"`
	Percent     float64 `json:"percent"`
	BytesDone   int64   `json:"bytes_done"`
	BytesTotal  int64   `json:"bytes_total"`
	SpeedMBps   float64 `json:"speed_mbps"`
	LocalDir    string  `json:"local_dir"`
}

// ModelDownloadEvent is emitted during model downloads.
type ModelDownloadEvent struct {
	ModelID    string  `json:"model_id"`
	Status     string  `json:"status"` // downloading | done | cancelled | error | deleted
	FileName   string  `json:"file_name"`
	BytesDone  int64   `json:"bytes_done"`
	BytesTotal int64   `json:"bytes_total"`
	Percent    float64 `json:"percent"`
	SpeedMBps  float64 `json:"speed_mbps"`
	Error      string  `json:"error,omitempty"`
}

// DefaultModelSpecs returns the built-in ungated MedGemma 2 GGUF catalog.
func DefaultModelSpecs() []ModelSpec {
	return []ModelSpec{
		{
			ID:            ModelE4B,
			Name:          "MedGemma 2 E4B",
			Quant:         "UD-Q6_K_XL",
			Role:          "Разбор файлов, фото и голоса",
			SizeLabel:     "8.4 ГБ",
			Subdir:        "e4b",
			CtxSize:       32768,
			LoadOnStartup: true,
			Files: []ModelFileSpec{
				{
					Name: "medgemma-2-E4B-it-UD-Q6_K_XL.gguf",
					URL:  "https://huggingface.co/unsloth/medgemma-2-E4B-it-GGUF/resolve/main/medgemma-2-E4B-it-UD-Q6_K_XL.gguf",
				},
				{
					Name: "mmproj-F16.gguf",
					URL:  "https://huggingface.co/unsloth/medgemma-2-E4B-it-GGUF/resolve/main/mmproj-F16.gguf",
				},
			},
		},
		{
			ID:            Model26B,
			Name:          "MedGemma 2 26B-A4B",
			Quant:         "UD-Q3_K_XL",
			Role:          "Глубокий анализ и чат",
			SizeLabel:     "14.1 ГБ",
			Subdir:        "26b",
			CtxSize:       16384,
			LoadOnStartup: false,
			Files: []ModelFileSpec{
				{
					Name: "medgemma-2-26B-A4B-it-UD-Q3_K_XL.gguf",
					URL:  "https://huggingface.co/unsloth/medgemma-2-26B-A4B-it-GGUF/resolve/main/medgemma-2-26B-A4B-it-UD-Q3_K_XL.gguf",
				},
				{
					Name: "mmproj-F16.gguf",
					URL:  "https://huggingface.co/unsloth/medgemma-2-26B-A4B-it-GGUF/resolve/main/mmproj-F16.gguf",
				},
			},
		},
	}
}

type activeDownload struct {
	cancel     context.CancelFunc
	bytesDone  int64
	bytesTotal int64
	percent    float64
	speedMBps  float64
}

// ModelManager manages downloading, verifying, deleting, and configuring MedGemma 2 GGUF models.
type ModelManager struct {
	mu         sync.Mutex
	dataDir    string
	specs      []ModelSpec
	onProgress func(ModelDownloadEvent)
	active     map[string]*activeDownload
	httpClient *http.Client
}

// NewModelManager creates a ModelManager rooted at dataDir.
func NewModelManager(dataDir string, onProgress func(ModelDownloadEvent)) *ModelManager {
	return &ModelManager{
		dataDir:    dataDir,
		specs:      DefaultModelSpecs(),
		onProgress: onProgress,
		active:     map[string]*activeDownload{},
		httpClient: &http.Client{Timeout: 0},
	}
}

// SetSpecs overrides the model catalog (intended for unit tests).
func (m *ModelManager) SetSpecs(specs []ModelSpec) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.specs = specs
}

func (m *ModelManager) specByID(id string) (ModelSpec, bool) {
	for _, s := range m.specs {
		if s.ID == id {
			return s, true
		}
	}
	return ModelSpec{}, false
}

func (m *ModelManager) managedDir(sp ModelSpec) string {
	return filepath.Join(m.dataDir, "models", sp.Subdir)
}

func (m *ModelManager) resolveModelDir(sp ModelSpec) (dir string, installed bool, managed bool) {
	managedDir := m.managedDir(sp)
	if allFilesExist(managedDir, sp.Files) {
		return managedDir, true, true
	}
	candidates := []string{
		filepath.Join("models", sp.Subdir),
		filepath.Join("..", "models", sp.Subdir),
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "models", sp.Subdir),
			filepath.Join(exeDir, "../../../models", sp.Subdir),
		)
	}
	for _, c := range candidates {
		if allFilesExist(c, sp.Files) {
			abs, err := filepath.Abs(c)
			if err == nil {
				return abs, true, false
			}
			return c, true, false
		}
	}
	return managedDir, false, false
}

func allFilesExist(dir string, files []ModelFileSpec) bool {
	if len(files) == 0 {
		return false
	}
	for _, f := range files {
		st, err := os.Stat(filepath.Join(dir, f.Name))
		if err != nil || st.IsDir() || st.Size() == 0 {
			return false
		}
	}
	return true
}

// ListModels returns status for every model in the catalog.
func (m *ModelManager) ListModels() []ModelInfo {
	m.mu.Lock()
	specs := append([]ModelSpec(nil), m.specs...)
	m.mu.Unlock()

	out := make([]ModelInfo, 0, len(specs))
	for _, sp := range specs {
		dir, installed, managed := m.resolveModelDir(sp)
		info := ModelInfo{
			ID:        sp.ID,
			Name:      sp.Name,
			Quant:     sp.Quant,
			Role:      sp.Role,
			SizeLabel: sp.SizeLabel,
			Installed: installed,
			Managed:   managed,
			LocalDir:  dir,
		}
		m.mu.Lock()
		if dl, ok := m.active[sp.ID]; ok {
			info.Downloading = true
			info.BytesDone = dl.bytesDone
			info.BytesTotal = dl.bytesTotal
			info.Percent = dl.percent
			info.SpeedMBps = dl.speedMBps
		}
		m.mu.Unlock()
		out = append(out, info)
	}
	return out
}

// SyncModelsIni writes <dataDir>/models.ini for all installed models and returns its path.
func (m *ModelManager) SyncModelsIni() (string, error) {
	m.mu.Lock()
	specs := append([]ModelSpec(nil), m.specs...)
	m.mu.Unlock()

	var sb strings.Builder
	sb.WriteString("version = 1\n")
	installedCount := 0
	for _, sp := range specs {
		dir, installed, _ := m.resolveModelDir(sp)
		if !installed || len(sp.Files) < 2 {
			continue
		}
		installedCount++
		modelPath := filepath.Join(dir, sp.Files[0].Name)
		mmprojPath := filepath.Join(dir, sp.Files[1].Name)
		sb.WriteString("\n[")
		sb.WriteString(sp.ID)
		sb.WriteString("]\n")
		sb.WriteString("model = " + modelPath + "\n")
		sb.WriteString("mmproj = " + mmprojPath + "\n")
		sb.WriteString(fmt.Sprintf("ctx-size = %d\n", sp.CtxSize))
		sb.WriteString("batch-size = 2048\n")
		sb.WriteString("ubatch-size = 2048\n")
		sb.WriteString("temp = 1.0\n")
		sb.WriteString("top-p = 0.95\n")
		sb.WriteString("top-k = 64\n")
		sb.WriteString("min-p = 0.0\n")
		sb.WriteString(fmt.Sprintf("load-on-startup = %v\n", sp.LoadOnStartup))
	}
	iniPath := filepath.Join(m.dataDir, "models.ini")
	if installedCount == 0 {
		_ = os.Remove(iniPath)
		return "", nil
	}
	if err := os.MkdirAll(m.dataDir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(iniPath, []byte(sb.String()), 0o644); err != nil {
		return "", err
	}
	return iniPath, nil
}

// DownloadModel downloads all GGUF files for modelID with HTTP Range resume and progress events.
func (m *ModelManager) DownloadModel(ctx context.Context, modelID string) error {
	m.mu.Lock()
	sp, ok := m.specByID(modelID)
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("неизвестная модель: %s", modelID)
	}
	if _, busy := m.active[modelID]; busy {
		m.mu.Unlock()
		return fmt.Errorf("загрузка модели %s уже идёт", modelID)
	}
	dlCtx, cancel := context.WithCancel(ctx)
	dl := &activeDownload{cancel: cancel}
	m.active[modelID] = dl
	m.mu.Unlock()

	defer func() {
		cancel()
		m.mu.Lock()
		delete(m.active, modelID)
		m.mu.Unlock()
	}()

	targetDir := m.managedDir(sp)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		m.emit(ModelDownloadEvent{ModelID: modelID, Status: "error", Error: err.Error()})
		return err
	}

	sizes := make([]int64, len(sp.Files))
	var totalBytes int64
	for i, f := range sp.Files {
		sz := m.headContentLength(dlCtx, f.URL)
		sizes[i] = sz
		if sz > 0 {
			totalBytes += sz
		}
	}

	var completedPrior int64
	for i, f := range sp.Files {
		dst := filepath.Join(targetDir, f.Name)
		if st, err := os.Stat(dst); err == nil && !st.IsDir() && st.Size() > 0 {
			completedPrior += st.Size()
			continue
		}
		fileSize, err := m.downloadFileWithResume(dlCtx, modelID, f, dst, completedPrior, totalBytes, sizes[i], dl)
		if err != nil {
			status := "error"
			if dlCtx.Err() != nil {
				status = "cancelled"
			}
			m.emit(ModelDownloadEvent{ModelID: modelID, Status: status, FileName: f.Name, Error: err.Error()})
			return err
		}
		completedPrior += fileSize
	}

	if _, err := m.SyncModelsIni(); err != nil {
		m.emit(ModelDownloadEvent{ModelID: modelID, Status: "error", Error: err.Error()})
		return err
	}

	m.emit(ModelDownloadEvent{
		ModelID:    modelID,
		Status:     "done",
		BytesDone:  completedPrior,
		BytesTotal: completedPrior,
		Percent:    100,
	})
	return nil
}

// CancelDownload aborts an active model download.
func (m *ModelManager) CancelDownload(modelID string) {
	m.mu.Lock()
	dl, ok := m.active[modelID]
	m.mu.Unlock()
	if ok && dl.cancel != nil {
		dl.cancel()
	}
}

// DeleteModel removes locally downloaded managed files for modelID.
func (m *ModelManager) DeleteModel(modelID string) error {
	m.mu.Lock()
	sp, ok := m.specByID(modelID)
	_, busy := m.active[modelID]
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("неизвестная модель: %s", modelID)
	}
	if busy {
		return fmt.Errorf("сначала отмените загрузку модели")
	}
	dir := m.managedDir(sp)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	_, _ = m.SyncModelsIni()
	m.emit(ModelDownloadEvent{ModelID: modelID, Status: "deleted"})
	return nil
}

func (m *ModelManager) headContentLength(ctx context.Context, url string) int64 {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return 0
	}
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return 0
	}
	resp.Body.Close()
	if resp.ContentLength > 0 {
		return resp.ContentLength
	}
	return 0
}

func (m *ModelManager) downloadFileWithResume(
	ctx context.Context,
	modelID string,
	f ModelFileSpec,
	dst string,
	priorBytes int64,
	totalBytes int64,
	expectedFileBytes int64,
	dl *activeDownload,
) (int64, error) {
	partPath := dst + ".part"
	var offset int64
	if st, err := os.Stat(partPath); err == nil && !st.IsDir() {
		offset = st.Size()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return 0, err
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	flags := os.O_CREATE | os.O_WRONLY
	switch resp.StatusCode {
	case http.StatusPartialContent:
		flags |= os.O_APPEND
	case http.StatusOK:
		offset = 0
		flags |= os.O_TRUNC
		if expectedFileBytes == 0 && resp.ContentLength > 0 {
			totalBytes += resp.ContentLength
		}
	case http.StatusRequestedRangeNotSatisfiable:
		if expectedFileBytes > 0 && offset != expectedFileBytes {
			_ = os.Remove(partPath)
			return 0, fmt.Errorf("размер %s не совпадает (%d != %d)", f.Name, offset, expectedFileBytes)
		}
		if err := os.Rename(partPath, dst); err != nil {
			return 0, err
		}
		return offset, nil
	default:
		return 0, fmt.Errorf("HTTP %d для %s", resp.StatusCode, f.Name)
	}

	out, err := os.OpenFile(partPath, flags, 0o644)
	if err != nil {
		return 0, err
	}
	defer out.Close()

	if totalBytes == 0 {
		if cl := resp.Header.Get("Content-Length"); cl != "" {
			if n, err := strconv.ParseInt(cl, 10, 64); err == nil {
				totalBytes = priorBytes + offset + n
			}
		}
	}

	buf := make([]byte, 256*1024)
	writtenSession := int64(0)
	startedAt := time.Now()
	lastEmit := time.Time{}

	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				return 0, werr
			}
			offset += int64(n)
			writtenSession += int64(n)

			if time.Since(lastEmit) >= 250*time.Millisecond {
				lastEmit = time.Now()
				m.updateProgress(modelID, f.Name, priorBytes+offset, totalBytes, writtenSession, startedAt, dl)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return 0, rerr
		}
	}

	if err := out.Close(); err != nil {
		return 0, err
	}
	if expectedFileBytes > 0 && offset != expectedFileBytes {
		return 0, fmt.Errorf("неполная загрузка %s (%d из %d байт)", f.Name, offset, expectedFileBytes)
	}
	if err := os.Rename(partPath, dst); err != nil {
		return 0, err
	}
	m.updateProgress(modelID, f.Name, priorBytes+offset, totalBytes, writtenSession, startedAt, dl)
	return offset, nil
}

func (m *ModelManager) updateProgress(
	modelID, fileName string,
	done, total, sessionBytes int64,
	startedAt time.Time,
	dl *activeDownload,
) {
	pct := 0.0
	if total > 0 {
		pct = float64(done) / float64(total) * 100
		if pct > 100 {
			pct = 100
		}
	}
	elapsed := time.Since(startedAt).Seconds()
	speed := 0.0
	if elapsed > 0.05 {
		speed = float64(sessionBytes) / (1024 * 1024) / elapsed
	}

	m.mu.Lock()
	dl.bytesDone = done
	dl.bytesTotal = total
	dl.percent = pct
	dl.speedMBps = speed
	m.mu.Unlock()

	m.emit(ModelDownloadEvent{
		ModelID:    modelID,
		Status:     "downloading",
		FileName:   fileName,
		BytesDone:  done,
		BytesTotal: total,
		Percent:    pct,
		SpeedMBps:  speed,
	})
}

func (m *ModelManager) emit(ev ModelDownloadEvent) {
	if m.onProgress != nil {
		m.onProgress(ev)
	}
}
