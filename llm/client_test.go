package llm

import (
	"testing"
)

func TestBuildMultimodalUserContentOrder(t *testing.T) {
	res := BuildMultimodalUserContent([]string{"abc123"}, "Describe")
	parts, ok := res.([]map[string]any)
	if !ok || len(parts) != 2 {
		t.Fatalf("expected 2 parts, got %#v", res)
	}
	if parts[0]["type"] != "image_url" || parts[1]["type"] != "text" {
		t.Fatalf("image_url must come before text, got %#v", parts)
	}
}

func TestDecodeParsedDocument(t *testing.T) {
	raw := "```json\n{\"title\":\"ОАК\",\"doc_type\":\"lab\",\"doc_date\":\"2026-11-18\",\"biomarkers\":[{\"canonical_name\":\"hemoglobin\",\"display_name\":\"Гемоглобин\",\"value\":112,\"unit\":\"г/л\",\"ref_min\":120,\"ref_max\":150,\"ref_text\":\"120-150\",\"flag\":\"low\"}],\"summary_ru\":\"Снижен гемоглобин\",\"questions_for_doctor_ru\":[\"Проверить ферритин?\"]}\n```"
	doc, err := DecodeParsedDocument(raw)
	if err != nil {
		t.Fatalf("DecodeParsedDocument: %v", err)
	}
	if doc.Title != "ОАК" || len(doc.Biomarkers) != 1 || doc.Biomarkers[0].Flag != "low" {
		t.Fatalf("unexpected decoded doc: %+v", doc)
	}
}

func TestDecodeVoiceNoteWithThoughtPrefix(t *testing.T) {
	raw := "thought...\n<channel|>{\"transcript\":\"Headache since morning\",\"symptoms\":[\"headache\"],\"severity\":\"moderate\",\"summary_ru\":\"Головная боль с утра.\"}"
	vn, err := decodeVoiceNote(raw)
	if err != nil {
		t.Fatalf("decodeVoiceNote: %v", err)
	}
	if vn.Severity != "moderate" || len(vn.Symptoms) != 1 {
		t.Fatalf("unexpected voice note: %+v", vn)
	}
}

func TestDecodeVoiceNoteWithPromptEchoAndTrailingPeriod(t *testing.T) {
	raw := `llama_mtmd_cli log {noise}
Transcribe this voice symptom note verbatim. Reply ONLY with JSON: {"transcript":"...","symptoms":["..."],"severity":"mild","summary_ru":"..."}.
{"transcript":"Болит голова с утра","symptoms":["головная боль"],"severity":"moderate","summary_ru":"Головная боль с утра."}`
	vn, err := decodeVoiceNote(raw)
	if err != nil {
		t.Fatalf("decodeVoiceNote failed on echoed prompt: %v", err)
	}
	if vn.Transcript != "Болит голова с утра" || vn.Severity != "moderate" || len(vn.Symptoms) != 1 {
		t.Fatalf("unexpected voice note: %+v", vn)
	}
}

func TestExtractJSONObjectWithBracesInStrings(t *testing.T) {
	raw := `prefix {"old": "ignore } brace"} middle {"transcript": "test {braces} \"quoted\"", "symptoms": [], "severity": "mild", "summary_ru": "ok"}`
	got := extractJSONObject(raw)
	if got != `{"transcript": "test {braces} \"quoted\"", "symptoms": [], "severity": "mild", "summary_ru": "ok"}` {
		t.Fatalf("unexpected extracted JSON: %s", got)
	}
}
