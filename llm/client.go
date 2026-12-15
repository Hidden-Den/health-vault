package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"health-vault/store"
)

// ParsedBiomarker is the structured biomarker item returned by MedGemma 2.
type ParsedBiomarker struct {
	CanonicalName string   `json:"canonical_name"`
	DisplayName   string   `json:"display_name"`
	Value         float64  `json:"value"`
	Unit          string   `json:"unit"`
	RefMin        *float64 `json:"ref_min"`
	RefMax        *float64 `json:"ref_max"`
	RefText       string   `json:"ref_text"`
	Flag          string   `json:"flag"`
}

// ParsedDocument is the strict JSON result of ParseDocument.
type ParsedDocument struct {
	Title      string            `json:"title"`
	DocType    string            `json:"doc_type"`
	DocDate    string            `json:"doc_date"`
	Biomarkers []ParsedBiomarker `json:"biomarkers"`
	SummaryRU  string            `json:"summary_ru"`
	Questions  []string          `json:"questions_for_doctor_ru"`
}

// ParsedVoiceNote is the structured result of TranscribeVoiceNote.
type ParsedVoiceNote struct {
	Transcript string   `json:"transcript"`
	Symptoms   []string `json:"symptoms"`
	Severity   string   `json:"severity"`
	SummaryRU  string   `json:"summary_ru"`
}

// ChatReply holds assistant response + optional thinking trace.
type ChatReply struct {
	Content          string `json:"content"`
	ReasoningContent string `json:"reasoning_content"`
	ModelUsed        string `json:"model_used"`
}

// Client calls local llama-server (and llama-mtmd-cli fallback for audio).
type Client struct {
	srv *ServerManager
}

// NewClient wraps a ServerManager.
func NewClient(srv *ServerManager) *Client {
	return &Client{srv: srv}
}

