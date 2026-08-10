package trackingcard

import (
	"image/color"
	"math"

	"github.com/fogleman/gg"
	"golang.org/x/image/font/gofont/gobold"
)

// applyWatermark tiles text diagonally across dc at the given opacity/angle.
func applyWatermark(dc *gg.Context, text string, opts WatermarkOptions) error {
	face, err := loadFace(gobold.TTF, opts.FontSize)
	if err != nil {
		return err
	}

	r, g, b, _ := opts.Color.RGBA()
	watermarkColor := color.NRGBA{
		R: uint8(r >> 8),
		G: uint8(g >> 8),
		B: uint8(b >> 8),
		A: uint8(clamp01(opts.Opacity) * 255),
	}

	w, h := float64(dc.Width()), float64(dc.Height())

	dc.Push()
	defer dc.Pop()

	dc.SetFontFace(face)
	dc.SetColor(watermarkColor)

	// Rotate about the card's center, then tile text across an area large
	// enough to cover every corner post-rotation.
	angleRad := opts.Angle * math.Pi / 180
	dc.RotateAbout(angleRad, w/2, h/2)

	diag := math.Hypot(w, h)
	startX, startY := (w-diag)/2, (h-diag)/2
	endX, endY := (w+diag)/2, (h+diag)/2

	for y := startY; y < endY; y += opts.SpacingY {
		for x := startX; x < endX; x += opts.SpacingX {
			dc.DrawStringAnchored(text, x, y, 0.5, 0.5)
		}
	}

	return nil
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
