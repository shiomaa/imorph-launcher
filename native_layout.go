//go:build windows

package main

import (
	"runtime"
	"time"
	"strings"
	"syscall"
	"unsafe"
)

const windowStyle = 0x00CA0000 // caption, system menu, minimize; no thick frame or maximize
var controlRects = map[uintptr]uiRect{}
var secondaryControls []uintptr
var layoutReady bool
var previousPanelExtra int
var uiScale int
var statusFont, headerLabel, linkHeading, buttonFont, primaryFont, expansionFont uintptr

func currentExtra() int {return 0}
func getClient(h uintptr) rect {
	var r rect
	user.NewProc("GetClientRect").Call(h, uintptr(unsafe.Pointer(&r)))
	return r
}
func initDPI() {
	p := user.NewProc("SetProcessDpiAwarenessContext")
	if p.Find() == nil {
		if ok, _, _ := p.Call(^uintptr(3)); ok != 0 {
			return
		}
	}
	p = user.NewProc("SetProcessDPIAware")
	if p.Find() == nil {
		p.Call()
	}
}
func windowDPI(h uintptr) int {
	if h != 0 {
		p := user.NewProc("GetDpiForWindow")
		if p.Find() == nil {
			if d, _, _ := p.Call(h); d != 0 {
				return int(d)
			}
		}
	}
	p := user.NewProc("GetDpiForSystem")
	if p.Find() == nil {
		if d, _, _ := p.Call(); d != 0 {
			return int(d)
		}
	}
	return 96
}
func outerSize(w, h int) (int, int) {
	r := rect{Right: int32(w), Bottom: int32(h)}
	p := user.NewProc("AdjustWindowRectExForDpi")
	if p.Find() != nil {
		user.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&r)), windowStyle, 0, 0)
	} else if ok, _, _ := p.Call(uintptr(unsafe.Pointer(&r)), windowStyle, 0, 0, uintptr(windowDPI(hwnd))); ok == 0 {
		user.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&r)), windowStyle, 0, 0)
	}
	return int(r.Right - r.Left), int(r.Bottom - r.Top)
}
var positionedControls=map[uintptr]uiRect{}
func positionControl(h uintptr, r uiRect) {
	if h == 0 {
		return
	}
	if previous,ok:=positionedControls[h];ok&&previous==r{return}
	if ok,_,_:=user.NewProc("SetWindowPos").Call(h,0,uintptr(r.X),uintptr(r.Y),uintptr(r.W),uintptr(r.H),0x4|0x8|0x10);ok!=0{positionedControls[h]=r}
}
func arrange() {
	if !layoutReady {
		return
	}
	r := getClient(hwnd)
	if r.Right <= 0 || r.Bottom <= 0 {
		return
	}
	shell := makeShellLayout(int(r.Right), int(r.Bottom), currentExtra(), windowDPI(hwnd))
	l := shell.content
	moving:=l;moving.y+=pageOffset(l)
	setScaledFonts(l.scale)
	for h, base := range controlRects {
		if h == siteBtn || h == discordBtn || h == foundBtn || h == pasteBtn || h == reinstallBtn || h == homeBtn || h == settingsBtn {
			continue
		}
		if updateRowExtra()>0 && (h==info || isLinkPanelControl(h)) {base.Y+=updateRowExtra()}
		target:=moving
		if h==headerLabel||h==profileBtn||h==editionSelectBtn||h==gameSelectCaption||h==editionSelectCaption{target=l}
		positionControl(h, target.place(base))
	}
	positionControl(homeBtn, shell.home)
	positionControl(settingsBtn, shell.settings)
	for i, h := range secondaryControls {
		positionControl(h, moving.secondary(i, len(secondaryControls)))
	}
	if linkEdit != 0 && !pageMotionActive {
		margin := uintptr(12 * l.scale / 100)
		send.Call(linkEdit, 0x00D3, 3, margin|(margin<<16))
		base := controlRects[linkEdit]
		base.Y+=updateRowExtra()
		r := l.place(base)
		region, _, _ := gdi.NewProc("CreateRoundRectRgn").Call(0, 0, uintptr(r.W+1), uintptr(r.H+1), uintptr(18*l.scale/100), uintptr(18*l.scale/100))
		if region != 0 {
			if ok, _, _ := user.NewProc("SetWindowRgn").Call(linkEdit, region, 1); ok == 0 {
				gdi.NewProc("DeleteObject").Call(region)
			}
		}
	}
	if !panelBatch{redrawPage(false)}
}

