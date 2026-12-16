import { Activity, FileText, FolderOpen, MessageSquare, Mic } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { api, type SearchResult } from "../lib/api";
import { useDialogModal } from "../lib/dialog";
import type { NavTab } from "./Header";

interface CommandPaletteProps {
  open: boolean;
  lockEnabled: boolean;
  onClose: () => void;
  onNavigate: (tab: NavTab) => void;
  onSelectCase: (caseId: number) => void;
  onSelectThread: (threadId: number, caseId: number | null) => void;
  onNewCase: () => void;
  onSelectDocument: (id: number) => void;
  onSelectTrend: (canon: string) => void;
  onOpenImport: () => void;
  onOpenSettings: () => void;
  onToggleTheme: () => void;
  onLockVault: () => void;
}

const EMPTY_SEARCH: SearchResult = {
  cases: [],
  chat_threads: [],
  documents: [],
  biomarkers: [],
  voice_notes: [],
};

export function CommandPalette({
  open,
  lockEnabled,
  onClose,
  onNavigate,
  onSelectCase,
  onSelectThread,
  onNewCase,
  onSelectDocument,
  onSelectTrend,
  onOpenImport,
  onOpenSettings,
  onToggleTheme,
  onLockVault,
}: CommandPaletteProps) {
  const ref = useRef<HTMLDialogElement | null>(null);
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<SearchResult>(EMPTY_SEARCH);

  useDialogModal(ref, open, onClose);

  useEffect(() => {
    if (open) {
      setQuery("");
      setResults(EMPTY_SEARCH);
    }
  }, [open]);

  useEffect(() => {
    const trimmed = query.trim();
    if (!open || trimmed.length < 2) {
      setResults(EMPTY_SEARCH);
      return;
    }
    const timer = window.setTimeout(() => {
      api
        .searchArchive(trimmed)
        .then(setResults)
        .catch(() => setResults(EMPTY_SEARCH));
    }, 120);
    return () => window.clearTimeout(timer);
  }, [query, open]);

  const commands = [
    { label: "Добавить документ", kbd: "⌘N", primary: true, run: () => onOpenImport() },
    { label: "Новая история", kbd: "", run: () => onNewCase() },
    { label: "Обзор", kbd: "", run: () => onNavigate("overview") },
    { label: "Документы", kbd: "", run: () => onNavigate("documents") },
    { label: "Динамика", kbd: "", run: () => onNavigate("trends") },
    { label: "Голос", kbd: "", run: () => onNavigate("voice") },
    { label: "Чаты", kbd: "", run: () => onNavigate("chat") },
    { label: "Сменить тему", kbd: "", run: () => onToggleTheme() },
    ...(lockEnabled ? [{ label: "Запереть архив", kbd: "⌘L", run: () => onLockVault() }] : []),
    { label: "Настройки", kbd: "⌘,", run: () => onOpenSettings() },
  ].filter((a) => a.label.toLowerCase().includes(query.toLowerCase().trim()));

  const caseHits = results.cases ?? [];
  const threadHits = results.chat_threads ?? [];
  const docHits = results.documents ?? [];
  const bmHits = results.biomarkers ?? [];
  const vnHits = results.voice_notes ?? [];
  const hasArchiveHits =
    caseHits.length > 0 ||
    threadHits.length > 0 ||
    docHits.length > 0 ||
    bmHits.length > 0 ||
    vnHits.length > 0;

  return (
    <dialog
      ref={ref}
      onClose={onClose}
      aria-label="Поиск и команды"
      className="w-full max-w-lg rounded-xl bg-panel border border-hairline p-0 text-ink animate-surface-enter"
    >
      <div className="flex items-center min-h-12 px-3 border-b border-subtle gap-2">
        <input
          type="text"
          autoFocus
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Поиск по архиву и командам..."
          className="w-full min-w-0 text-sm bg-transparent outline-none text-ink placeholder:text-ink-faint"
        />
        <kbd className="shrink-0 px-1.5 py-0.5 text-[10px] font-mono rounded border border-hairline text-ink-muted">
          Esc
        </kbd>
      </div>

      <div className="max-h-80 overflow-y-auto p-1.5 space-y-2">
        {caseHits.length > 0 ? (
          <div className="space-y-0.5">
            <div className="px-2.5 pt-1 text-[10px] font-medium uppercase tracking-wider text-ink-faint">
              Истории
            </div>
            {caseHits.slice(0, 5).map((c) => (
              <button
                key={`case-${c.id}`}
                type="button"
                onClick={() => {
                  onClose();
                  onSelectCase(c.id);
                }}
                className="w-full flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg text-xs text-ink hover:bg-paper pressable"
              >
                <span className="flex items-center gap-2 min-w-0">
                  <FolderOpen className="w-3.5 h-3.5 text-ink-muted shrink-0" />
                  <span className="truncate">{c.title}</span>
                </span>
                <span className="text-[11px] text-ink-muted tabular-nums shrink-0">{c.started_at}</span>
              </button>
            ))}
          </div>
        ) : null}

        {threadHits.length > 0 ? (
          <div className="space-y-0.5">
            <div className="px-2.5 pt-1 text-[10px] font-medium uppercase tracking-wider text-ink-faint">
              Чаты
            </div>
            {threadHits.slice(0, 5).map((t) => (
              <button
                key={`th-${t.id}`}
                type="button"
                onClick={() => {
                  onClose();
                  onSelectThread(t.id, t.case_id ?? null);
                }}
                className="w-full flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg text-xs text-ink hover:bg-paper pressable"
              >
                <span className="flex items-center gap-2 min-w-0">
                  <MessageSquare className="w-3.5 h-3.5 text-ink-muted shrink-0" />
                  <span className="truncate">{t.title}</span>
                </span>
                {t.case_title ? (
                  <span className="text-[11px] text-ink-muted truncate max-w-28 shrink-0">
                    {t.case_title}
                  </span>
                ) : null}
              </button>
            ))}
          </div>
        ) : null}

        {docHits.length > 0 ? (
          <div className="space-y-0.5">
            <div className="px-2.5 pt-1 text-[10px] font-medium uppercase tracking-wider text-ink-faint">
              Документы
            </div>
            {docHits.slice(0, 5).map((d) => (
              <button
                key={`doc-${d.id}`}
                type="button"
                onClick={() => {
                  onClose();
                  onSelectDocument(d.id);
                }}
                className="w-full flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg text-xs text-ink hover:bg-paper pressable"
              >
                <span className="flex items-center gap-2 min-w-0">
                  <FileText className="w-3.5 h-3.5 text-ink-muted shrink-0" />
                  <span className="truncate">{d.title}</span>
                </span>
                <span className="text-[11px] text-ink-muted tabular-nums shrink-0">{d.doc_date}</span>
              </button>
            ))}
          </div>
        ) : null}

        {bmHits.length > 0 ? (
          <div className="space-y-0.5">
            <div className="px-2.5 pt-1 text-[10px] font-medium uppercase tracking-wider text-ink-faint">
              Показатели
            </div>
            {bmHits.slice(0, 6).map((b) => (
              <button
                key={`bm-${b.id}`}
                type="button"
                onClick={() => {
                  onClose();
                  onSelectTrend(b.canonical_name);
                }}
                className="w-full flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg text-xs text-ink hover:bg-paper pressable"
              >
                <span className="flex items-center gap-2 min-w-0">
                  <Activity className="w-3.5 h-3.5 text-ink-muted shrink-0" />
                  <span className="truncate">{b.display_name}</span>
                </span>
                <span className="text-[11px] text-ink-muted tabular-nums shrink-0">
                  {b.value} {b.unit}
                </span>
              </button>
            ))}
          </div>
        ) : null}

        {vnHits.length > 0 ? (
          <div className="space-y-0.5">
            <div className="px-2.5 pt-1 text-[10px] font-medium uppercase tracking-wider text-ink-faint">
              Голосовые заметки
            </div>
            {vnHits.slice(0, 4).map((v) => (
              <button
                key={`vn-${v.id}`}
                type="button"
                onClick={() => {
                  onClose();
                  onNavigate("voice");
                }}
                className="w-full flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg text-xs text-ink hover:bg-paper pressable"
              >
                <span className="flex items-center gap-2 min-w-0">
                  <Mic className="w-3.5 h-3.5 text-ink-muted shrink-0" />
                  <span className="truncate">{v.summary_ru || v.transcript}</span>
                </span>
              </button>
            ))}
          </div>
        ) : null}

        {commands.length > 0 ? (
          <div className="space-y-0.5">
            {hasArchiveHits ? (
              <div className="px-2.5 pt-1 text-[10px] font-medium uppercase tracking-wider text-ink-faint">
                Команды
              </div>
            ) : null}
            {commands.map((a) => (
              <button
                key={a.label}
                type="button"
                onClick={() => {
                  onClose();
                  a.run();
                }}
                className={`w-full flex items-center justify-between px-2.5 py-1.5 rounded-lg text-xs pressable ${
                  a.primary ? "bg-ink text-canvas" : "text-ink hover:bg-paper"
                }`}
              >
                <span className="truncate">{a.label}</span>
                {a.kbd ? (
                  <kbd className="shrink-0 text-[10px] opacity-75 font-mono">{a.kbd}</kbd>
                ) : null}
              </button>
            ))}
          </div>
        ) : !hasArchiveHits ? (
          <div className="px-3 py-4 text-center text-xs text-ink-muted">Ничего не найдено</div>
        ) : null}
      </div>
    </dialog>
  );
}
