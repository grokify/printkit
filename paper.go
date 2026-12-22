package printkit

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Size is a page size, width by height.
type Size struct {
	Width, Height Length
}

// Landscape is the size with its longer side across.
func (s Size) Landscape() Size {
	if s.Width >= s.Height {
		return s
	}
	return Size{Width: s.Height, Height: s.Width}
}

// Portrait is the size with its longer side down.
func (s Size) Portrait() Size {
	if s.Height >= s.Width {
		return s
	}
	return Size{Width: s.Height, Height: s.Width}
}

// String describes the size in inches.
func (s Size) String() string {
	r := func(v float64) float64 { return math.Round(v*1000) / 1000 }
	return fmt.Sprintf("%gx%g in", r(s.Width.Inches()), r(s.Height.Inches()))
}

// Paper sizes, portrait.
var (
	Letter  = Size{In(8.5), In(11)}
	Legal   = Size{In(8.5), In(14)}
	Tabloid = Size{In(11), In(17)}
	A3      = Size{Millimeters(297), Millimeters(420)}
	A4      = Size{Millimeters(210), Millimeters(297)}
	A5      = Size{Millimeters(148), Millimeters(210)}
)

var papers = map[string]Size{
	"letter": Letter, "legal": Legal, "tabloid": Tabloid,
	"a3": A3, "a4": A4, "a5": A5,
}

// PaperNames are the names Paper accepts, sorted.
func PaperNames() []string {
	names := make([]string, 0, len(papers))
	for n := range papers {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Paper looks up a portrait paper size by name, such as "letter" or "a4", in
// any case.
func Paper(name string) (Size, error) {
	s, ok := papers[strings.ToLower(name)]
	if !ok {
		return Size{}, fmt.Errorf("printkit: unknown paper %q (want one of %s)", name, strings.Join(PaperNames(), ", "))
	}
	return s, nil
}
