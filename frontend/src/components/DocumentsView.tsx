import {
  Activity,
  Check,
  ChevronLeft,
  ChevronRight,
  Copy,
  ExternalLink,
  Eye,
  Plus,
  Search,
  Sparkles,
  Trash2,
  X,
} from "lucide-react";
import { useEffect, useState } from "react";
import { api, type Biomarker, type Document, type DocumentPreview, type HealthCase } from "../lib/api";
import { MarkdownContent } from "./MarkdownContent";
import { FlagBadge, docTypeLabel, formatRefRange } from "./StatusBadge";

interface DocumentsViewProps {
  caseId?: number | null;
  cases?: HealthCase[];
  selectedId: number | null;
  refreshTick: number;
  onSelectId: (id: number | null) => void;
  onChanged: () => void;
  onError: (err: unknown) => void;
  onOpenImport: () => void;
  onOpenTrend: (canonicalName: string) => void;
}

const FILTERS = [
  { id: "all", label: "Все" },
  { id: "lab", label: "Анализы" },
  { id: "discharge", label: "Выписки" },
  { id: "prescription", label: "Рецепты" },
  { id: "imaging", label: "Снимки" },
];

export function DocumentsView({
  caseId = null,
  cases = [],
  selectedId,
  refreshTick,
  onSelectId,
  onChanged,
  onError,
  onOpenImport,
  onOpenTrend,
}: DocumentsViewProps) {
  const [filter, setFilter] = useState("all");
  const [caseFilter, setCaseFilter] = useState<string>("all");
  const [search, setSearch] = useState("");
  const [docs, setDocs] = useState<Document[]>([]);
  const [activeDoc, setActiveDoc] = useState<Document | null>(null);
  const [editingRow, setEditingRow] = useState<Biomarker | null>(null);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [explaining, setExplaining] = useState(false);
  const [copiedQuestions, setCopiedQuestions] = useState(false);
  const [checkedQuestions, setCheckedQuestions] = useState<Record<number, boolean>>({});
  const [previewOpen, setPreviewOpen] = useState(false);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [preview, setPreview] = useState<DocumentPreview | null>(null);
  const [previewPage, setPreviewPage] = useState(0);

  useEffect(() => {
    const req = caseId ? api.listDocumentsByCase(caseId, filter) : api.listDocuments(filter);
    req
      .then((list) => {
        setDocs(list);
        if (list.length > 0 && (!selectedId || !list.some((d) => d.id === selectedId))) {
          onSelectId(list[0].id);
        } else if (list.length === 0) {
          onSelectId(null);
          setActiveDoc(null);
        }
      })
      .catch(onError);
  }, [caseId, filter, refreshTick]);

  useEffect(() => {
    setConfirmDelete(false);
    setEditingRow(null);
    setCheckedQuestions({});
    setPreviewOpen(false);
    setPreview(null);
    setPreviewPage(0);
    if (!selectedId) {
      setActiveDoc(null);
      return;
    }
    api.getDocument(selectedId).then(setActiveDoc).catch(onError);
  }, [selectedId, refreshTick]);

  const togglePreview = async () => {
    if (!activeDoc) return;
    if (previewOpen) {
      setPreviewOpen(false);
      return;
    }
    setPreviewOpen(true);
    setPreviewLoading(true);
    setPreviewPage(0);
    try {
      const p = await api.getDocumentOriginalPreview(activeDoc.id);
      setPreview(p);
    } catch (e) {
      onError(e);
      setPreviewOpen(false);
    } finally {
      setPreviewLoading(false);
    }
  };

  const handleSaveRow = async (row: Biomarker) => {
    try {
      await api.upsertBiomarker(row);
      setEditingRow(null);
      const updated = await api.getDocument(row.document_id);
      setActiveDoc(updated);
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  const handleDeleteRow = async (id: number) => {
    if (!activeDoc) return;
    try {
      await api.deleteBiomarker(id);
      const updated = await api.getDocument(activeDoc.id);
      setActiveDoc(updated);
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  const handleAddRow = async () => {
    if (!activeDoc) return;
    try {
      const saved = await api.upsertBiomarker({
        id: 0,
        document_id: activeDoc.id,
        canonical_name: "new_marker",
        display_name: "Новый показатель",
        value: 0,
        unit: "",
        ref_min: null,
        ref_max: null,
        ref_text: "",
        flag: "normal",
      } as Biomarker);
      const updated = await api.getDocument(activeDoc.id);
      setActiveDoc(updated);
      setEditingRow(saved);
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  const handleDeepExplain = async () => {
    if (!activeDoc || explaining) return;
    setExplaining(true);
    try {
      const updated = await api.deepExplainDocument(activeDoc.id, "medgemma-2-26b-a4b");
      setActiveDoc(updated);
      onChanged();
    } catch (e) {
      onError(e);
    } finally {
      setExplaining(false);
    }
  };

  const handleDeleteDoc = async () => {
    if (!activeDoc) return;
    try {
      await api.deleteDocument(activeDoc.id);
      setConfirmDelete(false);
      onSelectId(null);
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  const copyQuestions = async () => {
    const qs = activeDoc?.questions ?? [];
    if (!qs.length) return;
    await navigator.clipboard.writeText(qs.map((q) => `• ${q}`).join("\n"));
    setCopiedQuestions(true);
    setTimeout(() => setCopiedQuestions(false), 1500);
  };

  const handleChangeDocCase = async (nextCaseId: number) => {
    if (!activeDoc) return;
    try {
      await api.setDocumentCase(activeDoc.id, nextCaseId);
      const updated = await api.getDocument(activeDoc.id);
      setActiveDoc(updated);
      onChanged();
    } catch (e) {
      onError(e);
    }
  };

  if (docs.length === 0 && filter === "all") {
    return (
      <div className="min-h-full w-full flex flex-col items-center justify-center p-6">
        <div className="my-auto max-w-sm w-full rounded-xl border border-hairline bg-canvas p-6 text-center space-y-3">
          <h1 className="text-sm font-semibold text-ink">Документов пока нет</h1>
          <p className="text-xs text-ink-muted">
            Загрузите первый бланк анализа, рецепт или выписку для автоматического разбора.
          </p>
          <button
            type="button"
            onClick={onOpenImport}
            className="px-3.5 py-1.5 rounded-lg bg-ink text-canvas text-xs font-medium pressable"
          >
            Добавить документ
          </button>
        </div>
      </div>
    );
  }

  const previewPages = preview?.pages ?? [];
  const qLower = search.trim().toLowerCase();
  const visibleDocs = docs.filter((d) => {
    if (!caseId && caseFilter !== "all") {
      if (caseFilter === "none" && d.case_id) return false;
      if (caseFilter !== "none" && String(d.case_id ?? "") !== caseFilter) return false;
    }
    if (!qLower) return true;
    return (
      d.title.toLowerCase().includes(qLower) ||
      d.summary_ru.toLowerCase().includes(qLower) ||
      d.raw_text.toLowerCase().includes(qLower) ||
      d.doc_date.toLowerCase().includes(qLower)
    );
  });

  return (
    <div className="master-detail">
      <div className="master-pane bg-canvas flex flex-col min-h-0">
        <div className="p-2.5 border-b border-subtle space-y-2 shrink-0">
          <div className="flex items-center gap-1.5 px-2 py-1 rounded-lg bg-paper border border-hairline">
            <Search className="w-3.5 h-3.5 text-ink-muted shrink-0" />
            <input
              type="text"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Фильтр..."
              aria-label="Фильтр документов"
              className="w-full min-w-0 bg-transparent text-xs text-ink placeholder:text-ink-faint outline-none"
            />
            {search ? (
              <button
                type="button"
                aria-label="Сбросить фильтр"
                onClick={() => setSearch("")}
                className="text-ink-muted hover:text-ink shrink-0"
              >
                <X className="w-3 h-3" />
              </button>
            ) : null}
          </div>

          <div className="flex flex-wrap gap-1">
            {FILTERS.map((f) => (
              <button
                key={f.id}
                type="button"
                onClick={() => setFilter(f.id)}
                className={`px-2 py-1 rounded-md text-[11px] font-medium pressable ${
                  filter === f.id ? "bg-ink text-canvas" : "bg-paper text-ink-muted hover:text-ink"
                }`}
              >
                {f.label}
              </button>
            ))}
          </div>

          {!caseId && cases.length > 0 ? (
            <select
              aria-label="Фильтр по истории"
              value={caseFilter}
              onChange={(e) => setCaseFilter(e.target.value)}
              className="w-full px-2 py-1 rounded-lg bg-paper border border-hairline text-[11px] text-ink-soft"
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
        </div>

        <div className="flex-1 overflow-y-auto divide-y divide-subtle">
          {visibleDocs.length === 0 ? (
            <div className="p-4 text-center text-xs text-ink-muted">Нет документов</div>
          ) : (
            visibleDocs.map((d) => (
              <button
                key={d.id}
                type="button"
                onClick={() => onSelectId(d.id)}
                className={`w-full text-left px-3 py-2.5 pressable ${
                  activeDoc?.id === d.id ? "bg-selection" : "hover:bg-paper"
                }`}
              >
                <div className="text-xs font-medium text-ink truncate">{d.title}</div>
                <div className="text-[11px] text-ink-muted mt-0.5 flex items-center justify-between gap-2">
                  <span className="truncate">
                    {docTypeLabel(d.doc_type)}
                    {!caseId && d.case_title ? ` · ${d.case_title}` : ""}
                  </span>
                  <span className="shrink-0 tabular-nums">{d.doc_date}</span>
                </div>
              </button>
            ))
          )}
        </div>
      </div>

      <div className="flex-1 min-w-0 min-h-0 overflow-hidden">
        {!activeDoc ? (
          <div className="min-h-full flex items-center justify-center p-6 text-xs text-ink-muted">
            Выберите документ из списка
          </div>
        ) : (
          <div className={previewOpen ? "doc-with-preview" : "h-full min-h-0 overflow-y-auto"}>
            <div className={previewOpen ? "overflow-y-auto min-w-0" : ""}>
              <div className="w-full max-w-3xl mx-auto px-6 py-6 space-y-6">
                <div className="flex flex-wrap items-start justify-between gap-4">
                  <div className="min-w-0 space-y-1">
                    <h1 className="text-base font-semibold text-ink">{activeDoc.title}</h1>
                    <div className="flex flex-wrap items-center gap-2 text-xs text-ink-muted">
                      <span>{docTypeLabel(activeDoc.doc_type)}</span>
                      <span>·</span>
                      <span className="tabular-nums">{activeDoc.doc_date}</span>
                      {activeDoc.model_used ? (
                        <>
                          <span>·</span>
                          <span className="font-mono text-[11px]">{activeDoc.model_used}</span>
                        </>
                      ) : null}
                    </div>
                  </div>

                  <div className="flex flex-wrap items-center gap-2 shrink-0">
                    {cases.length > 0 ? (
                      <select
                        aria-label="История документа"
                        value={activeDoc.case_id ? String(activeDoc.case_id) : "0"}
                        onChange={(e) => void handleChangeDocCase(Number(e.target.value))}
                        className="px-2 py-1.5 rounded-lg bg-paper border border-hairline text-xs text-ink-soft max-w-44"
                      >
                        <option value="0">Без истории</option>
                        {cases.map((c) => (
                          <option key={c.id} value={String(c.id)}>
                            {c.title}
                          </option>
                        ))}
                      </select>
                    ) : null}

                    {activeDoc.source_path || activeDoc.raw_text ? (
                      <button
                        type="button"
                        onClick={togglePreview}
                        className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border text-xs font-medium pressable ${
                          previewOpen
                            ? "bg-selection border-hairline text-ink"
                            : "bg-paper border-hairline text-ink-soft hover:bg-selection"
                        }`}
                      >
                        <Eye className="w-3.5 h-3.5 shrink-0" />
                        <span>Оригинал</span>
                      </button>
                    ) : null}

                    <button
                      type="button"
                      disabled={explaining}
                      onClick={handleDeepExplain}
                      className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-paper border border-hairline text-xs font-medium text-ink hover:bg-selection pressable disabled:opacity-50"
                    >
                      <Sparkles className="w-3.5 h-3.5 shrink-0" />
                      <span>{explaining ? "Анализ..." : "Глубокий разбор"}</span>
                    </button>

                {confirmDelete ? (
                  <div className="flex items-center gap-1">
                    <button
                      type="button"
                      onClick={handleDeleteDoc}
                      className="px-2.5 py-1.5 rounded-lg text-xs font-medium text-white pressable"
                      style={{ backgroundColor: "var(--status-error)" }}
                    >
                      Удалить
                    </button>
                    <button
                      type="button"
                      onClick={() => setConfirmDelete(false)}
                      className="px-2 py-1.5 rounded-lg bg-paper border border-hairline text-xs text-ink-muted pressable"
                    >
                      Отмена
                    </button>
                  </div>
                ) : (
                  <button
                    type="button"
                    aria-label="Удалить документ"
                    onClick={() => setConfirmDelete(true)}
                    className="p-1.5 rounded-lg bg-paper border border-hairline text-ink-muted hover:text-ink pressable"
                  >
                    <Trash2 className="w-4 h-4" />
                  </button>
                )}
              </div>
            </div>

            {explaining ? (
              <div className="rounded-xl border border-hairline bg-canvas p-4 space-y-2">
                <div className="h-3.5 w-2/3 rounded skeleton" />
                <div className="h-3.5 w-full rounded skeleton" />
                <div className="h-3.5 w-4/5 rounded skeleton" />
              </div>
            ) : activeDoc.summary_ru ? (
              <section className="rounded-xl border border-hairline bg-canvas p-4 space-y-1.5">
                <h2 className="text-xs font-semibold text-ink">Объяснение</h2>
                <MarkdownContent content={activeDoc.summary_ru} className="text-xs text-ink-soft" />
              </section>
            ) : null}

            <section className="space-y-2">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2">
                  <h2 className="text-xs font-semibold text-ink">Показатели</h2>
                  <span className="px-1.5 py-0.5 text-[11px] rounded bg-paper border border-hairline text-ink-muted tabular-nums">
                    {(activeDoc.biomarkers ?? []).length}
                  </span>
                </div>
                <button
                  type="button"
                  onClick={handleAddRow}
                  className="inline-flex items-center gap-1 px-2 py-1 rounded-md bg-paper border border-hairline text-[11px] text-ink-soft hover:bg-selection pressable"
                >
                  <Plus className="w-3 h-3" />
                  <span>Строка</span>
                </button>
              </div>

              <div className="table-wrapper rounded-xl border border-hairline bg-canvas">
                <table className="w-full text-left border-collapse text-xs">
                  <thead>
                    <tr className="border-b border-hairline text-ink-muted">
                      <th className="py-2 px-3 font-medium">Показатель</th>
                      <th className="py-2 px-3 font-medium text-right">Значение</th>
                      <th className="py-2 px-3 font-medium">Единицы</th>
                      <th className="py-2 px-3 font-medium">Референс</th>
                      <th className="py-2 px-3 font-medium">Статус</th>
                      <th className="py-2 px-3 font-medium text-right">Действие</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-subtle">
                    {(activeDoc.biomarkers ?? []).map((b) => {
                      const isEd = editingRow?.id === b.id;
                      if (isEd && editingRow) {
                        return (
                          <tr
                            key={b.id}
                            className="bg-paper"
                            onKeyDown={(e) => {
                              if (e.key === "Enter") {
                                e.preventDefault();
                                void handleSaveRow(editingRow);
                              } else if (e.key === "Escape") {
                                setEditingRow(null);
                              }
                            }}
                          >
                            <td className="py-1.5 px-2">
                              <input
                                value={editingRow.display_name}
                                onChange={(e) =>
                                  setEditingRow({ ...editingRow, display_name: e.target.value })
                                }
                                className="w-full min-w-24 px-1.5 py-1 rounded bg-canvas border border-hairline text-xs"
                              />
                            </td>
                            <td className="py-1.5 px-2 text-right">
                              <input
                                type="number"
                                step="any"
                                value={editingRow.value}
                                onChange={(e) =>
                                  setEditingRow({
                                    ...editingRow,
                                    value: parseFloat(e.target.value) || 0,
                                  })
                                }
                                className="w-20 px-1.5 py-1 rounded bg-canvas border border-hairline text-xs tabular-nums text-right"
                              />
                            </td>
                            <td className="py-1.5 px-2">
                              <input
                                value={editingRow.unit}
                                onChange={(e) =>
                                  setEditingRow({ ...editingRow, unit: e.target.value })
                                }
                                className="w-16 px-1.5 py-1 rounded bg-canvas border border-hairline text-xs"
                              />
                            </td>
                            <td className="py-1.5 px-2">
                              <input
                                value={editingRow.ref_text}
                                onChange={(e) =>
                                  setEditingRow({ ...editingRow, ref_text: e.target.value })
                                }
                                className="w-20 px-1.5 py-1 rounded bg-canvas border border-hairline text-xs"
                              />
                            </td>
                            <td className="py-1.5 px-2">
                              <select
                                value={editingRow.flag}
                                onChange={(e) =>
                                  setEditingRow({ ...editingRow, flag: e.target.value })
                                }
                                className="px-1.5 py-1 rounded bg-canvas border border-hairline text-xs"
                              >
                                <option value="normal">Норма</option>
                                <option value="low">Ниже</option>
                                <option value="high">Выше</option>
                              </select>
                            </td>
                            <td className="py-1.5 px-2 text-right whitespace-nowrap space-x-1">
                              <button
                                type="button"
                                onClick={() => handleSaveRow(editingRow)}
                                className="px-2 py-1 rounded bg-ink text-canvas text-[11px] pressable"
                              >
                                Сохранить
                              </button>
                              <button
                                type="button"
                                onClick={() => setEditingRow(null)}
                                className="px-2 py-1 rounded bg-canvas border border-hairline text-[11px] text-ink-muted pressable"
                              >
                                Отмена
                              </button>
                            </td>
                          </tr>
                        );
                      }
                      return (
                        <tr
                          key={b.id}
                          onClick={() => setEditingRow(b)}
                          className="hover:bg-paper cursor-pointer"
                        >
                          <th className="py-2 px-3 font-medium text-ink">{b.display_name}</th>
                          <td className="py-2 px-3 tabular-nums text-ink text-right">{b.value}</td>
                          <td className="py-2 px-3 text-ink-muted">{b.unit || "—"}</td>
                          <td className="py-2 px-3 tabular-nums text-ink-muted">
                            {formatRefRange(b)}
                          </td>
                          <td className="py-2 px-3">
                            <FlagBadge flag={b.flag} />
                          </td>
                          <td className="py-2 px-3 text-right whitespace-nowrap space-x-1">
                            <button
                              type="button"
                              aria-label="Открыть динамику"
                              onClick={(e) => {
                                e.stopPropagation();
                                onOpenTrend(b.canonical_name);
                              }}
                              className="p-1 rounded text-ink-muted hover:text-ink"
                            >
                              <Activity className="w-3.5 h-3.5" />
                            </button>
                            <button
                              type="button"
                              aria-label="Удалить строку"
                              onClick={(e) => {
                                e.stopPropagation();
                                handleDeleteRow(b.id);
                              }}
                              className="p-1 rounded text-ink-faint hover:text-ink"
                            >
                              <Trash2 className="w-3.5 h-3.5" />
                            </button>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            </section>

            {(activeDoc.questions?.length ?? 0) > 0 ? (
              <section className="rounded-xl border border-hairline bg-canvas p-4 space-y-2.5">
                <div className="flex items-center justify-between">
                  <h2 className="text-xs font-semibold text-ink">Вопросы врачу</h2>
                  <button
                    type="button"
                    onClick={copyQuestions}
                    className="inline-flex items-center gap-1 px-2 py-1 rounded-md bg-paper border border-hairline text-[11px] text-ink-soft hover:bg-selection pressable"
                  >
                    {copiedQuestions ? <Check className="w-3 h-3" /> : <Copy className="w-3 h-3" />}
                    <span>{copiedQuestions ? "Скопировано" : "Скопировать"}</span>
                  </button>
                </div>
                <ul className="space-y-1.5">
                  {(activeDoc.questions ?? []).map((q, idx) => (
                    <li key={idx} className="flex items-start gap-2 text-xs">
                      <input
                        type="checkbox"
                        checked={!!checkedQuestions[idx]}
                        onChange={(e) =>
                          setCheckedQuestions({ ...checkedQuestions, [idx]: e.target.checked })
                        }
                        className="mt-0.5 accent-[var(--ink)]"
                      />
                      <span className={checkedQuestions[idx] ? "line-through text-ink-muted" : "text-ink-soft"}>
                        {q}
                      </span>
                    </li>
                  ))}
                </ul>
              </section>
            ) : null}
              </div>
            </div>

            {previewOpen ? (
              <aside className="doc-preview-pane bg-paper flex flex-col min-w-0 min-h-0">
                <div className="flex items-center justify-between gap-2 px-3 py-2 border-b border-hairline shrink-0">
                  <span className="text-xs font-medium text-ink truncate">
                    {preview?.filename || "Оригинал"}
                  </span>
                  <div className="flex items-center gap-1 shrink-0">
                    {preview?.kind === "image" && previewPages.length > 1 ? (
                      <>
                        <button
                          type="button"
                          aria-label="Предыдущая страница"
                          disabled={previewPage <= 0}
                          onClick={() => setPreviewPage((p) => Math.max(0, p - 1))}
                          className="p-1 rounded bg-panel border border-hairline text-ink-muted hover:text-ink disabled:opacity-40 pressable"
                        >
                          <ChevronLeft className="w-3.5 h-3.5" />
                        </button>
                        <span className="px-1.5 text-[11px] tabular-nums text-ink-muted">
                          {previewPage + 1} / {previewPages.length}
                        </span>
                        <button
                          type="button"
                          aria-label="Следующая страница"
                          disabled={previewPage >= previewPages.length - 1}
                          onClick={() =>
                            setPreviewPage((p) => Math.min(previewPages.length - 1, p + 1))
                          }
                          className="p-1 rounded bg-panel border border-hairline text-ink-muted hover:text-ink disabled:opacity-40 pressable"
                        >
                          <ChevronRight className="w-3.5 h-3.5" />
                        </button>
                      </>
                    ) : null}
                    {preview?.exists ? (
                      <button
                        type="button"
                        onClick={() => api.openDocumentOriginal(activeDoc.id).catch(onError)}
                        className="inline-flex items-center gap-1 px-2 py-1 rounded bg-panel border border-hairline text-[11px] text-ink-soft hover:text-ink pressable"
                      >
                        <ExternalLink className="w-3 h-3" />
                        <span>Открыть</span>
                      </button>
                    ) : null}
                    <button
                      type="button"
                      aria-label="Закрыть оригинал"
                      onClick={() => setPreviewOpen(false)}
                      className="p-1 rounded text-ink-muted hover:text-ink pressable"
                    >
                      <X className="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>

                <div className="flex-1 overflow-y-auto p-3 min-h-0">
                  {previewLoading ? (
                    <div className="space-y-2">
                      <div className="h-48 rounded-lg skeleton" />
                      <div className="h-3 w-2/3 rounded skeleton" />
                    </div>
                  ) : preview?.kind === "image" && previewPages[previewPage] ? (
                    <img
                      src={previewPages[previewPage]}
                      alt={preview.filename || activeDoc.title}
                      className="w-full h-auto rounded-lg border border-hairline bg-canvas"
                    />
                  ) : preview?.kind === "text" && preview.text ? (
                    <pre className="p-3 rounded-lg border border-hairline bg-canvas text-[11px] text-ink-soft whitespace-pre-wrap break-words font-mono leading-relaxed">
                      {preview.text}
                    </pre>
                  ) : (
                    <div className="h-full flex items-center justify-center text-xs text-ink-muted p-4 text-center">
                      Исходный файл недоступен
                    </div>
                  )}
                </div>
              </aside>
            ) : null}
          </div>
        )}
      </div>
    </div>
  );
}