func (c *Client) chatCompletion(ctx context.Context, payload map[string]any) (ChatReply, error) {
	if err := c.srv.EnsureRunning(ctx); err != nil {
		return ChatReply{}, err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return ChatReply{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.srv.BaseURL()+"/v1/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return ChatReply{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.srv.client.Do(req)
	if err != nil {
		return ChatReply{}, fmt.Errorf("llama-server request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return ChatReply{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return ChatReply{}, fmt.Errorf("llama-server status %d: %s", resp.StatusCode, strings.TrimSpace(string(bodyBytes)))
	}

	var parsed struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content          string `json:"content"`
				ReasoningContent string `json:"reasoning_content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(bodyBytes, &parsed); err != nil {
		return ChatReply{}, fmt.Errorf("decode completion: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return ChatReply{}, fmt.Errorf("empty completion choices")
	}
	return ChatReply{
		Content:          parsed.Choices[0].Message.Content,
		ReasoningContent: parsed.Choices[0].Message.ReasoningContent,
		ModelUsed:        parsed.Model,
	}, nil
}

// BuildMultimodalUserContent places images BEFORE text (MedGemma 2 requirement).
func BuildMultimodalUserContent(imagesB64 []string, promptText string) any {
	if len(imagesB64) == 0 {
		return promptText
	}
	parts := make([]map[string]any, 0, len(imagesB64)+1)
	for _, b64 := range imagesB64 {
		url := b64
		if !strings.HasPrefix(url, "data:") {
			url = "data:image/jpeg;base64," + b64
		}
		parts = append(parts, map[string]any{
			"type":      "image_url",
			"image_url": map[string]string{"url": url},
		})
	}
	parts = append(parts, map[string]any{
		"type": "text",
		"text": promptText,
	})
	return parts
}

// ParseDocument extracts structured biomarkers, Russian summary, and doctor questions.
func (c *Client) ParseDocument(ctx context.Context, model, text string, imagesB64 []string) (ParsedDocument, error) {
	if model == "" {
		model = ModelE4B
	}
	prompt := "Извлеки все медицинские показатели из документа в строгий JSON. " +
		"Используй английский snake_case для canonical_name (например: hemoglobin, ferritin, tsh, glucose, cholesterol, alt, ast, vitamin_d), " +
		"русское название для display_name, дату YYYY-MM-DD (если нет — пустая строка), doc_type (lab|discharge|prescription|imaging|other). " +
		"Добавь краткое понятное объяснение на русском (summary_ru) и 2–4 вопроса врачу (questions_for_doctor_ru)."
	if strings.TrimSpace(text) != "" {
		prompt += "\n\nТекст документа:\n" + text
	}

	schema := map[string]any{
		"type": "json_schema",
		"json_schema": map[string]any{
			"name":   "health_vault_document",
			"strict": true,
			"schema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title":    map[string]any{"type": "string"},
					"doc_type": map[string]any{"type": "string", "enum": []string{"lab", "discharge", "prescription", "imaging", "other"}},
					"doc_date": map[string]any{"type": "string"},
					"biomarkers": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"canonical_name": map[string]any{"type": "string"},
								"display_name":   map[string]any{"type": "string"},
								"value":          map[string]any{"type": "number"},
								"unit":           map[string]any{"type": "string"},
								"ref_min":        map[string]any{"type": []string{"number", "null"}},
								"ref_max":        map[string]any{"type": []string{"number", "null"}},
								"ref_text":       map[string]any{"type": "string"},
								"flag":           map[string]any{"type": "string", "enum": []string{"low", "normal", "high"}},
							},
							"required":             []string{"canonical_name", "display_name", "value", "unit", "ref_text", "flag"},
							"additionalProperties": false,
						},
					},
					"summary_ru":              map[string]any{"type": "string"},
					"questions_for_doctor_ru": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
				"required":             []string{"title", "doc_type", "doc_date", "biomarkers", "summary_ru", "questions_for_doctor_ru"},
				"additionalProperties": false,
			},
		},
	}

	payload := map[string]any{
		"model": model,
		"messages": []map[string]any{
			{"role": "system", "content": "You extract structured medical data from documents. Never invent values not present in the source."},
			{"role": "user", "content": BuildMultimodalUserContent(imagesB64, prompt)},
		},
		"response_format":       schema,
		"chat_template_kwargs":  map[string]any{"enable_thinking": false},
		"temperature":           1.0,
		"top_p":                 0.95,
		"top_k":                 64,
		"max_tokens":            2048,
	}

	reply, err := c.chatCompletion(ctx, payload)
	if err != nil {
		return ParsedDocument{}, err
	}
	return DecodeParsedDocument(reply.Content)
}

// DecodeParsedDocument parses JSON output (stripping markdown fences if present).
func DecodeParsedDocument(raw string) (ParsedDocument, error) {
	cleaned := extractJSONObject(raw)
	var out ParsedDocument
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return ParsedDocument{}, fmt.Errorf("parse document json: %w", err)
	}
	if out.Biomarkers == nil {
		out.Biomarkers = []ParsedBiomarker{}
	}
	if out.Questions == nil {
		out.Questions = []string{}
	}
	return out, nil
}

// DeepExplainDocument runs a deeper clinical explanation using the selected model (usually 26B-A4B).
func (c *Client) DeepExplainDocument(ctx context.Context, model string, doc store.Document, trendsSummary string) (string, []string, error) {
	if model == "" {
		model = Model26B
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Документ: %s (%s)\n", doc.Title, doc.DocDate))
	for _, b := range doc.Biomarkers {
		sb.WriteString(fmt.Sprintf("- %s: %g %s (норма %s, статус: %s)\n", b.DisplayName, b.Value, b.Unit, b.RefText, b.Flag))
	}
	if trendsSummary != "" {
		sb.WriteString("\nДинамика по прошлым анализам:\n" + trendsSummary)
	}
	sb.WriteString("\nЗадача: объясни результаты простым понятным языком на русском, отметь взаимосвязи отклонений (не ставя диагноз) и предложи 3–5 конкретных вопросов для врача. Верни строго JSON: {\"summary_ru\": \"...\", \"questions_for_doctor_ru\": [\"...\"]}.")

	schema := map[string]any{
		"type": "json_schema",
		"json_schema": map[string]any{
			"name":   "deep_explain",
			"strict": true,
			"schema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"summary_ru":              map[string]any{"type": "string"},
					"questions_for_doctor_ru": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
				"required":             []string{"summary_ru", "questions_for_doctor_ru"},
				"additionalProperties": false,
			},
		},
	}

	reply, err := c.chatCompletion(ctx, map[string]any{
		"model": model,
		"messages": []map[string]any{
			{"role": "system", "content": "You are a helpful medical assistant explaining lab results to a patient in Russian. Always ground in provided values and never diagnose."},
			{"role": "user", "content": sb.String()},
		},
		"response_format":      schema,
		"chat_template_kwargs": map[string]any{"enable_thinking": false},
		"temperature":          1.0,
		"top_p":                0.95,
		"top_k":                64,
		"max_tokens":           1536,
	})
	if err != nil {
		return "", nil, err
	}
	var res struct {
		SummaryRU string   `json:"summary_ru"`
		Questions []string `json:"questions_for_doctor_ru"`
	}
	if err := json.Unmarshal([]byte(extractJSONObject(reply.Content)), &res); err != nil {
		return "", nil, fmt.Errorf("parse deep explain json: %w", err)
	}
	return res.SummaryRU, res.Questions, nil
}

// TranscribeVoiceNote transcribes a 16kHz mono WAV via E4B (server input_audio with llama-mtmd-cli fallback).
func (c *Client) TranscribeVoiceNote(ctx context.Context, wavPath string) (ParsedVoiceNote, error) {
	audioBytes, err := os.ReadFile(wavPath)
	if err != nil {
		return ParsedVoiceNote{}, fmt.Errorf("read wav: %w", err)
	}
	b64 := base64.StdEncoding.EncodeToString(audioBytes)
	prompt := "Расшифруй аудиозаметку дословно на языке речи, выдели список симптомов, выраженность (mild, moderate или severe) и краткое резюме на русском. Верни только JSON с полями transcript, symptoms, severity и summary_ru."

	schema := map[string]any{
		"type": "json_schema",
		"json_schema": map[string]any{
			"name":   "health_vault_voice_note",
			"strict": true,
			"schema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"transcript": map[string]any{"type": "string"},
					"symptoms":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"severity":   map[string]any{"type": "string", "enum": []string{"mild", "moderate", "severe"}},
					"summary_ru": map[string]any{"type": "string"},
				},
				"required":             []string{"transcript", "symptoms", "severity", "summary_ru"},
				"additionalProperties": false,
			},
		},
	}

	// MedGemma 2 audio order: text BEFORE audio
	payload := map[string]any{
		"model": ModelE4B,
		"messages": []map[string]any{
			{
				"role": "user",
				"content": []map[string]any{
					{"type": "text", "text": prompt},
					{"type": "input_audio", "input_audio": map[string]any{"data": b64, "format": "wav"}},
				},
			},
		},
		"response_format":      schema,
		"chat_template_kwargs": map[string]any{"enable_thinking": false},
		"temperature":          0.4,
		"top_p":                0.95,
		"top_k":                64,
		"max_tokens":           2048,
	}

	var serverErr error
	reply, err := c.chatCompletion(ctx, payload)
	if err != nil {
		serverErr = err
	} else {
		parsed, perr := decodeVoiceNote(reply.Content)
		if perr == nil {
			return parsed, nil
		}
		serverErr = perr
	}

	// Fallback to llama-mtmd-cli (ensure 26B isn't occupying RAM on 24GB Mac)
	st := c.srv.Status()
	wasOwned := st.OwnedProcess
	if st.LoadedModel == Model26B && wasOwned {
		c.srv.Shutdown()
		defer func() { _ = c.srv.EnsureRunning(context.Background()) }()
	}
	parsed, cliErr := c.transcribeViaCLI(ctx, wavPath, prompt)
	if cliErr != nil && serverErr != nil {
		return ParsedVoiceNote{}, fmt.Errorf("server: %v; cli: %w", serverErr, cliErr)
	}
	return parsed, cliErr
}

func (c *Client) transcribeViaCLI(ctx context.Context, wavPath, prompt string) (ParsedVoiceNote, error) {
	modelsDir := filepath.Dir(c.srv.ModelsIni())
	modelPath := filepath.Join(modelsDir, "models", "e4b", "medgemma-2-E4B-it-UD-Q6_K_XL.gguf")
	mmprojPath := filepath.Join(modelsDir, "models", "e4b", "mmproj-F16.gguf")

	cliBin := findBinary("llama-mtmd-cli", "/opt/homebrew/bin/llama-mtmd-cli", "/usr/local/bin/llama-mtmd-cli")
	cmd := exec.CommandContext(ctx,
		cliBin,
		"-m", modelPath,
		"--mmproj", mmprojPath,
		"--jinja", "-n", "2048",
		"--temp", "0.4", "--top-p", "0.95", "--top-k", "64",
		"--audio", wavPath,
		"-p", prompt,
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return ParsedVoiceNote{}, fmt.Errorf("llama-mtmd-cli audio: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}
	return decodeVoiceNote(stdout.String())
}

func decodeVoiceNote(raw string) (ParsedVoiceNote, error) {
	// Strip channel/thought markers if CLI emitted thinking
	if idx := strings.LastIndex(raw, "<channel|>"); idx != -1 {
		raw = raw[idx+len("<channel|>"):]
	}
	cleaned := extractJSONObject(raw)
	var out ParsedVoiceNote
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return ParsedVoiceNote{}, fmt.Errorf("decode voice json: %w", err)
	}
	if out.Symptoms == nil {
		out.Symptoms = []string{}
	}
	switch out.Severity {
	case "mild", "moderate", "severe":
	default:
		out.Severity = "mild"
	}
	return out, nil
}

// ChatWithVault answers user questions strictly grounded in their SQLite archive.
func (c *Client) ChatWithVault(ctx context.Context, model string, thinking bool, history []store.ChatMessage, vaultContext, userMsg string) (ChatReply, error) {
	if model == "" {
		model = Model26B
	}
	sys := "Ты — локальный медицинский ассистент Health Vault. Отвечай на русском языке, опираясь ТОЛЬКО на переданные записи пользователя (анализы, выписки, голосовые заметки). " +
		"Всегда указывай дату и название документа-источника. Не ставь диагнозов и не назначай лечение — формулируй наблюдения и вопросы для обсуждения с врачом.\n\n" +
		vaultContext

	msgs := []map[string]any{
		{"role": "system", "content": sys},
	}
	start := 0
	if len(history) > 10 {
		start = len(history) - 10
	}
	for _, h := range history[start:] {
		msgs = append(msgs, map[string]any{"role": h.Role, "content": h.Content})
	}
	msgs = append(msgs, map[string]any{"role": "user", "content": userMsg})

	maxTok := 1536
	if thinking {
		maxTok = 3072
	}
	reply, err := c.chatCompletion(ctx, map[string]any{
		"model":                model,
		"messages":             msgs,
		"chat_template_kwargs": map[string]any{"enable_thinking": thinking},
		"temperature":          1.0,
		"top_p":                0.95,
		"top_k":                64,
		"max_tokens":           maxTok,
	})
	if err != nil {
		return ChatReply{}, err
	}
	if reply.ModelUsed == "" {
		reply.ModelUsed = model
	}
	return reply, nil
}

var jsonFenceRe = regexp.MustCompile("(?s)```(?:json)?\\s*(\\{.*?\\})\\s*```")

// extractJSONObjects scans raw for balanced top-level JSON objects (respecting string literals and escapes).
func extractJSONObjects(raw string) []string {
	var objects []string
	depth := 0
	start := -1
	inString := false
	escaped := false

	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}

		switch ch {
		case '"':
			if depth > 0 {
				inString = true
			}
		case '{':
			if depth == 0 {
				start = i
			}
			depth++
		case '}':
			if depth > 0 {
				depth--
				if depth == 0 && start != -1 {
					objects = append(objects, raw[start:i+1])
					start = -1
				}
			}
		}
	}
	return objects
}

func extractJSONObject(raw string) string {
	// Prefer the last valid balanced JSON object so echoed prompts or logs earlier in output are ignored.
	objs := extractJSONObjects(raw)
	for i := len(objs) - 1; i >= 0; i-- {
		if json.Valid([]byte(objs[i])) {
			return objs[i]
		}
	}
	matches := jsonFenceRe.FindAllStringSubmatch(raw, -1)
	for i := len(matches) - 1; i >= 0; i-- {
		if len(matches[i]) == 2 && json.Valid([]byte(matches[i][1])) {
			return matches[i][1]
		}
	}
	if len(objs) > 0 {
		return objs[len(objs)-1]
	}
	return strings.TrimSpace(raw)
}
