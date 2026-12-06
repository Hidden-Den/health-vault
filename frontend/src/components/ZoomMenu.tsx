import { useEffect, useRef, useState } from "react";

interface ZoomMenuProps {
  zoomPct: number;
  onZoomIn: () => void;
  onZoomOut: () => void;
  onZoomReset: () => void;
  onZoomSet: (pct: number) => void;
}

const PRESETS = [80, 90, 100, 110, 125, 150];

export function ZoomMenu({
  zoomPct,
  onZoomIn,
  onZoomOut,
  onZoomReset,
  onZoomSet,
}: ZoomMenuProps) {
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: PointerEvent) => {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    window.addEventListener("pointerdown", onDown);
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("pointerdown", onDown);
      window.removeEventListener("keydown", onKey);
    };
  }, [open]);

  return (
    <div ref={rootRef} className="relative shrink-0">
      <button
        type="button"
        aria-expanded={open}
        aria-label="Масштаб интерфейса"
        onClick={() => setOpen((v) => !v)}
        className="px-2 py-0.5 rounded-md bg-paper border border-hairline text-[11px] font-mono tabular-nums text-ink-muted hover:text-ink pressable"
      >
        {zoomPct}%
      </button>

      {open ? (
        <div
          role="group"
          aria-label="Выбор масштаба"
          className="absolute bottom-full right-0 mb-2 w-44 rounded-xl bg-panel border border-hairline p-2 space-y-2 z-50 animate-surface-enter"
        >
          <div className="flex items-center justify-between gap-1">
            <button
              type="button"
              aria-label="Уменьшить масштаб"
              onClick={onZoomOut}
              className="px-2 py-1 rounded-md bg-paper border border-hairline text-xs text-ink hover:bg-selection pressable"
            >
              −
            </button>
            <button
              type="button"
              onClick={onZoomReset}
              className="flex-1 py-1 rounded-md bg-paper border border-hairline text-xs font-mono tabular-nums text-ink hover:bg-selection pressable"
            >
              {zoomPct}%
            </button>
            <button
              type="button"
              aria-label="Увеличить масштаб"
              onClick={onZoomIn}
              className="px-2 py-1 rounded-md bg-paper border border-hairline text-xs text-ink hover:bg-selection pressable"
            >
              +
            </button>
          </div>

          <div className="grid grid-cols-3 gap-1">
            {PRESETS.map((pct) => (
              <button
                key={pct}
                type="button"
                onClick={() => {
                  onZoomSet(pct);
                  setOpen(false);
                }}
                className={`py-1 rounded-md text-[11px] font-mono tabular-nums pressable ${
                  zoomPct === pct
                    ? "bg-selection text-ink font-medium"
                    : "text-ink-muted hover:text-ink hover:bg-paper"
                }`}
              >
                {pct}%
              </button>
            ))}
          </div>
        </div>
      ) : null}
    </div>
  );
}
