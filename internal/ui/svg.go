package viffui

import (
	"bytes"
	"fmt"
	"image"
	"math"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"github.com/vivaui/viva/ui"

	vapp "viff/internal/app"
)

// decodeSVG rasterizes an SVG document into the same bitmap picture diffs
// already draw. oksvg covers the icon and illustration subset; unsupported
// elements are skipped rather than failing the whole picture. Text needs
// fonts and is left blank when none are loaded.
func decodeSVG(data []byte) (*ui.Bitmap, error) {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("svg: %w", err)
	}
	sw, sh := svgRasterSize(icon)
	if sw <= 0 || sh <= 0 {
		return nil, fmt.Errorf("the picture has no pixels")
	}
	img := image.NewRGBA(image.Rect(0, 0, sw, sh))
	icon.SetTarget(0, 0, float64(sw), float64(sh))
	scanner := rasterx.NewScannerGV(sw, sh, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(sw, sh, scanner), 1.0)
	return bitmapFromImage(img, data)
}

func svgRasterSize(icon *oksvg.SvgIcon) (int, int) {
	w := icon.ViewBox.W
	h := icon.ViewBox.H
	if w <= 0 || h <= 0 {
		w, h = 300, 150
	}
	scale := 1.0
	if longest := math.Max(w, h); longest > maxPictureSide {
		scale = maxPictureSide / longest
	}
	dw := int(math.Round(w * scale))
	dh := int(math.Round(h * scale))
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	return dw, dh
}

func svgDiff(res *vapp.DiffResult) bool {
	if res == nil || res.Image == nil {
		return false
	}
	return res.Image.Old.Format == "SVG" || res.Image.New.Format == "SVG"
}
