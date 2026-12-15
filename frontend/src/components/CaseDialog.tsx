import { X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { api, type HealthCase } from "../lib/api";
import { useDialogModal } from "../lib/dialog";
import { SegmentedControl } from "./SegmentedControl";

interface CaseDialogProps {
  open: boolean;
  editing: HealthCase | null;
  onClose: () => void;
  onSaved: (c: HealthCase) => void;
  onError: (err: unknown) => void;
}

export function CaseDialog({ open, editing, onClose, onSaved, onError }: CaseDialogProps) {
  const ref = useRef<HTMLDialogElement | null>(null);
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [startedAt, setStartedAt] = useState("");
  const [endedAt, setEndedAt] = useState("");
  const [status, setStatus] = useState("active");
  const [busy, setBusy] = useState(false);

  useDialogModal(ref, open, onClose);

  useEffect(() => {
    if (!open) return;
    if (editing) {
      setTitle(editing.title);
      setDescription(editing.description);
      setStartedAt(editing.started_at);
      setEndedAt(editing.ended_at);
      setStatus(editing.status || "active");
    } else {
      setTitle("");
      setDescription("");
      setStartedAt(new Date().toISOString().slice(0, 10));
      setEndedAt("");
      setStatus("active");
    }
  }, [open, editing]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim() || busy) return;
    setBusy(true);
    try {
      const saved = editing
        ? await api.updateCase(editing.id, title, description, status, startedAt, endedAt)
        : await api.createCase(title, description, startedAt);
      onSaved(saved);
      onClose();
    } catch (err) {
      onError(err);
    } finally {
      setBusy(false);
    }
  };

  return (
    <dialog
      ref={ref}
      onClose={onClose}
      aria-labelledby="case-dialog-title"
      className="w-full max-w-md rounded-xl bg-panel border border-hairline p-0 text-ink animate-surface-enter"
    >
      <form onSubmit={handleSubmit} className="p-5 space-y-4">
        <div className="flex items-center justify-between gap-2">
          <h1 id="case-dialog-title" className="text-sm font-semibold text-ink">
            {editing ? "Редактировать историю" : "Новая история"}
          </h1>
          <button
            type="button"
            aria-label="Закрыть"
            onClick={onClose}
            className="p-1 rounded text-ink-muted hover:text-ink pressable"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="space-y-3">
          <div className="space-y-1">
            <label htmlFor="case-title-input" className="text-xs font-medium text-ink-soft">
              Название
            </label>
            <input
              id="case-title-input"
              type="text"
              autoFocus
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Например, Гайморит · декабрь 2026"
              className="w-full px-3 py-2 rounded-lg bg-paper border border-hairline text-xs text-ink placeholder:text-ink-faint"
            />
          </div>

          <div className="grid grid-cols-2 gap-2.5">
            <div className="space-y-1">
              <label htmlFor="case-start-input" className="text-xs font-medium text-ink-soft">
                Начало
              </label>
              <input
                id="case-start-input"
                type="date"
                value={startedAt}
                onChange={(e) => setStartedAt(e.target.value)}
                className="w-full px-2.5 py-1.5 rounded-lg bg-paper border border-hairline text-xs text-ink tabular-nums"
              />
            </div>

            {editing ? (
              <div className="space-y-1">
                <label htmlFor="case-end-input" className="text-xs font-medium text-ink-soft">
                  Окончание
                </label>
                <input
                  id="case-end-input"
                  type="date"
                  value={endedAt}
                  onChange={(e) => setEndedAt(e.target.value)}
                  className="w-full px-2.5 py-1.5 rounded-lg bg-paper border border-hairline text-xs text-ink tabular-nums"
                />
              </div>
            ) : null}
          </div>

          {editing ? (
            <div className="space-y-1">
              <span className="text-xs font-medium text-ink-soft block">Статус</span>
              <SegmentedControl
                ariaLabel="Статус истории"
                value={status}
                onChange={setStatus}
                options={[
                  { value: "active", label: "Активна" },
                  { value: "resolved", label: "Завершена" },
                  { value: "archived", label: "Архив" },
                ]}
              />
            </div>
          ) : null}

          <div className="space-y-1">
            <label htmlFor="case-desc-input" className="text-xs font-medium text-ink-soft">
              Заметка
            </label>
            <textarea
              id="case-desc-input"
              rows={3}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Краткое описание эпизода или цели наблюдения..."
              className="w-full px-3 py-2 rounded-lg bg-paper border border-hairline text-xs text-ink placeholder:text-ink-faint resize-none"
            />
          </div>
        </div>

        <div className="flex items-center justify-end gap-2 pt-1">
          <button
            type="button"
            onClick={onClose}
            className="px-3 py-1.5 rounded-lg bg-paper border border-hairline text-xs text-ink-soft pressable"
          >
            Отмена
          </button>
          <button
            type="submit"
            disabled={busy || !title.trim()}
            className="px-3.5 py-1.5 rounded-lg bg-ink text-canvas text-xs font-medium pressable disabled:opacity-50"
          >
            {busy ? "Сохранение..." : editing ? "Сохранить" : "Создать"}
          </button>
        </div>
      </form>
    </dialog>
  );
}
