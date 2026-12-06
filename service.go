package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"health-vault/applog"
	"health-vault/auth"
	"health-vault/ingest"
	"health-vault/llm"
	"health-vault/store"
)

// ProgressEvent is emitted to the frontend during long model operations.
type ProgressEvent struct {
	Stage   string `json:"stage"`
	Message string `json:"message"`
}

// LockStatus describes the current vault lock and biometric state.
type LockStatus struct {
	Enabled            bool `json:"enabled"`
	Locked             bool `json:"locked"`
	BiometricAvailable bool `json:"biometric_available"`
	BiometricEnabled   bool `json:"biometric_enabled"`
	TimeoutMin         int  `json:"timeout_min"`
}

// DroppedImportResult describes the outcome of importing an OS-dropped file.
type DroppedImportResult struct {
	Kind      string           `json:"kind"` // "document" | "voice"
	Document  *store.Document  `json:"document,omitempty"`
	VoiceNote *store.VoiceNote `json:"voice_note,omitempty"`
}

// VaultService is the Wails v3 singleton service exposed to the frontend.
type VaultService struct {
	app    *application.App
	store  *store.Store
	srv    *llm.ServerManager
	models *llm.ModelManager
	client *llm.Client
	log    *applog.Logger
	lockMu sync.Mutex
	locked bool
}

// NewVaultService creates the service container.
func NewVaultService() *VaultService {
	return &VaultService{
		srv: llm.NewServerManager("http://127.0.0.1:8080"),
	}
}

// ServiceStartup initializes SQLite, logging, and ensures local llama-server is ready.
func (s *VaultService) ServiceStartup(ctx context.Context, opts application.ServiceOptions) error {
	s.app = application.Get()
	dataDir, err := store.DefaultDataDir()
	if err != nil {
		return err
	}
	lg, err := applog.New(dataDir)
	if err != nil {
		return err
	}
	s.log = lg

	st, err := store.Open(dataDir)
	if err != nil {
		s.log.Error("startup", "open sqlite", err)
		return err
	}
	s.store = st
	s.models = llm.NewModelManager(dataDir, func(ev llm.ModelDownloadEvent) {
		if s.app != nil {
			s.app.Event.Emit("vault:model-download", ev)
		}
	})
	if iniPath, iniErr := s.models.SyncModelsIni(); iniErr == nil && iniPath != "" {
		s.srv.SetModelsIni(iniPath)
	}
	s.client = llm.NewClient(s.srv)
	s.lockMu.Lock()
	s.locked = st.GetLockConfig().Enabled
	s.lockMu.Unlock()
	s.log.Info("startup", "Health Vault initialized at "+dataDir)

	if os.Getenv("HEALTH_VAULT_SKIP_LLM_AUTOSTART") != "1" {
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			if err := s.srv.EnsureRunning(bgCtx); err != nil {
				s.log.Error("llm", "llama-server startup", err)
			}
			if s.app != nil {
				s.app.Event.Emit("vault:status", s.srv.Status())
			}
		}()
	}
	return nil
}

// ServiceShutdown cleanly closes SQLite and stops any owned llama-server process.
func (s *VaultService) ServiceShutdown() error {
	if s.srv != nil {
		s.srv.Shutdown()
	}
	if s.store != nil {
		return s.store.Close()
	}
	return nil
}

func (s *VaultService) emitProgress(stage, msg string) {
	if s.app != nil {
		s.app.Event.Emit("vault:progress", ProgressEvent{Stage: stage, Message: msg})
	}
}

func (s *VaultService) wrapErr(scope, msg string, err error) error {
	code := "ERR_0000"
	if s.log != nil {
		code = s.log.Error(scope, msg, err)
	}
	return fmt.Errorf("%s (%s): %w", msg, code, err)
}

// ListAvailableModels returns installation and download status for MedGemma 2 models.
func (s *VaultService) ListAvailableModels() []llm.ModelInfo {
	if s.models == nil {
		return []llm.ModelInfo{}
	}
	return s.models.ListModels()
}

