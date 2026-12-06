import { Download, FolderOpen, Lock, RefreshCw, Trash2, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { api, type LockStatus, type ModelInfo, type ServerStatus, type Settings } from "../lib/api";
import { useDialogModal } from "../lib/dialog";
import type { ThemeMode } from "../lib/theme";
import { SegmentedControl } from "./SegmentedControl";

interface SettingsDialogProps {
  open: boolean;
  settings: Settings;
  status: ServerStatus | null;
  lockStatus: LockStatus;
  onClose: () => void;
  onSaveSettings: (s: Settings) => void;
  onThemeChange: (t: ThemeMode) => void;
  onStatusUpdated: (st: ServerStatus) => void;
  onLockStatusChange: (st: LockStatus) => void;
  onError: (err: unknown) => void;
}

export function SettingsDialog({
  open,
  settings,
  status,
  lockStatus,
  onClose,
  onSaveSettings,
  onThemeChange,
  onStatusUpdated,
  onLockStatusChange,
  onError,
}: SettingsDialogProps) {
  const ref = useRef<HTMLDialogElement | null>(null);
  const [restarting, setRestarting] = useState(false);
  const [models, setModels] = useState<ModelInfo[]>([]);
  const [confirmDeleteModel, setConfirmDeleteModel] = useState<string | null>(null);
  const [setupOpen, setSetupOpen] = useState(false);
  const [passcode, setPasscode] = useState("");
  const [confirmPasscode, setConfirmPasscode] = useState("");
  const [bioChoice, setBioChoice] = useState(true);
  const [timeoutChoice, setTimeoutChoice] = useState(5);
  const [disableOpen, setDisableOpen] = useState(false);
  const [disablePass, setDisablePass] = useState("");
  const [lockErr, setLockErr] = useState("");

  useDialogModal(ref, open, onClose);

  useEffect(() => {
    if (!open) {
      setConfirmDeleteModel(null);
      return;
    }
    api.listAvailableModels().then(setModels).catch(() => {});
  }, [open]);

  useEffect(() => {
    const off = api.onModelDownload((ev) => {
      if (ev.status === "done" || ev.status === "cancelled" || ev.status === "deleted" || ev.status === "error") {
        api.listAvailableModels().then(setModels).catch(() => {});
        if (ev.status === "done") {
          api.getServerStatus().then(onStatusUpdated).catch(() => {});
        }
        if (ev.status === "error" && ev.error) {
          onError(new Error(ev.error));
        }
        return;
      }
      setModels((prev) =>
        prev.map((m) =>
          m.id === ev.model_id
            ? {
                ...m,
                downloading: true,
                bytes_done: ev.bytes_done,
                bytes_total: ev.bytes_total,
                percent: ev.percent,
                speed_mbps: ev.speed_mbps,
              }
            : m
        )
      );
    });
    return () => off();
  }, []);

  const handleRestart = async () => {
    setRestarting(true);
    try {
      const st = await api.restartServer();
      onStatusUpdated(st);
    } catch (e) {
      onError(e);
    } finally {
      setRestarting(false);
    }
  };

  const handleEnableLock = async (e: React.FormEvent) => {
    e.preventDefault();
    setLockErr("");
    if (passcode.trim().length < 4) {
      setLockErr("Минимум 4 символа");
      return;
    }
    if (passcode !== confirmPasscode) {
      setLockErr("Пароли не совпадают");
      return;
    }
    try {
      const next = await api.setupVaultLock(passcode, bioChoice, timeoutChoice);
      onLockStatusChange(next);
      setSetupOpen(false);
      setPasscode("");
      setConfirmPasscode("");
    } catch (err) {
      setLockErr(err instanceof Error ? err.message : "Не удалось включить защиту");
    }
  };

  const handleDisableLock = async (e: React.FormEvent) => {
    e.preventDefault();
    setLockErr("");
    try {
      const next = await api.disableVaultLock(disablePass);
      onLockStatusChange(next);
      setDisableOpen(false);
      setDisablePass("");
    } catch (err) {
      setLockErr(err instanceof Error ? err.message : "Неверный пароль");
    }
  };

  return (
    <dialog
      ref={ref}
      onClose={onClose}
      aria-labelledby="settings-title"
      className="w-full max-w-md rounded-xl bg-panel border border-hairline p-0 text-ink animate-surface-enter"
    >
      <div className="p-4 space-y-3.5">
        <div className="flex items-center justify-between">
          <h1 id="settings-title" className="text-sm font-semibold text-ink">
            Настройки
          </h1>
          <button
            type="button"
            aria-label="Закрыть"
            onClick={onClose}
            className="p-1 rounded text-ink-muted hover:text-ink pressable"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="space-y-2 text-xs">
          <div className="flex items-center justify-between gap-3">
            <span className="text-ink-soft">Тема</span>
            <SegmentedControl
              ariaLabel="Тема"
              value={(settings.theme || "system") as ThemeMode}
              onChange={(t) => {
                onThemeChange(t);
                onSaveSettings({ ...settings, theme: t });
              }}
              options={[
                { value: "system", label: "Система" },
                { value: "light", label: "Светлая" },
                { value: "dark", label: "Тёмная" },
              ]}
            />
          </div>

          <div className="flex items-center justify-between gap-3">
            <span className="text-ink-soft">Разбор файлов</span>
            <SegmentedControl
              ariaLabel="Модель разбора"
              value={settings.default_parse || "medgemma-2-e4b"}
              onChange={(m) => onSaveSettings({ ...settings, default_parse: m })}
              options={[
                { value: "medgemma-2-e4b", label: "E4B" },
                { value: "medgemma-2-26b-a4b", label: "26B" },
              ]}
            />
          </div>

          <div className="flex items-center justify-between gap-3">
            <span className="text-ink-soft">Глубокий анализ</span>
            <SegmentedControl
              ariaLabel="Модель анализа"
              value={settings.default_analyze || "medgemma-2-26b-a4b"}
              onChange={(m) => onSaveSettings({ ...settings, default_analyze: m })}
              options={[
                { value: "medgemma-2-26b-a4b", label: "26B" },
                { value: "medgemma-2-e4b", label: "E4B" },
              ]}
            />
          </div>
        </div>

        <div className="pt-3 border-t border-subtle space-y-2 text-xs">
          <div className="flex items-center justify-between gap-2">
            <span className="font-medium text-ink">Модели MedGemma 2</span>
            <span className="text-[11px] text-ink-muted">Hugging Face</span>
          </div>
          <div className="space-y-2">
            {models.map((m) => (
              <div
                key={m.id}
                className="p-2.5 rounded-lg bg-paper border border-hairline space-y-2"
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="min-w-0">
                    <div className="flex items-center gap-1.5">
                      <span
                        className="w-1.5 h-1.5 rounded-full shrink-0"
                        style={{
                          backgroundColor: m.installed
                            ? "var(--status-success)"
                            : "var(--status-warn)",
                        }}
                      />
                      <span className="font-medium text-ink truncate">{m.name}</span>
                      <span className="text-[10px] font-mono text-ink-muted shrink-0">
                        {m.size_label}
                      </span>
                    </div>
                    <div className="text-[11px] text-ink-muted truncate">{m.role}</div>
                  </div>

                  <div className="flex items-center gap-1.5 shrink-0">
                    {m.downloading ? (
                      <button
                        type="button"
                        onClick={() => api.cancelModelDownload(m.id)}
                        className="px-2.5 py-1 rounded-md bg-canvas border border-hairline text-ink-soft hover:text-ink pressable"
                      >
                        Отмена
                      </button>
                    ) : m.installed ? (
                      m.managed ? (
                        confirmDeleteModel === m.id ? (
                          <div className="flex items-center gap-1">
                            <button
                              type="button"
                              onClick={() => {
                                setConfirmDeleteModel(null);
                                api.deleteDownloadedModel(m.id).catch(onError);
                              }}
                              className="px-2 py-1 rounded-md text-[11px] text-white pressable"
                              style={{ backgroundColor: "var(--status-error)" }}
                            >
                              Удалить
                            </button>
                            <button
                              type="button"
                              onClick={() => setConfirmDeleteModel(null)}
                              className="px-2 py-1 rounded-md bg-canvas border border-hairline text-[11px] text-ink-muted pressable"
                            >
                              Отмена
                            </button>
                          </div>
                        ) : (
                          <button
                            type="button"
                            aria-label={`Удалить ${m.name}`}
                            onClick={() => setConfirmDeleteModel(m.id)}
                            className="p-1.5 rounded-md bg-canvas border border-hairline text-ink-muted hover:text-ink pressable"
                          >
                            <Trash2 className="w-3.5 h-3.5" />
                          </button>
                        )
                      ) : (
                        <span className="px-2 py-0.5 rounded bg-canvas border border-hairline text-[11px] text-ink-muted">
                          Готова
                        </span>
                      )
                    ) : (
                      <button
                        type="button"
                        onClick={() => api.startModelDownload(m.id).catch(onError)}
                        className="inline-flex items-center gap-1 px-2.5 py-1 rounded-md bg-ink text-canvas font-medium pressable"
                      >
                        <Download className="w-3 h-3" />
                        <span>Скачать</span>
                      </button>
                    )}
                  </div>
                </div>

                {m.downloading ? (
                  <div className="space-y-1">
                    <div
                      role="progressbar"
                      aria-label={`Загрузка ${m.name}`}
                      aria-valuemin={0}
                      aria-valuemax={100}
                      aria-valuenow={Math.round(m.percent)}
                      className="h-1.5 w-full rounded-full bg-selection overflow-hidden"
                    >
                      <div
                        className="h-full bg-ink transition-all duration-150"
                        style={{ width: `${Math.min(100, Math.max(2, Math.round(m.percent)))}%` }}
                      />
                    </div>
                    <div className="flex items-center justify-between text-[10px] font-mono tabular-nums text-ink-muted">
                      <span>{Math.round(m.percent)}%</span>
                      <span>
                        {(m.bytes_done / (1024 * 1024 * 1024)).toFixed(2)} /{" "}
                        {m.bytes_total > 0 ? (m.bytes_total / (1024 * 1024 * 1024)).toFixed(2) : "?"} ГБ
                        {m.speed_mbps > 0 ? ` · ${m.speed_mbps.toFixed(1)} МБ/с` : ""}
                      </span>
                    </div>
                  </div>
                ) : null}
              </div>
            ))}
          </div>
        </div>

        <div className="pt-3 border-t border-subtle space-y-2.5 text-xs">
          <div className="flex items-center justify-between gap-2">
            <span className="inline-flex items-center gap-1.5 text-ink-soft">
              <Lock className="w-3.5 h-3.5 text-ink-muted" />
              <span>{lockStatus.enabled ? "Защита активна" : "Защита архива"}</span>
            </span>

            {!lockStatus.enabled && !setupOpen ? (
              <button
                type="button"
                onClick={() => {
                  setLockErr("");
                  setSetupOpen(true);
                }}
                className="px-2.5 py-1 rounded-md bg-paper border border-hairline text-ink hover:bg-selection pressable"
              >
                Включить пароль
              </button>
            ) : lockStatus.enabled && !disableOpen ? (
              <button
                type="button"
                onClick={() => {
                  setLockErr("");
                  setDisableOpen(true);
                }}
                className="px-2.5 py-1 rounded-md bg-paper border border-hairline text-ink-muted hover:text-ink pressable"
              >
                Отключить
              </button>
            ) : null}
          </div>

          {!lockStatus.enabled && setupOpen ? (
            <form onSubmit={handleEnableLock} className="p-3 rounded-lg bg-paper border border-hairline space-y-2.5">
              <div className="grid grid-cols-2 gap-2">
                <input
                  type="password"
                  value={passcode}
                  onChange={(e) => setPasscode(e.target.value)}
                  placeholder="Пароль"
                  className="px-2.5 py-1.5 rounded-md bg-canvas border border-hairline text-xs text-ink outline-none focus:border-ink"
                />
                <input
                  type="password"
                  value={confirmPasscode}
                  onChange={(e) => setConfirmPasscode(e.target.value)}
                  placeholder="Повтор"
                  className="px-2.5 py-1.5 rounded-md bg-canvas border border-hairline text-xs text-ink outline-none focus:border-ink"
                />
              </div>

              {lockStatus.biometric_available ? (
                <label className="flex items-center gap-2 text-xs text-ink-soft cursor-pointer">
                  <input
                    type="checkbox"
                    checked={bioChoice}
                    onChange={(e) => setBioChoice(e.target.checked)}
                    className="accent-[var(--ink)]"
                  />
                  <span>Touch ID</span>
                </label>
              ) : null}

              <div className="flex items-center justify-between gap-2">
                <span className="text-ink-muted">Автоблокировка</span>
                <SegmentedControl
                  ariaLabel="Таймаут автоблокировки"
                  value={String(timeoutChoice)}
                  onChange={(v) => setTimeoutChoice(Number(v))}
                  options={[
                    { value: "0", label: "Нет" },
                    { value: "5", label: "5 мин" },
                    { value: "15", label: "15 мин" },
                  ]}
                />
              </div>

              {lockErr ? (
                <p className="text-[11px]" style={{ color: "var(--status-error)" }}>
                  {lockErr}
                </p>
              ) : null}

              <div className="flex justify-end gap-1.5">
                <button
                  type="button"
                  onClick={() => setSetupOpen(false)}
                  className="px-2.5 py-1 rounded-md bg-canvas border border-hairline text-ink-muted pressable"
                >
                  Отмена
                </button>
                <button
                  type="submit"
                  className="px-3 py-1 rounded-md bg-ink text-canvas font-medium pressable"
                >
                  Сохранить
                </button>
              </div>
            </form>
          ) : null}

          {lockStatus.enabled ? (
            <div className="space-y-2">
              {lockStatus.biometric_available ? (
                <div className="flex items-center justify-between gap-2">
                  <span className="text-ink-muted">Touch ID</span>
                  <button
                    type="button"
                    onClick={() =>
                      api
                        .updateLockOptions(!lockStatus.biometric_enabled, lockStatus.timeout_min)
                        .then(onLockStatusChange)
                        .catch(onError)
                    }
                    className={`px-2.5 py-1 rounded-md border text-xs pressable ${
                      lockStatus.biometric_enabled
                        ? "bg-selection border-hairline text-ink"
                        : "bg-paper border-hairline text-ink-muted"
                    }`}
                  >
                    {lockStatus.biometric_enabled ? "Вкл" : "Выкл"}
                  </button>
                </div>
              ) : null}

              <div className="flex items-center justify-between gap-2">
                <span className="text-ink-muted">Автоблокировка</span>
                <SegmentedControl
                  ariaLabel="Таймаут автоблокировки"
                  value={String(lockStatus.timeout_min)}
                  onChange={(v) =>
                    api
                      .updateLockOptions(lockStatus.biometric_enabled, Number(v))
                      .then(onLockStatusChange)
                      .catch(onError)
                  }
                  options={[
                    { value: "0", label: "Нет" },
                    { value: "5", label: "5 мин" },
                    { value: "15", label: "15 мин" },
                  ]}
                />
              </div>

              {disableOpen ? (
                <form onSubmit={handleDisableLock} className="p-2.5 rounded-lg bg-paper border border-hairline space-y-2">
                  <div className="flex items-center gap-2">
                    <input
                      type="password"
                      value={disablePass}
                      onChange={(e) => setDisablePass(e.target.value)}
                      placeholder="Текущий пароль"
                      className="flex-1 min-w-0 px-2.5 py-1 rounded-md bg-canvas border border-hairline text-xs text-ink outline-none focus:border-ink"
                    />
                    <button
                      type="submit"
                      className="px-2.5 py-1 rounded-md text-xs text-white pressable shrink-0"
                      style={{ backgroundColor: "var(--status-error)" }}
                    >
                      Снять
                    </button>
                    <button
                      type="button"
                      onClick={() => setDisableOpen(false)}
                      className="px-2 py-1 rounded-md bg-canvas border border-hairline text-ink-muted pressable shrink-0"
                    >
                      Отмена
                    </button>
                  </div>
                  {lockErr ? (
                    <p className="text-[11px]" style={{ color: "var(--status-error)" }}>
                      {lockErr}
                    </p>
                  ) : null}
                </form>
              ) : null}
            </div>
          ) : null}
        </div>

        <div className="pt-3 border-t border-subtle space-y-2 text-xs">
          <div className="flex items-center justify-between gap-2">
            <span className="text-ink-muted">
              Сервер моделей · {status?.online ? "Активен" : "Офлайн"}
            </span>
            <button
              type="button"
              disabled={restarting}
              onClick={handleRestart}
              className="inline-flex items-center gap-1 px-2.5 py-1 rounded-md bg-paper border border-hairline text-ink-soft hover:bg-selection pressable disabled:opacity-50"
            >
              <RefreshCw className="w-3 h-3" />
              <span>{restarting ? "Запуск..." : "Перезапуск"}</span>
            </button>
          </div>
        </div>

        <div className="pt-3 border-t border-subtle flex items-center justify-between gap-2">
          <button
            type="button"
            onClick={() => api.openDataFolder()}
            className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-paper border border-hairline text-xs text-ink-soft hover:bg-selection pressable"
          >
            <FolderOpen className="w-3.5 h-3.5" />
            <span>Папка данных</span>
          </button>

          <button
            type="button"
            onClick={() => api.exportBackupJSON().catch(onError)}
            className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-ink text-canvas text-xs font-medium pressable"
          >
            <Download className="w-3.5 h-3.5" />
            <span>Экспорт JSON</span>
          </button>
        </div>
      </div>
    </dialog>
  );
}
