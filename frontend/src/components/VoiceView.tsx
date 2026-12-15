import { FolderOpen, Mic, Square, Trash2 } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { api, type HealthCase, type VoiceNote } from "../lib/api";
import { startMicRecording, type MicRecorder } from "../lib/audio";
import { MarkdownContent } from "./MarkdownContent";
import { severityLabel } from "./StatusBadge";

interface VoiceViewProps {
  caseId?: number | null;
  cases?: HealthCase[];
  refreshTick: number;
  onChanged: () => void;
  onError: (err: unknown) => void;
}

export function VoiceView({ caseId = null, cases = [], refreshTick, onChanged, onError }: VoiceViewProps) {
  const [notes, setNotes] = useState<VoiceNote[]>([]);
  const [caseFilter, setCaseFilter] = useState<string>("all");
  const [recording, setRecording] = useState(false);
  const [busy, setBusy] = useState(false);
  const [seconds, setSeconds] = useState(0);
  const [confirmId, setConfirmId] = useState<number | null>(null);
  const recorderRef = useRef<MicRecorder | null>(null);
  const timerRef = useRef<number | null>(null);

  useEffect(() => {
    const req = caseId ? api.listVoiceNotesByCase(caseId) : api.listVoiceNotes();
    req.then(setNotes).catch(onError);
  }, [caseId, refreshTick]);

  useEffect(() => {
    return () => {
      if (timerRef.current) window.clearInterval(timerRef.current);
    };
  }, []);

  const toggleRecord = async () => {
    if (recording) {
      if (timerRef.current) {
        window.clearInterval(timerRef.current);
        timerRef.current = null;
      }
      setRecording(false);
      setBusy(true);
      try {
        const b64 = await recorderRef.current?.stop();
        recorderRef.current = null;
        if (b64) {
          if (caseId) {
            await api.recordVoiceNoteToCase(b64, caseId);
          } else {
            await api.recordVoiceNote(b64);
          }
          onChanged();
        }
      } catch (e) {
        onError(e);
      } finally {
        setBusy(false);
        setSeconds(0);
      }
      return;
    }

    try {
      const rec = await startMicRecording();
      recorderRef.current = rec;
      setSeconds(0);
      setRecording(true);
      timerRef.current = window.setInterval(() => {
        setSeconds((s) => {
          if (s >= 29) {
            void toggleRecord();
          }
          return s + 1;
        });
      }, 1000);
    } catch (e) {
      onError(e);
    }
  };

  const handleImportAudio = async () => {
    try {
      const path = await api.pickAudioFile();
      if (!path) return;
      setBusy(true);
      if (caseId) {
        await api.importVoiceFileToCase(path, caseId);
      } else {
        await api.importVoiceFile(path);
      }
      onChanged();
    } catch (e) {
      onError(e);
    } finally {
      setBusy(false);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await api.deleteVoiceNote(id);
      setConfirmId(null);
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  const handleChangeNoteCase = async (noteId: number, nextCaseId: number) => {
    try {
      await api.setVoiceNoteCase(noteId, nextCaseId);
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  const visibleNotes = notes.filter((n) => {
    if (caseId || caseFilter === "all") return true;
    if (caseFilter === "none") return !n.case_id;
    return String(n.case_id ?? "") === caseFilter;
  });

  const mm = String(Math.floor(seconds / 60)).padStart(2, "0");
  const ss = String(seconds % 60).padStart(2, "0");

  return (
    <div className="w-full max-w-3xl mx-auto px-6 py-6 space-y-6">
      <div className="rounded-xl border border-hairline bg-canvas p-5 flex flex-wrap items-center justify-between gap-4">
        <div className="space-y-1 min-w-0">
          <h1 className="text-sm font-semibold text-ink">Дневник симптомов</h1>
          <p className="text-xs text-ink-muted">
            {recording ? (
              <span className="inline-flex items-center gap-1.5 text-ink tabular-nums">
                <span
                  className="w-2 h-2 rounded-full animate-pulse"
                  style={{ backgroundColor: "var(--status-error)" }}
                />
                Идёт запись · {mm}:{ss}
              </span>
            ) : busy ? (
              "Модель MedGemma 2 E4B расшифровывает запись..."
            ) : (
              "Надиктуйте самочувствие до 30 секунд — аудио обрабатывается локально."
            )}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2 shrink-0">
          {!caseId && cases.length > 0 ? (
            <select
              aria-label="Фильтр диктовок по истории"
              value={caseFilter}
              onChange={(e) => setCaseFilter(e.target.value)}
              className="px-2.5 py-1.5 rounded-lg bg-paper border border-hairline text-xs text-ink-soft max-w-40"
            >
              <option value="all">Все истории</option>
              <option value="none">Без истории</option>
              {cases.map((c) => (
                <option key={c.id} value={String(c.id)}>
                  {c.title}
                </option>
              ))}
            </select>
          ) : null}
          <button
            type="button"
            disabled={busy || recording}
            onClick={handleImportAudio}
            className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-paper border border-hairline text-xs text-ink-soft hover:bg-selection pressable disabled:opacity-50"
          >
            <FolderOpen className="w-3.5 h-3.5" />
            <span>Выбрать файл</span>
          </button>

          <button
            type="button"
            disabled={busy}
            onClick={toggleRecord}
            className="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg text-xs font-medium pressable disabled:opacity-50"
            style={
              recording
                ? { backgroundColor: "var(--status-error)", color: "#FFFFFF" }
                : { backgroundColor: "var(--ink)", color: "var(--bg-canvas)" }
            }
          >
            {recording ? <Square className="w-3.5 h-3.5" /> : <Mic className="w-3.5 h-3.5" />}
            <span>{recording ? "Стоп" : "Записать"}</span>
          </button>
        </div>
      </div>

      {busy ? (
        <div className="rounded-xl border border-hairline bg-canvas p-4 space-y-2">
          <div className="h-3.5 w-1/3 rounded skeleton" />
          <div className="h-3.5 w-full rounded skeleton" />
        </div>
      ) : null}

      <div className="space-y-3">
        {visibleNotes.length === 0 ? (
          <div className="rounded-xl border border-hairline bg-canvas p-6 text-center text-xs text-ink-muted">
            Пока нет голосовых заметок.
          </div>
        ) : (
          visibleNotes.map((n) => (
            <article key={n.id} className="rounded-xl border border-hairline bg-canvas p-4 space-y-2.5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex flex-wrap items-center gap-2 text-xs text-ink-muted tabular-nums">
                  <span>{n.recorded_at.slice(0, 16).replace("T", " ")}</span>
                  <span className="px-2 py-0.5 rounded bg-paper border border-hairline text-[11px] text-ink-soft">
                    {severityLabel(n.severity)}
                  </span>
                </div>

                <div className="flex items-center gap-2 shrink-0">
                  {cases.length > 0 ? (
                    <select
                      aria-label="История диктовки"
                      value={n.case_id ? String(n.case_id) : "0"}
                      onChange={(e) => void handleChangeNoteCase(n.id, Number(e.target.value))}
                      className="px-2 py-0.5 rounded-md bg-paper border border-hairline text-[11px] text-ink-soft max-w-40"
                    >
                      <option value="0">Без истории</option>
                      {cases.map((c) => (
                        <option key={c.id} value={String(c.id)}>
                          {c.title}
                        </option>
                      ))}
                    </select>
                  ) : null}

                {confirmId === n.id ? (
                  <div className="flex items-center gap-1">
                    <button
                      type="button"
                      onClick={() => handleDelete(n.id)}
                      className="px-2 py-0.5 rounded text-[11px] text-white pressable"
                      style={{ backgroundColor: "var(--status-error)" }}
                    >
                      Удалить
                    </button>
                    <button
                      type="button"
                      onClick={() => setConfirmId(null)}
                      className="px-2 py-0.5 rounded bg-paper border border-hairline text-[11px] text-ink-muted pressable"
                    >
                      Отмена
                    </button>
                  </div>
                ) : (
                  <button
                    type="button"
                    aria-label="Удалить заметку"
                    onClick={() => setConfirmId(n.id)}
                    className="p-1 rounded text-ink-faint hover:text-ink"
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                  </button>
                )}
                </div>
              </div>

              {n.summary_ru ? (
                <MarkdownContent content={n.summary_ru} className="text-xs font-medium text-ink" />
              ) : null}
              <p className="text-xs text-ink-soft leading-relaxed">{n.transcript}</p>

              {(n.symptoms?.length ?? 0) > 0 ? (
                <div className="flex flex-wrap gap-1.5 pt-0.5">
                  {(n.symptoms ?? []).map((sym, idx) => (
                    <span
                      key={idx}
                      className="px-2 py-0.5 rounded-md bg-paper border border-hairline text-[11px] text-ink-muted"
                    >
                      {sym}
                    </span>
                  ))}
                </div>
              ) : null}
            </article>
          ))
        )}
      </div>
    </div>
  );
}
