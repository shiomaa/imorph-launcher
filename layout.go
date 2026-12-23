package main

// All measurements are logical client pixels at the existing system DPI.
const minClientWidth = 600
const baseClientHeight = 322
const maxUIScale = 250 // percent; scales text, icons and controls together

type uiRect struct{ X, Y, W, H int }
type uiLayout struct{ width, x, y, scale int }

func panelExtra(settings, details, link bool) int {
	if settings {
		return 200
	}
	if details {
		return 245
	}
	if link {
		return 220
	}
	return 0
}
func makeLayout(w, h, extra int) uiLayout {
	w = max(w, minClientWidth)
	h = max(h, baseClientHeight+extra)
	// Uniform zoom is constrained by both dimensions and the visible panel.
	scale := min(maxUIScale, min(w*100/644, h*100/(baseClientHeight+extra)))
	// Allow moderate extra width even when the height limits zoom.
	cw := min(w, 644*scale*118/10000)
	return uiLayout{cw, (w - cw) / 2, (h - (baseClientHeight+extra)*scale/100) / 2, scale}
}
func (l uiLayout) place(r uiRect) uiRect {
	x1 := r.X * l.width / 644
	x2 := (r.X + r.W) * l.width / 644
	y1 := r.Y * l.scale / 100
	y2 := (r.Y + r.H) * l.scale / 100
	return uiRect{l.x + x1, l.y + y1, x2 - x1, y2 - y1}
}

func (l uiLayout) secondary(i, n int) uiRect {
	if n < 1 || i < 0 || i >= n {
		return uiRect{}
	}
	width := 180
	if n == 2 {
		width = 284
	}
	if n == 3 {
		width = 196
	}
	x := (644-n*(width+8)+8)/2 + i*(width+8)
	return l.place(uiRect{x, 236, width, 34})
}
