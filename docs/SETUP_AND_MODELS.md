[Back to README](../README.md) · [Features & Limitations](FEATURES_AND_LIMITATIONS.md)

# Setup & Models

## 1. Installing Health Vault

Download the latest release from [GitHub Releases](https://github.com/Hidden-Den/health-vault/releases):

- **macOS (Apple Silicon / ARM64):**
  - `health-vault-<version>-macos-arm64.dmg` (drag **Health Vault.app** to Applications) or `.app.zip`.
  - Release builds are ad-hoc signed. If macOS Gatekeeper warns that the app cannot be verified, clear the quarantine attribute:
    ```bash
    xattr -cr "/Applications/Health Vault.app"
    ```
- **Windows (x64):**
  - `health-vault-<version>-windows-amd64-setup.exe` (NSIS installer) or `health-vault-<version>-windows-amd64.exe` (standalone portable binary).

---

## 2. Installing External Dependencies

Health Vault delegates local LLM inference, PDF rasterization, and audio/HEIC normalization to standard native tools. Install them so all features work:

### macOS (Homebrew)

```bash
brew install llama.cpp ghostscript ffmpeg
```

`llama-server` is searched in `PATH`, `/opt/homebrew/bin/llama-server`, and `/usr/local/bin/llama-server`.

### Windows (`winget`)

```powershell
winget install ggml.llamacpp ArtifexSoftware.GhostScript Gyan.FFmpeg
```

Restart Health Vault (or your terminal) after installing so the updated `PATH` takes effect. On Windows, Health Vault searches `llama-server.exe` in `PATH` and `gswin64c` / `gswin32c` / `gs` for Ghostscript.

| Dependency | Required For | Fallback If Missing |
| :--- | :--- | :--- |
| `llama-server` (`llama.cpp`) | AI document parsing, Deep Analysis, voice transcription, archive chat | Archive, manual biomarker editing, trends, search, and Original preview still work |
| **Ghostscript** (`gs` / `gswin64c`) | PDF text extraction, scan page rendering, and PDF **Original** preview | Images (`.png`, `.jpg`) and plain text (`.txt`, `.md`, `.csv`) still import normally |
| **ffmpeg** | Voice diary normalization (16 kHz mono WAV) and `.heic`/`.webp` images on Windows | Standard JPEG/PNG images still fall back to Health Vault's pure-Go downscaler; voice recording/import fails with an `ffmpeg` error |

---

## 3. MedGemma 2 Model Catalog & Hardware Sizing

Health Vault configures two ungated Unsloth GGUF model packs from Hugging Face:

| Model ID | Name & Quantization | Size | Context | Role | Recommended RAM |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `medgemma-2-e4b` | **MedGemma 2 E4B** (`UD-Q6_K_XL` + `mmproj-F16.gguf`) | `8.4 GB` | `32,768` | Document/image parsing & voice transcription (`load-on-startup = true`) | **16 GB+** unified memory / RAM |
| `medgemma-2-26b-a4b` | **MedGemma 2 26B-A4B MoE** (`UD-Q3_K_XL` + `mmproj-F16.gguf`) | `14.1 GB` | `16,384` | Deep analysis & grounded archive chat (`load-on-startup = false`) | **24 GB+** unified memory / RAM |

`llama-server` runs in router mode with `--models-max 1` so only one model is resident in memory at a time.

---

## 4. Downloading Models In-App

1. Open **Settings (`⌘,` / `Ctrl+,`)** → **Модели MedGemma 2**.
2. Click **Скачать** next to **MedGemma 2 E4B** (and optionally **MedGemma 2 26B-A4B**).
3. Downloads write to `<dataDir>/models/<subdir>/*.part` and support **HTTP `Range` resume** if interrupted or cancelled.
4. Once all files for a pack finish, Health Vault automatically generates `<dataDir>/models.ini` (with `batch-size = 2048` and `ubatch-size = 2048` for multimodal vision/audio tokens) and starts/restarts `llama-server` on `http://127.0.0.1:8080`.
5. Deleting a managed model pack shuts down any owned `llama-server`, removes its directory, and updates or cleans up `models.ini`.

---

## 5. Using Existing Local Weights or Custom `models.ini`

Health Vault also auto-discovers pre-downloaded GGUF files placed in `models/e4b/` and `models/26b/` relative to the working directory or `../models/{e4b,26b}` with exact filenames:
- `e4b`: `medgemma-2-E4B-it-UD-Q6_K_XL.gguf` + `mmproj-F16.gguf`
- `26b`: `medgemma-2-26B-A4B-it-UD-Q3_K_XL.gguf` + `mmproj-F16.gguf`

### Environment Variables

| Variable | Effect |
| :--- | :--- |
| `HEALTH_VAULT_DATA_DIR` | Override default data directory (`~/Library/Application Support/HealthVault` or `%AppData%\HealthVault`) |
| `HEALTH_VAULT_MODELS_INI` | Point to a custom `models.ini` preset file |
| `HEALTH_VAULT_SKIP_LLM_AUTOSTART=1` | Disable automatic `llama-server` launch on startup (useful for UI testing without models) |

---

## 6. Troubleshooting

- **Sidebar shows `MedGemma · Офлайн`:**
  - Verify `llama-server` is installed and available in `PATH` (or `/opt/homebrew/bin/llama-server` on macOS).
  - Check **Settings → Модели MedGemma 2** to confirm at least `medgemma-2-e4b` is installed, then click **Перезапустить сервер**.
  - Inspect `logs/app.log` via **Settings → Скачать лог**.
- **PDF fails to parse or show in Original preview:**
  - Confirm Ghostscript is installed (`gs --version` on macOS, `gswin64c --version` on Windows).
- **Voice recording or audio import fails:**
  - Confirm `ffmpeg -version` works from terminal/PowerShell and grant microphone permission to Health Vault in OS privacy settings.
- **macOS says "Health Vault is damaged and can't be opened":**
  - Clear the quarantine extended attribute on the ad-hoc signed bundle: `xattr -cr "/Applications/Health Vault.app"`.
