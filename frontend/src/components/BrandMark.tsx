export function BrandMark({ className = "w-10 h-10" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 128 128"
      className={className}
      aria-hidden="true"
      shapeRendering="geometricPrecision"
    >
      <rect
        x="4"
        y="4"
        width="120"
        height="120"
        rx="28"
        fill="var(--bg-panel)"
        stroke="var(--border-hairline)"
        strokeWidth="3"
      />
      <rect
        x="26"
        y="26"
        width="76"
        height="76"
        rx="16"
        fill="none"
        stroke="var(--ink)"
        strokeWidth="7"
      />
      <path
        d="M56 42h16v14h14v16H72v14H56V72H42V56h14V42z"
        fill="var(--status-error)"
      />
    </svg>
  );
}
