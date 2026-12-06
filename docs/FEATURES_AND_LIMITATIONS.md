[Back to README](../README.md) · [Русская версия](USER_GUIDE.ru.md)

# Features & Limitations

> [!IMPORTANT]
> Health Vault is an offline personal medical archive and reference tool. It is **not** a medical device and must never be used as a substitute for professional medical judgment, diagnosis, or treatment.

---

## 1. Application Views & Workflows

### Overview (`Обзор`)
- Displays top-level archive counters: total documents, out-of-range biomarkers, and voice notes.
- Highlights the latest abnormal biomarkers with direct links to their trend charts.
- Lists recent documents for one-click inspection.
- Includes a **Load Demo Data** option on an empty archive so you can explore the interface before importing personal records or downloading models.

### Documents & Inline Biomarker Editor (`Документы`)
- **Import sources:**
  - Native file picker or OS Drag-and-Drop (`EnableFileDrop`) for `.pdf`, `.png`, `.jpg`, `.jpeg`, `.webp`, `.heic`, `.tiff`, `.bmp`, `.txt`, `.md`, `.csv`.
  - Plain text paste directly inside the Import dialog.
- **Structured AI Extraction (`MedGemma 2 E4B` or `26B-A4B`):**
  - Identifies document title, type (`lab`, `discharge`, `prescription`, `imaging`, `other`), and date (`YYYY-MM-DD`).
  - Extracts biomarkers with `display_name`, `canonical_name`, numeric `value`, `unit`, `ref_min`, `ref_max`, `ref_text`, and status flag (`low`, `normal`, `high`).
  - Generates a plain-Russian summary (`summary_ru`) and a checklist of questions for your doctor (`questions`).
- **Manual Correction:**
  - Add new biomarker rows, edit values/units/references inline, or delete rows at any time.
- **Deep Analysis (`Глубокий разбор`):**
  - Re-analyzes an existing document using `MedGemma 2 26B-A4B` (or selected model) to produce a richer explanation and expanded doctor questions.
- **Side-by-Side Original Preview (`Оригинал`):**
  - Opens a responsive preview pane (right side on wide windows, stacked below on narrow windows) showing rendered PDF pages (up to **5 pages**), normalized JPEG images, or source text (up to **64 KB**).
  - Includes a button to open the stored original file in your OS default viewer (Preview/Finder on macOS, default handler on Windows), strictly path-confined to `<dataDir>/files/`.

### Biomarker Trends (`Динамика`)
- Catalog of all tracked biomarkers grouped by `canonical_name`, showing latest value, flag, and measurement count.
- Interactive SVG trend chart with reference range band, previous-measurement delta, and tabular history linked back to source documents.

### Voice Symptom Diary (`Голос`)
- Record audio directly from your microphone inside the app or import audio files (`.wav`, `.mp3`, `.m4a`, `.aac`, `.ogg`, `.flac`, `.webm`, `.opus`) via picker or Drag-and-Drop.
- `ffmpeg` normalizes audio to **16 kHz mono PCM WAV** (capped at **30 seconds**).
- `MedGemma 2 E4B` transcribes the recording and extracts structured symptoms, severity (`mild`, `moderate`, `severe`), and a brief summary.

### Grounded Archive Chat (`Чат`)
- Persistent multi-turn chat grounded in your stored documents, biomarker values, and voice notes.
- Switch between `MedGemma 2 26B-A4B` and `MedGemma 2 E4B` directly in the chat header.
- Toggle `thinking` reasoning mode (`enable_thinking`) on or off.

### Global Unicode Search (`⌘K` / `Ctrl+K`)
- Command palette and live archive search across documents, biomarkers, and voice notes.
- Case-insensitive Unicode matching (including Russian Cyrillic) handled in Go (`strings.ToLower`), plus an inline filter bar inside the Documents list.