// StartModelDownload begins downloading a MedGemma 2 model pack asynchronously.
func (s *VaultService) StartModelDownload(modelID string) error {
	if s.models == nil {
		return fmt.Errorf("менеджер моделей не инициализирован")
	}
	go func() {
		err := s.models.DownloadModel(context.Background(), modelID)
		if err != nil {
			if s.log != nil {
				s.log.Error("models", "download "+modelID, err)
			}
			return
		}
		if iniPath, iniErr := s.models.SyncModelsIni(); iniErr == nil && iniPath != "" {
			s.srv.SetModelsIni(iniPath)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if rerr := s.srv.Restart(ctx); rerr != nil && s.log != nil {
			s.log.Error("llm", "restart after download", rerr)
		}
		if s.app != nil {
			s.app.Event.Emit("vault:status", s.srv.Status())
		}
	}()
	return nil
}

// CancelModelDownload cancels an active model download.
func (s *VaultService) CancelModelDownload(modelID string) {
	if s.models != nil {
		s.models.CancelDownload(modelID)
	}
}

// DeleteDownloadedModel deletes locally managed files for a model pack.
func (s *VaultService) DeleteDownloadedModel(modelID string) error {
	if s.models == nil {
		return fmt.Errorf("менеджер моделей не инициализирован")
	}
	// Stop owned llama-server first so Windows releases open GGUF file handles.
	s.srv.Shutdown()
	if err := s.models.DeleteModel(modelID); err != nil {
		return s.wrapErr("models", "Не удалось удалить модель", err)
	}
	iniPath, iniErr := s.models.SyncModelsIni()
	if iniErr != nil {
		return s.wrapErr("models", "Не удалось обновить models.ini", iniErr)
	}
	s.srv.SetModelsIni(iniPath)
	if iniPath != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if rerr := s.srv.EnsureRunning(ctx); rerr != nil && s.log != nil {
			s.log.Error("llm", "restart after model delete", rerr)
		}
	}
	if s.app != nil {
		s.app.Event.Emit("vault:status", s.srv.Status())
	}
	return nil
}

// GetServerStatus returns llama-server status and available models.
func (s *VaultService) GetServerStatus() llm.ServerStatus {
	return s.srv.Status()
}

// RestartServer restarts local llama-server.
func (s *VaultService) RestartServer() (llm.ServerStatus, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := s.srv.Restart(ctx); err != nil {
		return s.srv.Status(), s.wrapErr("llm", "Не удалось перезапустить сервер моделей", err)
	}
	st := s.srv.Status()
	if s.app != nil {
		s.app.Event.Emit("vault:status", st)
	}
	return st, nil
}

func (s *VaultService) requireUnlocked() error {
	s.lockMu.Lock()
	locked := s.locked
	s.lockMu.Unlock()
	if locked {
		return fmt.Errorf("архив заблокирован (ERR_LOCKED)")
	}
	return nil
}

func (s *VaultService) lockStatusLocked(cfg store.LockConfig) LockStatus {
	return LockStatus{
		Enabled:            cfg.Enabled,
		Locked:             s.locked,
		BiometricAvailable: auth.BiometricAvailable(),
		BiometricEnabled:   cfg.Biometric,
		TimeoutMin:         cfg.TimeoutMin,
	}
}

// GetLockStatus returns the current lock and biometric status.
func (s *VaultService) GetLockStatus() LockStatus {
	cfg := s.store.GetLockConfig()
	s.lockMu.Lock()
	defer s.lockMu.Unlock()
	return s.lockStatusLocked(cfg)
}

