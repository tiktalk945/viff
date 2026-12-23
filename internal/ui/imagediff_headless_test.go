//go:build vivahead

package viffui

import (
	"image/color"
	"strings"
	"testing"

	vapp "viff/internal/app"
	"viff/internal/domain"
)

// A picture file opens as two panes with the picture sizes instead of the
// "binary files differ" notice.
func TestImageDiffShowsPicture(t *testing.T) {
	f := newUIFixture(t)
	before := testPicture(t, 4, 3, color.RGBA{R: 200, A: 255})
	after := testPicture(t, 6, 5, color.RGBA{R: 30, G: 120, A: 255})
	f.write("logo.png", string(before))
	f.git("add", "logo.png")
	f.gitDated("2026-10-20T10:00:00", "commit", "-q", "-m", "Add logo")
	f.write("logo.png", string(after))
	f.start(1440, 900)
	f.win.openRepo(f.dir)
	f.settle()

	f.win.showDiff(vapp.DiffSource{
		Path:    "logo.png",
		Area:    domain.AreaUnstaged,
		Working: true,
		Kind:    domain.ChangeModified,
	}, true)
	f.settleTab()

	texts := strings.Join(f.s.Texts(), " | ")
	if strings.Contains(texts, "Binary file") {
		t.Fatalf("picture still reported as binary: %s", texts)
	}
	if !strings.Contains(texts, "PNG 4×3") {
		t.Errorf("old pane label missing: %s", texts)
	}
	if !strings.Contains(texts, "PNG 6×5") {
		t.Errorf("new pane label missing: %s", texts)
	}
	f.assertIdle()
}

func TestSVGDiffShowsPreviewAndSource(t *testing.T) {
	f := newUIFixture(t)
	before := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16" viewBox="0 0 24 16"><rect width="24" height="16" fill="#c81e3c"/></svg>` + "\n"
	after := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20"><rect width="40" height="20" fill="#1e78c8"/></svg>` + "\n"
	f.write("logo.svg", before)
	f.git("add", "logo.svg")
	f.gitDated("2026-10-20T10:00:00", "commit", "-q", "-m", "Add logo")
	f.write("logo.svg", after)
	f.start(1440, 900)
	f.win.openRepo(f.dir)
	f.settle()

	f.win.showDiff(vapp.DiffSource{
		Path:    "logo.svg",
		Area:    domain.AreaUnstaged,
		Working: true,
		Kind:    domain.ChangeModified,
	}, true)
	f.settleTab()

	texts := strings.Join(f.s.Texts(), " | ")
	if strings.Contains(texts, "Binary file") {
		t.Fatalf("svg reported as binary: %s", texts)
	}
	if !strings.Contains(texts, "SVG 24×16") {
		t.Errorf("old pane label missing: %s", texts)
	}
	if !strings.Contains(texts, "SVG 40×20") {
		t.Errorf("new pane label missing: %s", texts)
	}
	if strings.Contains(texts, `fill="#c81e3c"`) {
		t.Errorf("preview still showing source: %s", texts)
	}

	tab := f.win.ed.cur()
	if tab == nil || tab.res == nil || tab.res.Image == nil {
		t.Fatal("svg diff did not open as a picture")
	}
	if len(tab.res.Blocks) == 0 {
		t.Fatal("svg source blocks missing")
	}
	f.snap("svg-preview")
	f.click("Show SVG Source")
	f.settle()
	if tab := f.win.ed.cur(); tab == nil || !tab.svgSource {
		t.Fatal("source toggle did not switch the svg tab")
	}
	texts = strings.Join(f.s.Texts(), " | ")
	if strings.Contains(texts, "SVG 24×16") || strings.Contains(texts, "SVG 40×20") {
		t.Errorf("source view still showing picture labels: %s", texts)
	}
	if !strings.Contains(texts, "c81e3c") && !strings.Contains(texts, "1e78c8") {
		t.Errorf("source view missing svg markup: %s", texts)
	}
	f.snap("svg-source")
	f.click("Show SVG Preview")
	f.settle()
	if tab := f.win.ed.cur(); tab == nil || tab.svgSource {
		t.Fatal("preview toggle did not restore the svg picture")
	}
	f.snap("svg-preview")
	f.assertIdle()
}