type minMaxInfo struct{ Reserved, MaxSize, MaxPosition, MinTrack, MaxTrack struct{ X, Y int32 } }
type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}

func monitorWorkArea(h uintptr)(rect,bool){
	monitor,_,_:=user.NewProc("MonitorFromWindow").Call(h,2)
	mi:=monitorInfo{Size:uint32(unsafe.Sizeof(monitorInfo{}))}
	ok,_,_:=user.NewProc("GetMonitorInfoW").Call(monitor,uintptr(unsafe.Pointer(&mi)))
	return mi.Work,ok!=0
}
func fitPanels(_ int){
	if !layoutReady{return}
	arrange()
}
func fixedSizeForWindow(h uintptr)(int,int){
	dpi:=windowDPI(h)
	if work,ok:=monitorWorkArea(h);ok{return fixedWindowSize(dpi,int(work.Right-work.Left),int(work.Bottom-work.Top))}
	return fixedWindowSize(dpi,0,0)
}
func placeFixedWindow(h uintptr,x,y int){
	w,hh:=fixedSizeForWindow(h)
	if work,ok:=monitorWorkArea(h);ok{
		x=max(int(work.Left),min(x,int(work.Right)-w))
		y=max(int(work.Top),min(y,int(work.Bottom)-hh))
	}
	user.NewProc("SetWindowPos").Call(h,0,uintptr(x),uintptr(y),uintptr(w),uintptr(hh),0x4|0x10)
}

