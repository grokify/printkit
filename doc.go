// Package printkit describes printed pages: paper sizes, what a printer or
// print service can do (a Profile), and where a page's background, trim line
// and safe area fall (a Page). Layout code asks a Page where things may go
// instead of knowing which printer it is for, so one layout prints on a home
// laser printer with a white border, borderless on a photo printer, or with
// bleed for a service that trims to size.
//
// Lengths are in PostScript points (1/72 inch), the PDF's own unit. A Page's
// Raster gives the same geometry in pixels for drawing the page as an image,
// and the pdf subpackage writes such images as a PDF with the page's trim and
// bleed boxes.
//
// The package uses only the Go standard library.
package printkit
