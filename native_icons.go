//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

// Native vector icons: independent of installed emoji/icon fonts and DPI.
func buttonIcon(h uintptr) string {
	if h == launchBtn {
		if downloading {
			return "" // avoid a flat icon background crossing the progress fill
		}
		switch currentAction {
		case "launch":
			return "play"
		case "download", "site":
			return "download"
		case "refresh":
			return "refresh"
		case "register":
			return "check"
		case "found", "install", "addon":
			return "archive"
		case "wow":
			return "folder"
		case "details":
			return "info"
		}
	}
	id, _, _ := user.NewProc("GetDlgCtrlID").Call(h)
	switch id {
	case 1:
		return "refresh"
	case 2:
		return "check"
	case 3, 8, 10, 13, 17:
		return "link"
	case 4, 9:
		return "archive"
	case 6:
		return "folder"
	case 7:
		return "chevron"
	case 24:
		return "download"
	case 11:
		return "settings"
	case 25:
		return "download"
	case 26:
		return "chevron"
	case 27:
		return "home"
	case 12:
		return "window"
	case 14:
		return "info"
	case 15:
		return "refresh"
	case 16:
		return "file"
	case 18:
		return "download"
	case 20:
		return "close"
	}
	return ""
}

type bitmapHeader struct {
	Size                        uint32
	Width, Height               int32
	Planes, Bits                uint16
	Compression, ImageSize      uint32
	Xppm, Yppm                  int32
	ColorsUsed, ColorsImportant uint32
}

func blitPixels(dc uintptr, x, y, w, h int32, pixels []uint32) {
	if w <= 0 || h <= 0 || len(pixels) == 0 {
		return
	}
	bi := bitmapHeader{Size: 40, Width: w, Height: -h, Planes: 1, Bits: 32}
	gdi.NewProc("StretchDIBits").Call(dc, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, uintptr(w), uintptr(h), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&bi)), 0, 0x00CC0020)
	runtime.KeepAlive(pixels)
	runtime.KeepAlive(bi)
}
func drawNativeIcon(dc uintptr, kind string, x, y, size int32, color, bg uintptr) {
	if kind == "" || size < 8 {
		return
	}
	var strokes []iconStroke
	line := func(coords ...int32) {
		pts := make([]vec2, len(coords)/2)
		for i := range pts {
			pts[i] = vec2{float64(coords[2*i]), float64(coords[2*i+1])}
		}
		strokes = append(strokes, iconStroke{pts: pts})
	}
	circle := func(a, b, c, d int32) {
		strokes = append(strokes, iconStroke{pts: []vec2{{float64(a), float64(b)}, {float64(c), float64(d)}}, circle: true})
	}
	switch kind {
	case "home":
		line(3, 11, 12, 3, 21, 11)
		line(6, 10, 6, 21, 10, 21, 10, 15, 14, 15, 14, 21, 18, 21, 18, 10)
	case "chevron":
		line(5, 9, 12, 16, 19, 9)
	case "play":
		line(7, 3, 20, 12, 7, 21, 7, 3)
	case "download":
		line(12, 3, 12, 15)
		line(6, 10, 12, 16, 18, 10)
		line(4, 17, 4, 21, 20, 21, 20, 17)
	case "archive":
		line(4, 8, 20, 8, 20, 21, 4, 21, 4, 8)
		line(3, 3, 21, 3, 21, 8, 3, 8, 3, 3)
		line(9, 12, 15, 12)
	case "link":
		line(10, 8, 14, 4, 18, 4, 21, 7, 21, 10, 16, 15, 13, 15)
		line(14, 16, 10, 20, 6, 20, 3, 17, 3, 14, 8, 9, 11, 9)
		line(8, 16, 16, 8)
	case "settings":
		line(9, 3, 15, 3, 16, 6, 19, 6, 21, 10, 19, 12, 21, 14, 19, 18, 16, 18, 15, 21, 9, 21, 8, 18, 5, 18, 3, 14, 5, 12, 3, 10, 5, 6, 8, 6, 9, 3)
		circle(9, 9, 15, 15)
	case "check":
		line(4, 12, 9, 17, 20, 6)
	case "close":
		line(5, 5, 19, 19)
		line(5, 19, 19, 5)
	case "refresh":
		line(20, 10, 20, 5, 15, 2, 9, 2, 4, 6, 3, 11)
		line(15, 10, 20, 10, 20, 4)
		line(4, 14, 4, 19, 9, 22, 15, 22, 20, 18, 21, 13)
		line(9, 14, 4, 14, 4, 20)
	case "folder":
		line(3, 6, 10, 6, 13, 9, 21, 9, 21, 20, 3, 20, 3, 6)
	case "info":
		circle(3, 3, 21, 21)
		line(12, 10, 12, 17)
		line(12, 7, 12, 8)
	case "window":
		line(3, 5, 21, 5, 21, 19, 3, 19, 3, 5)
		line(3, 9, 21, 9)
	case "file":
		line(5, 3, 15, 3, 19, 7, 19, 21, 5, 21, 5, 3)
		line(15, 3, 15, 7, 19, 7)
		line(8, 12, 16, 12)
		line(8, 16, 16, 16)
	}
	blitPixels(dc, x, y, size, size, iconPixels(int(size), strokes, dibColor(bg), dibColor(color)))
}

func drawButtonContent(d *drawItem, label string, fg, bg uintptr) {
	txt, _ := syscall.UTF16PtrFromString(label)
	tr := d.Rect
	scale := max(93, uiScale)
	pad := int32(8 * scale / 100)
	tr.Left += pad
	tr.Right -= pad
	kind := buttonIcon(d.Hwnd)
	if kind != "" {
		size := int32(22 * scale / 100)
		gap := int32(8 * scale / 100)
		var measure rect
		user.NewProc("DrawTextW").Call(d.DC, uintptr(unsafe.Pointer(txt)), ^uintptr(0), uintptr(unsafe.Pointer(&measure)), 0xC20) // CALCRECT | NOPREFIX | SINGLELINE
		available := tr.Right - tr.Left - size - gap
		if available > 0 {
			tw := min(available, measure.Right-measure.Left)
			left := tr.Left + (tr.Right-tr.Left-size-gap-tw)/2
			drawNativeIcon(d.DC, kind, left, tr.Top+(tr.Bottom-tr.Top-size)/2, size, fg, bg)
			tr.Left = left + size + gap
			tr.Right = tr.Left + tw + 1
		}
	}
	user.NewProc("DrawTextW").Call(d.DC, uintptr(unsafe.Pointer(txt)), ^uintptr(0), uintptr(unsafe.Pointer(&tr)), 0x8825) // center, singleline, ellipsis, no prefix
	runtime.KeepAlive(txt)
}
