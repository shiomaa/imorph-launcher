package main

// All measurements are logical client pixels at the existing system DPI.
const minClientWidth = 600
const baseClientHeight = 510
const defaultClientWidth = 850
const maxContentWidth = 900 // preferred content width at 96 DPI

type uiRect struct{ X, Y, W, H int }
type uiLayout struct{ width, x, y, scale int }

func panelExtra(settings, details, link bool) int {
	if settings {
		return 0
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
	return l.place(uiRect{x, 460, width, 34})
}

type shellLayout struct {
	content uiLayout
	sidebar bool
	home, settings uiRect
}

func makeShellLayout(w, h, extra, dpi int) shellLayout {
	dpi = max(96, dpi)
	if w >= 820*dpi/96 {
		nav := 154*dpi/96
		l := makeLayoutForDPI(w-nav, h, extra, dpi)
		l.x += nav
		return shellLayout{l, true,
			uiRect{l.x-nav, l.y+58*l.scale/100, nav-12*dpi/96, 38*l.scale/100},
			uiRect{l.x-nav, l.y+104*l.scale/100, nav-12*dpi/96, 38*l.scale/100}}
	}
	l := makeLayoutForDPI(w,h,extra,dpi)
	return shellLayout{l,false,l.place(uiRect{340,10,136,34}),l.place(uiRect{488,10,136,34})}
}
