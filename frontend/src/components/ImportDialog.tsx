import { FolderOpen, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { api, type Document, type HealthCase } from "../lib/api";
import { useDialogModal } from "../lib/dialog";
import { SegmentedControl } from "./SegmentedControl";

interface ImportDialogProps {
  open: boolean;
  defaultModel: string;
  defaultCaseId?: number | null;
  cases?: HealthCase[];
  progressMsg: string;
  onClose: () => void;
  onImported: (doc: Document) => void;
  onError: (err: unknown) => void;
}

export function ImportDialog({
  open,
  defaultModel,
  defaultCaseId = null,
  cases = [],
  progressMsg,
  onClose,
  onImported,
  onError,
}: ImportDialogProps) {
  const ref = useRef<HTMLDialogElement | null>(null);
  const [mode, setMode] = useState<"file" | "text">("file");
  const [filePath, setFilePath] = useState("");
  const [text, setText] = useState("");
  const [model, setModel] = useState(defaultModel || "medgemma-2-e4b");
  const [selectedCaseId, setSelectedCaseId] = useState<number>(defaultCaseId ?? 0);
  const [busy, setBusy] = useState(false);

  useDialogModal(ref, open, onClose);

  useEffect(() => {
    if (open) {
      if (defaultModel) setModel(defaultModel);
      setSelectedCaseId(defaultCaseId ?? 0);
    }
  }, [open, defaultModel, defaultCaseId]);

  const pickFile = async () => {
    try {
      const p = await api.pickDocumentFile();
      if (p) setFilePath(p);
    } catch (e) {
      onError(e);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (busy) return;
    setBusy(true);
    try {
      const doc =
        mode === "file"
          ? await api.importDocumentFileToCase(filePath, model, selectedCaseId)
          : await api.importDocumentTextToCase(text, model, selectedCaseId);
      setFilePath("");
      setText("");
      onImported(doc);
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
      aria-labelledby="import-title"
      className="w-full max-w-lg rounded-xl bg-panel border border-hairline p-0 text-ink animate-surface-enter"
    >
      <form onSubmit={handleSubmit} className="p-5 space-y-4">
        <div className="flex items-center justify-between gap-2">
          <h1 id="import-title" className="text-sm font-semibold text-ink">
            Добавить документ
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

        <SegmentedControl
          ariaLabel="Способ добавления"
          value={mode}
          onChange={setMode}
          options={[
            { value: "file", label: "Файл" },
            { value: "text", label: "Текст" },
          ]}
        />

        {mode === "file" ? (
          <button
            type="button"
            onClick={pickFile}
            className="w-full flex items-center justify-center gap-2 py-8 px-4 rounded-xl border border-dashed border-hairline bg-paper hover:bg-selection text-xs text-ink-soft pressable"
          >
            <FolderOpen className="w-4 h-4 text-ink-muted shrink-0" />
            <span className="truncate">
              {filePath ? filePath : "Выбрать PDF, фото анализа или выписку"}
            </span>
          </button>
        ) : (
          <textarea
            rows={7}
            autoFocus
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder="Вставьте текст бланка анализа или выписки..."
            className="w-full rounded-xl bg-paper border border-hairline p-3 text-xs text-ink placeholder:text-ink-faint resize-none"
          />
        )}

        {cases.length > 0 ? (
          <div className="flex items-center justify-between gap-3">
            <label htmlFor="import-case-select" className="text-xs text-ink-muted shrink-0">
              История
            </label>
            <select
              id="import-case-select"
              value={String(selectedCaseId)}
              onChange={(e) => setSelectedCaseId(Number(e.target.value))}
              className="flex-1 min-w-0 px-2.5 py-1.5 rounded-lg bg-paper border border-hairline text-xs text-ink"
            >
              <option value="0">Без истории</option>
              {cases.map((c) => (
                <option key={c.id} value={String(c.id)}>
                  {c.title}
                </option>
              ))}
            </select>
          </div>
        ) : null}

        <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
          <SegmentedControl
            ariaLabel="Модель разбора"
            value={model}
            onChange={setModel}
            options={[
              { value: "medgemma-2-e4b", label: "E4B" },
              { value: "medgemma-2-26b-a4b", label: "26B" },
            ]}
          />

          <div className="flex items-center gap-2">
            {busy && progressMsg ? (
              <span className="text-[11px] text-ink-muted truncate max-w-44">{progressMsg}</span>
            ) : null}
            <button
              type="button"
              onClick={onClose}
              className="px-3 py-1.5 rounded-lg bg-paper border border-hairline text-xs text-ink-soft pressable"
            >
              Отмена
            </button>
            <button
              type="submit"
              disabled={busy || (mode === "file" ? !filePath : !text.trim())}
              className="px-3.5 py-1.5 rounded-lg bg-ink text-canvas text-xs font-medium pressable disabled:opacity-50"
            >
              {busy ? "Разбор..." : "Разобрать"}
            </button>
          </div>
        </div>
      </form>
    </dialog>
  );
}
