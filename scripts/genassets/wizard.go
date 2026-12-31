package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
)

// The sizes Inno Setup picks from, for 100% to 200% display scaling.
var (
	wizardSmall = []image.Point{{55, 58}, {69, 73}, {83, 87}, {110, 116}}
	wizardLarge = []image.Point{{164, 314}, {246, 459}, {328, 604}}
)

// bmp encodes an opaque image as a 24-bit Windows bitmap.
func bmp(img *image.NRGBA) []byte {
	const header = 14 + 40
	w, h := img.Rect.Dx(), img.Rect.Dy()
	row := (3*w + 3) &^ 3
	b := append(make([]byte, 0, header+row*h), 'B', 'M')
	b = le.AppendUint32(b, uint32(header+row*h))
	b = le.AppendUint32(b, 0)
	b = le.AppendUint32(b, header)
	b = le.AppendUint32(b, 40)
	b = le.AppendUint32(b, uint32(w))
	b = le.AppendUint32(b, uint32(h)) // positive: rows run bottom up
	b = le.AppendUint16(b, 1)
	b = le.AppendUint16(b, 24)
	b = le.AppendUint32(b, 0) // uncompressed
	b = le.AppendUint32(b, uint32(row*h))
	b = append(b, make([]byte, 16)...)
	for y := h - 1; y >= 0; y-- {
		for x := range w {
			c := img.NRGBAAt(x, y)
			b = append(b, c.B, c.G, c.R)
		}
		b = append(b, make([]byte, row-3*w)...)
	}
	return b
}

// gradient fills a w x h image with the tile's background.
func gradient(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		c := mix(bgTop, bgBottom, float64(y)/float64(h))
		draw.Draw(img, image.Rect(0, y, w, y+1), image.NewUniform(c), image.Point{}, draw.Src)
	}
	return img
}

// stamp draws the icon tile at side x side pixels with its corner at (x, y).
func stamp(dst *image.NRGBA, x, y, side int) {
	draw.Draw(dst, image.Rect(x, y, x+side, y+side), render(side, large, rounded), image.Point{}, draw.Over)
}

// wizardImages are the installer's header icons and side banners, by file name.
func wizardImages() map[string][]byte {
	files := map[string][]byte{}
	for _, s := range wizardSmall {
		img := image.NewNRGBA(image.Rect(0, 0, s.X, s.Y))
		draw.Draw(img, img.Rect, image.NewUniform(color.White), image.Point{}, draw.Src)
		stamp(img, 0, (s.Y-s.X)/2, s.X) // the header behind it is white
		files[fmt.Sprintf("scripts/wizard/small-%03d.bmp", s.X)] = bmp(img)
	}
	for _, s := range wizardLarge {
		img := gradient(s.X, s.Y)
		side := s.X * 5 / 8
		stamp(img, (s.X-side)/2, (s.Y-side)/2, side)
		files[fmt.Sprintf("scripts/wizard/large-%03d.bmp", s.X)] = bmp(img)
	}
	return files
}
