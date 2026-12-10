package x11ui

import (
	"image"
	"image/color"
	"testing"

	"github.com/BurntSushi/xgbutil/xgraphics"
	"github.com/BurntSushi/xgbutil/xrect"
)

func TestWidgetEnsureCanvasReusesExistingPixmap(t *testing.T) {
	w := &Widget{
		Rect: xrect.New(0, 0, 32, 24),
	}
	w.canvas = xgraphics.New(nil, image.Rect(0, 0, 32, 24))
	w.canvas.Pixmap = 101 // simulate already-bound X11 Pixmap

	origCanvas := w.canvas
	if !w.ensureCanvas() {
		t.Fatalf("expected ensureCanvas to reuse existing matching Pixmap")
	}
	if w.canvas != origCanvas || w.canvas.Pixmap != 101 {
		t.Fatalf("expected canvas and Pixmap to be reused without reallocation")
	}
	if w.rawimg == nil || w.rawimg.Rect.Dx() != 32 || w.rawimg.Rect.Dy() != 24 {
		t.Fatalf("expected matching rawimg to be initialized, got %v", w.rawimg)
	}

	// Changing dimensions must release old surface reference (and return false with nil xu).
	w.Rect = xrect.New(0, 0, 64, 48)
	if w.ensureCanvas() {
		t.Fatalf("expected ensureCanvas with nil xu to return false after resize")
	}
	if w.canvas != nil {
		t.Fatalf("expected old canvas to be cleared on resize")
	}
}

func TestWindowEnsureSurfaceReusesExistingPixmap(t *testing.T) {
	win := &Window{}
	win.ximg = xgraphics.New(nil, image.Rect(0, 0, 40, 20))
	win.ximg.Pixmap = 202

	orig := win.ximg
	if !win.ensureSurface(image.Rect(0, 0, 40, 20)) {
		t.Fatalf("expected Window.ensureSurface to reuse existing matching Pixmap")
	}
	if win.ximg != orig || win.ximg.Pixmap != 202 {
		t.Fatalf("expected Window.ximg to be reused without reallocation")
	}

	// Non-positive dimensions must fail safely without panicking.
	if win.ensureSurface(image.Rect(0, 0, 0, 20)) {
		t.Fatalf("expected zero-width ensureSurface to return false")
	}

	// Size change clears old surface and fails cleanly with nil X connection.
	if win.ensureSurface(image.Rect(0, 0, 80, 40)) {
		t.Fatalf("expected ensureSurface with nil Window to return false on resize")
	}
	if win.ximg != nil {
		t.Fatalf("expected old Window.ximg to be cleared on resize")
	}
}

func TestCopyRGBAToXGraphicsAndDestroySurface(t *testing.T) {
	rect := image.Rect(0, 0, 8, 6)
	dst := xgraphics.New(nil, rect)
	src := image.NewRGBA(rect)
	src.SetRGBA(3, 2, color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xFF})

	copyRGBAToXGraphics(dst, src)

	got := dst.At(3, 2).(xgraphics.BGRA)
	if got.R != 0x11 || got.G != 0x22 || got.B != 0x33 || got.A != 0xFF {
		t.Fatalf("pixel (3,2) = %+v, want RGB(0x11,0x22,0x33,0xFF)", got)
	}

	// Non-RGBA image fallback via copyImageToXGraphics.
	nrgba := image.NewNRGBA(rect)
	nrgba.SetNRGBA(1, 1, color.NRGBA{R: 0xAA, G: 0xBB, B: 0xCC, A: 0xFF})
	copyImageToXGraphics(dst, nrgba)
	got2 := dst.At(1, 1).(xgraphics.BGRA)
	if got2.R != 0xAA || got2.G != 0xBB || got2.B != 0xCC || got2.A != 0xFF {
		t.Fatalf("pixel (1,1) = %+v, want RGB(0xAA,0xBB,0xCC,0xFF)", got2)
	}

	dst.Pixmap = 303
	destroySurface(&dst)
	if dst != nil {
		t.Fatalf("expected destroySurface to nil out pointer")
	}
}