// SetupVaultLock sets a passcode and enables vault locking.
func (s *VaultService) SetupVaultLock(passcode string, enableBiometric bool, timeoutMin int) (LockStatus, error) {
	salt, hash, err := auth.HashPasscode(passcode)
	if err != nil {
		return s.GetLockStatus(), err
	}
	if timeoutMin < 0 {
		timeoutMin = 0
	}
	cfg := store.LockConfig{
		Enabled:    true,
		Salt:       salt,
		Hash:       hash,
		Biometric:  enableBiometric && auth.BiometricAvailable(),
		TimeoutMin: timeoutMin,
	}
	if err := s.store.SaveLockConfig(cfg); err != nil {
		return s.GetLockStatus(), s.wrapErr("auth", "Ошибка сохранения пароля", err)
	}
	s.lockMu.Lock()
	s.locked = false
	defer s.lockMu.Unlock()
	return s.lockStatusLocked(cfg), nil
}

// UpdateLockOptions updates biometric and auto-lock timeout options.
func (s *VaultService) UpdateLockOptions(enableBiometric bool, timeoutMin int) (LockStatus, error) {
	if err := s.requireUnlocked(); err != nil {
		return s.GetLockStatus(), err
	}
	cfg := s.store.GetLockConfig()
	if !cfg.Enabled {
		return s.GetLockStatus(), fmt.Errorf("блокировка не включена")
	}
	if timeoutMin < 0 {
		timeoutMin = 0
	}
	cfg.Biometric = enableBiometric && auth.BiometricAvailable()
	cfg.TimeoutMin = timeoutMin
	if err := s.store.SaveLockConfig(cfg); err != nil {
		return s.GetLockStatus(), s.wrapErr("auth", "Ошибка обновления настроек защиты", err)
	}
	return s.GetLockStatus(), nil
}

// DisableVaultLock verifies the current passcode and disables vault locking.
func (s *VaultService) DisableVaultLock(passcode string) (LockStatus, error) {
	cfg := s.store.GetLockConfig()
	if !cfg.Enabled {
		return s.GetLockStatus(), nil
	}
	if !auth.VerifyPasscode(passcode, cfg.Salt, cfg.Hash) {
		return s.GetLockStatus(), fmt.Errorf("неверный пароль")
	}
	if err := s.store.SaveLockConfig(store.LockConfig{TimeoutMin: cfg.TimeoutMin}); err != nil {
		return s.GetLockStatus(), s.wrapErr("auth", "Ошибка отключения защиты", err)
	}
	s.lockMu.Lock()
	s.locked = false
	defer s.lockMu.Unlock()
	return s.lockStatusLocked(store.LockConfig{TimeoutMin: cfg.TimeoutMin}), nil
}

// LockVault locks the vault immediately when lock protection is enabled.
func (s *VaultService) LockVault() LockStatus {
	cfg := s.store.GetLockConfig()
	s.lockMu.Lock()
	defer s.lockMu.Unlock()
	if cfg.Enabled {
		s.locked = true
	}
	return s.lockStatusLocked(cfg)
}

// UnlockWithPasscode verifies the passcode and unlocks the vault.
func (s *VaultService) UnlockWithPasscode(passcode string) (LockStatus, error) {
	cfg := s.store.GetLockConfig()
	if !cfg.Enabled {
		s.lockMu.Lock()
		s.locked = false
		s.lockMu.Unlock()
		return s.GetLockStatus(), nil
	}
	if !auth.VerifyPasscode(passcode, cfg.Salt, cfg.Hash) {
		return s.GetLockStatus(), fmt.Errorf("неверный пароль")
	}
	s.lockMu.Lock()
	s.locked = false
	defer s.lockMu.Unlock()
	return s.lockStatusLocked(cfg), nil
}

// UnlockWithBiometric prompts macOS Touch ID / system authentication to unlock the vault.
func (s *VaultService) UnlockWithBiometric() (LockStatus, error) {
	cfg := s.store.GetLockConfig()
	if !cfg.Enabled {
		s.lockMu.Lock()
		s.locked = false
		s.lockMu.Unlock()
		return s.GetLockStatus(), nil
	}
	if !cfg.Biometric || !auth.BiometricAvailable() {
		return s.GetLockStatus(), fmt.Errorf("Touch ID отключён или недоступен")
	}
	if err := auth.EvaluateBiometric("Разблокировать архив Health Vault"); err != nil {
		return s.GetLockStatus(), err
	}
	s.lockMu.Lock()
	s.locked = false
	defer s.lockMu.Unlock()
	return s.lockStatusLocked(cfg), nil
}

