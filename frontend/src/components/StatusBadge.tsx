import type { Biomarker } from "../lib/api";

export function FlagBadge({ flag }: { flag: string }) {
  if (flag === "high") {
    return (
      <span className="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-medium bg-[var(--status-error-bg)] text-[var(--status-error)]">
        Выше
      </span>
    );
  }
  if (flag === "low") {
    return (
      <span className="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-medium bg-[var(--status-warn-bg)] text-[var(--status-warn)]">
        Ниже
      </span>
    );
  }
  return (
    <span className="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-medium bg-[var(--status-success-bg)] text-[var(--status-success-text)]">
      Норма
    </span>
  );
}

export function formatRefRange(b: Pick<Biomarker, "ref_min" | "ref_max" | "ref_text">): string {
  if (b.ref_text) return b.ref_text;
  if (b.ref_min != null && b.ref_max != null) return `${b.ref_min}–${b.ref_max}`;
  if (b.ref_max != null) return `< ${b.ref_max}`;
  if (b.ref_min != null) return `> ${b.ref_min}`;
  return "—";
}

export function docTypeLabel(t: string): string {
  switch (t) {
    case "lab":
      return "Анализы";
    case "discharge":
      return "Выписки";
    case "prescription":
      return "Рецепты";
    case "imaging":
      return "Снимки";
    default:
      return "Прочее";
  }
}

export function severityLabel(s: string): string {
  switch (s) {
    case "severe":
      return "Выраженно";
    case "moderate":
      return "Умеренно";
    default:
      return "Лёгко";
  }
}

export function pluralMeasurements(n: number): string {
  const mod10 = n % 10;
  const mod100 = n % 100;
  if (mod10 === 1 && mod100 !== 11) return `${n} замер`;
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return `${n} замера`;
  return `${n} замеров`;
}
