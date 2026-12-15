import { useEffect, useRef, useState } from "react";
import { CaseDialog } from "./components/CaseDialog";
import { CaseView, type CaseSubTab } from "./components/CaseView";
import { ChatView } from "./components/ChatView";
import { CommandPalette } from "./components/CommandPalette";
import { DocumentsView } from "./components/DocumentsView";
import { ErrorToast } from "./components/ErrorToast";
import { Header, type NavTab } from "./components/Header";
import { ImportDialog } from "./components/ImportDialog";
import { OverviewView } from "./components/OverviewView";
import { SettingsDialog } from "./components/SettingsDialog";
import { Sidebar } from "./components/Sidebar";
import { TrendsView } from "./components/TrendsView";
import { VaultLockScreen } from "./components/VaultLockScreen";
import { VoiceView } from "./components/VoiceView";
import {
  api,
  parseAppError,
  type AppError,
  type HealthCase,
  type LockStatus,
  type OverviewStats,
  type ServerStatus,
  type Settings,
} from "./lib/api";
import { applyTheme, getStoredTheme, type ThemeMode } from "./lib/theme";
import {
  attachSplitResizer,
  SIDEBAR_DEFAULT_WIDTH,
  SIDEBAR_MAX_WIDTH,
  SIDEBAR_MIN_WIDTH,
} from "./lib/splitResizer";
import { UIZoomController } from "./lib/zoom";

