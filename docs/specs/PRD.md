# printkit: Product Requirements

## Problem

Programs that make printable pages (calendars, posters, cards, reports drawn
as images) each have to decide where a page's background may go, where text
is safe, and how to hand the result to a printer. The answer depends on the
printer, not the layout:

- A home or office printer cannot print the paper's edge, so a background
  that runs to the edge is cut off unevenly.
- A photo printer printing borderless enlarges the page slightly so that ink
  runs off the edge, losing a little of every side.
- A print service that trims to size wants the background to run past the
  trim line (bleed), content kept inside a safe area, and a PDF whose trim
  and bleed boxes say where to cut.

When each layout hard-codes one printer's margins, the same layout cannot be
printed another way, and print rules leak into layout code.

## Users

Go developers whose programs draw pages as images and print them, at home or
through a print service.

## Goals

1. Describe a printer or print service once, as a profile, separately from any
   layout.
2. Give layout code a page's geometry for a profile: the canvas to draw, the
   trim line, where a background may run, and the safe area, in points and in
   pixels.
3. Write drawn pages to a PDF that home printers print at actual size and that
   print services accept, with trim and bleed boxes.
4. Use only the Go standard library, so the module is safe to depend on
   anywhere.

## Non-goals

- Drawing layouts, text or fonts. Callers draw; printkit says where.
- Colour management and CMYK conversion. RGB is accepted by home printers and
  most print services; CMYK, if ever needed, is a separate optional module.
- Vector PDF content (embedded fonts, paths). Pages are raster images at print
  resolution.
- Talking to printers or print services' ordering APIs.

## Requirements

| ID | Requirement |
|----|-------------|
| R1 | Paper sizes by name (Letter, Legal, Tabloid, A3, A4, A5), portrait and landscape |
| R2 | Profiles with bleed, safe margin, unprintable margin, borderless overscan and resolution, validated |
| R3 | Built-in profiles for a home printer with a border, a borderless photo printer, and a service that trims |
| R4 | Page geometry for a profile and trim size, in points and in pixels |
| R5 | Proofing guides drawn over a page image |
| R6 | A PDF of raster pages with MediaBox, BleedBox and TrimBox, and Unicode metadata |
| R7 | No dependencies outside the Go standard library |

## Success measures

- A layout prints correctly with each built-in profile without changes to its
  own code.
- PDFs open without errors in common readers and validators, and print at
  actual size.
