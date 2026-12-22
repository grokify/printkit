package printkit

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Profile describes what a printer, or a print service, can do with a page.
// It holds no layout: layouts ask a Page, built from a profile, where things
// may go.
type Profile struct {
	// Name identifies the profile, such as "home-laser".
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Bleed is how far a background runs past the trim line, for printing
	// that is cut to size afterwards. Zero for home printing.
	Bleed Length `json:"bleed"`
	// Safe is how far text, and anything else that must not be cut, stays
	// in from the trim line.
	Safe Length `json:"safe"`
	// Unprintable is the band at the paper's edge the printer cannot print.
	// A printer that prints borderless, or a service that trims, has none.
	Unprintable Length `json:"unprintable"`
	// Overscan is the fraction by which a borderless printer enlarges the
	// page so that ink reaches the edge, such as 0.03. That much of the page
	// is lost off its edges, half on each side.
	Overscan float64 `json:"overscan,omitempty"`
	// DPI is the resolution to draw pages at.
	DPI int `json:"dpi"`
}

// EdgeToEdge reports whether a background may run to the paper's edge.
func (p Profile) EdgeToEdge() bool { return p.Unprintable == 0 }

// Validate checks the profile's values.
func (p Profile) Validate() error {
	var errs []error
	if p.Name == "" {
		errs = append(errs, errors.New("no name"))
	}
	if p.Bleed < 0 || p.Safe < 0 || p.Unprintable < 0 {
		errs = append(errs, errors.New("negative bleed, safe or unprintable length"))
	}
	if p.Bleed > 0 && p.Unprintable > 0 {
		errs = append(errs, errors.New("bleed needs a printer that prints to the edge (unprintable must be zero)"))
	}
	if p.Overscan < 0 || p.Overscan > 0.1 {
		errs = append(errs, fmt.Errorf("overscan %g is not 0-0.1", p.Overscan))
	}
	if p.DPI < 72 || p.DPI > 1200 {
		errs = append(errs, fmt.Errorf("dpi %d is not 72-1200", p.DPI))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("printkit: profile %q: %w", p.Name, err)
	}
	return nil
}

// Built-in profiles. Their lengths are conservative: they suit most printers
// of each kind rather than one model.
var (
	// HomeLaser is a home or office laser or inkjet printer on plain paper,
	// which leaves a white band at every edge.
	HomeLaser = Profile{
		Name:        "home-laser",
		Description: "Home or office printer with a white border",
		Safe:        In(0.25),
		Unprintable: In(0.25),
		DPI:         300,
	}
	// HomePhoto is a photo printer printing borderless: it enlarges the page
	// slightly so that ink runs off every edge.
	HomePhoto = Profile{
		Name:        "home-photo",
		Description: "Photo printer printing borderless",
		Safe:        In(0.3),
		Overscan:    0.03,
		DPI:         300,
	}
	// Trimmed is a print service that prints oversize and cuts to the trim
	// line, as most print-on-demand services do. A service whose own file
	// requirements differ needs a profile of its own.
	Trimmed = Profile{
		Name:        "trimmed",
		Description: "Print service that trims to size, 0.125 in bleed",
		Bleed:       In(0.125),
		Safe:        In(0.25),
		DPI:         300,
	}
)

var profiles = map[string]Profile{
	HomeLaser.Name: HomeLaser,
	HomePhoto.Name: HomePhoto,
	Trimmed.Name:   Trimmed,
}

// ProfileNames are the built-in profiles' names, sorted.
func ProfileNames() []string {
	names := make([]string, 0, len(profiles))
	for n := range profiles {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// LookupProfile returns a built-in profile by name, in any case.
func LookupProfile(name string) (Profile, error) {
	p, ok := profiles[strings.ToLower(name)]
	if !ok {
		return Profile{}, fmt.Errorf("printkit: unknown profile %q (want one of %s)", name, strings.Join(ProfileNames(), ", "))
	}
	return p, nil
}