### Vault Lock & macOS Touch ID (`Защита архива`)
- Optional passcode protection (`PBKDF2-SHA256`, 200,000 iterations, random 16-byte salt, constant-time verification, minimum 4 characters).
- Optional **Touch ID** unlock on macOS via `LocalAuthentication` (`LAContext`).
- Configurable inactivity auto-lock timeout and instant lock via sidebar button or `⌘L` / `Ctrl+L`.
- Backend enforcement (`requireUnlocked()`): all data read/write methods reject requests with `ERR_LOCKED` while locked.

### In-App MedGemma 2 Model Manager (`Модели MedGemma 2`)
- View installed, managed, or externally discovered (`../models/{e4b,26b}`) model packs.
- Download ungated Unsloth GGUF packs from Hugging Face with live progress (MB/s, bytes, percentage), HTTP `Range` resume via `.part` files, cancellation, and deletion.
- Automatically regenerates `<dataDir>/models.ini` and restarts `llama-server` when needed.

### Interface Ergonomics, Backups & Diagnostics
- **Ink & Paper Monochrome:** Light, Dark, and System themes; resizable floating sidebar (`220–420 px`, persisted, double-click to reset) with cursor-tracking edge glow.
- **Calmed `rem` Zoom:** `70%–200%` root `font-size` scaling via `ZoomMenu` in the sidebar footer (`80%–150%` presets), `⌘+` / `⌘-` / `⌘0`, or throttled trackpad pinch / `Ctrl+Wheel`.
- **Backups & Logs:** Export full archive data as `health-vault-backup.json` and save/open `logs/app.log` from Settings.

---

## 2. Capabilities vs. Limitations Matrix

| Area | What Health Vault Can Do | What Health Vault Does NOT Do / Current Limits |
| :--- | :--- | :--- |
| **Medical Scope** | Organize lab reports, discharges, biomarkers, and symptoms; generate plain-language summaries and questions for a doctor | **Not a medical device.** Does not diagnose, prescribe, triage emergencies, or guarantee OCR/LLM accuracy |
| **Document Formats** | `.pdf`, `.png`, `.jpg`, `.jpeg`, `.webp`, `.heic`, `.tiff`, `.bmp`, `.txt`, `.md`, `.csv`, pasted text, OS Drag-and-Drop | No `.docx` / `.xlsx` / `.rtf`, no DICOM/PACS imaging, no HL7/FHIR/EHR import |
| **PDF Processing** | Extracts text via Ghostscript; falls back to rendering first **3 pages** (`150 DPI`) for AI scan OCR; **Original** preview renders up to **5 pages** | Pages beyond 3 (for scanned PDFs) are not sent to AI OCR; pages beyond 5 are not shown in inline preview (open in OS viewer instead) |
| **Voice Notes** | Mic recording + `.wav`, `.mp3`, `.m4a`, `.aac`, `.ogg`, `.flac`, `.webm`, `.opus` → 16 kHz mono WAV via `ffmpeg` | Hard-capped at **30 seconds** per recording; requires `ffmpeg` in `PATH` |
| **Local AI (`llama.cpp`)** | Runs `MedGemma 2 E4B` (`8.4 GB`) and `26B-A4B` (`14.1 GB`) locally on `127.0.0.1:8080` | External `llama-server` binary is **not bundled**; `--models-max 1` keeps only 1 model loaded at a time |
| **Privacy & Encryption** | 100% offline inference; PBKDF2 passcode + macOS Touch ID session/API lock (`ERR_LOCKED`) | **No at-rest encryption** of `vault.db` or `files/` on disk (use FileVault / BitLocker); Hugging Face network access occurs when downloading models |
| **Sync & Multi-User** | Single-user local archive + manual JSON backup export | No cloud sync, no user accounts, no mobile companion app, no multi-patient profiles |
| **Localization** | Full Russian UI and Russian medical prompts; bilingual GitHub docs | Desktop UI and AI prompts are **Russian-only** (no English UI toggle yet) |
| **Platform Support** | Native builds for **macOS ARM64** and **Windows x64** | No Linux release binaries yet; no macOS Intel (`x86_64`) release artifact |
