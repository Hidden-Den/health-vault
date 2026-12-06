import { X } from "lucide-react";
import { api, type AppError } from "../lib/api";

interface ErrorToastProps {
  error: AppError | null;
  onDismiss: () => void;
}

export function ErrorToast({ error, onDismiss }: ErrorToastProps) {
  if (!error) return null;

  const copySummary = async () => {
    try {
      const logs = await api.getLogSummary();
      await navigator.clipboard.writeText(`${error.code}: ${error.message}\n\n${logs}`);
    } catch {}
  };

  return (
    <div
      role="status"
      className="fixed bottom-4 right-4 z-50 flex flex-wrap items-center gap-3 px-3 py-2 rounded-lg border border-hairline bg-panel animate-surface-enter max-w-xl"
    >
      <div className="flex items-center gap-2 min-w-0">
        <span
          className="w-2 h-2 rounded-full shrink-0"
          style={{ backgroundColor: "var(--status-error)" }}
        />
        <span className="text-xs font-medium text-ink truncate">{error.message}</span>
        <span className="px-1.5 py-0.5 text-[10px] font-mono rounded bg-paper text-ink-muted shrink-0">
          {error.code}
        </span>
      </div>
      <div className="flex items-center gap-1.5 text-xs shrink-0">
        <button
          type="button"
          onClick={copySummary}
          className="px-2 py-0.5 rounded bg-paper border border-hairline text-ink-soft hover:text-ink pressable"
        >
          Скопировать
        </button>
        <button
          type="button"
          onClick={() => api.downloadLogs()}
          className="px-2 py-0.5 rounded bg-paper border border-hairline text-ink-soft hover:text-ink pressable"
        >
          Логи
        </button>
        <button
          type="button"
          onClick={() => api.openLogsFolder()}
          className="px-2 py-0.5 rounded bg-paper border border-hairline text-ink-soft hover:text-ink pressable"
        >
          Папка
        </button>
        <button
          type="button"
          aria-label="Закрыть"
          onClick={onDismiss}
          className="p-1 rounded text-ink-muted hover:text-ink pressable"
        >
          <X className="w-3.5 h-3.5" />
        </button>
      </div>
    </div>
  );
}
