package main

import "math"

// Paint at the actual device pixel resolution, blending edges with the known
// opaque background. Each pixel is a Windows BGRX DIB pixel.
func mixPixel(bg, fg uint32, a float64) uint32 {
	if a <= 0 {
		return bg
	}
	if a >= 1 {
		return fg
	}
	var out uint32
	for i := uint(0); i < 24; i += 8 {
		b, f := float64((bg>>i)&255), float64((fg>>i)&255)
		out |= uint32(math.Round(b+(f-b)*a)) << i
	}
	return out
}
func dibColor(c uintptr) uint32 { return uint32((c&255)<<16 | c&0xff00 | (c>>16)&255) }
func roundedPixels(w, h int, radius float64, bg, fill, edge uint32, focus bool) []uint32 {
	return roundedProgressPixels(w, h, radius, bg, fill, fill, edge, focus, 0)
}

// The progress colour is clipped by the same antialiased outer shape.
func roundedProgressPixels(w, h int, radius float64, bg, fill, progress, edge uint32, focus bool, percent int) []uint32 {
	if w < 1 || h < 1 {
		return nil
	}
	boundary := w * max(0, min(100, percent)) / 100
	r := math.Min(radius, float64(min(w, h))/2)
	pixels := make([]uint32, w*h)
	cx, cy := float64(w)/2, float64(h)/2
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := math.Abs(float64(x)+.5-cx) - (cx - r)
			dy := math.Abs(float64(y)+.5-cy) - (cy - r)
			d := math.Max(dx, dy) - r
			if dx > 0 && dy > 0 {
				d = math.Hypot(dx, dy) - r
			}
			surface := fill
			if x < boundary {
				surface = progress
			}
			c := mixPixel(bg, surface, .5-d)
			if focus {
				c = mixPixel(c, edge, math.Max(0, math.Min(.5-d, d+2.5)))
			}
			pixels[y*w+x] = c
		}
	}
	return pixels
}

type vec2 struct{ x, y float64 }
type iconStroke struct {
	pts    []vec2
	circle bool
}

func segmentDist(x, y float64, a, b vec2) float64 {
	dx, dy := b.x-a.x, b.y-a.y
	t := 0.0
	if n := dx*dx + dy*dy; n > 0 {
		t = math.Max(0, math.Min(1, ((x-a.x)*dx+(y-a.y)*dy)/n))
	}
	return math.Hypot(x-a.x-t*dx, y-a.y-t*dy)
}
func iconPixels(size int, strokes []iconStroke, bg, fg uint32) []uint32 {
	if size < 1 {
		return nil
	}
	pixels := make([]uint32, size*size)
	scale := float64(size) / 24
	// 1.9 logical px strokes, with rounded ends and antialiased edges.
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			px, py := (float64(x)+.5)/scale, (float64(y)+.5)/scale
			d := 100.0
			for _, s := range strokes {
				if s.circle {
					a, b := s.pts[0], s.pts[1]
					cx, cy := (a.x+b.x)/2, (a.y+b.y)/2
					r := (b.x - a.x) / 2
					d = math.Min(d, math.Abs(math.Hypot(px-cx, py-cy)-r))
				} else {
					for i := 1; i < len(s.pts); i++ {
						d = math.Min(d, segmentDist(px, py, s.pts[i-1], s.pts[i]))
					}
				}
			}
			pixels[y*size+x] = mixPixel(bg, fg, .5+(.95-d)*scale)
		}
	}
	return pixels
}

func smoothProgress(from,to,elapsed,duration int)int{
	if duration<=0||elapsed>=duration{return to}
	if elapsed<=0||from>=to{return from}
	t:=float64(elapsed)/float64(duration)
	t=1-(1-t)*(1-t)*(1-t)
	return min(to,from+int(math.Round(float64(to-from)*t)))
}
