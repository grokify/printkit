printkit
========

[![Go CI][go-ci-svg]][go-ci-url]
[![Go Lint][go-lint-svg]][go-lint-url]
[![Go SAST][go-sast-svg]][go-sast-url]
[![Coverage][coverage-svg]][coverage-url]
[![Docs][docs-godoc-svg]][docs-godoc-url]
[![License][license-svg]][license-url]

 [go-ci-svg]: https://github.com/grokify/printkit/actions/workflows/go-ci.yaml/badge.svg?branch=main
 [go-ci-url]: https://github.com/grokify/printkit/actions/workflows/go-ci.yaml
 [go-lint-svg]: https://github.com/grokify/printkit/actions/workflows/go-lint.yaml/badge.svg?branch=main
 [go-lint-url]: https://github.com/grokify/printkit/actions/workflows/go-lint.yaml
 [go-sast-svg]: https://github.com/grokify/printkit/actions/workflows/go-sast-codeql.yaml/badge.svg?branch=main
 [go-sast-url]: https://github.com/grokify/printkit/actions/workflows/go-sast-codeql.yaml
 [coverage-svg]: https://img.shields.io/badge/coverage-94.8%25-brightgreen
 [coverage-url]: https://github.com/grokify/printkit
 [docs-godoc-svg]: https://pkg.go.dev/badge/github.com/grokify/printkit
 [docs-godoc-url]: https://pkg.go.dev/github.com/grokify/printkit
 [license-svg]: https://img.shields.io/badge/license-MIT-blue.svg
 [license-url]: https://github.com/grokify/printkit/blob/main/LICENSE

printkit lays out printed pages for whichever printer they go to, and writes
them as a PDF. It uses only the Go standard library.

A layout asks a `Page` where things may go instead of knowing the printer, so
the same layout prints:

- on a home or office printer, which leaves a white border;
- borderless on a photo printer, which enlarges the page slightly and loses a
  little of each edge;
- through a print service that prints oversize and trims to size, which wants
  a bleed and a PDF with trim and bleed boxes.

## Installation

```bash
go get github.com/grokify/printkit
```

## Concepts

| Term | Meaning |
|------|---------|
| Profile | What a printer or print service can do: bleed, safe margin, unprintable margin, borderless overscan and resolution |
| Trim | The finished page size, where the paper is cut |
| Bleed | How far the background runs past the trim line, so that cutting leaves no white edge |
| Canvas | The image to draw and the PDF page: the trim size plus the bleed |
| Background box | Where a full-page background goes: the whole canvas when the printer prints to the edge, otherwise the printable part of the paper |
| Safe box | Where text, and anything else that must not be cut or lost, belongs |

Built-in profiles:

| Profile | For | Bleed | Background | Safe margin |
|---------|-----|-------|------------|-------------|
| `home-laser` | Home or office printer with a border | none | inside a 0.25 in border | 0.25 in |
| `home-photo` | Photo printer printing borderless | none | to the edge | 0.3 in |
| `trimmed` | Print service that trims to size | 0.125 in | to the bleed edge | 0.25 in |

A service with its own file requirements gets a `Profile` of its own.

## Usage

```go
pg, err := printkit.NewPage(printkit.Trimmed, printkit.Letter)
if err != nil {
	return err
}
r := pg.Raster() // pixel geometry at the profile's resolution (300 dpi)

img := image.NewNRGBA(r.Canvas)
draw.Draw(img, r.Canvas, image.White, image.Point{}, draw.Src)
draw.Draw(img, r.Background, image.NewUniform(navy), image.Point{}, draw.Src)
// Draw text and pictures inside r.Safe.

doc := pdf.New(pg, pdf.Info{Title: "Poster"})
if err := doc.AddImage(img, 92); err != nil {
	return err
}
_, err = doc.WriteTo(f)
```

`printkit.DrawGuides(img, r, 4)` outlines the background, trim line and safe
area on a copy of a page, for proofing.

## Printing at home

Print the PDF at **actual size** (100%), not "fit to page". For the
`home-photo` profile, turn on the printer's borderless printing.

## Scope

Pages are raster images at print resolution; printkit does not draw text or
manage colour. RGB pages suit home printers and most print services. See
[docs/specs](docs/specs) for requirements and the roadmap.

## License

MIT
