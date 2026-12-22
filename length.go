package printkit

import "math"

// Length is a distance on paper in PostScript points, 1/72 inch. Points are
// the PDF's own unit, so pages and boxes convert to PDF without rounding.
type Length float64

// Common units.
const (
	Point Length = 1
	Inch  Length = 72
	MM    Length = 72 / 25.4
)

// In is a length in inches.
func In(v float64) Length { return Length(v) * Inch }

// Millimeters is a length in millimeters.
func Millimeters(v float64) Length { return Length(v) * MM }

// Inches is the length in inches.
func (l Length) Inches() float64 { return float64(l / Inch) }

// Millimeters is the length in millimeters.
func (l Length) Millimeters() float64 { return float64(l / MM) }

// Pixels is the length in pixels at dpi, rounded to the nearest pixel.
func (l Length) Pixels(dpi int) int { return int(math.Round(l.Inches() * float64(dpi))) }
