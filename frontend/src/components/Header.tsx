import { Plus } from "lucide-react";

export type NavTab = "overview" | "documents" | "trends" | "voice" | "chat" | "case";

const TAB_TITLES: Record<NavTab, string> = {
  overview: "Обзор",
  documents: "Документы",
  trends: "Динамика",
  voice: "Голос",
  chat: "Чаты",
  case: "История",
};

interface HeaderProps {
  tab: NavTab;
  caseTitle?: string;
  hasDocs: boolean;
  progressMsg: string;
  onOpenImport: () => void;
}

export function Header({
  tab,
  caseTitle,
  hasDocs,
  progressMsg,
  onOpenImport,
}: HeaderProps) {
  const showAddButton =
    (tab === "overview" && hasDocs) ||
    (tab === "documents" && hasDocs) ||
    tab === "case";

  const title = tab === "case" && caseTitle ? caseTitle : TAB_TITLES[tab];

  return (
    <header
      className="sticky top-0 z-20 flex items-center justify-between gap-3 min-h-[44px] px-5 liquid-glass select-none shrink-0"
      style={{ "--wails-draggable": "drag", WebkitAppRegion: "drag" } as React.CSSProperties}
    >
      <div
        className="flex items-center gap-2.5 min-w-0"
        style={{ "--wails-draggable": "no-drag", WebkitAppRegion: "no-drag" } as React.CSSProperties}
      >
        <span className="text-sm font-semibold text-ink truncate">{title}</span>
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
      </div>
    </header>
  );
}
