package printkit_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"github.com/grokify/printkit"
	"github.com/grokify/printkit/pdf"
)

// A page is laid out once per profile: the background fills what the
// printer can print, and text stays in the safe area.
func Example() {
	for _, profile := range []printkit.Profile{printkit.HomeLaser, printkit.Trimmed} {
		pg, err := printkit.NewPage(profile, printkit.Letter)
		if err != nil {
			panic(err)
		}
		r := pg.Raster()
		img := image.NewNRGBA(r.Canvas)
		draw.Draw(img, r.Canvas, image.White, image.Point{}, draw.Src)
		draw.Draw(img, r.Background, image.NewUniform(color.NRGBA{0x1b, 0x3a, 0x5c, 0xff}), image.Point{}, draw.Src)
		// ... draw text and pictures inside r.Safe ...

		doc := pdf.New(pg, pdf.Info{Title: "Example"})
		if err := doc.AddImage(img, 90); err != nil {
			panic(err)
		}
		var buf bytes.Buffer
		if _, err := doc.WriteTo(&buf); err != nil {
			panic(err)
		}
		fmt.Printf("%s: canvas %v, %v px, safe area from %v\n", profile.Name, pg.Canvas, r.Canvas.Size(), r.Safe.Min)
	}
	// Output:
	// home-laser: canvas 8.5x11 in, (2550,3300) px, safe area from (75,75)
	// trimmed: canvas 8.75x11.25 in, (2625,3375) px, safe area from (113,113)
}
