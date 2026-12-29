package main

import (
	"strconv"
	"strings"
)

// glyphS is the "S" of the SERVERUS wordmark in web/src/components/Brand.tsx:
// Segoe UI Variable Text Bold (its heaviest weight, which font-extrabold
// renders), in 2048 units per em with y pointing down. Extracted once with the
// Windows GDI GetGlyphOutlineW API so that builds do not depend on the font.
const glyphS = "M47 -95L181 -346C253 -303.33 315.5 -274.5 368.5 -259.5C421.5 -244.5 477.33 -237 536 -237C613.33 -237 670.33 -251.83 707 -281.5C743.67 -311.17 762 -351.67 762 -403C762 -452.33 747.33 -490.17 718 -516.5C688.67 -542.83 634.67 -565 556 -583C396 -619.67 279.67 -671.67 207 -739C134.33 -806.33 98 -900.33 98 -1021C98 -1142.33 145 -1245.5 239 -1330.5C333 -1415.5 464.67 -1458 634 -1458C704.67 -1458 774 -1450 842 -1434C910 -1418 974.67 -1394.67 1036 -1364L915 -1109C859.67 -1140.33 807.67 -1162.67 759 -1176C710.33 -1189.33 665 -1196 623 -1196C558.33 -1196 508 -1183.33 472 -1158C436 -1132.67 418 -1096.33 418 -1049C418 -1005.67 434.5 -972.33 467.5 -949C500.5 -925.67 559.67 -904.33 645 -885C800.33 -849.67 912.67 -797 982 -727C1051.33 -657 1086 -558.33 1086 -431C1086 -295 1038.17 -185 942.5 -101C846.83 -17 708 25 526 25C446.67 25 363.67 14.5 277 -6.5C190.33 -27.5 113.67 -57 47 -95Z"

// flatten turns a closed path of absolute M, L, C and Z commands into a polygon.
func flatten(d string) [][2]float64 {
	const steps = 16
	for _, c := range []string{"M", "L", "C", "Z"} {
		d = strings.ReplaceAll(d, c, " "+c+" ")
	}
	f := strings.Fields(d)
	var pts [][2]float64
	i := 0
	next := func() [2]float64 {
		x, _ := strconv.ParseFloat(f[i], 64)
		y, _ := strconv.ParseFloat(f[i+1], 64)
		i += 2
		return [2]float64{x, y}
	}
	for i < len(f) {
		cmd := f[i]
		i++
		switch cmd {
		case "M", "L":
			pts = append(pts, next())
		case "C":
			a, b, c, e := pts[len(pts)-1], next(), next(), next()
			for n := 1; n <= steps; n++ {
				t := float64(n) / steps
				u := 1 - t
				var p [2]float64
				for k := range p {
					p[k] = u*u*u*a[k] + 3*u*u*t*b[k] + 3*u*t*t*c[k] + t*t*t*e[k]
				}
				pts = append(pts, p)
			}
		}
	}
	return pts
}

// bounds returns the corners of the box around a polygon.
func bounds(pts [][2]float64) (lo, hi [2]float64) {
	lo, hi = pts[0], pts[0]
	for _, p := range pts {
		for k := range p {
			lo[k], hi[k] = min(lo[k], p[k]), max(hi[k], p[k])
		}
	}
	return lo, hi
}

// inside reports whether a point is within the polygon (even-odd rule).
func inside(px, py float64, pts [][2]float64) bool {
	in := false
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		if (a[1] > py) != (b[1] > py) && px < a[0]+(py-a[1])/(b[1]-a[1])*(b[0]-a[0]) {
			in = !in
		}
	}
	return in
}
