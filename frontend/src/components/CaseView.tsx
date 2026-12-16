import { Link2, Pencil, Trash2, X } from "lucide-react";
import { useEffect, useState } from "react";
import { api, type Document, type HealthCase, type VoiceNote } from "../lib/api";
import { ChatView } from "./ChatView";
import { DocumentsView } from "./DocumentsView";
import { SegmentedControl } from "./SegmentedControl";
import { VoiceView } from "./VoiceView";

export type CaseSubTab = "chats" | "docs" | "voice";

interface CaseViewProps {
  activeCase: HealthCase;
  cases: HealthCase[];
  subTab: CaseSubTab;
  selectedDocId: number | null;
  selectedThreadId: number | null;
  refreshTick: number;
  chatModel: string;
  chatThinking: boolean;
  onSubTabChange: (t: CaseSubTab) => void;
  onSelectDocId: (id: number | null) => void;
  onSelectThreadId: (id: number | null) => void;
  onChatModelChange: (m: string) => void;
  onChatThinkingChange: (v: boolean) => void;
  onEditCase: () => void;
  onDeleteCase: (id: number) => void;
  onOpenImport: () => void;
  onOpenTrend: (canon: string) => void;
  onChanged: () => void;
  onError: (err: unknown) => void;
}

function caseStatusLabel(status: string): string {
  switch (status) {
    case "resolved":
      return "Завершена";
    case "archived":
      return "Архив";
    default:
      return "Активна";
  }
}

