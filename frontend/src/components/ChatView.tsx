import { Send } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { api, type ChatMessage } from "../lib/api";
import { MarkdownContent } from "./MarkdownContent";

interface ChatViewProps {
  model: string;
  thinking: boolean;
  messages: ChatMessage[];
  onMessagesChange: (msgs: ChatMessage[]) => void;
  onError: (err: unknown) => void;
}

const STARTERS = [
  "Какие показатели сейчас вне нормы и как они менялись?",
  "Собери краткую сводку для приёма у терапевта",
  "Какие вопросы стоит задать врачу по последнему анализу?",
];

export function ChatView({
  model,
  thinking,
  messages,
  onMessagesChange,
  onError,
}: ChatViewProps) {
  const [input, setInput] = useState("");
  const [sending, setSending] = useState(false);
  const endRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    endRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages.length, sending]);

  const send = async (textToSend?: string) => {
    const q = (textToSend ?? input).trim();
    if (!q || sending) return;
    if (!textToSend) setInput("");
    setSending(true);
    try {
      await api.sendChatMessage(q, model, thinking);
      const updated = await api.listChatMessages();
      onMessagesChange(updated);
    } catch (e) {
      onError(e);
    } finally {
      setSending(false);
    }
  };

  return (
    <div className="h-full flex flex-col min-h-0">
      <div className="flex-1 overflow-y-auto px-6 py-6">
        {messages.length === 0 ? (
          <div className="min-h-full w-full flex flex-col items-center justify-center">
            <div className="my-auto max-w-xl w-full space-y-4 text-center">
              <div className="space-y-1.5">
                <h1 className="text-sm font-semibold text-ink">Вопросы по вашему архиву</h1>
                <p className="text-xs text-ink-muted">
                  Ответы опираются только на загруженные анализы и заметки. Не заменяет консультацию врача.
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
            placeholder="Спросить по анализам и заметкам..."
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
  );
}
