import { ArrowUpRight, FilePlus2, Sparkles } from "lucide-react";
import type { OverviewStats } from "../lib/api";
import { FlagBadge, docTypeLabel, formatRefRange } from "./StatusBadge";

interface OverviewViewProps {
  stats: OverviewStats | null;
  loading: boolean;
  onOpenImport: () => void;
  onLoadDemo: () => void;
  onOpenDocument: (id: number) => void;
  onOpenTrend: (canonicalName: string) => void;
}

export function OverviewView({
  stats,
  loading,
  onOpenImport,
  onLoadDemo,
  onOpenDocument,
  onOpenTrend,
}: OverviewViewProps) {
  if (loading && !stats) {
    return (
      <div className="w-full max-w-4xl mx-auto px-6 py-6 space-y-4">
        <div className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,11rem),1fr))] gap-3">
          <div className="h-20 rounded-xl skeleton" />
          <div className="h-20 rounded-xl skeleton" />
          <div className="h-20 rounded-xl skeleton" />
        </div>
        <div className="h-44 rounded-xl skeleton" />
      </div>
    );
  }

  if (!stats || stats.document_count === 0) {
    return (
      <div className="min-h-full w-full flex flex-col items-center justify-center p-6">
        <div className="my-auto max-w-md w-full rounded-xl border border-hairline bg-canvas p-6 text-center space-y-4">
          <div className="mx-auto w-10 h-10 rounded-lg bg-paper border border-hairline flex items-center justify-center">
            <FilePlus2 className="w-5 h-5 text-ink" />
          </div>
          <div className="space-y-1.5">
            <h1 className="text-base font-semibold text-ink">Архив пока пуст</h1>
            <p className="text-xs text-ink-muted leading-relaxed">
              Загрузите PDF или фото анализа. Локальная модель извлечёт показатели и сохранит их на вашем Mac.
            </p>
          </div>
          <div className="flex flex-wrap items-center justify-center gap-2 pt-1">
            <button
              type="button"
              onClick={onOpenImport}
              className="px-3.5 py-1.5 rounded-lg bg-ink text-canvas text-xs font-medium pressable"
            >
              Добавить документ
            </button>
            <button
              type="button"
              onClick={onLoadDemo}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-paper border border-hairline text-xs text-ink-soft hover:bg-selection pressable"
            >
              <Sparkles className="w-3.5 h-3.5" />
              <span>Демо-данные</span>
            </button>
          </div>
        </div>
      </div>
    );
  }

  const abnormals = stats.abnormal_latest ?? [];
  const recents = stats.recent_docs ?? [];

  return (
    <div className="w-full max-w-4xl mx-auto px-6 py-6 space-y-6">
      <section className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,11rem),1fr))] gap-3">
        <div className="rounded-xl border border-hairline bg-canvas p-4">
          <div className="text-xs text-ink-muted">Документов</div>
          <div className="mt-1 text-2xl font-semibold text-ink tabular-nums">{stats.document_count}</div>
        </div>
        <div className="rounded-xl border border-hairline bg-canvas p-4">
          <div className="text-xs text-ink-muted">Отклонений</div>
          <div className="mt-1 text-2xl font-semibold text-ink tabular-nums">{stats.abnormal_count}</div>
        </div>
        <div className="rounded-xl border border-hairline bg-canvas p-4">
          <div className="text-xs text-ink-muted">Голосовых заметок</div>
          <div className="mt-1 text-2xl font-semibold text-ink tabular-nums">{stats.voice_note_count}</div>
        </div>
      </section>

      <section className="space-y-2.5">
        <div className="flex items-center gap-2">
          <h2 className="text-sm font-semibold text-ink">Отклонения от нормы</h2>
          <span className="px-1.5 py-0.5 text-[11px] rounded bg-paper border border-hairline text-ink-muted tabular-nums">
            {abnormals.length}
          </span>
        </div>

        {abnormals.length === 0 ? (
          <div className="rounded-xl border border-hairline bg-canvas p-4 text-xs text-ink-muted">
            По последним анализам все отслеживаемые показатели в пределах нормы.
          </div>
        ) : (
          <div className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,17rem),1fr))] gap-2.5">
            {abnormals.map((b) => (
              <button
                key={b.canonical_name}
                type="button"
                onClick={() => onOpenTrend(b.canonical_name)}
                className="text-left rounded-xl border border-hairline bg-canvas hover:bg-paper p-3.5 pressable flex items-center justify-between gap-3"
              >
                <div className="min-w-0 space-y-1">
                  <div className="flex items-center gap-2">
                    <span className="text-xs font-medium text-ink truncate">{b.display_name}</span>
                    <FlagBadge flag={b.flag} />
                  </div>
                  <div className="text-xs text-ink-muted tabular-nums">
                    {b.value} {b.unit} · норма {formatRefRange(b)} · {b.doc_date}
                  </div>
                </div>
                <ArrowUpRight className="w-4 h-4 text-ink-faint shrink-0" />
              </button>
            ))}
          </div>
        )}
      </section>

      <section className="space-y-2.5">
        <h2 className="text-sm font-semibold text-ink">Последние документы</h2>
        <div className="rounded-xl border border-hairline bg-canvas divide-y divide-subtle overflow-hidden">
          {recents.map((doc) => (
            <button
              key={doc.id}
              type="button"
              onClick={() => onOpenDocument(doc.id)}
              className="w-full text-left px-4 py-3 hover:bg-paper pressable flex items-center justify-between gap-3"
            >
              <div className="min-w-0">
                <div className="text-xs font-medium text-ink truncate">{doc.title}</div>
                <div className="text-[11px] text-ink-muted truncate mt-0.5">
                  {docTypeLabel(doc.doc_type)} · {doc.doc_date}
                </div>
              </div>
              <ArrowUpRight className="w-4 h-4 text-ink-faint shrink-0" />
            </button>
          ))}
        </div>
      </section>
    </div>
  );
}
