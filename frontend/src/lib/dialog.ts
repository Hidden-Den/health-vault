import { useEffect, type RefObject } from "react";

export function useDialogModal(
  ref: RefObject<HTMLDialogElement | null>,
  open: boolean,
  onClose: () => void
): void {
  useEffect(() => {
    const dlg = ref.current;
    if (!dlg) return;
    if (open && !dlg.open) {
      dlg.showModal();
    } else if (!open && dlg.open) {
      dlg.close();
    }
  }, [ref, open]);

  useEffect(() => {
    const dlg = ref.current;
    if (!dlg) return;

    const isOutside = (e: PointerEvent) => {
      const r = dlg.getBoundingClientRect();
      return (
        e.clientX < r.left ||
        e.clientX > r.right ||
        e.clientY < r.top ||
        e.clientY > r.bottom
      );
    };

    let pressedOutside = false;
    const onDown = (e: PointerEvent) => {
      pressedOutside = dlg.open && isOutside(e);
    };
    const onUp = (e: PointerEvent) => {
      if (pressedOutside && dlg.open && isOutside(e)) {
        onClose();
      }
      pressedOutside = false;
    };

    dlg.addEventListener("pointerdown", onDown);
    dlg.addEventListener("pointerup", onUp);
    return () => {
      dlg.removeEventListener("pointerdown", onDown);
      dlg.removeEventListener("pointerup", onUp);
    };
  }, [ref, onClose]);
}
