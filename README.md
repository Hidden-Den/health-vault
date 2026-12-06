**English** · [Русский](README.ru.md)

# Health Vault

[![Release v0.2.0](https://img.shields.io/badge/release-v0.2.0-111113?style=flat-square)](https://github.com/Hidden-Den/health-vault/releases/tag/v0.2.0)
[![Platforms](https://img.shields.io/badge/platforms-macOS%20ARM64%20%7C%20Windows%20x64-111113?style=flat-square)](https://github.com/Hidden-Den/health-vault/releases)
[![Stack](https://img.shields.io/badge/stack-Wails%20v3%20%C2%B7%20Go%20%C2%B7%20SQLite%20%C2%B7%20React-111113?style=flat-square)](docs/ARCHITECTURE.md)
[![Offline AI](https://img.shields.io/badge/AI-Local%20MedGemma%202-111113?style=flat-square)](docs/SETUP_AND_MODELS.md)

**Health Vault** is an offline desktop organizer for personal medical lab reports, hospital discharges, biomarker trends, voice symptom notes, and grounded archive Q&A — powered locally by **MedGemma 2** (`E4B` and `26B-A4B MoE`) via `llama-server`. Zero cloud APIs, zero accounts, zero telemetry.

> [!IMPORTANT]
> **Medical Disclaimer:** Health Vault is a personal reference and organization tool, **not** a medical device. AI-generated explanations, summaries, and doctor question checklists are strictly informational, may contain OCR or reasoning errors, and do not constitute medical advice, diagnosis, or treatment. Always verify extracted numbers against your original lab report and consult a qualified physician.

---

## What Health Vault Can Do

- **Document & Lab Report Import (with OS Drag-and-Drop):** Import `.pdf`, `.png`, `.jpg`, `.jpeg`, `.webp`, `.heic`, `.tiff`, `.bmp`, `.txt`, `.md`, `.csv`, paste plain text, or drag files directly into the window. `MedGemma 2 E4B` extracts document metadata, biomarker values, units, reference ranges, flags (`low` / `normal` / `high`), a plain-language summary, and a checklist of questions for your doctor.
- **Inline Biomarker Editing & Side-by-Side Original Preview:** Add, edit, or delete extracted biomarker rows inline. Open the **Original** (`Оригинал`) side-by-side pane to inspect rendered PDF pages (up to 5 pages), images, or source text alongside extracted tables, or open the stored file in your OS viewer.
- **Biomarker Trends:** Track any biomarker across multiple dates with an SVG trend chart, reference corridor shading, delta from the previous measurement, and out-of-range highlights.
- **Deep Analysis (`MedGemma 2 26B-A4B`):** Run a deeper second-pass explanation and expanded doctor question list on any stored document.
- **Voice Symptom Diary:** Record directly from your microphone or import `.wav`, `.mp3`, `.m4a`, `.aac`, `.ogg`, `.flac`, `.webm`, or `.opus` files (normalized via `ffmpeg` to 16 kHz mono PCM WAV, max 30 seconds). `MedGemma 2 E4B` transcribes the audio and extracts structured symptoms, severity (`mild` / `moderate` / `severe`), and a summary.
- **Grounded Archive Chat:** Ask questions across your stored lab reports, biomarker history, and voice notes with model switching (`26B-A4B` or `E4B`) and optional `thinking` reasoning mode.
- **Global Unicode Search (`⌘K` / `Ctrl+K`):** Case-insensitive Unicode search (including Cyrillic) across documents, biomarkers, and voice notes, plus an inline document filter.
- **App Passcode & macOS Touch ID Lock:** Protect the UI and backend API with a `PBKDF2-SHA256` passcode (200,000 iterations), macOS Touch ID (`LocalAuthentication`), inactivity auto-lock, and instant `⌘L` / `Ctrl+L` lock.
- **In-App MedGemma 2 Model Manager:** Download ungated Unsloth GGUF weights (`E4B` `8.4 GB` and `26B-A4B` `14.1 GB`) from Hugging Face directly inside Settings with HTTP `Range` resume, cancellation, deletion, and automatic `models.ini` generation.
- **Ergonomic Monochrome UI:** Light / Dark / System themes, resizable split sidebar (`220–420 px`), calmed trackpad pinch & keyboard `rem` zoom (`70%–200%`) with a live footer zoom menu, JSON archive backup export, and local diagnostic log export.

---

## What Health Vault Does Not Do (Limitations & Non-Goals)

- **Not a diagnostic or clinical tool:** Does not diagnose conditions, prescribe medications, calculate clinical risk scores, or replace a doctor.
- **No cloud sync, accounts, or mobile apps:** Data lives strictly on a single machine in SQLite (`vault.db`) and `<dataDir>/files/`. Backups are manual JSON exports from Settings.
- **No at-rest database or file encryption:** The Vault passcode locks the application UI and rejects backend service calls (`ERR_LOCKED`), **not** the underlying SQLite file or `files/` folder on disk. Rely on OS full-disk encryption (**FileVault** on macOS, **BitLocker** on Windows) to protect data at rest.
- **External runtime binaries are not bundled:** You must install `llama-server` (`llama.cpp`) for AI inference, **Ghostscript** for PDF text/scan rendering, and **ffmpeg** for voice notes (and HEIC/WebP conversion on Windows). Without them, the archive, manual editing, search, and trends still work, while AI/PDF/voice features stay unavailable.
- **Document, preview & audio bounds:** PDF AI OCR scans the first **3 pages** (when embedded text is under 120 characters); Original preview renders up to **5 PDF pages**; voice notes are capped at **30 seconds**; `llama-server` runs with `--models-max 1` (one model loaded in memory at a time).
- **No clinical integrations or multi-user profiles:** No DICOM/PACS radiology viewer, no HL7/FHIR/EHR import, no multi-patient switching, and no medication reminders.
- **Russian-first UI & AI prompts:** All desktop UI labels and AI system prompts are currently in Russian.

---

## Installation & Quick Start

1. **Download the app** from [GitHub Releases](https://github.com/Hidden-Den/health-vault/releases):
   - **macOS (Apple Silicon / ARM64):** `health-vault-*-macos-arm64.dmg` or `.app.zip`. Since builds are ad-hoc signed, if macOS Gatekeeper blocks launch, run:
     ```bash
     xattr -cr "/Applications/Health Vault.app"
     ```
   - **Windows (x64):** `health-vault-*-windows-amd64-setup.exe` (installer) or `health-vault-*-windows-amd64.exe` (portable).

2. **Install local runtime dependencies:**
   - **macOS (Homebrew):**
     ```bash
     brew install llama.cpp ghostscript ffmpeg
     ```
   - **Windows (`winget`):**
     ```powershell
     winget install ggml.llamacpp ArtifexSoftware.GhostScript Gyan.FFmpeg
     ```
   *(See [Setup & Models](docs/SETUP_AND_MODELS.md) for manual `PATH` notes and `models.ini` overrides.)*

3. **Download MedGemma 2 models:**
   - Open **Settings (`⌘,` / `Ctrl+,`) → Модели MedGemma 2**.
   - Click **Скачать** on **MedGemma 2 E4B** (`8.4 GB`, required for parsing & voice; runs well on **16 GB+ RAM**) and optionally **MedGemma 2 26B-A4B** (`14.1 GB`, recommended for deep analysis & chat on **24 GB+ RAM**).
   - Once downloaded, `models.ini` is generated automatically and `llama-server` starts on `http://127.0.0.1:8080`.

---

## Keyboard Shortcuts

| Shortcut | Action |
| :--- | :--- |
| `⌘K` / `Ctrl+K` | Command palette & global Unicode search |
| `⌘N` / `Ctrl+N` | Import document |
| `⌘,` / `Ctrl+,` | Open Settings |
| `⌘L` / `Ctrl+L` | Lock vault (when passcode is enabled) |
| `⌘+` / `⌘-` / `⌘0` (`Ctrl+` / `Ctrl-` / `Ctrl0`) | Zoom interface (`70%–200%`, reset to `100%`) |
| `ArrowLeft` / `ArrowRight` (on sidebar divider) | Resize sidebar (`220–420 px`; double-click to reset) |

---

## Documentation

| Guide | Language | Covers |
| :--- | :--- | :--- |
| [Features & Limitations](docs/FEATURES_AND_LIMITATIONS.md) | English | Full walkthrough of every view, supported formats, and capabilities vs. limitations |
| [Setup & Models](docs/SETUP_AND_MODELS.md) | English | macOS/Windows installation, dependencies, MedGemma 2 sizing, `models.ini`, troubleshooting |
| [Architecture](docs/ARCHITECTURE.md) | English | System diagram, Go/React packages, SQLite schema, `llama-server` contracts, security model, CI/CD |
| [Руководство пользователя](docs/USER_GUIDE.ru.md) | Русский | Полная инструкция пользователя, сценарии работы, ограничения и решение проблем |
| [README на русском](README.ru.md) | Русский | Русскоязычная версия обзорного README |

---

## Data Storage & Privacy

All user data stays local in a single directory (override via `HEALTH_VAULT_DATA_DIR`):

- **macOS:** `~/Library/Application Support/HealthVault`
- **Windows:** `%AppData%\HealthVault`

Inside: `vault.db` (SQLite WAL), `files/` (stored originals & 16 kHz WAV voice notes), `models/` (downloaded GGUF weights), `models.ini`, and `logs/app.log`.

---

## Building from Source

Prerequisites: Go `1.26+`, Node.js `24+`, `pnpm`, Task (`v3`), and Wails v3 CLI (`v3.1.0`).

```bash
# Run development mode
wails3 dev

# Build macOS .app bundle
wails3 task darwin:package

# Build Windows binary
wails3 task windows:build

# Build frontend, vet, and run Go tests
cd frontend && pnpm install && pnpm build && cd ..
go vet ./...
go test ./...
```
