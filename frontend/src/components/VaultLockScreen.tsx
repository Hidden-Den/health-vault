import { Fingerprint, Lock } from "lucide-react";
import { useState } from "react";
import { api, type LockStatus } from "../lib/api";

interface VaultLockScreenProps {
  status: LockStatus;
  onUnlocked: (next: LockStatus) => void;
}

export function VaultLockScreen({ status, onUnlocked }: VaultLockScreenProps) {
  const [passcode, setPasscode] = useState("");
  const [busy, setBusy] = useState(false);
  const [errMsg, setErrMsg] = useState("");

  const handlePasscodeSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!passcode.trim() || busy) return;
    setBusy(true);
    setErrMsg("");
    try {
      const next = await api.unlockWithPasscode(passcode);
      setPasscode("");
      onUnlocked(next);
    } catch (err) {
      setErrMsg(err instanceof Error ? err.message : "Неверный пароль");
    } finally {
      setBusy(false);
    }
  };

  const handleBiometric = async () => {
    if (busy) return;
    setBusy(true);
    setErrMsg("");
    try {
      const next = await api.unlockWithBiometric();
      onUnlocked(next);
    } catch (err) {
      setErrMsg(err instanceof Error ? err.message : "Аутентификация отменена");
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="h-full flex flex-col bg-window text-ink select-none">
      <div
        className="h-[44px] shrink-0"
        style={{ "--wails-draggable": "drag", WebkitAppRegion: "drag" } as React.CSSProperties}
      />
      <div className="flex-1 flex items-center justify-center p-6">
        <form
          onSubmit={handlePasscodeSubmit}
          className="w-full max-w-xs rounded-xl border border-hairline bg-panel p-6 text-center space-y-4 animate-surface-enter"
        >
          <div className="mx-auto w-10 h-10 rounded-xl bg-paper border border-hairline flex items-center justify-center">
            <Lock className="w-4 h-4 text-ink" />
          </div>

          <div className="space-y-1">
            <h1 className="text-sm font-semibold text-ink">Архив заперт</h1>
            <p className="text-xs text-ink-muted">Health Vault</p>
          </div>

          <div className="space-y-2 text-left">
            <input
              type="password"
              autoFocus
              value={passcode}
              onChange={(e) => {
                setPasscode(e.target.value);
                if (errMsg) setErrMsg("");
              }}
              placeholder="Пароль"
              className="w-full px-3 py-2 rounded-lg bg-paper border border-hairline text-xs text-ink placeholder:text-ink-faint outline-none focus:border-ink"
            />
            {errMsg ? (
              <p className="text-[11px]" style={{ color: "var(--status-error)" }}>
                {errMsg}
              </p>
            ) : null}
          </div>

          <div className="flex flex-col gap-2">
            <button
              type="submit"
              disabled={busy || !passcode.trim()}
              className="w-full py-2 rounded-lg bg-ink text-canvas text-xs font-medium pressable disabled:opacity-40"
            >
              {busy ? "Проверка..." : "Разблокировать"}
            </button>

            {status.biometric_available && status.biometric_enabled ? (
              <button
                type="button"
                disabled={busy}
                onClick={handleBiometric}
                className="w-full inline-flex items-center justify-center gap-1.5 py-2 rounded-lg bg-paper border border-hairline text-xs text-ink hover:bg-selection pressable disabled:opacity-50"
              >
                <Fingerprint className="w-3.5 h-3.5 shrink-0" />
                <span>Touch ID</span>
              </button>
            ) : null}
          </div>
        </form>
      </div>
    </div>
  );
}
