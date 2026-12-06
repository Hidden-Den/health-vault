export class UIZoomController {
  private key = "app_ui_zoom";
  private min = 0.7;
  private max = 2.0;
  private stepButton = 0.1;
  private stepWheel = 0.05;
  private onChange?: (pct: number) => void;
  public zoom = 1.0;

  constructor(opts?: { defaultZoom?: number; onChange?: (pct: number) => void }) {
    this.onChange = opts?.onChange;
    const saved = parseFloat(localStorage.getItem(this.key) || "");
    this.zoom = this.clamp(Number.isFinite(saved) ? saved : (opts?.defaultZoom ?? 1.0));
    this.apply();
  }

  private clamp(val: number): number {
    if (Number.isNaN(val)) return 1.0;
    return Math.round(Math.min(this.max, Math.max(this.min, val)) * 100) / 100;
  }

  public set(val: number): void {
    this.zoom = this.clamp(val);
    this.apply();
    localStorage.setItem(this.key, String(this.zoom));
    this.onChange?.(Math.round(this.zoom * 100));
  }

  private apply(): void {
    document.documentElement.style.setProperty("--app-zoom", String(this.zoom));
  }

  public zoomIn(step = this.stepButton): void {
    this.set(this.zoom + step);
  }

  public zoomOut(step = this.stepButton): void {
    this.set(this.zoom - step);
  }

  public reset(): void {
    this.set(1.0);
  }

  public bind(): () => void {
    let wheelAccum = 0;
    let lastWheelEventAt = 0;
    let lastStepAt = 0;

    const onKey = (e: KeyboardEvent) => {
      if (!(e.metaKey || e.ctrlKey)) return;
      if (e.key === "=" || e.key === "+") {
        e.preventDefault();
        this.zoomIn();
      } else if (e.key === "-") {
        e.preventDefault();
        this.zoomOut();
      } else if (e.key === "0") {
        e.preventDefault();
        this.reset();
      }
    };

    const onWheel = (e: WheelEvent) => {
      if (!(e.ctrlKey || e.metaKey)) return;
      e.preventDefault();

      const now = performance.now();
      if (now - lastWheelEventAt > 500) {
        wheelAccum = 0;
      }
      lastWheelEventAt = now;

      if (e.deltaY === 0) return;
      // Discrete line-mode mouse wheels (deltaMode === 1) step cleanly per notch;
      // high-frequency pixel trackpad pinch events stay clamped to keep zooming calm.
      const delta =
        e.deltaMode === 1
          ? Math.sign(e.deltaY) * 60
          : Math.max(-24, Math.min(24, e.deltaY));

      if ((delta > 0 && wheelAccum < 0) || (delta < 0 && wheelAccum > 0)) {
        wheelAccum = 0;
      }
      wheelAccum += delta;

      if (Math.abs(wheelAccum) < 60) return;
      if (now - lastStepAt < 110) return;

      lastStepAt = now;
      if (wheelAccum < 0) {
        this.zoomIn(this.stepWheel);
      } else {
        this.zoomOut(this.stepWheel);
      }
      wheelAccum = 0;
    };

    window.addEventListener("keydown", onKey);
    window.addEventListener("wheel", onWheel, { passive: false });
    return () => {
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("wheel", onWheel);
    };
  }
}
