package printkit

import (
	"fmt"
	"image"
	"math"
)

// Box is a rectangle on a page. Its origin is the top-left corner of the
// page's canvas (the trimmed page plus its bleed), and y runs down.
type Box struct {
	Left, Top, Right, Bottom Length
}

// Width is the box's width.
func (b Box) Width() Length { return b.Right - b.Left }

// Height is the box's height.
func (b Box) Height() Length { return b.Bottom - b.Top }

// Inset is the box moved in by d on every side.
func (b Box) Inset(d Length) Box {
	return Box{b.Left + d, b.Top + d, b.Right - d, b.Bottom - d}
}

// tolerance absorbs floating-point error when converting to pixels, so that
// a length of exactly 2550 px does not round up to 2551.
const tolerance = 1e-6

func px(l Length, dpi int) float64 { return l.Inches() * float64(dpi) }

// Pixels is the box in pixels at dpi, rounded outwards so that it covers the
// whole box.
func (b Box) Pixels(dpi int) image.Rectangle {
	f := func(l Length) int { return int(math.Floor(px(l, dpi) + tolerance)) }
	c := func(l Length) int { return int(math.Ceil(px(l, dpi) - tolerance)) }
	return image.Rect(f(b.Left), f(b.Top), c(b.Right), c(b.Bottom))
}

// InnerPixels is the box in pixels at dpi, rounded inwards so that it lies
// within the box.
func (b Box) InnerPixels(dpi int) image.Rectangle {
	f := func(l Length) int { return int(math.Floor(px(l, dpi) + tolerance)) }
	c := func(l Length) int { return int(math.Ceil(px(l, dpi) - tolerance)) }
	return image.Rect(c(b.Left), c(b.Top), f(b.Right), f(b.Bottom))
}

// Page is the geometry of one page printed with a profile: where the paper
// is cut, where a background should run to, and where content is safe.
type Page struct {
	Profile Profile
	// Trim is the finished page size.
	Trim Size
	// Canvas is the size to draw, and the PDF page's size: the trim size
	// plus the bleed on every side.
	Canvas Size
	// BleedBox is the whole canvas.
	BleedBox Box
	// TrimBox is the finished page on the canvas.
	TrimBox Box
	// Background is where a full-page background should be painted: the
	// whole canvas when the printer prints to the edge, otherwise the part
	// of the paper it can print.
	Background Box
	// SafeBox is where text, and anything else that must not be cut or lost
	// to the printer's border, belongs.
	SafeBox Box
}

// NewPage lays out a page of the trim size for a profile.
func NewPage(p Profile, trim Size) (Page, error) {
	if err := p.Validate(); err != nil {
		return Page{}, err
	}
	if trim.Width <= 0 || trim.Height <= 0 {
		return Page{}, fmt.Errorf("printkit: page size %v is empty", trim)
	}
	b := p.Bleed
	pg := Page{
		Profile: p,
		Trim:    trim,
		Canvas:  Size{trim.Width + 2*b, trim.Height + 2*b},
	}
	pg.BleedBox = Box{0, 0, pg.Canvas.Width, pg.Canvas.Height}
	pg.TrimBox = pg.BleedBox.Inset(b)
	pg.Background = pg.BleedBox
	if !p.EdgeToEdge() {
		pg.Background = pg.TrimBox.Inset(p.Unprintable)
	}
	// Content keeps clear of the trim line, of the printer's border, and of
	// what a borderless printer loses off each side to overscan.
	lost := Length(p.Overscan / 2 * float64(max(trim.Width, trim.Height)))
	pg.SafeBox = pg.TrimBox.Inset(max(p.Safe, p.Unprintable, lost))
	if pg.SafeBox.Width() <= 0 || pg.SafeBox.Height() <= 0 {
		return Page{}, fmt.Errorf("printkit: profile %q leaves no safe area on a %v page", p.Name, trim)
	}
	return pg, nil
}

// Raster is a page's geometry in pixels, for drawing the page as an image.
type Raster struct {
	DPI int
	// Canvas is the image to draw, at the origin.
	Canvas image.Rectangle
	// Trim, Background and Safe are the page's boxes. Trim and Background
	// round outwards, Safe inwards.
	Trim, Background, Safe image.Rectangle
}

// Raster is the page's geometry at the profile's resolution.
func (pg Page) Raster() Raster {
	dpi := pg.Profile.DPI
	canvas := image.Rect(0, 0, pg.Canvas.Width.Pixels(dpi), pg.Canvas.Height.Pixels(dpi))
	return Raster{
		DPI:        dpi,
		Canvas:     canvas,
		Trim:       pg.TrimBox.Pixels(dpi).Intersect(canvas),
		Background: pg.Background.Pixels(dpi).Intersect(canvas),
		Safe:       pg.SafeBox.InnerPixels(dpi),
	}
}
