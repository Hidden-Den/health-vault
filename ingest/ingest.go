package ingest

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// PreparedDocument holds normalized text, images (base64 data URIs), and stored file path.
type PreparedDocument struct {
	StoredPath   string
	ExtractedTxt string
	ImagesB64    []string
}

// StoreFile copies a user file into <dataDir>/files/<uuid>.<ext> safely.
func StoreFile(dataDir, srcPath string) (string, error) {
	filesDir := filepath.Join(dataDir, "files")
	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		return "", fmt.Errorf("create files dir: %w", err)
	}
	ext := strings.ToLower(filepath.Ext(srcPath))
	if ext == "" {
		ext = ".bin"
	}
	dst := filepath.Join(filesDir, uuid.NewString()+ext)

	in, err := os.Open(srcPath)
	if err != nil {
		return "", fmt.Errorf("open source file: %w", err)
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return "", fmt.Errorf("create stored file: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return "", fmt.Errorf("copy file: %w", err)
	}
	return dst, nil
}

// PrepareDocument stores and extracts text or normalized images from a PDF or image file.
func PrepareDocument(dataDir, srcPath string) (PreparedDocument, error) {
	stored, err := StoreFile(dataDir, srcPath)
	if err != nil {
		return PreparedDocument{}, err
	}
	ext := strings.ToLower(filepath.Ext(stored))
	switch ext {
	case ".pdf":
		return preparePDF(stored)
	case ".png", ".jpg", ".jpeg", ".webp", ".heic", ".tiff", ".bmp":
		b64, err := normalizeImageToJPEG(stored)
		if err != nil {
			return PreparedDocument{}, err
		}
		return PreparedDocument{StoredPath: stored, ImagesB64: []string{b64}}, nil
	case ".txt", ".md", ".csv":
		b, err := os.ReadFile(stored)
		if err != nil {
			return PreparedDocument{}, err
		}
		return PreparedDocument{StoredPath: stored, ExtractedTxt: string(b)}, nil
	default:
		return PreparedDocument{}, fmt.Errorf("unsupported file extension %s", ext)
	}
}

