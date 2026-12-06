import { useEffect, useState } from "react";
import { api, type Biomarker, type BiomarkerSummary } from "../lib/api";
import { FlagBadge, formatRefRange, pluralMeasurements } from "./StatusBadge";

interface TrendsViewProps {
  selectedCanon: string | null;
  refreshTick: number;
  onSelectCanon: (canon: string) => void;
  onError: (err: unknown) => void;
}

export function TrendsView({
  selectedCanon,
  refreshTick,
  onSelectCanon,
  onError,
}: TrendsViewProps) {
  const [catalog, setCatalog] = useState<BiomarkerSummary[]>([]);
  const [points, setPoints] = useState<Biomarker[]>([]);
  const [hoverIdx, setHoverIdx] = useState<number | null>(null);

  useEffect(() => {
    api
      .listBiomarkerCatalog()
      .then((list) => {
        setCatalog(list);
        if (list.length > 0 && (!selectedCanon || !list.some((c) => c.canonical_name === selectedCanon))) {
          onSelectCanon(list[0].canonical_name);
        }
      })
      .catch(onError);
  }, [refreshTick]);

  useEffect(() => {
    setHoverIdx(null);
    if (!selectedCanon) {
      setPoints([]);
      return;
    }
    api.getBiomarkerTrend(selectedCanon).then(setPoints).catch(onError);
  }, [selectedCanon, refreshTick]);

  const activeMeta = catalog.find((c) => c.canonical_name === selectedCanon) ?? null;

  if (catalog.length === 0) {
    return (
      <div className="min-h-full w-full flex flex-col items-center justify-center p-6">
        <div className="my-auto max-w-sm w-full rounded-xl border border-hairline bg-canvas p-6 text-center space-y-2">
          <h1 className="text-sm font-semibold text-ink">Нет данных динамики</h1>
          <p className="text-xs text-ink-muted">
            Добавьте хотя бы один анализ, чтобы отслеживать изменения показателей.
          </p>
        </div>
      </div>
    );
  }

  const delta =
    points.length > 1
      ? Math.round((points[points.length - 1].value - points[0].value) * 100) / 100
      : null;

  return (
    <div className="master-detail">
      <div className="master-pane bg-canvas overflow-y-auto divide-y divide-subtle">
        {catalog.map((c) => (
          <button
            key={c.canonical_name}
            type="button"
            onClick={() => onSelectCanon(c.canonical_name)}
            className={`w-full text-left px-3 py-2.5 pressable ${
              selectedCanon === c.canonical_name ? "bg-selection" : "hover:bg-paper"
            }`}
          >
            <div className="flex items-center justify-between gap-2">
              <span className="text-xs font-medium text-ink truncate">{c.display_name}</span>
              <FlagBadge flag={c.latest_flag} />
            </div>
            <div className="mt-0.5 flex items-center justify-between text-[11px] text-ink-muted tabular-nums">
              <span>
                {c.latest_value} {c.unit}
              </span>
              <span>{pluralMeasurements(c.count)}</span>
            </div>
          </button>
        ))}
      </div>

      <div className="flex-1 overflow-y-auto min-w-0">
        {!activeMeta || points.length === 0 ? (
          <div className="min-h-full flex items-center justify-center p-6 text-xs text-ink-muted">
            Выберите показатель из списка
          </div>
        ) : (
          <div className="w-full max-w-3xl mx-auto px-6 py-6 space-y-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
              <div>
                <h1 className="text-base font-semibold text-ink">{activeMeta.display_name}</h1>
                <p className="text-xs text-ink-muted mt-0.5 tabular-nums">
                  Последнее значение: {activeMeta.latest_value} {activeMeta.unit} · норма{" "}
                  {formatRefRange({
                    ref_min: activeMeta.ref_min,
                    ref_max: activeMeta.ref_max,
                    ref_text: "",
                  })}
                </p>
              </div>
              <div className="flex items-center gap-2">
                {delta != null ? (
                  <span className="px-2 py-0.5 rounded bg-paper border border-hairline text-[11px] font-medium text-ink-soft tabular-nums">
                    {delta > 0 ? `+${delta}` : delta} {activeMeta.unit}
                  </span>
                ) : null}
                <FlagBadge flag={activeMeta.latest_flag} />
              </div>
            </div>

            <TrendChart points={points} hoverIdx={hoverIdx} onHover={setHoverIdx} />

            <div className="table-wrapper rounded-xl border border-hairline bg-canvas">
              <table className="w-full text-left border-collapse text-xs">
                <thead>
                  <tr className="border-b border-hairline text-ink-muted">
                    <th className="py-2 px-3 font-medium">Дата</th>
                    <th className="py-2 px-3 font-medium text-right">Значение</th>
                    <th className="py-2 px-3 font-medium">Референс</th>
                    <th className="py-2 px-3 font-medium">Статус</th>
                    <th className="py-2 px-3 font-medium">Документ</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-subtle">
                  {points.map((p) => (
                    <tr key={p.id}>
                      <td className="py-2 px-3 tabular-nums text-ink-muted">{p.doc_date}</td>
                      <td className="py-2 px-3 tabular-nums font-medium text-ink text-right">
                        {p.value} {p.unit}
                      </td>
                      <td className="py-2 px-3 tabular-nums text-ink-muted">{formatRefRange(p)}</td>
                      <td className="py-2 px-3">
                        <FlagBadge flag={p.flag} />
                      </td>
                      <td className="py-2 px-3 text-ink-soft truncate max-w-xs">{p.doc_title}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

function TrendChart({
  points,
  hoverIdx,
  onHover,
}: {
  points: Biomarker[];
  hoverIdx: number | null;
  onHover: (idx: number | null) => void;
}) {
  const W = 680;
  const H = 220;
  const PAD_L = 48;
  const PAD_R = 24;
  const PAD_T = 20;
  const PAD_B = 34;

  const vals = points.map((p) => p.value);
  const latest = points[points.length - 1];
  const refMin = latest.ref_min ?? null;
  const refMax = latest.ref_max ?? null;

  let minY = Math.min(...vals);
  let maxY = Math.max(...vals);
  if (refMin != null) minY = Math.min(minY, refMin);
  if (refMax != null) maxY = Math.max(maxY, refMax);
  if (minY === maxY) {
    minY -= 1;
    maxY += 1;
  }
  const padY = (maxY - minY) * 0.15;
  minY -= padY;
  maxY += padY;

  const mapX = (i: number) =>
    points.length === 1
      ? (PAD_L + W - PAD_R) / 2
      : PAD_L + (i / (points.length - 1)) * (W - PAD_L - PAD_R);
  const mapY = (v: number) => H - PAD_B - ((v - minY) / (maxY - minY)) * (H - PAD_T - PAD_B);

  const poly = points.map((p, i) => `${mapX(i)},${mapY(p.value)}`).join(" ");
  const bandTop = refMax != null ? mapY(refMax) : null;
  const bandBot = refMin != null ? mapY(refMin) : null;
  const midY = (minY + maxY) / 2;

  const dotColor = (flag: string) => {
    if (flag === "high") return "var(--status-error)";
    if (flag === "low") return "var(--status-warn)";
    return "var(--status-success)";
  };

  return (
    <div className="rounded-xl border border-hairline bg-canvas p-4">
      <svg viewBox={`0 0 ${W} ${H}`} className="w-full h-56 overflow-visible">
        {bandTop != null && bandBot != null ? (
          <rect
            x={PAD_L}
            y={bandTop}
            width={W - PAD_L - PAD_R}
            height={Math.max(2, bandBot - bandTop)}
            fill="var(--status-success)"
            opacity={0.1}
            rx={4}
          />
        ) : null}

        <line
          x1={PAD_L}
          y1={mapY(midY)}
          x2={W - PAD_R}
          y2={mapY(midY)}
          stroke="var(--border-subtle)"
          strokeDasharray="3 3"
        />
        <line x1={PAD_L} y1={H - PAD_B} x2={W - PAD_R} y2={H - PAD_B} stroke="var(--border-hairline)" />
        <line x1={PAD_L} y1={PAD_T} x2={PAD_L} y2={H - PAD_B} stroke="var(--border-hairline)" />

        <text x={PAD_L - 8} y={PAD_T + 4} textAnchor="end" fontSize="10" fill="var(--ink-muted)">
          {maxY.toFixed(1)}
        </text>
        <text x={PAD_L - 8} y={mapY(midY) + 3} textAnchor="end" fontSize="10" fill="var(--ink-faint)">
          {midY.toFixed(1)}
        </text>
        <text x={PAD_L - 8} y={H - PAD_B} textAnchor="end" fontSize="10" fill="var(--ink-muted)">
          {minY.toFixed(1)}
        </text>

        {points.length > 1 ? (
          <polyline
            fill="none"
            stroke="var(--ink)"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            points={poly}
          />
        ) : null}

        {hoverIdx != null && points[hoverIdx] ? (
          <line
            x1={mapX(hoverIdx)}
            y1={PAD_T}
            x2={mapX(hoverIdx)}
            y2={H - PAD_B}
            stroke="var(--border-hairline)"
            strokeDasharray="2 2"
          />
        ) : null}

        {points.map((p, i) => {
          const cx = mapX(i);
          const cy = mapY(p.value);
          return (
            <g
              key={p.id}
              onMouseEnter={() => onHover(i)}
              onMouseLeave={() => onHover(null)}
              className="cursor-pointer"
            >
              <circle cx={cx} cy={cy} r={14} fill="transparent" />
              <circle
                cx={cx}
                cy={cy}
                r={hoverIdx === i ? 6 : 4.5}
                fill={dotColor(p.flag)}
                stroke="var(--bg-canvas)"
                strokeWidth="2"
              />
              <text x={cx} y={H - 12} textAnchor="middle" fontSize="10" fill="var(--ink-muted)">
                {p.doc_date}
              </text>
            </g>
          );
        })}
      </svg>

      <div className="mt-2 min-h-4 text-xs text-ink-soft tabular-nums">
        {hoverIdx != null && points[hoverIdx] ? (
          <>
            {points[hoverIdx].doc_date}: <strong className="text-ink">{points[hoverIdx].value}</strong>{" "}
            {points[hoverIdx].unit} — {points[hoverIdx].doc_title}
          </>
        ) : (
          <span className="text-ink-faint">Наведите на точку графика для деталей</span>
        )}
      </div>
    </div>
  );
}
