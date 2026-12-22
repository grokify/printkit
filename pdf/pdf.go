// Package pdf writes pages drawn as images into a PDF, one image filling
// each page, with the page's trim and bleed boxes set so that print services
// can check and cut it. It uses only the Go standard library.
package pdf

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"math"
	"strings"
	"unicode/utf16"

	"github.com/grokify/printkit"
)

// Info is the document's metadata. Empty fields are left out, except
// Producer, which defaults to "printkit".
type Info struct {
	Title, Author, Subject, Creator, Producer string
}

// Document is a PDF being assembled. Every page has the same geometry.
type Document struct {
	page  printkit.Page
	info  Info
	pages []jpegPage
}

type jpegPage struct {
	w, h int
	gray bool
	data []byte
}

// New starts a document whose pages have the page's geometry.
func New(page printkit.Page, info Info) *Document {
	return &Document{page: page, info: info}
}

// Len is the number of pages added.
func (d *Document) Len() int { return len(d.pages) }

// aspectTolerance is how far a page image's shape may differ from the
// canvas's before it is refused rather than stretched.
const aspectTolerance = 0.01

func (d *Document) checkShape(w, h int) error {
	if w <= 0 || h <= 0 {
		return errors.New("pdf: empty page image")
	}
	want := float64(d.page.Canvas.Width / d.page.Canvas.Height)
	got := float64(w) / float64(h)
	if math.Abs(got/want-1) > aspectTolerance {
		return fmt.Errorf("pdf: page image is %dx%d, not the shape of the %v canvas", w, h, d.page.Canvas)
	}
	return nil
}

// AddImage encodes img as a JPEG at quality (1-100) and adds it as a page.
// The image should be the page's Raster canvas; one of another size but the
// same shape is scaled to fit.
func (d *Document) AddImage(img image.Image, quality int) error {
	if quality < 1 || quality > 100 {
		return fmt.Errorf("pdf: quality %d is not 1-100", quality)
	}
	b := img.Bounds()
	if err := d.checkShape(b.Dx(), b.Dy()); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return err
	}
	return d.AddJPEG(buf.Bytes())
}

// AddJPEG adds an already encoded baseline or progressive JPEG as a page.
func (d *Document) AddJPEG(data []byte) error {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("pdf: page is not a JPEG: %w", err)
	}
	if err := d.checkShape(cfg.Width, cfg.Height); err != nil {
		return err
	}
	switch cfg.ColorModel {
	case color.GrayModel, color.YCbCrModel:
	default:
		return errors.New("pdf: only RGB and grayscale JPEG pages are supported")
	}
	gray := cfg.ColorModel == color.GrayModel
	d.pages = append(d.pages, jpegPage{w: cfg.Width, h: cfg.Height, gray: gray, data: data})
	return nil
}

// pdfBox is a box as a PDF rectangle: points from the canvas's bottom-left.
func (d *Document) pdfBox(b printkit.Box) string {
	h := d.page.Canvas.Height
	return fmt.Sprintf("[%s %s %s %s]", num(b.Left), num(h-b.Bottom), num(b.Right), num(h-b.Top))
}

// num formats a length in points with at most three decimals.
func num(l printkit.Length) string {
	s := fmt.Sprintf("%.3f", float64(l))
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" {
		return "0"
	}
	return s
}

// text encodes a string for a PDF: a literal string when it is printable
// ASCII, otherwise UTF-16BE with a byte order mark, in hex.
func text(s string) string {
	ascii := true
	for _, r := range s {
		if r < 32 || r > 126 {
			ascii = false
			break
		}
	}
	if ascii {
		r := strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`)
		return "(" + r.Replace(s) + ")"
	}
	var b strings.Builder
	b.WriteString("<FEFF")
	for _, u := range utf16.Encode([]rune(s)) {
		fmt.Fprintf(&b, "%04X", u)
	}
	b.WriteString(">")
	return b.String()
}

// WriteTo writes the PDF. It is an error to write a document with no pages.
func (d *Document) WriteTo(w io.Writer) (int64, error) {
	if len(d.pages) == 0 {
		return 0, errors.New("pdf: no pages")
	}
	pw := &writer{w: bufio.NewWriter(w)}
	pw.raw("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")

	// Objects: 1 catalog, 2 page tree, 3 info, then three per page: the
	// page, its content stream and its image.
	pw.object(func() { pw.printf("<< /Type /Catalog /Pages 2 0 R >>") })
	pw.object(func() {
		pw.printf("<< /Type /Pages /Count %d /Kids [", len(d.pages))
		for i := range d.pages {
			pw.printf(" %d 0 R", 4+3*i)
		}
		pw.printf(" ] >>")
	})
	pw.object(func() {
		producer := d.info.Producer
		if producer == "" {
			producer = "printkit"
		}
		pw.printf("<< /Producer %s", text(producer))
		for _, kv := range [][2]string{{"Title", d.info.Title}, {"Author", d.info.Author}, {"Subject", d.info.Subject}, {"Creator", d.info.Creator}} {
			if kv[1] != "" {
				pw.printf(" /%s %s", kv[0], text(kv[1]))
			}
		}
		pw.printf(" >>")
	})

	media := d.pdfBox(d.page.BleedBox)
	trim := d.pdfBox(d.page.TrimBox)
	cw, ch := num(d.page.Canvas.Width), num(d.page.Canvas.Height)
	for i, pg := range d.pages {
		contents, img := 5+3*i, 6+3*i
		pw.object(func() {
			pw.printf("<< /Type /Page /Parent 2 0 R /MediaBox %s /BleedBox %s /TrimBox %s", media, media, trim)
			pw.printf(" /Resources << /XObject << /Im0 %d 0 R >> >> /Contents %d 0 R >>", img, contents)
		})
		stream := fmt.Sprintf("q %s 0 0 %s 0 0 cm /Im0 Do Q", cw, ch)
		pw.object(func() { pw.printf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream) })
		pw.object(func() {
			cs := "/DeviceRGB"
			if pg.gray {
				cs = "/DeviceGray"
			}
			pw.printf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace %s /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n",
				pg.w, pg.h, cs, len(pg.data))
			pw.raw(string(pg.data))
			pw.printf("\nendstream")
		})
	}

	xref := pw.n
	pw.printf("xref\n0 %d\n0000000000 65535 f \n", len(pw.offsets)+1)
	for _, o := range pw.offsets {
		pw.printf("%010d 00000 n \n", o)
	}
	pw.printf("trailer\n<< /Size %d /Root 1 0 R /Info 3 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(pw.offsets)+1, xref)
	if pw.err != nil {
		return pw.n, pw.err
	}
	return pw.n, pw.w.Flush()
}

// writer counts bytes, records object offsets and keeps the first error.
type writer struct {
	w       *bufio.Writer
	n       int64
	offsets []int64
	err     error
}

func (p *writer) raw(s string) {
	if p.err != nil {
		return
	}
	n, err := p.w.WriteString(s)
	p.n += int64(n)
	p.err = err
}

func (p *writer) printf(format string, a ...any) { p.raw(fmt.Sprintf(format, a...)) }

// object writes the next numbered object, its body written by body.
func (p *writer) object(body func()) {
	p.offsets = append(p.offsets, p.n)
	p.printf("%d 0 obj\n", len(p.offsets))
	body()
	p.raw("\nendobj\n")
}
