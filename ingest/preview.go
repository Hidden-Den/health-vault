package ingest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// DocumentPreview holds rendered image pages or original text for side-by-side inspection.
type DocumentPreview struct {
	Kind     string   `json:"kind"` // "image" | "text" | "none"
	Filename string   `json:"filename"`
	Pages    []string `json:"pages"`
	Text     string   `json:"text"`
	Exists   bool     `json:"exists"`
}

// IsAudioExt reports whether ext is a supported audio file extension.
func IsAudioExt(ext string) bool {
	switch strings.ToLower(strings.TrimSpace(ext)) {
	case ".wav", ".mp3", ".m4a", ".aac", ".ogg", ".flac", ".webm", ".opus":
		return true
	default:
		return false
	}
}

// IsDocumentExt reports whether ext is a supported document or image extension.
func IsDocumentExt(ext string) bool {
	switch strings.ToLower(strings.TrimSpace(ext)) {
	case ".pdf", ".png", ".jpg", ".jpeg", ".webp", ".heic", ".tiff", ".bmp", ".txt", ".md", ".csv":
		return true
	default:
		return false
	}
}

// ResolveStoredFile verifies that sourcePath resides inside <dataDir>/files and exists on disk.
func ResolveStoredFile(dataDir, sourcePath string) (string, error) {
	if strings.TrimSpace(sourcePath) == "" {
		return "", fmt.Errorf("empty source path")
	}
	filesRoot := filepath.Join(dataDir, "files")
	absRoot, err := filepath.Abs(filesRoot)
	if err != nil {
		return "", err
	}
	if realRoot, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = realRoot
	}

	absSrc, err := filepath.Abs(filepath.Clean(sourcePath))
	if err != nil {
		return "", err
	}
	realSrc, err := filepath.EvalSymlinks(absSrc)
	if err != nil {
		return "", err
	}

	rel, err := filepath.Rel(absRoot, realSrc)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path outside vault files directory")
	}
	info, err := os.Stat(realSrc)
	if err != nil || info.IsDir() {
		return "", fmt.Errorf("stored file unavailable")
	}
	return realSrc, nil
}

// BuildDocumentPreview renders image pages or text from a stored file inside <dataDir>/files.
// Falls back to rawText when the original file is absent (e.g. text-pasted or demo entries).
func BuildDocumentPreview(dataDir, sourcePath, rawText string) (DocumentPreview, error) {
	out := DocumentPreview{
		Kind:  "none",
		Pages: []string{},
	}

	if safePath, err := ResolveStoredFile(dataDir, sourcePath); err == nil {
		out.Filename = filepath.Base(safePath)
		out.Exists = true
		ext := strings.ToLower(filepath.Ext(safePath))

		switch ext {
		case ".png", ".jpg", ".jpeg", ".webp", ".heic", ".tiff", ".bmp":
			b64, err := normalizeImageToJPEG(safePath)
			if err != nil {
				return out, err
			}
			out.Kind = "image"
			out.Pages = []string{"data:image/jpeg;base64," + b64}
			return out, nil

		case ".pdf":
			pages, err := renderPDFPreviewPages(safePath)
			if err == nil && len(pages) > 0 {
				out.Kind = "image"
				out.Pages = pages
				return out, nil
			}
			if strings.TrimSpace(rawText) != "" {
				out.Kind = "text"
				out.Text = rawText
				return out, nil
			}
			return out, err

		case ".txt", ".md", ".csv":
			b, err := os.ReadFile(safePath)
			if err != nil {
				return out, err
			}
			const maxPreviewBytes = 64 * 1024
			if len(b) > maxPreviewBytes {
				b = b[:maxPreviewBytes]
			}
			out.Kind = "text"
			out.Text = string(b)
			return out, nil
		}
	}

	if strings.TrimSpace(rawText) != "" {
		out.Kind = "text"
		out.Text = rawText
		return out, nil
	}
	return out, nil
}

func renderPDFPreviewPages(pdfPath string) ([]string, error) {
	tmpDir, err := os.MkdirTemp("", "hv-preview-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	pattern := filepath.Join(tmpDir, "page-%d.png")
	cmd := exec.Command(
		findGhostscript(), "-q", "-dSAFER", "-dNOPAUSE", "-dBATCH",
		"-sDEVICE=png16m", "-r130", "-dFirstPage=1", "-dLastPage=5",
		"-sOutputFile="+pattern, pdfPath,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("render pdf preview: %w (%s)", err, string(out))
	}

	matches, err := filepath.Glob(filepath.Join(tmpDir, "page-*.png"))
	if err != nil || len(matches) == 0 {
		return nil, fmt.Errorf("no pages rendered")
	}
	sort.Strings(matches)

	pages := make([]string, 0, len(matches))
	for _, p := range matches {
		b64, err := normalizeImageToJPEG(p)
		if err != nil {
			return nil, err
		}
		pages = append(pages, "data:image/jpeg;base64,"+b64)
	}
	return pages, nil
}