// GetOverview returns summary stats and abnormal biomarkers.
func (s *VaultService) GetOverview() (store.OverviewStats, error) {
	if err := s.requireUnlocked(); err != nil {
		return store.OverviewStats{}, err
	}
	res, err := s.store.GetOverview()
	if err != nil {
		return store.OverviewStats{}, s.wrapErr("store", "Ошибка чтения обзора", err)
	}
	return res, nil
}

// LoadDemoData seeds 3 sample Russian lab reports.
func (s *VaultService) LoadDemoData() error {
	if err := s.requireUnlocked(); err != nil {
		return err
	}
	if err := s.store.LoadDemoData(); err != nil {
		return s.wrapErr("store", "Ошибка загрузки демо-данных", err)
	}
	return nil
}

// ListDocuments returns stored documents filtered by docType.
func (s *VaultService) ListDocuments(docType string) ([]store.Document, error) {
	if err := s.requireUnlocked(); err != nil {
		return nil, err
	}
	docs, err := s.store.ListDocuments(docType)
	if err != nil {
		return nil, s.wrapErr("store", "Ошибка списка документов", err)
	}
	return docs, nil
}

// GetDocument returns a document with all its biomarkers.
func (s *VaultService) GetDocument(id int64) (store.Document, error) {
	if err := s.requireUnlocked(); err != nil {
		return store.Document{}, err
	}
	doc, err := s.store.GetDocument(id)
	if err != nil {
		return store.Document{}, s.wrapErr("store", "Ошибка загрузки документа", err)
	}
	return doc, nil
}

// DeleteDocument removes a document by ID.
func (s *VaultService) DeleteDocument(id int64) error {
	if err := s.requireUnlocked(); err != nil {
		return err
	}
	if err := s.store.DeleteDocument(id); err != nil {
		return s.wrapErr("store", "Ошибка удаления документа", err)
	}
	return nil
}

// PickDocumentFile opens a native macOS file picker for PDF or images.
func (s *VaultService) PickDocumentFile() (string, error) {
	path, err := s.app.Dialog.OpenFile().
		SetTitle("Выберите анализ или выписку").
		AddFilter("Документы и снимки", "*.pdf;*.png;*.jpg;*.jpeg;*.webp;*.heic;*.txt").
		PromptForSingleSelection()
	if err != nil {
		return "", nil
	}
	return path, nil
}

// PickAudioFile opens a native macOS file picker for audio notes.
func (s *VaultService) PickAudioFile() (string, error) {
	path, err := s.app.Dialog.OpenFile().
		SetTitle("Выберите аудиозапись").
		AddFilter("Аудио", "*.wav;*.m4a;*.mp3;*.ogg;*.webm").
		PromptForSingleSelection()
	if err != nil {
		return "", nil
	}
	return path, nil
}

// ImportDocumentFile ingests a local PDF/image/text file, parses it with MedGemma 2, and saves to SQLite.
func (s *VaultService) ImportDocumentFile(filePath, model string) (store.Document, error) {
	if err := s.requireUnlocked(); err != nil {
		return store.Document{}, err
	}
	if strings.TrimSpace(filePath) == "" {
		return store.Document{}, fmt.Errorf("файл не выбран")
	}
	s.emitProgress("ingest", "Подготовка файла")
	prep, err := ingest.PrepareDocument(s.store.DataDir(), filePath)
	if err != nil {
		return store.Document{}, s.wrapErr("ingest", "Не удалось обработать файл", err)
	}
	return s.parseAndSave(model, prep.StoredPath, prep.ExtractedTxt, prep.ImagesB64)
}

