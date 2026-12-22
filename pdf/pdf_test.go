package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/grokify/printkit"
)

func page(t *testing.T, p printkit.Profile) printkit.Page {
	t.Helper()
	p.DPI = 72
	pg, err := printkit.NewPage(p, printkit.Letter)
	if err != nil {
		t.Fatal(err)
	}
	return pg
}

func solid(r image.Rectangle) *image.NRGBA {
	img := image.NewNRGBA(r)
	draw.Draw(img, r, image.NewUniform(color.NRGBA{0x20, 0x40, 0x60, 0xff}), image.Point{}, draw.Src)
	return img
}

func TestWrite(t *testing.T) {
	pg := page(t, printkit.Trimmed)
	doc := New(pg, Info{Title: "Proof (draft)", Author: "Zoë"})
	for range 2 {
		if err := doc.AddImage(solid(pg.Raster().Canvas), 80); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	n, err := doc.WriteTo(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if n != int64(buf.Len()) {
		t.Fatalf("wrote %d, counted %d", buf.Len(), n)
	}
	out := buf.String()
	for _, want := range []string{
		"%PDF-1.4",
		"/Count 2",
		"/MediaBox [0 0 630 810] /BleedBox [0 0 630 810] /TrimBox [9 9 621 801]",
		"/Title (Proof \\(draft\\))",
		"/Author <FEFF005A006F00EB>",
		"/ColorSpace /DeviceRGB",
		"/Filter /DCTDecode",
		"q 630 0 0 810 0 0 cm /Im0 Do Q",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("PDF lacks %q", want)
		}
	}
	if !strings.Contains(out, "/Producer (printkit)") {
		t.Error("default producer missing")
	}
	checkXref(t, out)
}

func TestProducerAndEmptyFields(t *testing.T) {
	pg := page(t, printkit.HomeLaser)
	doc := New(pg, Info{Title: "Poster", Producer: "Example Press"})
	if err := doc.AddImage(solid(pg.Raster().Canvas), 80); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := doc.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "/Producer (Example Press)") {
		t.Error("producer not written")
	}
	for _, absent := range []string{"printkit", "/Creator", "/Author", "/Subject"} {
		if strings.Contains(out, absent) {
			t.Errorf("PDF has %q", absent)
		}
	}
	checkXref(t, out)
}

// checkXref checks that startxref points at the table and that every entry
// points at its object.
func checkXref(t *testing.T, out string) {
	t.Helper()
	m := regexp.MustCompile(`startxref\n(\d+)\n%%EOF\n$`).FindStringSubmatch(out)
	if m == nil {
		t.Fatal("no startxref at the end")
	}
	off, err := strconv.Atoi(m[1])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out[off:], "xref\n0 ") {
		t.Fatalf("startxref %d does not point at the xref table", off)
	}
	lines := strings.Split(out[off:], "\n")
	count, err := strconv.Atoi(strings.Fields(lines[1])[1])
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < count; i++ {
		o, err := strconv.Atoi(strings.Fields(lines[2+i])[0])
		if err != nil {
			t.Fatal(err)
		}
		if want := fmt.Sprintf("%d 0 obj\n", i); !strings.HasPrefix(out[o:], want) {
			t.Fatalf("xref entry %d points at %q", i, out[o:o+12])
		}
	}
}

func TestGrayJPEG(t *testing.T) {
	pg := page(t, printkit.HomeLaser)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 85, 110)), nil); err != nil {
		t.Fatal(err)
	}
	doc := New(pg, Info{})
	if err := doc.AddJPEG(buf.Bytes()); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if _, err := doc.WriteTo(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "/ColorSpace /DeviceGray") {
		t.Fatal("grayscale page is not DeviceGray")
	}
	if doc.Len() != 1 {
		t.Fatalf("len = %d", doc.Len())
	}
}

func TestErrors(t *testing.T) {
	pg := page(t, printkit.HomeLaser)
	doc := New(pg, Info{})
	if _, err := doc.WriteTo(&bytes.Buffer{}); err == nil {
		t.Fatal("empty document written")
	}
	if err := doc.AddImage(solid(image.Rect(0, 0, 100, 100)), 80); err == nil {
		t.Fatal("square image accepted for a letter page")
	}
	if err := doc.AddImage(solid(pg.Raster().Canvas), 0); err == nil {
		t.Fatal("quality 0 accepted")
	}
	if err := doc.AddJPEG([]byte("not a jpeg")); err == nil {
		t.Fatal("non-JPEG accepted")
	}
}
