export const SIDEBAR_DEFAULT_WIDTH = 260;
export const SIDEBAR_MIN_WIDTH = 220;
export const SIDEBAR_MAX_WIDTH = 420;
const STORAGE_KEY_DEFAULT = "app_sidebar_width";

export interface SplitResizerOptions {
  sidebar: HTMLElement;
  shell: HTMLElement;
  handle: HTMLElement;
  storageKey?: string;
  defaultWidth?: number;
  min?: number;
  max?: number;
}

export function attachSplitResizer({
  sidebar,
  shell,
  handle,
  storageKey = STORAGE_KEY_DEFAULT,
  defaultWidth = SIDEBAR_DEFAULT_WIDTH,
  min = SIDEBAR_MIN_WIDTH,
  max = SIDEBAR_MAX_WIDTH,
}: SplitResizerOptions): () => void {
  const clamp = (w: number): number => {
    const viewportCap = Math.max(min, Math.floor(window.innerWidth * 0.45));
    const upper = Math.min(max, viewportCap);
    return Math.round(Math.min(upper, Math.max(min, w)));
  };

  const apply = (w: number, persist = false) => {
    const next = clamp(w);
    sidebar.style.width = `${next}px`;
    handle.setAttribute("aria-valuenow", String(next));
    if (persist) {
      try {
        localStorage.setItem(storageKey, String(next));
      } catch {
        // ignore storage quota errors
      }
    }
  };

  let stored = NaN;
  try {
    stored = parseFloat(localStorage.getItem(storageKey) ?? "");
  } catch {
    stored = NaN;
  }
  apply(Number.isFinite(stored) ? stored : defaultWidth, false);

  let dragStartX: number | null = null;
  let dragStartW: number | null = null;
  let hovering = false;

  const setGlowY = (clientY: number) => {
    const rect = shell.getBoundingClientRect();
    shell.style.setProperty("--edge-glow-y", `${clientY - rect.top}px`);
  };

  const restoreBodyDragStyles = () => {
    document.body.style.userSelect = "";
    document.body.style.cursor = "";
  };

  const onPointerEnter = (e: PointerEvent) => {
    hovering = true;
    setGlowY(e.clientY);
    shell.dataset.edgeActive = "true";
  };

  const onPointerMove = (e: PointerEvent) => {
    setGlowY(e.clientY);
    if (dragStartX !== null && dragStartW !== null) {
      apply(dragStartW + (e.clientX - dragStartX), false);
    }
  };

  const onPointerLeave = () => {
    hovering = false;
    if (dragStartX === null) {
      shell.dataset.edgeActive = "false";
    }
  };

  const onPointerDown = (e: PointerEvent) => {
    if (e.button !== 0) return;
    e.preventDefault();
    dragStartX = e.clientX;
    dragStartW = sidebar.getBoundingClientRect().width;
    document.body.style.userSelect = "none";
    document.body.style.cursor = "col-resize";
    try {
      handle.setPointerCapture(e.pointerId);
    } catch {
      // ignore if synthetic event
    }
    shell.dataset.edgeActive = "true";
    setGlowY(e.clientY);
  };

  const endDrag = (e: PointerEvent) => {
    if (dragStartX === null || dragStartW === null) return;
    apply(dragStartW + (e.clientX - dragStartX), true);
    dragStartX = null;
    dragStartW = null;
    restoreBodyDragStyles();
    try {
      if (handle.hasPointerCapture(e.pointerId)) {
        handle.releasePointerCapture(e.pointerId);
      }
    } catch {
      // ignore
    }
    if (!hovering && !handle.matches(":hover")) {
      shell.dataset.edgeActive = "false";
    }
  };

  const onDoubleClick = () => {
    apply(defaultWidth, true);
  };

  const onKeyDown = (e: KeyboardEvent) => {
    const step = e.shiftKey ? 24 : 12;
    const cur = sidebar.getBoundingClientRect().width;
    if (e.key === "ArrowLeft") {
      e.preventDefault();
      apply(cur - step, true);
    } else if (e.key === "ArrowRight") {
      e.preventDefault();
      apply(cur + step, true);
    } else if (e.key === "Home") {
      e.preventDefault();
      apply(min, true);
    } else if (e.key === "End") {
      e.preventDefault();
      apply(max, true);
    } else if (e.key === "Enter") {
      e.preventDefault();
      apply(defaultWidth, true);
    }
  };

  const onWindowResize = () => {
    const cur = sidebar.getBoundingClientRect().width;
    if (cur > 0) apply(cur, false);
  };

  handle.addEventListener("pointerenter", onPointerEnter);
  handle.addEventListener("pointermove", onPointerMove);
  handle.addEventListener("pointerleave", onPointerLeave);
  handle.addEventListener("pointerdown", onPointerDown);
  handle.addEventListener("pointerup", endDrag);
  handle.addEventListener("pointercancel", endDrag);
  handle.addEventListener("dblclick", onDoubleClick);
  handle.addEventListener("keydown", onKeyDown);
  window.addEventListener("resize", onWindowResize);

  return () => {
    handle.removeEventListener("pointerenter", onPointerEnter);
    handle.removeEventListener("pointermove", onPointerMove);
    handle.removeEventListener("pointerleave", onPointerLeave);
    handle.removeEventListener("pointerdown", onPointerDown);
    handle.removeEventListener("pointerup", endDrag);
    handle.removeEventListener("pointercancel", endDrag);
    handle.removeEventListener("dblclick", onDoubleClick);
    handle.removeEventListener("keydown", onKeyDown);
    window.removeEventListener("resize", onWindowResize);
    restoreBodyDragStyles();
  };
}
