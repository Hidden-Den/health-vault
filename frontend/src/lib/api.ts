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
  ChatThread,
  Document,
  HealthCase,
  OverviewStats,
  SearchResult,
  Settings,
  VoiceNote,
} from "../../bindings/health-vault/store/models";

export type {
  Biomarker,
  BiomarkerSummary,
  ChatMessage,
  ChatThread,
  Document,
  DocumentPreview,
  DroppedImportResult,
  HealthCase,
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
  importDocumentFileToCase: (path: string, model: string, caseId: number) =>
    VaultService.ImportDocumentFileToCase(path, model, caseId),
  importDocumentText: (text: string, model: string) => VaultService.ImportDocumentText(text, model),
  importDocumentTextToCase: (text: string, model: string, caseId: number) =>
    VaultService.ImportDocumentTextToCase(text, model, caseId),
  importDroppedFile: (path: string, model: string) => VaultService.ImportDroppedFile(path, model),
  importDroppedFileToCase: (path: string, model: string, caseId: number) =>
    VaultService.ImportDroppedFileToCase(path, model, caseId),
  deepExplainDocument: (docId: number, model: string) => VaultService.DeepExplainDocument(docId, model),
  getDocumentOriginalPreview: (docId: number) =>
    VaultService.GetDocumentOriginalPreview(docId).then((p) => ({
      ...p,
      pages: p?.pages ?? [],
    })),
  openDocumentOriginal: (docId: number) => VaultService.OpenDocumentOriginal(docId),
  searchArchive: (query: string) =>
    VaultService.SearchArchive(query).then((r) => ({
      cases: r?.cases ?? [],
      chat_threads: r?.chat_threads ?? [],
      documents: r?.documents ?? [],
      biomarkers: r?.biomarkers ?? [],
      voice_notes: r?.voice_notes ?? [],
    })),
  upsertBiomarker: (b: Biomarker) => VaultService.UpsertBiomarker(b),
  deleteBiomarker: (id: number) => VaultService.DeleteBiomarker(id),
  listBiomarkerCatalog: () => VaultService.ListBiomarkerCatalog().then((r) => r ?? []),
  getBiomarkerTrend: (canon: string) => VaultService.GetBiomarkerTrend(canon).then((r) => r ?? []),
  recordVoiceNote: (wavB64: string) => VaultService.RecordVoiceNote(wavB64),
  recordVoiceNoteToCase: (wavB64: string, caseId: number) =>
    VaultService.RecordVoiceNoteToCase(wavB64, caseId),
  importVoiceFile: (path: string) => VaultService.ImportVoiceFile(path),
  importVoiceFileToCase: (path: string, caseId: number) =>
    VaultService.ImportVoiceFileToCase(path, caseId),
  listVoiceNotes: () => VaultService.ListVoiceNotes().then((r) => r ?? []),
  listVoiceNotesByCase: (caseId: number) =>
    VaultService.ListVoiceNotesByCase(caseId).then((r) => r ?? []),
  deleteVoiceNote: (id: number) => VaultService.DeleteVoiceNote(id),
  listCases: () => VaultService.ListCases().then((r) => r ?? []),
  createCase: (title: string, description: string, startedAt: string) =>
    VaultService.CreateCase(title, description, startedAt),
  updateCase: (
    id: number,
    title: string,
    description: string,
    status: string,
    startedAt: string,
    endedAt: string
  ) => VaultService.UpdateCase(id, title, description, status, startedAt, endedAt),
  deleteCase: (id: number) => VaultService.DeleteCase(id),
  setDocumentCase: (docId: number, caseId: number) => VaultService.SetDocumentCase(docId, caseId),
  setVoiceNoteCase: (noteId: number, caseId: number) => VaultService.SetVoiceNoteCase(noteId, caseId),
  listDocumentsByCase: (caseId: number, docType: string) =>
    VaultService.ListDocumentsByCase(caseId, docType).then((r) => r ?? []),
  listChatThreads: (caseId: number, includeAll: boolean) =>
    VaultService.ListChatThreads(caseId, includeAll).then((r) => r ?? []),
  createChatThread: (caseId: number, title: string, includeGlobal: boolean) =>
    VaultService.CreateChatThread(caseId, title, includeGlobal),
  updateChatThread: (id: number, title: string, includeGlobal: boolean) =>
    VaultService.UpdateChatThread(id, title, includeGlobal),
  deleteChatThread: (id: number) => VaultService.DeleteChatThread(id),
  listThreadMessages: (threadId: number) =>
    VaultService.ListThreadMessages(threadId).then((r) => r ?? []),
  clearThreadMessages: (threadId: number) => VaultService.ClearThreadMessages(threadId),
  sendThreadMessage: (threadId: number, text: string, model: string, thinking: boolean) =>
    VaultService.SendThreadMessage(threadId, text, model, thinking),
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
