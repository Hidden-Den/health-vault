import { Events } from "@wailsio/runtime";
import { VaultService } from "../../bindings/health-vault";
import type {
  DroppedImportResult,
  LockStatus,
  ProgressEvent,
} from "../../bindings/health-vault/models";
import type { DocumentPreview } from "../../bindings/health-vault/ingest/models";
import type {
  ModelDownloadEvent,
  ModelInfo,
  ServerStatus,
} from "../../bindings/health-vault/llm/models";
import type {
  Biomarker,
  BiomarkerSummary,
  ChatMessage,
  Document,
  OverviewStats,
  SearchResult,
  Settings,
  VoiceNote,
} from "../../bindings/health-vault/store/models";

export type {
  Biomarker,
  BiomarkerSummary,
  ChatMessage,
  Document,
  DocumentPreview,
  DroppedImportResult,
  LockStatus,
  ModelDownloadEvent,
  ModelInfo,
  OverviewStats,
  ProgressEvent,
  SearchResult,
  ServerStatus,
  Settings,
  VoiceNote,
};

export type AppError = {
  message: string;
  code: string;
};

export function parseAppError(err: unknown): AppError {
  const raw = err instanceof Error ? err.message : String(err || "Неизвестная ошибка");
  const match = raw.match(/(ERR_[A-Za-z0-9]+)/);
  const code = match ? match[1] : "ERR_LOCAL";
  const clean = raw.replace(/\s*\(ERR_[A-Za-z0-9]+\)\s*/g, " ").trim();
  return { message: clean || raw, code };
}

export const api = {
  getServerStatus: () => VaultService.GetServerStatus(),
  restartServer: () => VaultService.RestartServer(),
  listAvailableModels: () => VaultService.ListAvailableModels().then((r) => r ?? []),
  startModelDownload: (modelId: string) => VaultService.StartModelDownload(modelId),
  cancelModelDownload: (modelId: string) => VaultService.CancelModelDownload(modelId),
  deleteDownloadedModel: (modelId: string) => VaultService.DeleteDownloadedModel(modelId),
  getOverview: () => VaultService.GetOverview(),
  loadDemoData: () => VaultService.LoadDemoData(),
  listDocuments: (docType: string) => VaultService.ListDocuments(docType).then((r) => r ?? []),
  getDocument: (id: number) => VaultService.GetDocument(id),
  deleteDocument: (id: number) => VaultService.DeleteDocument(id),
  pickDocumentFile: () => VaultService.PickDocumentFile(),
  pickAudioFile: () => VaultService.PickAudioFile(),
  importDocumentFile: (path: string, model: string) => VaultService.ImportDocumentFile(path, model),
  importDocumentText: (text: string, model: string) => VaultService.ImportDocumentText(text, model),
  importDroppedFile: (path: string, model: string) => VaultService.ImportDroppedFile(path, model),
  deepExplainDocument: (docId: number, model: string) => VaultService.DeepExplainDocument(docId, model),
  getDocumentOriginalPreview: (docId: number) =>
    VaultService.GetDocumentOriginalPreview(docId).then((p) => ({
      ...p,
      pages: p?.pages ?? [],
    })),
  openDocumentOriginal: (docId: number) => VaultService.OpenDocumentOriginal(docId),
  searchArchive: (query: string) =>
    VaultService.SearchArchive(query).then((r) => ({
      documents: r?.documents ?? [],
      biomarkers: r?.biomarkers ?? [],
      voice_notes: r?.voice_notes ?? [],
    })),
  upsertBiomarker: (b: Biomarker) => VaultService.UpsertBiomarker(b),
  deleteBiomarker: (id: number) => VaultService.DeleteBiomarker(id),
  listBiomarkerCatalog: () => VaultService.ListBiomarkerCatalog().then((r) => r ?? []),
  getBiomarkerTrend: (canon: string) => VaultService.GetBiomarkerTrend(canon).then((r) => r ?? []),
  recordVoiceNote: (wavB64: string) => VaultService.RecordVoiceNote(wavB64),
  importVoiceFile: (path: string) => VaultService.ImportVoiceFile(path),
  listVoiceNotes: () => VaultService.ListVoiceNotes().then((r) => r ?? []),
  deleteVoiceNote: (id: number) => VaultService.DeleteVoiceNote(id),
  listChatMessages: () => VaultService.ListChatMessages().then((r) => r ?? []),
  clearChat: () => VaultService.ClearChat(),
  sendChatMessage: (text: string, model: string, thinking: boolean) =>
    VaultService.SendChatMessage(text, model, thinking),
  getSettings: () => VaultService.GetSettings(),
  saveSettings: (s: Settings) => VaultService.SaveSettings(s),
  getLockStatus: () => VaultService.GetLockStatus(),
  setupVaultLock: (passcode: string, enableBiometric: boolean, timeoutMin: number) =>
    VaultService.SetupVaultLock(passcode, enableBiometric, timeoutMin),
  updateLockOptions: (enableBiometric: boolean, timeoutMin: number) =>
    VaultService.UpdateLockOptions(enableBiometric, timeoutMin),
  disableVaultLock: (passcode: string) => VaultService.DisableVaultLock(passcode),
  lockVault: () => VaultService.LockVault(),
  unlockWithPasscode: (passcode: string) => VaultService.UnlockWithPasscode(passcode),
  unlockWithBiometric: () => VaultService.UnlockWithBiometric(),
  exportBackupJSON: () => VaultService.ExportBackupJSON(),
  getLogSummary: () => VaultService.GetLogSummary(),
  downloadLogs: () => VaultService.DownloadLogs(),
  openDataFolder: () => VaultService.OpenDataFolder(),
  openLogsFolder: () => VaultService.OpenLogsFolder(),
  onProgress: (cb: (ev: ProgressEvent) => void) =>
    Events.On("vault:progress", (e: { data: ProgressEvent }) => cb(e.data)),
  onStatus: (cb: (st: ServerStatus) => void) =>
    Events.On("vault:status", (e: { data: ServerStatus }) => cb(e.data)),
  onModelDownload: (cb: (ev: ModelDownloadEvent) => void) =>
    Events.On("vault:model-download", (e: { data: ModelDownloadEvent }) => cb(e.data)),
  onFilesDropped: (cb: (paths: string[]) => void) =>
    Events.On("vault:files-dropped", (e: { data: string[] | null }) => cb(e.data ?? [])),
};
