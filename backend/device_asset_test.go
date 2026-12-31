package backend

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeSVG(t *testing.T) {
	raw := []byte(`<svg viewBox="0 0 800 90" onload="alert(1)"><script>evil()</script><rect width="800" height="90" onclick="x()"/><image href="https://evil.example/x.png"/></svg>`)
	out, err := SanitizeSVG(raw)
	if err != nil {
		t.Fatalf("SanitizeSVG failed: %v", err)
	}
	s := string(out)
	if strings.Contains(strings.ToLower(s), "<script") {
		t.Errorf("script tag was not stripped: %s", s)
	}
	if strings.Contains(strings.ToLower(s), "onload") || strings.Contains(strings.ToLower(s), "onclick") {
		t.Errorf("event handlers were not stripped: %s", s)
	}
	if strings.Contains(s, "https://evil.example") {
		t.Errorf("external href was not stripped: %s", s)
	}
	if !strings.Contains(s, `width="800"`) || !strings.Contains(s, `height="90"`) {
		t.Errorf("width/height attributes were not injected from viewBox: %s", s)
	}
}

func TestResizeImageNearest(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2400, 300))
	src.Set(0, 0, color.NRGBA{R: 255, A: 255})
	dst := resizeImageNearest(src, 1200)
	if dst.Bounds().Dx() != 1200 || dst.Bounds().Dy() != 150 {
		t.Fatalf("expected 1200x150, got %dx%d", dst.Bounds().Dx(), dst.Bounds().Dy())
	}
}

func TestSaveUserDeviceImageValidation(t *testing.T) {
	tmp := t.TempDir()
	imgPath := filepath.Join(tmp, "test.png")
	f, err := os.Create(imgPath)
	if err != nil {
		t.Fatalf("create png: %v", err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 100, 20))
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	_ = f.Close()

	// Invalid ID must be rejected
	if err := SaveUserDeviceImageFromFile("../bad", imgPath); err == nil {
		t.Fatalf("expected error for path traversal device ID")
	}
}