func findTool(names []string, darwinFallbacks ...string) string {
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	if runtime.GOOS == "darwin" {
		for _, p := range darwinFallbacks {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	if len(names) > 0 {
		return names[0]
	}
	return ""
}

func findGhostscript() string {
	if runtime.GOOS == "windows" {
		return findTool([]string{"gswin64c", "gswin32c", "gs"})
	}
	return findTool([]string{"gs"}, "/opt/homebrew/bin/gs", "/usr/local/bin/gs")
}

func findFFmpeg() string {
	return findTool([]string{"ffmpeg"}, "/opt/homebrew/bin/ffmpeg", "/usr/local/bin/ffmpeg")
}

func preparePDF(pdfPath string) (PreparedDocument, error) {
	gsBin := findGhostscript()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(gsBin, "-q", "-dNOPAUSE", "-dBATCH", "-sDEVICE=txtwrite", "-sOutputFile=-", pdfPath)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err == nil {
		txt := strings.TrimSpace(stdout.String())
		if len([]rune(txt)) >= 120 {
			return PreparedDocument{StoredPath: pdfPath, ExtractedTxt: txt}, nil
		}
	}

	tmpDir, err := os.MkdirTemp("", "hv-pdf-*")
	if err != nil {
		return PreparedDocument{}, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	pattern := filepath.Join(tmpDir, "page-%d.png")
	renderCmd := exec.Command(
		gsBin, "-q", "-dSAFER", "-dNOPAUSE", "-dBATCH",
		"-sDEVICE=png16m", "-r150", "-dFirstPage=1", "-dLastPage=3",
		"-sOutputFile="+pattern, pdfPath,
	)
	if out, err := renderCmd.CombinedOutput(); err != nil {
		return PreparedDocument{}, fmt.Errorf("render pdf pages: %w (%s)", err, string(out))
	}

	matches, err := filepath.Glob(filepath.Join(tmpDir, "page-*.png"))
	if err != nil || len(matches) == 0 {
		return PreparedDocument{}, fmt.Errorf("no pages rendered from pdf")
	}
	sort.Strings(matches)

	imgs := make([]string, 0, len(matches))
	for _, p := range matches {
		b64, err := normalizeImageToJPEG(p)
		if err != nil {
			return PreparedDocument{}, err
		}
		imgs = append(imgs, b64)
	}
	return PreparedDocument{
		StoredPath:   pdfPath,
		ExtractedTxt: strings.TrimSpace(stdout.String()),
		ImagesB64:    imgs,
	}, nil
}

func normalizeImageToJPEG(imgPath string) (string, error) {
	tmpOut := filepath.Join(os.TempDir(), "hv-img-"+uuid.NewString()+".jpg")
	defer os.Remove(tmpOut)

	converted := false
	if runtime.GOOS == "darwin" {
		if err := exec.Command("sips", "-Z", "1600", "-s", "format", "jpeg", imgPath, "--out", tmpOut).Run(); err == nil {
			converted = true
		}
	}
	var ffErr error
	var ffOut []byte
	if !converted {
		ff := exec.Command(findFFmpeg(), "-y", "-i", imgPath, "-vf", "scale='min(1600,iw)':'min(1600,ih)':force_original_aspect_ratio=decrease", tmpOut)
		ffOut, ffErr = ff.CombinedOutput()
		if ffErr == nil {
			converted = true
		}
	}
	if !converted {
		// Pure-Go fallback for JPEG/PNG on Windows or systems without sips/ffmpeg
		f, err := os.Open(imgPath)
		if err != nil {
			return "", fmt.Errorf("open image: %w (ffmpeg: %v %s)", err, ffErr, strings.TrimSpace(string(ffOut)))
		}
		img, _, decErr := image.Decode(f)
		f.Close()
		if decErr != nil {
			return "", fmt.Errorf("decode image: %w (ffmpeg: %v %s)", decErr, ffErr, strings.TrimSpace(string(ffOut)))
		}
		img = downscaleImage(img, 1600)
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 88}); err != nil {
			return "", fmt.Errorf("encode jpeg: %w", err)
		}
		return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
	}
	b, err := os.ReadFile(tmpOut)
	if err != nil {
		return "", fmt.Errorf("read normalized image: %w", err)
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

func downscaleImage(src image.Image, maxDim int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxDim && h <= maxDim || w == 0 || h == 0 {
		return src
	}
	nw, nh := w, h
	if w >= h {
		nw = maxDim
		nh = max(1, h*maxDim/w)
	} else {
		nh = maxDim
		nw = max(1, w*maxDim/h)
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		y0 := b.Min.Y + y*h/nh
		y1 := min(b.Max.Y, max(y0+1, b.Min.Y+(y+1)*h/nh))
		for x := 0; x < nw; x++ {
			x0 := b.Min.X + x*w/nw
			x1 := min(b.Max.X, max(x0+1, b.Min.X+(x+1)*w/nw))
			var sr, sg, sb, sa, cnt uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					r, g, bl, a := src.At(sx, sy).RGBA()
					sr += uint64(r)
					sg += uint64(g)
					sb += uint64(bl)
					sa += uint64(a)
					cnt++
				}
			}
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8((sr / cnt) >> 8),
				G: uint8((sg / cnt) >> 8),
				B: uint8((sb / cnt) >> 8),
				A: uint8((sa / cnt) >> 8),
			})
		}
	}
	return dst
}

// PrepareAudioFile copies and normalizes an audio file to 16kHz mono PCM WAV (max 30s).
func PrepareAudioFile(dataDir, srcPath string) (string, error) {
	stored, err := StoreFile(dataDir, srcPath)
	if err != nil {
		return "", err
	}
	return normalizeToWAV16k(dataDir, stored)
}

// SaveAudioBase64 decodes base64 WAV/audio bytes and normalizes them to 16kHz mono PCM WAV.
func SaveAudioBase64(dataDir, b64Data string) (string, error) {
	if idx := strings.Index(b64Data, ","); idx != -1 {
		b64Data = b64Data[idx+1:]
	}
	raw, err := base64.StdEncoding.DecodeString(b64Data)
	if err != nil {
		return "", fmt.Errorf("decode audio base64: %w", err)
	}
	filesDir := filepath.Join(dataDir, "files")
	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		return "", err
	}
	tmpRaw := filepath.Join(filesDir, uuid.NewString()+".raw.wav")
	if err := os.WriteFile(tmpRaw, raw, 0o644); err != nil {
		return "", err
	}
	defer os.Remove(tmpRaw)
	return normalizeToWAV16k(dataDir, tmpRaw)
}

func normalizeToWAV16k(dataDir, inPath string) (string, error) {
	filesDir := filepath.Join(dataDir, "files")
	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		return "", err
	}
	outPath := filepath.Join(filesDir, uuid.NewString()+".wav")
	cmd := exec.Command(findFFmpeg(), "-y", "-i", inPath, "-t", "30", "-ar", "16000", "-ac", "1", "-c:a", "pcm_s16le", outPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("ffmpeg normalize wav: %w (%s)", err, string(out))
	}
	return outPath, nil
}
