package printkit

import (
	"image"
	"image/color"
	"image/draw"
)

// Guide colours, chosen to stand out on most artwork.
var (
	GuideTrim       = color.NRGBA{0xe0, 0x1e, 0x37, 0xff} // red
	GuideBackground = color.NRGBA{0xf2, 0x9d, 0x0c, 0xff} // orange
	GuideSafe       = color.NRGBA{0x1f, 0x6f, 0xeb, 0xff} // blue
)

// DrawGuides outlines a raster page's boxes on dst for proofing: the
// background's extent in orange, the trim line in red and the safe area in
// blue, each width pixels wide and drawn just inside its box. Print the
// page without guides.
func DrawGuides(dst draw.Image, r Raster, width int) {
	width = max(width, 1)
	if r.Background != r.Canvas {
		outline(dst, r.Background, width, GuideBackground)
	}
	if r.Trim != r.Canvas {
		outline(dst, r.Trim, width, GuideTrim)
	}
	outline(dst, r.Safe, width, GuideSafe)
}

func outline(dst draw.Image, b image.Rectangle, w int, c color.Color) {
	src := image.NewUniform(c)
	for _, r := range []image.Rectangle{
		image.Rect(b.Min.X, b.Min.Y, b.Max.X, b.Min.Y+w),
		image.Rect(b.Min.X, b.Max.Y-w, b.Max.X, b.Max.Y),
		image.Rect(b.Min.X, b.Min.Y, b.Min.X+w, b.Max.Y),
		image.Rect(b.Max.X-w, b.Min.Y, b.Max.X, b.Max.Y),
	} {
		draw.Draw(dst, r.Intersect(b), src, image.Point{}, draw.Over)
	}
}
