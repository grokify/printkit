package printkit

import (
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

func near(a, b Length) bool { return math.Abs(float64(a-b)) < 1e-9 }

func TestLength(t *testing.T) {
	if In(1) != 72 {
		t.Fatalf("1 in = %v pt", In(1))
	}
	if got := Millimeters(25.4); !near(got, Inch) {
		t.Fatalf("25.4 mm = %v pt", got)
	}
	if got := In(8.5).Pixels(300); got != 2550 {
		t.Fatalf("8.5 in at 300 dpi = %d px", got)
	}
	if got := Millimeters(210).Millimeters(); math.Abs(got-210) > 1e-9 {
		t.Fatalf("210 mm round trip = %v", got)
	}
}

func TestPaper(t *testing.T) {
	s, err := Paper("A4")
	if err != nil {
		t.Fatal(err)
	}
	if s != A4 || s.String() != "8.268x11.693 in" {
		t.Fatalf("a4 = %v", s)
	}
	if Letter.Landscape() != (Size{In(11), In(8.5)}) || Letter.Landscape().Portrait() != Letter {
		t.Fatal("landscape and portrait do not swap")
	}
	if _, err := Paper("folio"); err == nil || !strings.Contains(err.Error(), "letter") {
		t.Fatalf("unknown paper error = %v", err)
	}
}

func TestProfiles(t *testing.T) {
	for _, n := range ProfileNames() {
		p, err := LookupProfile(n)
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := LookupProfile("HOME-LASER"); err != nil {
		t.Fatal(err)
	}
	if _, err := LookupProfile("press"); err == nil {
		t.Fatal("unknown profile accepted")
	}
	bad := []Profile{
		{DPI: 300},
		{Name: "x", DPI: 10},
		{Name: "x", DPI: 300, Bleed: In(0.1), Unprintable: In(0.2)},
		{Name: "x", DPI: 300, Safe: -1},
		{Name: "x", DPI: 300, Overscan: 0.5},
	}
	for _, p := range bad {
		if err := p.Validate(); err == nil {
			t.Errorf("%+v validated", p)
		}
	}
}

func TestNewPage(t *testing.T) {
	t.Run("home-laser", func(t *testing.T) {
		pg, err := NewPage(HomeLaser, Letter)
		if err != nil {
			t.Fatal(err)
		}
		if pg.Canvas != Letter || pg.TrimBox != pg.BleedBox {
			t.Fatalf("canvas %v trim %v bleed %v", pg.Canvas, pg.TrimBox, pg.BleedBox)
		}
		if want := (Box{In(0.25), In(0.25), In(8.25), In(10.75)}); pg.Background != want || pg.SafeBox != want {
			t.Fatalf("background %v safe %v, want %v", pg.Background, pg.SafeBox, want)
		}
	})
	t.Run("home-photo", func(t *testing.T) {
		pg, err := NewPage(HomePhoto, Letter)
		if err != nil {
			t.Fatal(err)
		}
		if pg.Background != pg.BleedBox {
			t.Fatalf("borderless background %v, want the whole page", pg.Background)
		}
		// Overscan loses 1.5% of 11 in off each side, 0.165 in: under the
		// 0.3 in safe margin.
		if !near(pg.SafeBox.Left, In(0.3)) {
			t.Fatalf("safe left = %v", pg.SafeBox.Left.Inches())
		}
	})
	t.Run("trimmed", func(t *testing.T) {
		pg, err := NewPage(Trimmed, Letter)
		if err != nil {
			t.Fatal(err)
		}
		if want := (Size{In(8.75), In(11.25)}); pg.Canvas != want {
			t.Fatalf("canvas %v, want %v", pg.Canvas, want)
		}
		if want := (Box{In(0.125), In(0.125), In(8.625), In(11.125)}); pg.TrimBox != want {
			t.Fatalf("trim %v, want %v", pg.TrimBox, want)
		}
		if !near(pg.SafeBox.Left, In(0.375)) || pg.Background != pg.BleedBox {
			t.Fatalf("safe %v background %v", pg.SafeBox, pg.Background)
		}
		r := pg.Raster()
		// The trim line falls mid-pixel (37.5 px); its box rounds outwards.
		if r.Canvas != image.Rect(0, 0, 2625, 3375) || r.Trim != image.Rect(37, 37, 2588, 3338) {
			t.Fatalf("raster canvas %v trim %v", r.Canvas, r.Trim)
		}
		if r.Safe != image.Rect(113, 113, 2512, 3262) {
			t.Fatalf("raster safe %v", r.Safe)
		}
	})
	t.Run("errors", func(t *testing.T) {
		if _, err := NewPage(HomeLaser, Size{}); err == nil {
			t.Fatal("empty page accepted")
		}
		if _, err := NewPage(HomeLaser, Size{In(0.4), In(0.4)}); err == nil {
			t.Fatal("page with no safe area accepted")
		}
		if _, err := NewPage(Profile{Name: "x"}, Letter); err == nil {
			t.Fatal("invalid profile accepted")
		}
	})
}

func TestBoxPixels(t *testing.T) {
	b := Box{Left: In(0.1), Top: In(0.1), Right: In(1), Bottom: In(1)}
	if got := b.Pixels(100); got != image.Rect(10, 10, 100, 100) {
		t.Fatalf("exact pixels = %v", got)
	}
	b = Box{Left: In(0.105), Top: In(0.105), Right: In(0.995), Bottom: In(0.995)}
	if got := b.Pixels(100); got != image.Rect(10, 10, 100, 100) {
		t.Fatalf("outer pixels = %v", got)
	}
	if got := b.InnerPixels(100); got != image.Rect(11, 11, 99, 99) {
		t.Fatalf("inner pixels = %v", got)
	}
}

func TestDrawGuides(t *testing.T) {
	pg, err := NewPage(Profile{Name: "t", Bleed: In(0.125), Safe: In(0.25), DPI: 72}, Size{In(2), In(2)})
	if err != nil {
		t.Fatal(err)
	}
	r := pg.Raster()
	img := image.NewNRGBA(r.Canvas)
	DrawGuides(img, r, 1)
	if got := img.NRGBAAt(r.Trim.Min.X, r.Trim.Min.Y+20); got != GuideTrim {
		t.Fatalf("trim guide = %v", got)
	}
	if got := img.NRGBAAt(r.Safe.Min.X+20, r.Safe.Min.Y); got != GuideSafe {
		t.Fatalf("safe guide = %v", got)
	}
	if got := img.NRGBAAt(0, 0); got != (color.NRGBA{}) {
		t.Fatalf("bleed corner painted: %v", got)
	}
}