// ImportDocumentText parses pasted text with MedGemma 2 and saves to SQLite.
func (s *VaultService) ImportDocumentText(text, model string) (store.Document, error) {
	if err := s.requireUnlocked(); err != nil {
		return store.Document{}, err
	}
	if strings.TrimSpace(text) == "" {
		return store.Document{}, fmt.Errorf("текст пустой")
	}
	return s.parseAndSave(model, "", text, nil)
}

func (s *VaultService) parseAndSave(model, sourcePath, rawText string, imagesB64 []string) (store.Document, error) {
	if model == "" {
		model = s.store.GetSettings().DefaultParse
	}
	s.emitProgress("llm", "Разбор показателей моделью "+model)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()

	parsed, err := s.client.ParseDocument(ctx, model, rawText, imagesB64)
	if err != nil {
		return store.Document{}, s.wrapErr("llm", "Ошибка разбора документа", err)
	}

	docDate := strings.TrimSpace(parsed.DocDate)
	if docDate == "" {
		docDate = time.Now().Format("2006-01-02")
	}
	title := strings.TrimSpace(parsed.Title)
	if title == "" {
		title = "Медицинский документ"
	}

	bms := make([]store.Biomarker, 0, len(parsed.Biomarkers))
	for _, b := range parsed.Biomarkers {
		bms = append(bms, store.Biomarker{
			CanonicalName: b.CanonicalName,
			DisplayName:   b.DisplayName,
			Value:         b.Value,
			Unit:          b.Unit,
			RefMin:        b.RefMin,
			RefMax:        b.RefMax,
			RefText:       b.RefText,
			Flag:          b.Flag,
		})
	}

	s.emitProgress("save", "Сохранение в архив")
	doc, err := s.store.CreateDocument(store.Document{
		Title:      title,
		DocType:    parsed.DocType,
		DocDate:    docDate,
		SourcePath: sourcePath,
		RawText:    rawText,
		SummaryRU:  parsed.SummaryRU,
		Questions:  parsed.Questions,
		ModelUsed:  model,
		Biomarkers: bms,
	})
	if err != nil {
		return store.Document{}, s.wrapErr("store", "Ошибка сохранения документа", err)
	}
	s.emitProgress("done", "Готово")
	return doc, nil
}

// ImportDroppedFile routes an OS-dropped file to document or audio ingestion.
func (s *VaultService) ImportDroppedFile(filePath, model string) (DroppedImportResult, error) {
	if err := s.requireUnlocked(); err != nil {
		return DroppedImportResult{}, err
	}
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filePath)))
	if ingest.IsAudioExt(ext) {
		vn, err := s.ImportVoiceFile(filePath)
		if err != nil {
			return DroppedImportResult{}, err
		}
		return DroppedImportResult{Kind: "voice", VoiceNote: &vn}, nil
	}
	if ingest.IsDocumentExt(ext) {
		doc, err := s.ImportDocumentFile(filePath, model)
		if err != nil {
			return DroppedImportResult{}, err
		}
		return DroppedImportResult{Kind: "document", Document: &doc}, nil
	}
	return DroppedImportResult{}, fmt.Errorf("неподдерживаемый формат файла: %s", ext)
}

// SearchArchive searches documents, biomarkers, and voice notes.
func (s *VaultService) SearchArchive(query string) (store.SearchResult, error) {
	if err := s.requireUnlocked(); err != nil {
		return store.SearchResult{}, err
	}
	res, err := s.store.SearchArchive(query)
	if err != nil {
		return store.SearchResult{}, s.wrapErr("store", "Ошибка поиска по архиву", err)
	}
	return res, nil
}

// GetDocumentOriginalPreview renders image pages or original text for a document.
func (s *VaultService) GetDocumentOriginalPreview(docID int64) (ingest.DocumentPreview, error) {
	if err := s.requireUnlocked(); err != nil {
		return ingest.DocumentPreview{}, err
	}
	doc, err := s.store.GetDocument(docID)
	if err != nil {
		return ingest.DocumentPreview{}, s.wrapErr("store", "Документ не найден", err)
	}
	prev, err := ingest.BuildDocumentPreview(s.store.DataDir(), doc.SourcePath, doc.RawText)
	if err != nil {
		return ingest.DocumentPreview{}, s.wrapErr("ingest", "Не удалось подготовить превью", err)
	}
	return prev, nil
}

