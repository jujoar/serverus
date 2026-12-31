package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
)

// socialText is the lettering, drawn by textmask.ps1.
//
//go:embed social-text.png
var socialText []byte

const (
	socialW, socialH = 1280, 640 // GitHub's social preview size
	accentColor      = 0x2dd4bf
	taglineColor     = 0x9aa4b2
	taglineTop       = 480 // the mask below this line is the tagline
)

// glow adds a soft teal light centred on (cx, cy).
func glow(img *image.NRGBA, cx, cy, radius, strength float64) {
	a := rgb(accentColor)
	for y := range socialH {
		for x := range socialW {
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / radius
			if d >= 1 {
				continue
			}
			t := strength * (1 - d) * (1 - d)
			c := img.NRGBAAt(x, y)
			f := func(p, q uint8) uint8 { return uint8(math.Round(float64(p) + (float64(q)-float64(p))*t)) }
			img.SetNRGBA(x, y, color.NRGBA{f(c.R, a.R), f(c.G, a.G), f(c.B, a.B), 255})
		}
	}
}

// socialPreview draws the banner GitHub shows when the repository is shared.
func socialPreview() (*image.NRGBA, error) {
	text, err := png.Decode(bytes.NewReader(socialText))
	if err != nil {
		return nil, fmt.Errorf("social-text.png: %w", err)
	}
	if text.Bounds() != image.Rect(0, 0, socialW, socialH) {
		return nil, fmt.Errorf("social-text.png is %v, want %dx%d", text.Bounds(), socialW, socialH)
	}
	mask := image.NewAlpha(text.Bounds())
	for y := range socialH {
		for x := range socialW {
			r, _, _, _ := text.At(x, y).RGBA()
			mask.SetAlpha(x, y, color.Alpha{uint8(r >> 8)})
		}
	}

	img := gradient(socialW, socialH)
	glow(img, socialW/2, 190, 520, 0.16)
	const tile = 216
	stamp(img, (socialW-tile)/2, 78, tile)
	for _, part := range []struct {
		area  image.Rectangle
		color uint32
	}{
		{image.Rect(0, 0, socialW, taglineTop), 0xffffff},
		{image.Rect(0, taglineTop, socialW, socialH), taglineColor},
	} {
		draw.DrawMask(img, part.area, image.NewUniform(rgb(part.color)), image.Point{}, mask, part.area.Min, draw.Over)
	}
	bar := image.Rect(socialW/2-56, 466, socialW/2+56, 472)
	draw.Draw(img, bar, image.NewUniform(rgb(accentColor)), image.Point{}, draw.Src)
	return img, nil
}
