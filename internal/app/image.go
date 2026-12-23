package app

import (
	"bytes"
	"encoding/xml"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"strconv"
	"strings"
	"unicode"

	"viff/internal/gitcli"
)

// The picture formats Viff shows in a diff. PNG, JPEG and GIF come from the
// standard library. SVG is text, so it is recognised from the document root
// and rasterized in the interface.
const (
	imagePNG  = "PNG"
	imageJPEG = "JPEG"
	imageGIF  = "GIF"
	imageSVG  = "SVG"
)

// svgDefaultWidth and svgDefaultHeight are the CSS replaced-element defaults
// when an SVG names neither a size nor a viewBox.
const (
	svgDefaultWidth  = 300
	svgDefaultHeight = 150
)

// ImageSide is one picture of an image diff: its format and pixel size. The
// bytes stay in the Content of the side; the interface decodes them when the
// tab is shown, so loading a diff never pays for a picture nobody looks at.
type ImageSide struct {
	Format string
	Width  int
	Height int
}

// ImageDiff is set when the two sides are pictures instead of text. A side is
// the zero value when the file does not exist there (added or deleted).
type ImageDiff struct {
	Old, New ImageSide
}

// ImageFormat names the picture format of data, or "" when Viff cannot draw
// it. The bytes decide, not the file name: a picture keeps its type through a
// rename, and a text file called .png is not one.
func ImageFormat(data []byte) string {
	switch {
	case len(data) > 8 && bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return imagePNG
	case len(data) > 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return imageJPEG
	case len(data) > 6 && (bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a"))):
		return imageGIF
	case looksLikeSVG(data):
		return imageSVG
	}
	return ""
}

// looksLikeSVG reports a document whose root element is svg. The file name is
// ignored: a .svg that is really HTML stays text, and an SVG stored under
// another suffix still opens as a picture.
func looksLikeSVG(data []byte) bool {
	s := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	for {
		s = bytes.TrimLeftFunc(s, unicode.IsSpace)
		switch {
		case bytes.HasPrefix(s, []byte("<?xml")):
			end := bytes.Index(s, []byte("?>"))
			if end < 0 {
				return false
			}
			s = s[end+2:]
		case bytes.HasPrefix(s, []byte("<!--")):
			end := bytes.Index(s, []byte("-->"))
			if end < 0 {
				return false
			}
			s = s[end+3:]
		case len(s) >= 9 && bytes.EqualFold(s[:9], []byte("<!DOCTYPE")):
			end := bytes.IndexByte(s, '>')
			if end < 0 {
				return false
			}
			s = s[end+1:]
		default:
			if len(s) < 4 || !bytes.EqualFold(s[:4], []byte("<svg")) {
				return false
			}
			if len(s) == 4 {
				return true
			}
			c := s[4]
			return c == '>' || c == '/' || unicode.IsSpace(rune(c))
		}
	}
}

// svgPixelSize reads the intrinsic size of an SVG. Width and height win when
// both parse as positive lengths; otherwise the viewBox is used; otherwise
// the CSS default 300×150.
func svgPixelSize(data []byte) (int, int) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err != nil {
			return svgDefaultWidth, svgDefaultHeight
		}
		start, ok := tok.(xml.StartElement)
		if !ok || !strings.EqualFold(start.Name.Local, "svg") {
			continue
		}
		width, height := 0.0, 0.0
		viewW, viewH := 0.0, 0.0
		for _, attr := range start.Attr {
			switch strings.ToLower(attr.Name.Local) {
			case "width":
				width = svgLength(attr.Value)
			case "height":
				height = svgLength(attr.Value)
			case "viewbox":
				fields := strings.Fields(attr.Value)
				if len(fields) == 4 {
					viewW, _ = strconv.ParseFloat(fields[2], 64)
					viewH, _ = strconv.ParseFloat(fields[3], 64)
				}
			}
		}
		if width <= 0 {
			width = viewW
		}
		if height <= 0 {
			height = viewH
		}
		if width <= 0 {
			width = svgDefaultWidth
		}
		if height <= 0 {
			height = svgDefaultHeight
		}
		return clampSVGSide(width), clampSVGSide(height)
	}
}

func svgLength(raw string) float64 {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.HasSuffix(raw, "%") {
		return 0
	}
	i := 0
	for i < len(raw) && (raw[i] == '+' || raw[i] == '-' || raw[i] == '.' || raw[i] >= '0' && raw[i] <= '9') {
		i++
	}
	if i == 0 {
		return 0
	}
	v, err := strconv.ParseFloat(raw[:i], 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func clampSVGSide(v float64) int {
	n := int(math.Round(v))
	if n < 1 {
		return 1
	}
	return n
}

// imageSide describes one side, or the zero value when it is not a picture.
func imageSide(c gitcli.Content) ImageSide {
	if !c.Exists || len(c.Data) == 0 {
		return ImageSide{}
	}
	format := ImageFormat(c.Data)
	if format == "" {
		return ImageSide{}
	}
	if format == imageSVG {
		w, h := svgPixelSize(c.Data)
		return ImageSide{Format: format, Width: w, Height: h}
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(c.Data))
	if err != nil {
		return ImageSide{}
	}
	return ImageSide{Format: format, Width: cfg.Width, Height: cfg.Height}
}

// imageDiffInfo returns both picture sizes when this diff compares pictures: at
// least one side is one, and no side that exists is something else.
func imageDiffInfo(o, n gitcli.Content) *ImageDiff {
	oldSide, newSide := imageSide(o), imageSide(n)
	if oldSide.Format == "" && newSide.Format == "" {
		return nil
	}
	if o.Exists && oldSide.Format == "" {
		return nil
	}
	if n.Exists && newSide.Format == "" {
		return nil
	}
	return &ImageDiff{Old: oldSide, New: newSide}
}