// OpenDocumentOriginal opens the stored original file in the default macOS viewer.
func (s *VaultService) OpenDocumentOriginal(docID int64) error {
	if err := s.requireUnlocked(); err != nil {
		return err
	}
	doc, err := s.store.GetDocument(docID)
	if err != nil {
		return s.wrapErr("store", "Документ не найден", err)
	}
	safePath, err := ingest.ResolveStoredFile(s.store.DataDir(), doc.SourcePath)
	if err != nil {
		return s.wrapErr("ingest", "Исходный файл не найден", err)
	}
	if err := openOSPath(safePath); err != nil {
		return s.wrapErr("ingest", "Не удалось открыть файл", err)
	}
	return nil
}

func openOSPath(target string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", target).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", target).Start()
	default:
		return exec.Command("xdg-open", target).Start()
	}
}

// DeepExplainDocument runs a deeper clinical explanation using the selected model.
func (s *VaultService) DeepExplainDocument(docID int64, model string) (store.Document, error) {
	if err := s.requireUnlocked(); err != nil {
		return store.Document{}, err
	}
	doc, err := s.store.GetDocument(docID)
	if err != nil {
		return store.Document{}, s.wrapErr("store", "Документ не найден", err)
	}
	if model == "" {
		model = s.store.GetSettings().DefaultAnalyze
	}
	var trends strings.Builder
	for _, b := range doc.Biomarkers {
		pts, err := s.store.GetBiomarkerTrend(b.CanonicalName)
		if err == nil && len(pts) > 1 {
			trends.WriteString(fmt.Sprintf("- %s: ", b.DisplayName))
			for i, p := range pts {
				if i > 0 {
					trends.WriteString(" → ")
				}
				trends.WriteString(fmt.Sprintf("%g (%s)", p.Value, p.DocDate))
			}
			trends.WriteString("\n")
		}
	}

	s.emitProgress("llm", "Глубокий разбор моделью "+model)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	summary, qs, err := s.client.DeepExplainDocument(ctx, model, doc, trends.String())
	if err != nil {
		return store.Document{}, s.wrapErr("llm", "Ошибка глубокого разбора", err)
	}
	if err := s.store.UpdateDocumentSummary(docID, summary, qs, model); err != nil {
		return store.Document{}, s.wrapErr("store", "Ошибка обновления резюме", err)
	}
	s.emitProgress("done", "Готово")
	return s.store.GetDocument(docID)
}

// UpsertBiomarker saves inline edits or adds a new biomarker row.
func (s *VaultService) UpsertBiomarker(b store.Biomarker) (store.Biomarker, error) {
	if err := s.requireUnlocked(); err != nil {
		return store.Biomarker{}, err
	}
	res, err := s.store.UpsertBiomarker(b)
	if err != nil {
		return store.Biomarker{}, s.wrapErr("store", "Ошибка сохранения показателя", err)
	}
	return res, nil
}

// DeleteBiomarker deletes a biomarker row.
func (s *VaultService) DeleteBiomarker(id int64) error {
	if err := s.requireUnlocked(); err != nil {
		return err
	}
	if err := s.store.DeleteBiomarker(id); err != nil {
		return s.wrapErr("store", "Ошибка удаления показателя", err)
	}
	return nil
}

// ListBiomarkerCatalog returns tracked biomarkers for Trends.
func (s *VaultService) ListBiomarkerCatalog() ([]store.BiomarkerSummary, error) {
	if err := s.requireUnlocked(); err != nil {
		return nil, err
	}
	res, err := s.store.ListBiomarkerCatalog()
	if err != nil {
		return nil, s.wrapErr("store", "Ошибка каталога показателей", err)
	}
	return res, nil
}

