//go:build windows

package main

import (
	"runtime"
	"os"
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"path/filepath"
	"time"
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
	case 3, 8, 10, 13, 17,29:
		return "link"
	case 4, 9:
		return "archive"
	case 6:
		return "folder"
	case 7,28:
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

func drawSurfaceText(dc uintptr, label string, r uiRect, font,color uintptr, flags uintptr) {
	p,_ := syscall.UTF16PtrFromString(label)
	rc := rect{int32(r.X),int32(r.Y),int32(r.X+r.W),int32(r.Y+r.H)}
	gdi.NewProc("SetBkMode").Call(dc,1)
	gdi.NewProc("SetTextColor").Call(dc,color)
	old,_,_ := gdi.NewProc("SelectObject").Call(dc,font)
	user.NewProc("DrawTextW").Call(dc,uintptr(unsafe.Pointer(p)),^uintptr(0),uintptr(unsafe.Pointer(&rc)),flags)
	gdi.NewProc("SelectObject").Call(dc,old)
	runtime.KeepAlive(p)
}

func drawGameBanner(d *drawItem, fg,bg,edge uintptr) {
	scale := max(1,uiScale)
	u := func(v int) int { return v*scale/100 }
	left,top := int(d.Rect.Left),int(d.Rect.Top)
	width,height := int(d.Rect.Right-d.Rect.Left),int(d.Rect.Bottom-d.Rect.Top)
	if width < u(200) || height < u(90) {
		drawButtonContent(d,buttonLabels[d.Hwnd],fg,bg)
		return
	}
	if pixels:=bannerArtwork(activeProfile.ID,width,height,scale,bg);len(pixels)>0 {
		blitPixels(d.DC,d.Rect.Left,d.Rect.Top,int32(width),int32(height),pixels)
	}
	cx,cy:=left+width-u(68),top+height/2
	drawGameIcon(d.DC,activeProfile,cx-u(26),cy-u(26),u(52),fg,bg)
	title := activeProfile.Short
	switch activeProfile.ID {
	case "retail": title="MIDNIGHT"
	case "forever": title="FOREVER"
	case "mop": title="PANDARIA"
	case "anniversary": title="BURNING CRUSADE"
	case "era": title="CLASSIC ERA"
	case "titan": title="TITAN REFORGED"
	}
	w := width-u(148)
	drawSurfaceText(d.DC,"WORLD OF WARCRAFT",uiRect{left+u(20),top+u(9),w,u(23)},uiFont,rgb(223,198,150),0x8824)
	drawSurfaceText(d.DC,title,uiRect{left+u(20),top+u(34),w,u(41)},statusFont,fg,0x8824)
	// Explicit visible affordance, independent of decorative artwork.
	pill:=uiRect{left+u(20),top+u(82),min(w,u(220)),u(30)}
	pb:=brush(rgb(24,24,36))
	fillSurface(d.DC,pill,pb,u(12))
	gdi.NewProc("DeleteObject").Call(pb)
	drawSurfaceText(d.DC,activeEdition+" · Игра и вариант",uiRect{pill.X+u(9),pill.Y,pill.W-u(34),pill.H},buttonFont,fg,0x8824)
	drawNativeIcon(d.DC,"chevron",int32(pill.X+pill.W-u(25)),int32(pill.Y+u(6)),int32(u(18)),fg,rgb(24,24,36))
}

// Extract the actual icon resources from the user's installed WoW executable.
// No third-party game artwork is bundled or fetched. Cached handles are owned
// by this process and are released when the UI closes.
type cachedGameIcon struct { Path string; Handle uintptr }
var gameIcons = map[string]cachedGameIcon{}

func updateGameIcon(p gameProfile,path string) {
	old,ok:=gameIcons[p.ID]
	if ok && old.Path==path && old.Handle!=0 {return}
	if old.Handle!=0 {user.NewProc("DestroyIcon").Call(old.Handle)}
	delete(gameIcons,p.ID)
	if st,e:=os.Stat(path);e!=nil || !st.Mode().IsRegular(){return}
	if actual,ok:=profileForPath(path);!ok || actual.ID!=p.ID{return}
	name,e:=syscall.UTF16PtrFromString(path)
	if e!=nil{return}
	var icon uintptr
	var n uintptr
	large:=user.NewProc("PrivateExtractIconsW")
	if large.Find()==nil {
		n,_,_=large.Call(uintptr(unsafe.Pointer(name)),0,128,128,uintptr(unsafe.Pointer(&icon)),0,1,0)
	}
	if n!=1 || icon==0 {
		if icon!=0 {user.NewProc("DestroyIcon").Call(icon);icon=0}
		n,_,_=syscall.NewLazyDLL("shell32.dll").NewProc("ExtractIconExW").Call(uintptr(unsafe.Pointer(name)),0,uintptr(unsafe.Pointer(&icon)),0,1)
	}
	runtime.KeepAlive(name)
	if n==1 && icon!=0 {gameIcons[p.ID]=cachedGameIcon{path,icon}} else if icon!=0 {user.NewProc("DestroyIcon").Call(icon)}
}
func releaseGameIcons(){
	for _,v:=range gameIcons {if v.Handle!=0 {user.NewProc("DestroyIcon").Call(v.Handle)}}
	gameIcons=map[string]cachedGameIcon{}
}
func drawGameIcon(dc uintptr,p gameProfile,x,y,size int,fg,bg uintptr){
	if v:=gameIcons[p.ID];v.Handle!=0 {
		user.NewProc("DrawIconEx").Call(dc,uintptr(x),uintptr(y),v.Handle,uintptr(size),uintptr(size),0,0,3)
		return
	}
	// Uninstalled clients have a neutral monitor glyph, not a fake WoW logo.
	drawNativeIcon(dc,"window",int32(x),int32(y),int32(size),fg,bg)
}
func drawGameChoice(d *drawItem, p gameProfile,label string,fg,bg uintptr){
	scale:=max(1,uiScale)
	size:=28*scale/100
	x,y:=int(d.Rect.Left)+14*scale/100,int(d.Rect.Top)+(int(d.Rect.Bottom-d.Rect.Top)-size)/2
	drawGameIcon(d.DC,p,x,y,size,fg,bg)
	left:=x+size+12*scale/100
	drawSurfaceText(d.DC,label,uiRect{left,int(d.Rect.Top),int(d.Rect.Right)-left-8*scale/100,int(d.Rect.Bottom-d.Rect.Top)},buttonFont,fg,0x8824)
}

const midnightWallpaper="https://bnetcmsus-a.akamaihd.net/cms/content_entry_media/GDN9FYR7YK4X1755799666389.png"
const maxArtBytes=12<<20
type artworkResult struct {id string; img image.Image}
var artworkResults=make(chan artworkResult,8)
var artworkRequested=map[string]bool{}
var artworkImages=map[string]image.Image{}
type artCacheEntry struct {w,h,scale int; pixels []uint32}
var artCache=map[string]artCacheEntry{}

func decodeArtwork(b []byte) image.Image {
	if len(b)==0||len(b)>maxArtBytes{return nil}
	cfg,_,e:=image.DecodeConfig(bytes.NewReader(b))
	if e!=nil||cfg.Width<1||cfg.Height<1||int64(cfg.Width)*int64(cfg.Height)>12000000{return nil}
	img,_,e:=image.Decode(bytes.NewReader(b))
	if e!=nil{return nil}
	return img
}
func loadArtwork(id string) image.Image {
	dir:=filepath.Join(base,"Artwork")
	for _,ext:=range []string{".jpg",".png",".jpeg"}{
		path:=filepath.Join(dir,id+ext)
		f,e:=os.Open(path)
		if e!=nil{continue}
		b,e:=io.ReadAll(io.LimitReader(f,maxArtBytes+1));f.Close()
		if e==nil{if img:=decodeArtwork(b);img!=nil{return img}}
	}
	if id!="retail"{return nil}
	c:=http.Client{Timeout:12*time.Second,CheckRedirect:func(req *http.Request,via []*http.Request)error{return http.ErrUseLastResponse}}
	res,e:=c.Get(midnightWallpaper)
	if e!=nil{return nil}
	defer res.Body.Close()
	if res.StatusCode!=200{return nil}
	b,e:=io.ReadAll(io.LimitReader(res.Body,maxArtBytes+1))
	if e!=nil{return nil}
	img:=decodeArtwork(b)
	if img!=nil&&os.MkdirAll(dir,0755)==nil{
		// Keep local artwork local. Never replace a user-supplied image.
		if f,e:=os.OpenFile(filepath.Join(dir,id+".png"),os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);e==nil{_,_=f.Write(b);_=f.Close()}
	}
	return img
}
func requestArtwork(id string){
	if artworkRequested[id]{return}
	artworkRequested[id]=true
	window:=hwnd
	go func(){artworkResults<-artworkResult{id,loadArtwork(id)};user.NewProc("PostMessageW").Call(window,0x8013,0,0)}()
}
func finishArtwork(){
	select{
	case result:=<-artworkResults:
		if result.img!=nil{artworkImages[result.id]=result.img;delete(artCache,result.id);invalidate(profileBtn)}
	default:
	}
}
func bannerArtwork(id string,w,h,scale int,bg uintptr) []uint32{
	img:=artworkImages[id]
	if img==nil||w<=0||h<=0||int64(w)*int64(h)>5000000{return nil}
	if c:=artCache[id];c.w==w&&c.h==h&&c.scale==scale{return c.pixels}
	b:=img.Bounds()
	// Center-crop to fill banner and use a strong left-to-right dark overlay.
	sw,sh:=b.Dx(),b.Dy()
	cw,ch:=sw,sh
	if int64(sw)*int64(h)>int64(sh)*int64(w){cw=sh*w/h}else{ch=sw*h/w}
	cw,ch=max(1,cw),max(1,ch)
	sx,sy:=b.Min.X+(sw-cw)/2,b.Min.Y+(sh-ch)/2
	mask:=roundedPixels(w,h,float64(10*scale)/100,0,0xffffff,0,false)
	px:=make([]uint32,w*h)
	for y:=0;y<h;y++{for x:=0;x<w;x++{
		r,g,b,_:=img.At(sx+x*cw/w,sy+y*ch/h).RGBA()
		color:=uint32(r>>8)<<16|uint32(g>>8)<<8|uint32(b>>8)
		shade:=0.83-0.46*float64(x)/float64(max(1,w-1))
		color=mixPixel(color,0x10101a,shade)
		px[y*w+x]=mixPixel(dibColor(rgb(24,24,36)),color,float64(mask[y*w+x]&255)/255)
	}}
	artCache[id]=artCacheEntry{w,h,scale,px}
	return px
}
