import { Check, MessageSquarePlus, Pencil, Send, Trash2, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { api, type ChatMessage, type ChatThread } from "../lib/api";
import { MarkdownContent } from "./MarkdownContent";
import { SegmentedControl } from "./SegmentedControl";

interface ChatViewProps {
  caseId?: number | null;
  selectedThreadId: number | null;
  refreshTick: number;
  model: string;
  thinking: boolean;
  onSelectThreadId: (id: number | null) => void;
  onModelChange: (m: string) => void;
  onThinkingChange: (v: boolean) => void;
  onChanged: () => void;
  onError: (err: unknown) => void;
}

const STARTERS = [
  "Какие показатели сейчас вне нормы и как они менялись?",
  "Собери краткую сводку для приёма у терапевта",
  "Какие вопросы стоит задать врачу по последнему анализу?",
];

export function ChatView({
  caseId = null,
  selectedThreadId,
  refreshTick,
  model,
  thinking,
  onSelectThreadId,
  onModelChange,
  onThinkingChange,
  onChanged,
  onError,
}: ChatViewProps) {
  const [threads, setThreads] = useState<ChatThread[]>([]);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [input, setInput] = useState("");
  const [sending, setSending] = useState(false);
  const [confirmDeleteThreadId, setConfirmDeleteThreadId] = useState<number | null>(null);
  const [confirmClear, setConfirmClear] = useState(false);
  const [renamingId, setRenamingId] = useState<number | null>(null);
  const [renameText, setRenameText] = useState("");
  const endRef = useRef<HTMLDivElement | null>(null);

  const activeThread = threads.find((t) => t.id === selectedThreadId) ?? null;

  const loadThreads = async (preferId?: number | null) => {
    try {
      const list = caseId
        ? await api.listChatThreads(caseId, false)
        : await api.listChatThreads(0, true);
      setThreads(list);
      const target = preferId ?? selectedThreadId;
      if (list.length > 0 && (!target || !list.some((t) => t.id === target))) {
        onSelectThreadId(list[0].id);
      } else if (list.length === 0) {
        onSelectThreadId(null);
        setMessages([]);
      }
    } catch (e) {
      onError(e);
    }
  };

  useEffect(() => {
    void loadThreads();
  }, [caseId, refreshTick]);

  useEffect(() => {
    setConfirmClear(false);
    if (!selectedThreadId) {
      setMessages([]);
      return;
    }
    api.listThreadMessages(selectedThreadId).then(setMessages).catch(onError);
  }, [selectedThreadId, refreshTick]);

  useEffect(() => {
    endRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages.length, sending]);

  const handleCreateThread = async () => {
    try {
      const created = await api.createChatThread(caseId ?? 0, "Новый чат", !caseId);
      await loadThreads(created.id);
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  const handleRenameSubmit = async (th: ChatThread) => {
    const clean = renameText.trim();
    setRenamingId(null);
    if (!clean || clean === th.title) return;
    try {
      await api.updateChatThread(th.id, clean, th.include_global_context);
      await loadThreads(th.id);
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  const handleDeleteThread = async (id: number) => {
    try {
      await api.deleteChatThread(id);
      setConfirmDeleteThreadId(null);
      await loadThreads(selectedThreadId === id ? null : selectedThreadId);
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  const handleToggleGlobal = async () => {
    if (!activeThread) return;
    try {
      await api.updateChatThread(
        activeThread.id,
        activeThread.title,
        !activeThread.include_global_context
      );
      await loadThreads(activeThread.id);
    } catch (e) {
      onError(e);
    }
  };

  const handleClearMessages = async () => {
    if (!activeThread) return;
    try {
      await api.clearThreadMessages(activeThread.id);
      setConfirmClear(false);
      setMessages([]);
      await loadThreads(activeThread.id);
    } catch (e) {
      onError(e);
    }
  };

  const send = async (textToSend?: string) => {
    const q = (textToSend ?? input).trim();
    if (!q || sending) return;
    if (!textToSend) setInput("");
    setSending(true);
    try {
      let tid = selectedThreadId;
      if (!tid) {
        const created = await api.createChatThread(caseId ?? 0, "Новый чат", !caseId);
        tid = created.id;
        onSelectThreadId(tid);
      }
      await api.sendThreadMessage(tid, q, model, thinking);
      const updated = await api.listThreadMessages(tid);
      setMessages(updated);
      await loadThreads(tid);
      onChanged();
    } catch (e) {
      onError(e);
    } finally {
      setSending(false);
    }
  };

  return (
    <div className="master-detail">
      <div className="master-pane bg-canvas flex flex-col min-h-0">
        <div className="p-2.5 border-b border-subtle shrink-0">
          <button
            type="button"
            onClick={handleCreateThread}
            className="w-full inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-ink text-canvas text-xs font-medium pressable"
          >
            <MessageSquarePlus className="w-3.5 h-3.5 shrink-0" />
            <span>Новый чат</span>
          </button>
        </div>

        <div className="flex-1 overflow-y-auto divide-y divide-subtle">
          {threads.length === 0 ? (
            <div className="p-4 text-center text-xs text-ink-muted">
              Нет веток чата
            </div>
          ) : (
            threads.map((th) => {
              const active = activeThread?.id === th.id;
              const isRenaming = renamingId === th.id;
              return (
                <div
                  key={th.id}
                  onClick={() => {
                    if (!isRenaming) onSelectThreadId(th.id);
                  }}
                  className={`px-3 py-2.5 cursor-pointer group ${
                    active ? "bg-selection" : "hover:bg-paper"
                  }`}
                >
                  {isRenaming ? (
                    <div className="flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
                      <input
                        type="text"
                        autoFocus
                        value={renameText}
                        onChange={(e) => setRenameText(e.target.value)}
                        onKeyDown={(e) => {
                          if (e.key === "Enter") void handleRenameSubmit(th);
                          else if (e.key === "Escape") setRenamingId(null);
                        }}
                        className="flex-1 min-w-0 px-1.5 py-0.5 rounded bg-canvas border border-hairline text-xs text-ink"
                      />
                      <button
                        type="button"
                        aria-label="Сохранить название"
                        onClick={() => void handleRenameSubmit(th)}
                        className="p-1 text-ink"
                      >
                        <Check className="w-3 h-3" />
                      </button>
                      <button
                        type="button"
                        aria-label="Отменить"
                        onClick={() => setRenamingId(null)}
                        className="p-1 text-ink-muted"
                      >
                        <X className="w-3 h-3" />
                      </button>
                    </div>
                  ) : (
                    <div className="flex items-start justify-between gap-1.5">
                      <div className="min-w-0 flex-1">
                        <div className="text-xs font-medium text-ink truncate">{th.title}</div>
                        <div className="text-[11px] text-ink-muted mt-0.5 flex items-center gap-1.5">
                          {!caseId && th.case_title ? (
                            <span className="px-1.5 py-0.2 rounded bg-paper border border-hairline truncate max-w-28">
                              {th.case_title}
                            </span>
                          ) : null}
                          <span className="tabular-nums shrink-0">{th.message_count} сообщ.</span>
                        </div>
                      </div>

                      {confirmDeleteThreadId === th.id ? (
                        <div
                          className="flex items-center gap-1 shrink-0"
                          onClick={(e) => e.stopPropagation()}
                        >
                          <button
                            type="button"
                            onClick={() => void handleDeleteThread(th.id)}
                            className="px-1.5 py-0.5 rounded text-[10px] text-white pressable"
                            style={{ backgroundColor: "var(--status-error)" }}
                          >
                            Удалить
                          </button>
                          <button
                            type="button"
                            onClick={() => setConfirmDeleteThreadId(null)}
                            className="px-1.5 py-0.5 rounded bg-paper border border-hairline text-[10px] text-ink-muted"
                          >
                            Нет
                          </button>
                        </div>
                      ) : (
                        <div
                          className="flex items-center gap-0.5 opacity-0 group-hover:opacity-100 focus-within:opacity-100 shrink-0"
                          onClick={(e) => e.stopPropagation()}
                        >
                          <button
                            type="button"
                            aria-label="Переименовать чат"
                            onClick={() => {
                              setRenamingId(th.id);
                              setRenameText(th.title);
                            }}
                            className="p-1 rounded text-ink-muted hover:text-ink"
                          >
                            <Pencil className="w-3 h-3" />
                          </button>
                          <button
                            type="button"
                            aria-label="Удалить чат"
                            onClick={() => setConfirmDeleteThreadId(th.id)}
                            className="p-1 rounded text-ink-faint hover:text-ink"
                          >
                            <Trash2 className="w-3 h-3" />
                          </button>
                        </div>
                      )}
                    </div>
                  )}
                </div>
              );
            })
          )}
        </div>
      </div>

      <div className="flex-1 flex flex-col min-w-0 min-h-0">
        <div className="flex flex-wrap items-center justify-between gap-2 px-5 py-2.5 border-b border-subtle bg-canvas shrink-0">
          <div className="min-w-0 flex items-center gap-2">
            <span className="text-xs font-semibold text-ink truncate">
              {activeThread ? activeThread.title : "Новый чат"}
            </span>
            {activeThread?.case_id ? (
              <button
                type="button"
                onClick={handleToggleGlobal}
                title="Подключать базовые анализы из общего архива"
                className={`px-2 py-0.5 rounded-md border text-[11px] pressable shrink-0 ${
                  activeThread.include_global_context
                    ? "bg-selection border-hairline text-ink"
                    : "bg-paper border-hairline text-ink-muted"
                }`}
              >
                {activeThread.include_global_context ? "История + Архив" : "Только история"}
              </button>
            ) : null}
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <SegmentedControl
              ariaLabel="Модель чата"
              value={model}
              onChange={onModelChange}
              options={[
                { value: "medgemma-2-26b-a4b", label: "26B" },
                { value: "medgemma-2-e4b", label: "E4B" },
              ]}
            />
            <button
              type="button"
              onClick={() => onThinkingChange(!thinking)}
              className={`px-2.5 py-1 rounded-lg border text-xs font-medium pressable shrink-0 ${
                thinking
                  ? "bg-selection border-hairline text-ink"
                  : "bg-paper border-hairline text-ink-muted"
              }`}
            >
              Рассуждения
            </button>
            {messages.length > 0 && activeThread ? (
              confirmClear ? (
                <div className="flex items-center gap-1 shrink-0">
                  <button
                    type="button"
                    onClick={handleClearMessages}
                    className="px-2 py-1 rounded-lg text-xs font-medium text-white pressable"
                    style={{ backgroundColor: "var(--status-error)" }}
                  >
                    Очистить
                  </button>
                  <button
                    type="button"
                    onClick={() => setConfirmClear(false)}
                    className="px-2 py-1 rounded-lg bg-paper border border-hairline text-xs text-ink-muted pressable"
                  >
                    Отмена
                  </button>
                </div>
              ) : (
                <button
                  type="button"
                  aria-label="Очистить сообщения"
                  onClick={() => setConfirmClear(true)}
                  className="p-1.5 rounded-lg bg-paper border border-hairline text-ink-muted hover:text-ink pressable shrink-0"
                >
                  <Trash2 className="w-3.5 h-3.5" />
                </button>
              )
            ) : null}
          </div>
        </div>

        <div className="flex-1 overflow-y-auto px-6 py-6 min-h-0">
          {messages.length === 0 ? (
            <div className="min-h-full w-full flex flex-col items-center justify-center">
              <div className="my-auto max-w-xl w-full space-y-4 text-center">
                <div className="space-y-1.5">
                  <h1 className="text-sm font-semibold text-ink">
                    {caseId ? "Чат по этой истории" : "Вопросы по вашему архиву"}
                  </h1>
                  <p className="text-xs text-ink-muted">
                    {caseId
                      ? "Ответы опираются на документы и диктовки этой истории. Не заменяет консультацию врача."
                      : "Ответы опираются на загруженные анализы и заметки. Не заменяет консультацию врача."}
                  </p>
                </div>
                <div className="flex flex-col gap-2 pt-1">
                  {STARTERS.map((s) => (
                    <button
                      key={s}
                      type="button"
                      onClick={() => send(s)}
                      className="text-left px-3.5 py-2.5 rounded-xl border border-hairline bg-canvas hover:bg-paper text-xs text-ink-soft pressable"
                    >
                      {s}
                    </button>
                  ))}
                </div>
              </div>
            </div>
          ) : (
            <div className="w-full max-w-3xl mx-auto space-y-4">
              {messages.map((m) => (
                <div
                  key={m.id}
                  className={`rounded-xl border border-hairline p-4 space-y-2 ${
                    m.role === "user" ? "bg-paper ml-12" : "bg-canvas mr-6"
                  }`}
                >
                  <div className="flex items-center justify-between text-[11px] text-ink-muted">
                    <span>{m.role === "user" ? "Вы" : "MedGemma 2"}</span>
                    {m.model_used ? <span className="font-mono">{m.model_used}</span> : null}
                  </div>

                  {m.reasoning_content ? (
                    <details className="rounded-lg bg-paper border border-subtle px-3 py-2 text-xs">
                      <summary className="cursor-pointer text-ink-muted select-none">
                        Ход рассуждений
                      </summary>
                      <MarkdownContent content={m.reasoning_content} muted className="mt-2" />
                    </details>
                  ) : null}

                  {m.role === "user" ? (
                    <div className="text-xs text-ink leading-relaxed whitespace-pre-wrap">
                      {m.content}
                    </div>
                  ) : (
                    <MarkdownContent content={m.content} className="text-xs text-ink" />
                  )}
                </div>
              ))}

              {sending ? (
                <div className="rounded-xl border border-hairline bg-canvas mr-6 p-4 space-y-2">
                  <div className="h-3 w-1/4 rounded skeleton" />
                  <div className="h-3 w-full rounded skeleton" />
                  <div className="h-3 w-3/4 rounded skeleton" />
                </div>
              ) : null}
              <div ref={endRef} />
            </div>
          )}
        </div>

        <form
          onSubmit={(e) => {
            e.preventDefault();
            void send();
          }}
          className="px-6 py-3.5 border-t border-hairline bg-canvas shrink-0"
        >
          <div className="w-full max-w-3xl mx-auto flex items-center gap-2">
            <input
              type="text"
              value={input}
              onChange={(e) => setInput(e.target.value)}
              placeholder={
                caseId ? "Спросить по документам и диктовкам истории..." : "Спросить по анализам и заметкам..."
              }
              className="flex-1 min-w-0 px-3 py-2 rounded-lg bg-paper border border-hairline text-xs text-ink placeholder:text-ink-faint"
            />
            <button
              type="submit"
              disabled={sending || !input.trim()}
              className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg bg-ink text-canvas text-xs font-medium pressable disabled:opacity-50 shrink-0"
            >
              <Send className="w-3.5 h-3.5" />
              <span>Отправить</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
