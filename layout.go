package main

// All measurements are logical client pixels at the existing system DPI.
const minClientWidth = 600
const baseClientHeight = 322
const maxContentWidth = 900 // preferred content width at 96 DPI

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
	return makeLayoutForDPI(w, h, extra, 96)
}

func makeLayoutForDPI(w, h, extra, dpi int) uiLayout {
	w = max(w, minClientWidth)
	h = max(h, baseClientHeight+extra)
	// Window resizing changes available space, not the preferred font size.
	// Use monitor DPI as the zoom ceiling, shrinking only if a panel must fit.
	preferred := max(1, dpi*100/96)
	scale := min(preferred, min(w*100/644, h*100/(baseClientHeight+extra)))
	// Grow the content column moderately; avoid full-monitor-width controls.
	cw := min(w, maxContentWidth*scale/100)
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