export default function App() {
  const [tab, setTab] = useState<NavTab>("overview");
  const [overview, setOverview] = useState<OverviewStats | null>(null);
  const [loading, setLoading] = useState(true);
  const [status, setStatus] = useState<ServerStatus | null>(null);
  const [progressMsg, setProgressMsg] = useState("");
  const [selectedDocId, setSelectedDocId] = useState<number | null>(null);
  const [selectedCanon, setSelectedCanon] = useState<string | null>(null);
  const [refreshTick, setRefreshTick] = useState(0);
  const [error, setError] = useState<AppError | null>(null);

  const [importOpen, setImportOpen] = useState(false);
  const [cmdOpen, setCmdOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);

  const [settings, setSettings] = useState<Settings>({
    theme: getStoredTheme(),
    default_parse: "medgemma-2-e4b",
    default_analyze: "medgemma-2-26b-a4b",
    enable_thinking: true,
  });

  const [chatModel, setChatModel] = useState("medgemma-2-26b-a4b");
  const [chatThinking, setChatThinking] = useState(true);
  const [cases, setCases] = useState<HealthCase[]>([]);
  const [activeCaseId, setActiveCaseId] = useState<number | null>(null);
  const [caseSubTab, setCaseSubTab] = useState<CaseSubTab>("chats");
  const [selectedThreadId, setSelectedThreadId] = useState<number | null>(null);
  const [caseDialogOpen, setCaseDialogOpen] = useState(false);
  const [editingCase, setEditingCase] = useState<HealthCase | null>(null);
  const [lockStatus, setLockStatus] = useState<LockStatus>({
    enabled: false,
    locked: false,
    biometric_available: false,
    biometric_enabled: false,
    timeout_min: 5,
  });
  const [lockReady, setLockReady] = useState(false);
  const [dragOver, setDragOver] = useState(false);
  const dragDepthRef = useRef(0);

  const [zoomPct, setZoomPct] = useState(100);
  const [zoomPillVisible, setZoomPillVisible] = useState(false);
  const zoomCtrlRef = useRef<UIZoomController | null>(null);
  const zoomTimerRef = useRef<number | null>(null);
  const sidebarRef = useRef<HTMLElement | null>(null);
  const splitShellRef = useRef<HTMLDivElement | null>(null);
  const splitHandleRef = useRef<HTMLDivElement | null>(null);

  const triggerRefresh = () => setRefreshTick((t) => t + 1);
  const handleError = (err: unknown) => setError(parseAppError(err));

  useEffect(() => {
    const ctrl = new UIZoomController({
      onChange: (pct) => {
        setZoomPct(pct);
        setZoomPillVisible(true);
        if (zoomTimerRef.current) window.clearTimeout(zoomTimerRef.current);
        zoomTimerRef.current = window.setTimeout(() => setZoomPillVisible(false), 1200);
      },
    });
    zoomCtrlRef.current = ctrl;
    setZoomPct(Math.round(ctrl.zoom * 100));
    const unbind = ctrl.bind();
    return () => {
      unbind();
      if (zoomTimerRef.current) window.clearTimeout(zoomTimerRef.current);
    };
  }, []);

  useEffect(() => {
    const sidebar = sidebarRef.current;
    const shell = splitShellRef.current;
    const handle = splitHandleRef.current;
    if (!sidebar || !shell || !handle) return;
    return attachSplitResizer({ sidebar, shell, handle });
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!(e.metaKey || e.ctrlKey)) return;
      const k = e.key.toLowerCase();
      if (k === "k" && !lockStatus.locked) {
        e.preventDefault();
        setCmdOpen((v) => !v);
      } else if (k === "n" && !lockStatus.locked) {
        e.preventDefault();
        setImportOpen(true);
      } else if (e.key === "," && !lockStatus.locked) {
        e.preventDefault();
        setSettingsOpen(true);
      } else if (k === "l" && lockStatus.enabled && !lockStatus.locked) {
        e.preventDefault();
        void handleLockVault();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [lockStatus.enabled, lockStatus.locked]);

  useEffect(() => {
    api.getServerStatus().then(setStatus).catch(() => {});
    api
      .getSettings()
      .then((st) => {
        setSettings(st);
        setChatModel(st.default_analyze || "medgemma-2-26b-a4b");
        setChatThinking(st.enable_thinking);
        applyTheme((st.theme as ThemeMode) || "system");
      })
      .catch(() => {});
    api
      .getLockStatus()
      .then(setLockStatus)
      .catch(() => {})
      .finally(() => setLockReady(true));

    const offProg = api.onProgress((ev) => {
      if (ev.stage === "done") setProgressMsg("");
      else setProgressMsg(ev.message);
    });
    const offStatus = api.onStatus((st) => setStatus(st));
    return () => {
      offProg();
      offStatus();
    };
  }, []);

  useEffect(() => {
    if (!lockReady || lockStatus.locked) return;
    setLoading(true);
    api
      .getOverview()
      .then(setOverview)
      .catch(handleError)
      .finally(() => setLoading(false));
    api.listCases().then(setCases).catch(() => {});
  }, [refreshTick, lockReady, lockStatus.locked]);

  useEffect(() => {
    if (!lockStatus.enabled || lockStatus.locked || lockStatus.timeout_min <= 0) return;
    let timer = 0;
    const reset = () => {
      window.clearTimeout(timer);
      timer = window.setTimeout(() => {
        void handleLockVault();
      }, lockStatus.timeout_min * 60 * 1000);
    };
    reset();
    window.addEventListener("pointerdown", reset);
    window.addEventListener("keydown", reset);
    return () => {
      window.clearTimeout(timer);
      window.removeEventListener("pointerdown", reset);
      window.removeEventListener("keydown", reset);
    };
  }, [lockStatus.enabled, lockStatus.locked, lockStatus.timeout_min]);

  useEffect(() => {
    const offDrop = api.onFilesDropped(async (paths) => {
      dragDepthRef.current = 0;
      setDragOver(false);
      if (lockStatus.locked || !paths?.length) return;
      for (const p of paths) {
        try {
          const scopedCaseId = tab === "case" && activeCaseId ? activeCaseId : 0;
          const res = await api.importDroppedFileToCase(p, settings.default_parse, scopedCaseId);
          triggerRefresh();
          if (res.kind === "voice") {
            if (scopedCaseId > 0) {
              setCaseSubTab("voice");
              setTab("case");
            } else {
              setTab("voice");
            }
          } else if (res.document) {
            setSelectedDocId(res.document.id);
            if (scopedCaseId > 0) {
              setCaseSubTab("docs");
              setTab("case");
            } else {
              setTab("documents");
            }
          }
        } catch (err) {
          handleError(err);
        }
      }
    });
    return () => offDrop();
  }, [lockStatus.locked, settings.default_parse, tab, activeCaseId]);

  const handleLoadDemo = async () => {
    try {
      await api.loadDemoData();
      triggerRefresh();
    } catch (e) {
      handleError(e);
    }
  };

  const handleSaveSettings = async (next: Settings) => {
    setSettings(next);
    try {
      await api.saveSettings(next);
    } catch (e) {
      handleError(e);
    }
  };

  const handleToggleTheme = () => {
    const order: ThemeMode[] = ["system", "light", "dark"];
    const next = order[(order.indexOf(settings.theme as ThemeMode) + 1) % order.length];
    applyTheme(next);
    void handleSaveSettings({ ...settings, theme: next });
  };

  const handleDeleteCase = async (id: number) => {
    try {
      await api.deleteCase(id);
      if (activeCaseId === id) {
        setActiveCaseId(null);
        setTab("overview");
      }
      triggerRefresh();
    } catch (e) {
      handleError(e);
    }
  };

  const handleLockVault = async () => {
    setCmdOpen(false);
    setImportOpen(false);
    setSettingsOpen(false);
    setCaseDialogOpen(false);
    try {
      const next = await api.lockVault();
      setLockStatus(next);
    } catch (e) {
      handleError(e);
    }
  };

  const activeCase = cases.find((c) => c.id === activeCaseId) ?? null;
  const hasDocs = (overview?.document_count ?? 0) > 0;

  if (lockReady && lockStatus.locked) {
    return (
      <VaultLockScreen
        status={lockStatus}
        onUnlocked={(next) => {
          setLockStatus(next);
          triggerRefresh();
        }}
      />
    );
  }

  return (
    <div
      data-file-drop-target="true"
      onDragEnter={(e) => {
        if (e.dataTransfer?.types?.includes("Files")) {
          dragDepthRef.current += 1;
          setDragOver(true);
        }
      }}
      onDragOver={(e) => {
        if (e.dataTransfer?.types?.includes("Files")) {
          e.preventDefault();
        }
      }}
      onDragLeave={() => {
        dragDepthRef.current = Math.max(0, dragDepthRef.current - 1);
        if (dragDepthRef.current === 0) setDragOver(false);
      }}
      onDrop={() => {
        dragDepthRef.current = 0;
        setDragOver(false);
      }}
      className="h-full flex bg-window text-ink relative"
    >
      <Sidebar
        sidebarRef={sidebarRef}
        tab={tab}
        cases={cases}
        activeCaseId={activeCaseId}
        status={status}
        lockEnabled={lockStatus.enabled}
        zoomPct={zoomPct}
        onSelect={setTab}
        onSelectCase={(id) => {
          setActiveCaseId(id);
          setTab("case");
        }}
        onNewCase={() => {
          setEditingCase(null);
          setCaseDialogOpen(true);
        }}
        onOpenCommand={() => setCmdOpen(true)}
        onOpenSettings={() => setSettingsOpen(true)}
        onLockVault={handleLockVault}
        onZoomIn={() => zoomCtrlRef.current?.zoomIn()}
        onZoomOut={() => zoomCtrlRef.current?.zoomOut()}
        onZoomReset={() => zoomCtrlRef.current?.reset()}
        onZoomSet={(pct) => zoomCtrlRef.current?.set(pct / 100)}
      />

      <div className="p-2 pl-0 flex-1 min-w-0 min-h-0 flex">
        <div
          ref={splitShellRef}
          className="split-panel-shell flex flex-col"
          data-edge-active="false"
        >
          <div className="split-panel flex-1 flex flex-col min-w-0 min-h-0">
            <Header
              tab={tab}
              caseTitle={activeCase?.title}
              hasDocs={hasDocs}
              progressMsg={progressMsg}
              onOpenImport={() => setImportOpen(true)}
            />

            <main className="main-container flex-1 overflow-y-auto min-w-0 min-h-0">
              {tab === "overview" ? (
                <OverviewView
                  stats={overview}
                  loading={loading}
                  onOpenImport={() => setImportOpen(true)}
                  onLoadDemo={handleLoadDemo}
                  onOpenDocument={(id) => {
                    setSelectedDocId(id);
                    setTab("documents");
                  }}
                  onOpenTrend={(canon) => {
                    setSelectedCanon(canon);
                    setTab("trends");
                  }}
                />
              ) : null}

              {tab === "documents" ? (
                <DocumentsView
                  cases={cases}
                  selectedId={selectedDocId}
                  refreshTick={refreshTick}
                  onSelectId={setSelectedDocId}
                  onChanged={triggerRefresh}
                  onError={handleError}
                  onOpenImport={() => setImportOpen(true)}
                  onOpenTrend={(canon) => {
                    setSelectedCanon(canon);
                    setTab("trends");
                  }}
                />
              ) : null}

              {tab === "trends" ? (
                <TrendsView
                  selectedCanon={selectedCanon}
                  refreshTick={refreshTick}
                  onSelectCanon={setSelectedCanon}
                  onError={handleError}
                />
              ) : null}

              {tab === "voice" ? (
                <VoiceView
                  cases={cases}
                  refreshTick={refreshTick}
                  onChanged={triggerRefresh}
                  onError={handleError}
                />
              ) : null}

              {tab === "chat" ? (
                <ChatView
                  selectedThreadId={selectedThreadId}
                  refreshTick={refreshTick}
                  model={chatModel}
                  thinking={chatThinking}
                  onSelectThreadId={setSelectedThreadId}
                  onModelChange={setChatModel}
                  onThinkingChange={setChatThinking}
                  onChanged={triggerRefresh}
                  onError={handleError}
                />
              ) : null}

              {tab === "case" && activeCase ? (
                <CaseView
                  activeCase={activeCase}
                  cases={cases}
                  subTab={caseSubTab}
                  selectedDocId={selectedDocId}
                  selectedThreadId={selectedThreadId}
                  refreshTick={refreshTick}
                  chatModel={chatModel}
                  chatThinking={chatThinking}
                  onSubTabChange={setCaseSubTab}
                  onSelectDocId={setSelectedDocId}
                  onSelectThreadId={setSelectedThreadId}
                  onChatModelChange={setChatModel}
                  onChatThinkingChange={setChatThinking}
                  onEditCase={() => {
                    setEditingCase(activeCase);
                    setCaseDialogOpen(true);
                  }}
                  onDeleteCase={handleDeleteCase}
                  onOpenImport={() => setImportOpen(true)}
                  onOpenTrend={(canon) => {
                    setSelectedCanon(canon);
                    setTab("trends");
                  }}
                  onChanged={triggerRefresh}
                  onError={handleError}
                />
              ) : null}
            </main>
          </div>

          <div className="split-edge-glow" aria-hidden="true">
            <div className="split-edge-glow-beam" />
          </div>

          <div
            ref={splitHandleRef}
            className="split-resize-handle"
            role="separator"
            aria-orientation="vertical"
            aria-label="Изменить ширину боковой панели"
            aria-valuemin={SIDEBAR_MIN_WIDTH}
            aria-valuemax={SIDEBAR_MAX_WIDTH}
            aria-valuenow={SIDEBAR_DEFAULT_WIDTH}
            tabIndex={0}
          />
        </div>
      </div>

      <ImportDialog
        open={importOpen}
        defaultModel={settings.default_parse}
        defaultCaseId={tab === "case" ? activeCaseId : null}
        cases={cases}
        progressMsg={progressMsg}
        onClose={() => setImportOpen(false)}
        onImported={(doc) => {
          setSelectedDocId(doc.id);
          if (tab === "case" && doc.case_id && doc.case_id === activeCaseId) {
            setCaseSubTab("docs");
          } else {
            setTab("documents");
          }
          triggerRefresh();
        }}
        onError={handleError}
      />

      <CaseDialog
        open={caseDialogOpen}
        editing={editingCase}
        onClose={() => setCaseDialogOpen(false)}
        onSaved={(saved) => {
          setActiveCaseId(saved.id);
          setTab("case");
          triggerRefresh();
        }}
        onError={handleError}
      />

      <CommandPalette
        open={cmdOpen}
        lockEnabled={lockStatus.enabled}
        onClose={() => setCmdOpen(false)}
        onNavigate={setTab}
        onSelectCase={(id) => {
          setActiveCaseId(id);
          setTab("case");
        }}
        onSelectThread={(threadId, cId) => {
          setSelectedThreadId(threadId);
          if (cId) {
            setActiveCaseId(cId);
            setCaseSubTab("chats");
            setTab("case");
          } else {
            setTab("chat");
          }
        }}
        onNewCase={() => {
          setEditingCase(null);
          setCaseDialogOpen(true);
        }}
        onSelectDocument={(id) => {
          setSelectedDocId(id);
          setTab("documents");
        }}
        onSelectTrend={(canon) => {
          setSelectedCanon(canon);
          setTab("trends");
        }}
        onOpenImport={() => setImportOpen(true)}
        onOpenSettings={() => setSettingsOpen(true)}
        onToggleTheme={handleToggleTheme}
        onLockVault={handleLockVault}
      />

      <SettingsDialog
        open={settingsOpen}
        settings={settings}
        status={status}
        lockStatus={lockStatus}
        onClose={() => setSettingsOpen(false)}
        onSaveSettings={handleSaveSettings}
        onThemeChange={applyTheme}
        onStatusUpdated={setStatus}
        onLockStatusChange={setLockStatus}
        onError={handleError}
      />

      {dragOver ? (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/35 backdrop-blur-sm pointer-events-none">
          <div className="rounded-xl border border-hairline bg-panel px-6 py-4 text-center space-y-1 animate-surface-enter">
            <div className="text-sm font-semibold text-ink">Отпустите для импорта</div>
            <div className="text-xs text-ink-muted">PDF, фото анализа или аудиозаметка</div>
          </div>
        </div>
      ) : null}

      {zoomPillVisible ? (
        <div className="fixed bottom-4 left-1/2 -translate-x-1/2 z-50 px-3 py-1 rounded-full bg-ink text-canvas text-xs font-mono tabular-nums animate-surface-enter">
          {zoomPct}%
        </div>
      ) : null}

      <ErrorToast error={error} onDismiss={() => setError(null)} />
    </div>
  );
}