// GetBiomarkerTrend returns time-series points for a biomarker.
func (s *VaultService) GetBiomarkerTrend(canonicalName string) ([]store.Biomarker, error) {
	if err := s.requireUnlocked(); err != nil {
		return nil, err
	}
	res, err := s.store.GetBiomarkerTrend(canonicalName)
	if err != nil {
		return nil, s.wrapErr("store", "Ошибка динамики показателя", err)
	}
	return res, nil
}

// RecordVoiceNote accepts base64 WAV audio from the microphone, transcribes via E4B, and saves.
func (s *VaultService) RecordVoiceNote(wavBase64 string) (store.VoiceNote, error) {
	if err := s.requireUnlocked(); err != nil {
		return store.VoiceNote{}, err
	}
	s.emitProgress("ingest", "Подготовка аудио")
	wavPath, err := ingest.SaveAudioBase64(s.store.DataDir(), wavBase64)
	if err != nil {
		return store.VoiceNote{}, s.wrapErr("ingest", "Ошибка обработки записи", err)
	}
	return s.transcribeAndSaveVoice(wavPath)
}

// ImportVoiceFile ingests an existing audio file, transcribes via E4B, and saves.
func (s *VaultService) ImportVoiceFile(filePath string) (store.VoiceNote, error) {
	if err := s.requireUnlocked(); err != nil {
		return store.VoiceNote{}, err
	}
	if strings.TrimSpace(filePath) == "" {
		return store.VoiceNote{}, fmt.Errorf("файл не выбран")
	}
	s.emitProgress("ingest", "Конвертация аудио")
	wavPath, err := ingest.PrepareAudioFile(s.store.DataDir(), filePath)
	if err != nil {
		return store.VoiceNote{}, s.wrapErr("ingest", "Ошибка конвертации аудио", err)
	}
	return s.transcribeAndSaveVoice(wavPath)
}

func (s *VaultService) transcribeAndSaveVoice(wavPath string) (store.VoiceNote, error) {
	s.emitProgress("llm", "Расшифровка аудио моделью E4B")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	parsed, err := s.client.TranscribeVoiceNote(ctx, wavPath)
	if err != nil {
		return store.VoiceNote{}, s.wrapErr("llm", "Ошибка расшифровки аудио", err)
	}
	vn, err := s.store.AddVoiceNote(store.VoiceNote{
		AudioPath:  wavPath,
		Transcript: parsed.Transcript,
		Symptoms:   parsed.Symptoms,
		Severity:   parsed.Severity,
		SummaryRU:  parsed.SummaryRU,
		ModelUsed:  llm.ModelE4B,
	})
	if err != nil {
		return store.VoiceNote{}, s.wrapErr("store", "Ошибка сохранения заметки", err)
	}
	s.emitProgress("done", "Готово")
	return vn, nil
}

// ListVoiceNotes returns all voice symptom notes.
func (s *VaultService) ListVoiceNotes() ([]store.VoiceNote, error) {
	if err := s.requireUnlocked(); err != nil {
		return nil, err
	}
	res, err := s.store.ListVoiceNotes()
	if err != nil {
		return nil, s.wrapErr("store", "Ошибка загрузки заметок", err)
	}
	return res, nil
}

// DeleteVoiceNote removes a voice note.
func (s *VaultService) DeleteVoiceNote(id int64) error {
	if err := s.requireUnlocked(); err != nil {
		return err
	}
	return s.store.DeleteVoiceNote(id)
}

// ListChatMessages returns persisted chat history.
func (s *VaultService) ListChatMessages() ([]store.ChatMessage, error) {
	if err := s.requireUnlocked(); err != nil {
		return nil, err
	}
	return s.store.ListChatMessages()
}

// ClearChat clears chat history.
func (s *VaultService) ClearChat() error {
	if err := s.requireUnlocked(); err != nil {
		return err
	}
	return s.store.ClearChat()
}

