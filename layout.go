package main

// All measurements are logical client pixels at the existing system DPI.
const minClientWidth = 600
const baseClientHeight = 530
const defaultClientWidth = 900
const fixedOuterWidth, fixedOuterHeight = 900,560

func fixedWindowSize(dpi,workW,workH int)(int,int){
	w,h:=fixedOuterWidth*dpi/96,fixedOuterHeight*dpi/96
	if workW>0&&w>workW{h=max(1,h*workW/w);w=workW}
	if workH>0&&h>workH{w=max(1,w*workH/h);h=workH}
	return w,h
}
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
	w = max(w, 1)
	h = max(h, 1)
	// Window resizing changes available space, not the preferred font size.
	// Use monitor DPI as the zoom ceiling, shrinking only if a panel must fit.
	preferred := max(1, dpi*100/96)
	scale := max(1,min(preferred, min(w*100/644, h*100/(baseClientHeight+extra))))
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
	width:=(564-(n-1)*8)/n
	x:=40+i*(width+8)
	return l.place(uiRect{x,478,width,34})
}

type shellLayout struct {
	content uiLayout
	sidebar bool
	home, settings uiRect
}

func makeShellLayout(w, h, extra, dpi int) shellLayout {
	dpi = max(96, dpi)
	if w >= 820*dpi/96 {
		// Grow gently in large windows, bounded at 150% of monitor DPI.
		// The sidebar stays alongside the content instead of floating as a tiny island.
		factor:=100+min(50,max(0,(w*96/dpi-1000)/20))
		effective:=min(dpi*factor/100,h*96/(baseClientHeight+extra))
		effective=max(1,effective)
		nav:=154*effective/96
		l:=makeLayoutForDPI(w-nav,h,extra,effective)
		l.x+=nav
		l.x=max(l.x,nav+8*effective/96)
		l.width=min(l.width,max(1,w-l.x-8*effective/96))
		if w*96/dpi>=1200 {l.y=max(0,min(l.y,32*dpi/96))}
		return shellLayout{l, true,
			uiRect{l.x-nav, l.y+58*l.scale/100, nav-12*effective/96, 38*l.scale/100},
			uiRect{l.x-nav, l.y+104*l.scale/100, nav-12*effective/96, 38*l.scale/100}}
	}
	l := makeLayoutForDPI(w,h,extra,dpi)
	return shellLayout{l,false,l.place(uiRect{340,10,136,34}),l.place(uiRect{488,10,136,34})}
}

type settingsSection struct {
	Card, Heading uiRect
	Rows []uiRect
}
var settingsSections = []settingsSection{
	{uiRect{20,49,604,140},uiRect{34,61,576,23},[]uiRect{{34,88,576,40},{34,136,282,40},{328,136,282,40}}},
	{uiRect{20,201,604,144},uiRect{34,213,576,23},[]uiRect{{34,239,282,40},{328,239,282,40},{34,287,282,40},{328,287,282,40}}},
	{uiRect{20,357,604,143},uiRect{34,369,576,23},[]uiRect{{34,397,576,30},{34,435,576,48}}},
}

func pageSlideOffset(distance,elapsed,duration int)int{
	if distance<=0||duration<=0||elapsed>=duration{return 0}
	if elapsed<=0{return distance}
	remaining:=float64(duration-elapsed)/float64(duration)
	return int(float64(distance)*remaining*remaining*remaining+0.5)
}
