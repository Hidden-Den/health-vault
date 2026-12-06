import { Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import { SegmentedControl } from "./SegmentedControl";

export type NavTab = "overview" | "documents" | "trends" | "voice" | "chat";

const TAB_TITLES: Record<NavTab, string> = {
  overview: "Обзор",
  documents: "Документы",
  trends: "Динамика",
  voice: "Голос",
  chat: "Чат",
};

interface HeaderProps {
  tab: NavTab;
  hasDocs: boolean;
  progressMsg: string;
  onOpenImport: () => void;
  chatModel: string;
  chatThinking: boolean;
  hasChatMessages: boolean;
  onChatModelChange: (m: string) => void;
  onChatThinkingChange: (v: boolean) => void;
  onClearChat: () => void;
}

export function Header({
  tab,
  hasDocs,
  progressMsg,
  onOpenImport,
  chatModel,
  chatThinking,
  hasChatMessages,
  onChatModelChange,
  onChatThinkingChange,
  onClearChat,
}: HeaderProps) {
  const [confirmClear, setConfirmClear] = useState(false);

  const showAddButton =
    (tab === "overview" && hasDocs) ||
    (tab === "documents" && hasDocs);

  return (
    <header
      className="sticky top-0 z-20 flex items-center justify-between gap-3 min-h-[44px] px-5 liquid-glass select-none shrink-0"
      style={{ "--wails-draggable": "drag", WebkitAppRegion: "drag" } as React.CSSProperties}
    >
      <div
        className="flex items-center gap-2.5 min-w-0"
        style={{ "--wails-draggable": "no-drag", WebkitAppRegion: "no-drag" } as React.CSSProperties}
      >
        <span className="text-sm font-semibold text-ink truncate">{TAB_TITLES[tab]}</span>
        {progressMsg ? (
          <span className="px-2 py-0.5 rounded-md bg-paper border border-hairline text-[11px] text-ink-muted truncate">
            {progressMsg}
          </span>
        ) : null}
      </div>

      <div
        className="flex items-center gap-2 shrink-0"
        style={{ "--wails-draggable": "no-drag", WebkitAppRegion: "no-drag" } as React.CSSProperties}
      >
        {showAddButton ? (
          <button
            type="button"
            onClick={onOpenImport}
            className="inline-flex items-center gap-1.5 px-3 py-1 rounded-lg bg-ink text-canvas text-xs font-medium pressable shrink-0"
          >
            <Plus className="w-3.5 h-3.5 shrink-0" />
            <span>Добавить</span>
          </button>
        ) : null}

        {tab === "chat" ? (
          <>
            <SegmentedControl
              ariaLabel="Модель чата"
              value={chatModel}
              onChange={onChatModelChange}
              options={[
                { value: "medgemma-2-26b-a4b", label: "26B" },
                { value: "medgemma-2-e4b", label: "E4B" },
              ]}
            />
            <button
              type="button"
              onClick={() => onChatThinkingChange(!chatThinking)}
              className={`px-2.5 py-1 rounded-lg border text-xs font-medium pressable shrink-0 ${
                chatThinking
                  ? "bg-selection border-hairline text-ink"
                  : "bg-paper border-hairline text-ink-muted"
              }`}
            >
              Рассуждения
            </button>
            {hasChatMessages ? (
              confirmClear ? (
                <div className="flex items-center gap-1 shrink-0">
                  <button
                    type="button"
                    onClick={() => {
                      setConfirmClear(false);
                      onClearChat();
                    }}
                    className="px-2.5 py-1 rounded-lg text-xs font-medium text-white pressable"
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
                  aria-label="Очистить чат"
                  onClick={() => setConfirmClear(true)}
                  className="p-1.5 rounded-lg bg-paper border border-hairline text-ink-muted hover:text-ink pressable shrink-0"
                >
                  <Trash2 className="w-3.5 h-3.5" />
                </button>
              )
            ) : null}
          </>
        ) : null}
      </div>
    </header>
  );
}
