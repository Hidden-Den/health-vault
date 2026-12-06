import {
  Activity,
  FileText,
  LayoutGrid,
  Lock,
  MessageSquare,
  Mic,
  Search,
  Settings,
} from "lucide-react";
import type { ServerStatus } from "../lib/api";
import type { NavTab } from "./Header";
import { ZoomMenu } from "./ZoomMenu";

interface SidebarProps {
  sidebarRef: React.RefObject<HTMLElement>;
  tab: NavTab;
  status: ServerStatus | null;
  lockEnabled: boolean;
  zoomPct: number;
  onSelect: (t: NavTab) => void;
  onOpenCommand: () => void;
  onOpenSettings: () => void;
  onLockVault: () => void;
  onZoomIn: () => void;
  onZoomOut: () => void;
  onZoomReset: () => void;
  onZoomSet: (pct: number) => void;
}

const ITEMS: { id: NavTab; label: string; icon: React.ComponentType<{ className?: string }> }[] = [
  { id: "overview", label: "Обзор", icon: LayoutGrid },
  { id: "documents", label: "Документы", icon: FileText },
  { id: "trends", label: "Динамика", icon: Activity },
  { id: "voice", label: "Голос", icon: Mic },
  { id: "chat", label: "Чат", icon: MessageSquare },
];

export function Sidebar({
  sidebarRef,
  tab,
  status,
  lockEnabled,
  zoomPct,
  onSelect,
  onOpenCommand,
  onOpenSettings,
  onLockVault,
  onZoomIn,
  onZoomOut,
  onZoomReset,
  onZoomSet,
}: SidebarProps) {
  const online = status?.online ?? false;
  const activeLabel =
    status?.loaded_model === "medgemma-2-26b-a4b"
      ? "MedGemma · 26B"
      : status?.loaded_model
      ? "MedGemma · E4B"
      : online
      ? "MedGemma · Готов"
      : "MedGemma · Офлайн";

  return (
    <aside
      ref={sidebarRef}
      style={{ width: 260 }}
      className="shrink-0 bg-window flex flex-col select-none min-w-0"
    >
      <div
        className="h-[44px] shrink-0"
        style={{ "--wails-draggable": "drag", WebkitAppRegion: "drag" } as React.CSSProperties}
      />

      <div className="px-2.5 pb-2">
        <button
          type="button"
          onClick={onOpenCommand}
          className="w-full flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-panel border border-hairline text-xs text-ink-muted hover:text-ink pressable"
        >
          <span className="flex items-center gap-2 min-w-0">
            <Search className="w-3.5 h-3.5 shrink-0" />
            <span className="truncate">Поиск</span>
          </span>
          <kbd className="text-[10px] font-mono text-ink-faint shrink-0">⌘K</kbd>
        </button>
      </div>

      <nav aria-label="Разделы" className="flex-1 px-2.5 space-y-0.5 overflow-y-auto">
        {ITEMS.map((item) => {
          const Icon = item.icon;
          const active = tab === item.id;
          return (
            <button
              key={item.id}
              type="button"
              onClick={() => onSelect(item.id)}
              className={`w-full flex items-center gap-2.5 px-2.5 py-1.5 rounded-lg text-xs font-medium pressable ${
                active
                  ? "bg-selection text-ink"
                  : "text-ink-muted hover:text-ink hover:bg-paper"
              }`}
            >
              <Icon className="w-4 h-4 shrink-0" />
              <span className="truncate">{item.label}</span>
            </button>
          );
        })}
      </nav>

      <div className="p-2.5 border-t border-subtle space-y-1">
        <div className="flex items-center justify-between gap-2 px-2 py-1 text-[11px] text-ink-muted">
          <div className="flex items-center gap-2 min-w-0">
            <span
              className="w-1.5 h-1.5 rounded-full shrink-0"
              style={{ backgroundColor: online ? "var(--status-success)" : "var(--status-warn)" }}
            />
            <span className="truncate">{activeLabel}</span>
          </div>
          <ZoomMenu
            zoomPct={zoomPct}
            onZoomIn={onZoomIn}
            onZoomOut={onZoomOut}
            onZoomReset={onZoomReset}
            onZoomSet={onZoomSet}
          />
        </div>

        <button
          type="button"
          onClick={onOpenSettings}
          className="w-full flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg text-xs text-ink-muted hover:text-ink hover:bg-paper pressable"
        >
          <span className="flex items-center gap-2.5 min-w-0">
            <Settings className="w-4 h-4 shrink-0" />
            <span className="truncate">Настройки</span>
          </span>
          <kbd className="text-[10px] font-mono text-ink-faint shrink-0">⌘,</kbd>
        </button>

        {lockEnabled ? (
          <button
            type="button"
            onClick={onLockVault}
            className="w-full flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg text-xs text-ink-muted hover:text-ink hover:bg-paper pressable"
          >
            <span className="flex items-center gap-2.5 min-w-0">
              <Lock className="w-4 h-4 shrink-0" />
              <span className="truncate">Запереть</span>
            </span>
            <kbd className="text-[10px] font-mono text-ink-faint shrink-0">⌘L</kbd>
          </button>
        ) : null}
      </div>
    </aside>
  );
}
