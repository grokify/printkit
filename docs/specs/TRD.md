# printkit: Technical Requirements

## Packages

| Package | Contents |
|---------|----------|
| `printkit` | `Length`, `Size` and paper sizes; `Profile` and the built-in profiles; `Page`, `Box` and `Raster` geometry; `DrawGuides` |
| `printkit/pdf` | `Document`: raster pages written as a PDF |

Both import only the standard library. `printkit/pdf` imports `printkit` for
page geometry; `printkit` imports nothing of its own.

## Units

`Length` is in PostScript points (1/72 inch), the PDF's unit, so boxes convert
to PDF exactly. Constructors `In` and `Millimeters` and methods `Inches`,
`Millimeters` and `Pixels(dpi)` convert.

## Geometry

`NewPage(profile, trim)` returns a `Page`:

- `Canvas` = trim + 2 × bleed. It is the image to draw and the PDF page size.
- `BleedBox` = the canvas; `TrimBox` = the canvas inset by the bleed.
- `Background` = the bleed box when the profile prints to the edge
  (`Unprintable` = 0), else the trim box inset by the unprintable margin.
- `SafeBox` = the trim box inset by the largest of the safe margin, the
  unprintable margin, and half the overscan of the longer side.

Boxes have a top-left origin with y down, as images do. `Raster()` converts to
pixels at the profile's DPI: canvas exactly, trim and background rounded
outwards, safe area rounded inwards, so content inside it is inside the box.

A profile is invalid when it has bleed and an unprintable margin (bleed needs
edge-to-edge printing), negative lengths, overscan outside 0–0.1, or DPI
outside 72–1200. `NewPage` rejects an invalid profile, an empty size, or a
safe area with no room.

## PDF

- PDF 1.4: catalog, page tree, info dictionary, and per page a page object,
  content stream and image XObject.
- Each page's image fills the canvas. `MediaBox` and `BleedBox` are the
  canvas; `TrimBox` is the trim box in PDF coordinates (bottom-left origin).
- Images are JPEG (`/DCTDecode`): `AddImage` encodes, `AddJPEG` takes
  encoded data. RGB (YCbCr) and grayscale are supported; CMYK is refused.
- An image whose shape differs from the canvas by more than 1% is refused
  rather than stretched.
- Info strings are PDF literal strings when printable ASCII, else UTF-16BE
  with a byte order mark. Empty Info fields are left out; Producer defaults
  to "printkit" and is replaced by the caller's when given.
- Output is deterministic: no creation dates or IDs.
- Writing counts bytes for the cross-reference table and returns the first
  write error.

## Quality

- Unit tests for geometry of every built-in profile, pixel rounding, profile
  validation, guides, and the PDF's boxes, metadata and cross-reference
  offsets.
- `golangci-lint run` with the organisation's configuration reports no
  issues.