// SendChatMessage sends a grounded question to the selected MedGemma 2 model.
func (s *VaultService) SendChatMessage(userText, model string, thinking bool) (store.ChatMessage, error) {
	if err := s.requireUnlocked(); err != nil {
		return store.ChatMessage{}, err
	}
	if strings.TrimSpace(userText) == "" {
		return store.ChatMessage{}, fmt.Errorf("пустое сообщение")
	}
	if model == "" {
		model = s.store.GetSettings().DefaultAnalyze
	}
	if _, err := s.store.AddChatMessage(store.ChatMessage{Role: "user", Content: userText}); err != nil {
		return store.ChatMessage{}, s.wrapErr("store", "Ошибка сохранения сообщения", err)
	}
	history, _ := s.store.ListChatMessages()
	vaultCtx, err := s.store.BuildVaultContext()
	if err != nil {
		return store.ChatMessage{}, s.wrapErr("store", "Ошибка сборки контекста", err)
	}

	s.emitProgress("llm", "Ответ готовит "+model)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	reply, err := s.client.ChatWithVault(ctx, model, thinking, history, vaultCtx, userText)
	if err != nil {
		return store.ChatMessage{}, s.wrapErr("llm", "Ошибка ответа модели", err)
	}
	saved, err := s.store.AddChatMessage(store.ChatMessage{
		Role:             "assistant",
		Content:          reply.Content,
		ReasoningContent: reply.ReasoningContent,
		ModelUsed:        model,
	})
	if err != nil {
		return store.ChatMessage{}, s.wrapErr("store", "Ошибка сохранения ответа", err)
	}
	s.emitProgress("done", "Готово")
	return saved, nil
}

// GetSettings returns user settings.
func (s *VaultService) GetSettings() store.Settings {
	return s.store.GetSettings()
}

// SaveSettings persists user settings.
func (s *VaultService) SaveSettings(st store.Settings) error {
	return s.store.SaveSettings(st)
}

// ExportBackupJSON saves an archive JSON export via native save dialog.
func (s *VaultService) ExportBackupJSON() (string, error) {
	if err := s.requireUnlocked(); err != nil {
		return "", err
	}
	data, err := s.store.ExportJSON()
	if err != nil {
		return "", s.wrapErr("store", "Ошибка экспорта", err)
	}
	target, err := s.app.Dialog.SaveFile().
		SetMessage("Экспорт архива Health Vault").
		SetFilename("health-vault-backup.json").
		PromptForSingleSelection()
	if err != nil || target == "" {
		return "", nil
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return "", s.wrapErr("store", "Ошибка записи файла", err)
	}
	return target, nil
}

// GetLogSummary returns recent diagnostic log lines.
func (s *VaultService) GetLogSummary() string {
	if s.log == nil {
		return ""
	}
	return s.log.Summary()
}

// DownloadLogs copies app.log to a user-chosen path.
func (s *VaultService) DownloadLogs() (string, error) {
	if s.log == nil {
		return "", nil
	}
	raw, err := os.ReadFile(s.log.LogPath())
	if err != nil {
		return "", s.wrapErr("log", "Лог ещё пуст", err)
	}
	target, err := s.app.Dialog.SaveFile().
		SetMessage("Сохранить диагностический лог").
		SetFilename(filepath.Base(s.log.LogPath())).
		PromptForSingleSelection()
	if err != nil || target == "" {
		return "", nil
	}
	if err := os.WriteFile(target, raw, 0o644); err != nil {
		return "", s.wrapErr("log", "Не удалось сохранить лог", err)
	}
	return target, nil
}

// OpenDataFolder opens the Health Vault data folder in the OS file manager.
func (s *VaultService) OpenDataFolder() {
	if s.store != nil {
		_ = openOSPath(s.store.DataDir())
	}
}

// OpenLogsFolder opens the logs folder in the OS file manager.
func (s *VaultService) OpenLogsFolder() {
	if s.log != nil {
		_ = openOSPath(s.log.LogsDir())
	}
}
