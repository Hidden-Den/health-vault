[Back to README](../README.md) · [Setup & Models](SETUP_AND_MODELS.md)

# Architecture

## 1. System Overview

Health Vault is a Wails v3 desktop application combining a Go backend, embedded pure-Go SQLite (`modernc.org/sqlite`), a React + TypeScript + Tailwind CSS v4 frontend, and a managed local `llama-server` (`llama.cpp` router mode) process.

```mermaid
flowchart LR
  UI["React + TS UI (Wails Webview)"] -->|"Wails Bindings + Events"| SVC["VaultService (service.go)"]
  SVC --> AUTH["auth (PBKDF2 + Touch ID)"]
  SVC --> STORE["store (SQLite WAL + Search)"]
  SVC --> INGEST["ingest (PDF/Image/Audio)"]
  SVC --> MODELS["llm.ModelManager (HF + models.ini)"]
  SVC --> CLIENT["llm.Client (OpenAI HTTP)"]
  CLIENT -->|"127.0.0.1:8080"| LLAMA["llama-server (--models-max 1)"]
```

---

## 2. Repository Structure

| Path | Responsibility |
| :--- | :--- |
| `main.go` | Wails v3 app bootstrap, `VaultService` registration, `EnableFileDrop`, `WindowFilesDropped` → `vault:files-dropped` event |
| `service.go` | Exposed Wails service methods, `requireUnlocked()` gate, OS file open (`open` / `rundll32` / `xdg-open`), backup/log export |
| `store/` | SQLite WAL + FK migrations (`store.go`), CRUD & trend queries (`queries.go`), lock config (`analytics.go`), Go Unicode search (`search.go`), demo dataset (`seed.go`) |
| `ingest/` | File storage in `<dataDir>/files`, Ghostscript PDF text/page rendering, `sips`/`ffmpeg`/pure-Go antialiased image downscaler (`ingest.go`), side-by-side preview builder (`preview.go`) |
| `llm/` | `llama-server` lifecycle (`server.go`), multimodal chat/JSON client (`client.go`), Hugging Face model catalog, `Range` resume downloader, and `models.ini` generator (`models.go`) |
| `auth/` | `PBKDF2-SHA256` (200k iterations, 16-byte salt, constant-time compare) and macOS `LocalAuthentication` (`biometric_darwin.go` / `biometric_other.go`) |
| `applog/` | Rolling diagnostic logger (`<dataDir>/logs/app.log`) with short error codes (`ERR_XXXX`) |
| `frontend/src/` | Ink & Paper Monochrome React UI (`components/`), Wails API wrapper, `UIZoomController` (`lib/zoom.ts`), Tranq split-panel resizer (`lib/splitResizer.ts`) |
| `.github/workflows/` | Self-hosted `Hidden-Den` CI (`ci.yml`) and tag release pipeline (`release.yml`) for macOS ARM64 & Windows x64 |

---

## 3. SQLite Schema (`vault.db`)

Database pragmas: `PRAGMA journal_mode = WAL;`, `PRAGMA foreign_keys = ON;`, `PRAGMA busy_timeout = 5000;` with `SetMaxOpenConns(1)`.

- `documents`: `id`, `title`, `doc_type` (`lab|discharge|prescription|imaging|other`), `doc_date`, `source_path`, `raw_text`, `summary_ru`, `questions_json`, `model_used`, `created_at`
- `biomarkers`: `id`, `document_id` (FK cascade), `canonical_name`, `display_name`, `value`, `unit`, `ref_min`, `ref_max`, `ref_text`, `flag` (`low|normal|high`)
- `voice_notes`: `id`, `recorded_at`, `audio_path`, `transcript`, `symptoms_json`, `severity` (`mild|moderate|severe`), `summary_ru`, `model_used`
- `chat_messages`: `id`, `role` (`user|assistant`), `content`, `reasoning_content`, `model_used`, `created_at`
- `settings`: `theme`, `default_parse`, `default_analyze`, `enable_thinking`, `lock_enabled`, `lock_salt`, `lock_hash`, `lock_biometric`, `lock_timeout_min`

---

## 4. `llama-server` & Multimodal Contracts

- `ServerManager` runs `llama-server --models-preset <models.ini> --models-max 1 --jinja --host 127.0.0.1 --port 8080`.
- `--models-max 1` ensures `E4B` (`8.4 GB`) and `26B-A4B` (`14.1 GB`) are never resident simultaneously on 16–24 GB machines.
- `models.ini` configures `batch-size = 2048` and `ubatch-size = 2048` so multimodal vision/audio token sequences do not fail on chunking.
- **Content-part ordering:**
  - Images: `image_url` blocks placed **before** `text` prompt blocks.
  - Audio: `input_audio` blocks placed **after** `text` prompt blocks.
- Thinking toggle is passed via `chat_template_kwargs: { "enable_thinking": <bool> }`.

---

## 5. Security & Design Decisions

- **Unicode Search in Go:** SQLite's built-in `LOWER()` only handles ASCII. `store/search.go` filters records using Go `strings.ToLower` so Cyrillic searches work reliably.
- **Path Confinement:** `ingest.ResolveStoredFile` resolves symlinks and rejects any file path outside `<dataDir>/files` before previewing or opening in the OS viewer.
- **Session/API Lock vs. Disk Encryption:** `auth.HashPasscode` uses `PBKDF2-SHA256` (`200,000` iterations, 16-byte random salt) and `subtle.ConstantTimeCompare`. `VaultService.requireUnlocked()` blocks data methods with `ERR_LOCKED` while locked. Because `vault.db` and `files/` are stored unencrypted on disk, OS disk encryption (FileVault / BitLocker) is recommended.
- **UI Ergonomics:** Smart `rem` scaling (`html { font-size: calc(16px * var(--app-zoom, 1)); }`) paired with throttled trackpad wheel accumulation (`60 px` threshold, `110 ms` cooldown) and a persisted `220–420 px` split sidebar with cursor-tracking `--ink` edge glow.

---

## 6. CI/CD & Releases

- `.github/workflows/ci.yml` runs on self-hosted `Hidden-Den` runners (`[self-hosted, macOS, ARM64]` and `[self-hosted, Windows]`) with local disk caches (`cache: false`), fork-PR guards, frontend build, `wails3` package/build, `go vet ./...`, and `go test ./...`.
- `.github/workflows/release.yml` builds tag releases (`v*`) producing macOS `.dmg`/`.app.zip` and Windows NSIS `setup.exe` / portable `.exe` artifacts.