export function CaseView({
  activeCase,
  cases,
  subTab,
  selectedDocId,
  selectedThreadId,
  refreshTick,
  chatModel,
  chatThinking,
  onSubTabChange,
  onSelectDocId,
  onSelectThreadId,
  onChatModelChange,
  onChatThinkingChange,
  onEditCase,
  onDeleteCase,
  onOpenImport,
  onOpenTrend,
  onChanged,
  onError,
}: CaseViewProps) {
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [attachOpen, setAttachOpen] = useState(false);
  const [unattachedDocs, setUnattachedDocs] = useState<Document[]>([]);
  const [unattachedNotes, setUnattachedNotes] = useState<VoiceNote[]>([]);

  useEffect(() => {
    setConfirmDelete(false);
    setAttachOpen(false);
  }, [activeCase.id]);

  const openAttachPicker = async () => {
    if (attachOpen) {
      setAttachOpen(false);
      return;
    }
    setAttachOpen(true);
    try {
      if (subTab === "docs") {
        const all = await api.listDocuments("all");
        setUnattachedDocs(all.filter((d) => d.case_id !== activeCase.id));
      } else if (subTab === "voice") {
        const all = await api.listVoiceNotes();
        setUnattachedNotes(all.filter((n) => n.case_id !== activeCase.id));
      }
    } catch (e) {
      onError(e);
    }
  };

  const attachDoc = async (docId: number) => {
    try {
      await api.setDocumentCase(docId, activeCase.id);
      setUnattachedDocs((prev) => prev.filter((d) => d.id !== docId));
      onSelectDocId(docId);
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  const attachVoice = async (noteId: number) => {
    try {
      await api.setVoiceNoteCase(noteId, activeCase.id);
      setUnattachedNotes((prev) => prev.filter((n) => n.id !== noteId));
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  const period = activeCase.ended_at
    ? `${activeCase.started_at} — ${activeCase.ended_at}`
    : activeCase.started_at;

  return (
    <div className="h-full flex flex-col min-h-0">
      <div className="px-5 py-3 border-b border-hairline bg-canvas flex flex-wrap items-center justify-between gap-3 shrink-0">
        <div className="min-w-0 space-y-0.5">
          <div className="flex flex-wrap items-center gap-2 min-w-0">
            <h1 className="text-sm font-semibold text-ink truncate">{activeCase.title}</h1>
            <span className="px-2 py-0.5 rounded bg-paper border border-hairline text-[11px] text-ink-soft shrink-0">
              {caseStatusLabel(activeCase.status)}
            </span>
            {period ? (
              <span className="text-[11px] text-ink-muted tabular-nums shrink-0">{period}</span>
            ) : null}
          </div>
          {activeCase.description ? (
            <p className="text-xs text-ink-muted truncate max-w-xl">{activeCase.description}</p>
          ) : null}
        </div>

        <div className="flex flex-wrap items-center gap-2 shrink-0">
          <SegmentedControl
            ariaLabel="Разделы истории"
            value={subTab}
            onChange={(v) => {
              setAttachOpen(false);
              onSubTabChange(v as CaseSubTab);
            }}
            options={[
              { value: "chats", label: `Чаты · ${activeCase.chat_count}` },
              { value: "docs", label: `Документы · ${activeCase.doc_count}` },
              { value: "voice", label: `Диктовки · ${activeCase.voice_count}` },
            ]}
          />

          {subTab !== "chats" ? (
            <button
              type="button"
              onClick={openAttachPicker}
              className={`inline-flex items-center gap-1 px-2.5 py-1 rounded-lg border text-xs pressable ${
                attachOpen
                  ? "bg-selection border-hairline text-ink"
                  : "bg-paper border-hairline text-ink-soft hover:text-ink"
              }`}
            >
              <Link2 className="w-3.5 h-3.5" />
              <span>Привязать</span>
            </button>
          ) : null}

          <button
            type="button"
            aria-label="Редактировать историю"
            onClick={onEditCase}
            className="p-1.5 rounded-lg bg-paper border border-hairline text-ink-muted hover:text-ink pressable"
          >
            <Pencil className="w-3.5 h-3.5" />
          </button>

          {confirmDelete ? (
            <div className="flex items-center gap-1">
              <button
                type="button"
                onClick={() => onDeleteCase(activeCase.id)}
                className="px-2.5 py-1 rounded-lg text-xs font-medium text-white pressable"
                style={{ backgroundColor: "var(--status-error)" }}
              >
                Удалить
              </button>
              <button
                type="button"
                onClick={() => setConfirmDelete(false)}
                className="px-2 py-1 rounded-lg bg-paper border border-hairline text-xs text-ink-muted pressable"
              >
                Отмена
              </button>
            </div>
          ) : (
            <button
              type="button"
              aria-label="Удалить историю"
              onClick={() => setConfirmDelete(true)}
              className="p-1.5 rounded-lg bg-paper border border-hairline text-ink-muted hover:text-ink pressable"
            >
              <Trash2 className="w-3.5 h-3.5" />
            </button>
          )}
        </div>
      </div>

      {attachOpen ? (
        <div className="px-5 py-3 border-b border-hairline bg-paper space-y-2 shrink-0">
          <div className="flex items-center justify-between gap-2">
            <span className="text-xs font-medium text-ink">
              {subTab === "docs"
                ? "Прикрепить документ из архива"
                : "Прикрепить диктовку из архива"}
            </span>
            <button
              type="button"
              aria-label="Закрыть список"
              onClick={() => setAttachOpen(false)}
              className="p-1 rounded text-ink-muted hover:text-ink"
            >
              <X className="w-3.5 h-3.5" />
            </button>
          </div>
          {subTab === "docs" ? (
            unattachedDocs.length === 0 ? (
              <div className="text-xs text-ink-muted">Нет других документов в архиве</div>
            ) : (
              <div className="flex flex-wrap gap-1.5 max-h-28 overflow-y-auto">
                {unattachedDocs.map((d) => (
                  <button
                    key={d.id}
                    type="button"
                    onClick={() => void attachDoc(d.id)}
                    className="px-2.5 py-1 rounded-lg bg-canvas border border-hairline text-xs text-ink-soft hover:bg-selection pressable"
                  >
                    {d.title} · <span className="text-ink-muted tabular-nums">{d.doc_date}</span>
                  </button>
                ))}
              </div>
            )
          ) : unattachedNotes.length === 0 ? (
            <div className="text-xs text-ink-muted">Нет других диктовок в архиве</div>
          ) : (
            <div className="flex flex-wrap gap-1.5 max-h-28 overflow-y-auto">
              {unattachedNotes.map((n) => (
                <button
                  key={n.id}
                  type="button"
                  onClick={() => void attachVoice(n.id)}
                  className="px-2.5 py-1 rounded-lg bg-canvas border border-hairline text-xs text-ink-soft hover:bg-selection pressable max-w-xs truncate"
                >
                  {n.summary_ru || n.transcript || n.recorded_at.slice(0, 16)}
                </button>
              ))}
            </div>
          )}
        </div>
      ) : null}

      <div className="flex-1 min-w-0 min-h-0 overflow-y-auto">
        {subTab === "chats" ? (
          <ChatView
            caseId={activeCase.id}
            selectedThreadId={selectedThreadId}
            refreshTick={refreshTick}
            model={chatModel}
            thinking={chatThinking}
            onSelectThreadId={onSelectThreadId}
            onModelChange={onChatModelChange}
            onThinkingChange={onChatThinkingChange}
            onChanged={onChanged}
            onError={onError}
          />
        ) : null}

        {subTab === "docs" ? (
          <DocumentsView
            caseId={activeCase.id}
            cases={cases}
            selectedId={selectedDocId}
            refreshTick={refreshTick}
            onSelectId={onSelectDocId}
            onChanged={onChanged}
            onError={onError}
            onOpenImport={onOpenImport}
            onOpenTrend={onOpenTrend}
          />
        ) : null}

        {subTab === "voice" ? (
          <VoiceView
            caseId={activeCase.id}
            cases={cases}
            refreshTick={refreshTick}
            onChanged={onChanged}
            onError={onError}
          />
        ) : null}
      </div>
    </div>
  );
}