// Replace all fonts together; release only fonts we own, after controls switch.
func setScaledFonts(scale int) {
	if scale == uiScale && uiFont != 0 {
		return
	}
	// Use regular Segoe UI and moderate semibold weights. Verify the selected face.
	makeFont := func(size, weight int) uintptr {
		createFace := func(name string) uintptr {
			face, _ := syscall.UTF16PtrFromString(name)
			f, _, _ := gdi.NewProc("CreateFontW").Call(uintptr(-max(1, (size*scale+50)/100)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 6, 0, uintptr(unsafe.Pointer(face)))
			runtime.KeepAlive(face)
			return f
		}
		f := createFace("Segoe UI Variable Text")
		if f != 0 {
			dc, _, _ := user.NewProc("GetDC").Call(hwnd)
			if dc != 0 {
				old, _, _ := gdi.NewProc("SelectObject").Call(dc, f)
				var name [128]uint16
				n, _, _ := gdi.NewProc("GetTextFaceW").Call(dc, 128, uintptr(unsafe.Pointer(&name[0])))
				gdi.NewProc("SelectObject").Call(dc, old)
				user.NewProc("ReleaseDC").Call(hwnd, dc)
				if n != 0 && strings.HasPrefix(strings.ToLower(syscall.UTF16ToString(name[:])), "segoe ui") {
					return f
				}
			}
			gdi.NewProc("DeleteObject").Call(f)
		}
		return createFace("Segoe UI")
	}
	u, a, b := makeFont(15, 400), makeFont(20, 600), makeFont(25, 600)
	c, d, e := makeFont(15, 500), makeFont(17, 600), makeFont(32, 600)
	if u == 0 || a == 0 || b == 0 || c == 0 || d == 0 || e==0 {
		for _, f := range []uintptr{u, a, b, c, d,e} {
			if f != 0 {
				gdi.NewProc("DeleteObject").Call(f)
			}
		}
		return
	}
	old := []uintptr{uiFont, headingFont, statusFont, buttonFont, primaryFont,expansionFont}
	uiFont, headingFont, statusFont, buttonFont, primaryFont, expansionFont,uiScale = u, a, b, c, d,e, scale
	for h := range controlRects {
		f := uiFont
		if h == headerLabel || h == linkHeading {
			f = headingFont
		}
		if h == statusLabel {
			f = statusFont
		}
		if h==behaviorSection||h==serviceSection||h==launcherUpdateHeading {f=primaryFont}
		send.Call(h, 0x30, f, 1)
	}
	for _, f := range old {
		if f != 0 {
			gdi.NewProc("DeleteObject").Call(f)
		}
	}
}

func isStatusCardControl(h uintptr) bool {
	return h != 0 && (h == statusLabel || h == foundLabel || h == gameCaption || h == morphCaption || h == gameStatusLabel || h == morphStatusLabel || h==siteCaption || h==siteStatusLabel)
}

func buttonBackdrop(h uintptr) uintptr {
	// Owner-drawn rounded corners must blend into the card, not the window.
	for _,c:=range settingsControls{if c==h{return rgb(34,34,48)}}
	for _,c:=range gamePickerControls{if c==h{return rgb(34,34,48)}}
	for _,c:=range editionPickerControls{if c==h{return rgb(34,34,48)}}
	if h==siteBtn||h==discordBtn||h==foundBtn||h==pasteBtn||h==reinstallBtn{return rgb(29,29,42)}
	if h == launchBtn || h == alternateBtn || h == detailsBtn || h==guideBtn || h==linkConfirmBtn||h==linkCancelBtn {
		return rgb(34,34,48)
	}
	if h == homeBtn || h == settingsBtn {
		r := getClient(hwnd)
		if makeShellLayout(int(r.Right),int(r.Bottom),currentExtra(),windowDPI(hwnd)).sidebar {
			return rgb(29,29,42)
		}
	}
	return rgb(24,24,36)
}

func fillSurface(dc uintptr, r uiRect, b uintptr, radius int) {
	if r.W <= 0 || r.H <= 0 || b == 0 { return }
	if radius <= 0 {
		rc := rect{int32(r.X),int32(r.Y),int32(r.X+r.W),int32(r.Y+r.H)}
		user.NewProc("FillRect").Call(dc,uintptr(unsafe.Pointer(&rc)),b)
		return
	}
	selectObject := gdi.NewProc("SelectObject")
	oldBrush,_,_ := selectObject.Call(dc,b)
	nullPen,_,_ := gdi.NewProc("GetStockObject").Call(8)
	oldPen,_,_ := selectObject.Call(dc,nullPen)
	gdi.NewProc("RoundRect").Call(dc,uintptr(r.X),uintptr(r.Y),uintptr(r.X+r.W),uintptr(r.Y+r.H),uintptr(radius),uintptr(radius))
	selectObject.Call(dc,oldPen)
	selectObject.Call(dc,oldBrush)
}

func paintLauncherSurface(dc uintptr) {
	r := getClient(hwnd)
	fillSurface(dc,uiRect{0,0,int(r.Right),int(r.Bottom)},backgroundBrush,0)
	if !layoutReady { return }
	paintExpansionBackground(dc,int(r.Right),int(r.Bottom))
	s := makeShellLayout(int(r.Right),int(r.Bottom),currentExtra(),windowDPI(hwnd))
	l := s.content
	if s.sidebar {
		nav := uiRect{s.home.X-6,l.y,s.home.W+12,(baseClientHeight+currentExtra())*l.scale/100}
		// Art remains below the navigation; use an opaque panel only in minimal mode.
		if prefs.DisableArtwork || artworkFrames[activeProfile.ID]==nil{fillSurface(dc,nav,navBrush,12*l.scale/100)}
		drawSurfaceText(dc,"iMorph",uiRect{nav.X+14,nav.Y+12,nav.W-24,32*l.scale/100},headingFont,rgb(231,231,242),0x8824)
		drawSurfaceText(dc,"Beta "+launcherVersion,uiRect{nav.X+14,nav.Y+nav.H-34*l.scale/100,nav.W-24,22*l.scale/100},uiFont,rgb(156,152,174),0x8824)
	}
	if !settingsOpen&&!linkOpen{
		drawSurfaceText(dc,"WORLD OF WARCRAFT",l.place(uiRect{20,48,604,23}),uiFont,rgb(223,198,150),0x8824)
		drawSurfaceText(dc,expansionTitle(activeProfile.ID),l.place(uiRect{20,74,604,46}),expansionFont,rgb(245,245,251),0x8824)
	}
	l.y+=pageOffset(l)
	if settingsOpen {for _,section:=range settingsSections{fillSurface(dc,l.place(section.Card),cardBrush,18*l.scale/100)}}
	if gamePickerOpen{
		height:=294
		if editionPickerOpen{height=282}
		fillSurface(dc,l.place(uiRect{20,196,604,height}),cardBrush,18*l.scale/100)
	} else if linkOpen {
		fillSurface(dc,l.place(uiRect{20,49,604,298}),cardBrush,18*l.scale/100)
	} else if !settingsOpen {
		fillSurface(dc,l.place(uiRect{20,198,604,322}),cardBrush,24*l.scale/100)
		if alternativesOpen&&len(secondaryControls)>0{
			accent:=brush(rgb(74,52,108))
			fillSurface(dc,l.place(uiRect{42,469,256,7}),accent,0)
			fillSurface(dc,l.place(uiRect{32,473,580,44}),accent,12*l.scale/100)
			fillSurface(dc,l.place(uiRect{34,475,576,40}),navBrush,10*l.scale/100)
			gdi.NewProc("DeleteObject").Call(accent)
		}
		line := l.place(uiRect{42,296,560,1})
		dividerBrush := brush(rgb(57,55,73))
		fillSurface(dc,line,dividerBrush,0)
		gdi.NewProc("DeleteObject").Call(dividerBrush)
		
	}
}

func isLinkPanelControl(h uintptr) bool {
	for _,c:=range linkControls {if h==c {return true}}
	return false
}
func updateRowExtra() int {
	return 0
}


var pageMotionActive bool
var pageMotionStart time.Time
var previousPage string
var pageFrame int
var panelBatch, panelRedrawDisabled bool
const pageMotionDuration = 180
func redrawPage(immediate bool){
	flags:=uintptr(0x85)
	if immediate{flags|=0x100}
	user.NewProc("RedrawWindow").Call(hwnd,0,0,flags)
}
func beginPanelBatch(){
	panelBatch=true
	if layoutReady{
		visible,_,_:=user.NewProc("IsWindowVisible").Call(hwnd)
		if visible!=0{send.Call(hwnd,0x000B,0,0);panelRedrawDisabled=true}
	}
}
func endPanelBatch(){
	panelBatch=false
	if panelRedrawDisabled{send.Call(hwnd,0x000B,1,0);panelRedrawDisabled=false}
	if layoutReady{redrawPage(true)}
}
func currentPageKey()string{
	if settingsOpen{return "settings"}
	if gamePickerOpen{if editionPickerOpen{return "variant"};return "game"}
	if linkOpen{return "link"}
	if detailsOpen{return "details"}
	return "home"
}
func beginPageTransition(){
	key:=currentPageKey()
	old:=previousPage
	previousPage=key
	if old==key||old==""||!layoutReady{return}
	if (old=="home"||old=="game"||old=="variant")&&(key=="home"||key=="game"||key=="variant"){stopPageTransition();return}
	if !progressMotionAllowed(){stopPageTransition();return}
	if minimized,_,_:=user.NewProc("IsIconic").Call(hwnd);minimized!=0{stopPageTransition();return}
	pageMotionStart=time.Now()
	pageFrame=8
	pageMotionActive=true
	if t,_,_:=user.NewProc("SetTimer").Call(hwnd,45,16,0);t==0{stopPageTransition()}
}
func stopPageTransition(){
	pageMotionActive=false
	pageFrame=0
	user.NewProc("KillTimer").Call(hwnd,45)
}
func pageOffset(l uiLayout)int{return -pageFrame*l.scale/100}
func tickPageTransition(){
	if !pageMotionActive{return}
	now:=int(time.Since(pageMotionStart)/time.Millisecond)
	next:=pageSlideOffset(8,now,pageMotionDuration)
	if minimized,_,_:=user.NewProc("IsIconic").Call(hwnd);minimized!=0{stopPageTransition();arrange();return}
	if next==pageFrame&&now<pageMotionDuration{return}
	pageFrame=next
	if now>=pageMotionDuration{stopPageTransition()}
	arrange()
}
