//go:build windows

package main

import (
	"runtime"
	"os"
	"fmt"
	"strings"
	"image"
	"io"
	"net/http"
	"path/filepath"
	"time"
	"syscall"
	"unsafe"
)

// Native vector icons: independent of installed emoji/icon fonts and DPI.
func buttonIcon(h uintptr) string {
	if h==selfUpdateBtn&&launcherBusy{return ""}
	if h == launchBtn {
		if downloading {
			return "" // avoid a flat icon background crossing the progress fill
		}
		switch currentAction {
		case "launch":
			if lastPolledMorph=="loaded"{return "check"}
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
		return "archive"
	case 27:
		return "home"
	case 12:
		return ""
	case 36:
		return "file"
	case 39:
		return "reset"
	case 37:
		return "folder"
	case 14:
		return "info"
	case 38:
		return "file"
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
	case "reset":
		// Single counter-clockwise arrow, distinct from sync/recheck.
		line(7, 19, 11, 21, 15, 21, 19, 18, 21, 14, 21, 10, 19, 6, 15, 3, 11, 3, 7, 5, 3, 10)
		line(3, 4, 3, 10, 9, 10)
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
	txt, _ := syscall.UTF16PtrFromString(launcherLines(label))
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
	p,_ := syscall.UTF16PtrFromString(launcherLines(label))
	rc := rect{int32(r.X),int32(r.Y),int32(r.X+r.W),int32(r.Y+r.H)}
	gdi.NewProc("SetBkMode").Call(dc,1)
	gdi.NewProc("SetTextColor").Call(dc,color)
	old,_,_ := gdi.NewProc("SelectObject").Call(dc,font)
	user.NewProc("DrawTextW").Call(dc,uintptr(unsafe.Pointer(p)),^uintptr(0),uintptr(unsafe.Pointer(&rc)),flags)
	gdi.NewProc("SelectObject").Call(dc,old)
	runtime.KeepAlive(p)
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


var artworkSources=map[string][]string{
	"retail":{"https://bnetcmsus-a.akamaihd.net/cms/blog_thumbnail/33/333FZSZTWBKX1755721739173.png","https://bnetcmsus-a.akamaihd.net/cms/content_entry_media/GDN9FYR7YK4X1755799666389.png","https://bnetcmsus-a.akamaihd.net/cms/content_entry_media/AZNVF42KU9BY1756855683235.png"},
	"forever":{"https://bnetcmsus-a.akamaihd.net/cms/content_entry_media/t2/T2J3BJNES7241793235431765.png","https://bnetcmsus-a.akamaihd.net/cms/blog_thumbnail/vi/VI9AY6LNA97H1790051485653.png"},
	"mop":{"https://bnetcmsus-a.akamaihd.net/cms/content_entry_media/CF24DOGD5P711753133721408.png","https://bnetcmsus-a.akamaihd.net/cms/content_entry_media/I5D8YQYY2NKM1753133661363.png"},
	"anniversary":{"https://bnetcmsus-a.akamaihd.net/cms/content_entry_media/3f/3F7V2QWSSRCK1770317485433.png"},
	"era":{"https://bnetcmsus-a.akamaihd.net/cms/content_entry_media/3NZ4LNMV3QK61565217358499.jpg"},
	"titan":{"https://nie.res.netease.com/r/pic/20260724/6d3d6c4a-a206-4c98-804f-45b5d9323eb2.png","https://nie.res.netease.com/r/pic/20260724/0a7946e9-1670-4cd5-8f5a-7727838e7840.png"},
}
type artworkFrame struct {w,h int; pixels []uint32}
type artworkResult struct{id string; frame *artworkFrame; err string; generation uint64; imported bool}
var artworkResults=make(chan artworkResult,8)
var artworkRequested=map[string]bool{}
var artworkLastTry=map[string]time.Time{}
var artworkFrames=map[string]*artworkFrame{}
var artworkErrors=map[string]string{}
var artworkGeneration=map[string]uint64{}
var artworkImporting=map[string]bool{}
var artworkPrefetchStarted bool
var artworkPrefetchPending []string
var artworkPrefetchID string

func loadArtwork(id string)(image.Image,string){
	dir:=filepath.Join(base,"Artwork")
	if id=="global"||strings.HasPrefix(id,"custom-"){
		file,e:=os.Open(filepath.Join(dir,customFileID(id)+".user"));if e!=nil{return nil,e.Error()};b,e:=io.ReadAll(io.LimitReader(file,maxArtBytes+1));file.Close();if e!=nil{return nil,e.Error()};img:=decodeArtwork(b);if img==nil{return nil,launcherText("Файл изображения повреждён")};return img,""
	}
	for _,ext:=range []string{".jpg",".png",".jpeg",".download.jpg",".download.png",".cache"}{
		f,e:=os.Open(filepath.Join(dir,id+ext));if e!=nil{continue}
		b,e:=io.ReadAll(io.LimitReader(f,maxArtBytes+1));f.Close()
		if e==nil{if img:=decodeArtwork(b);img!=nil{return img,""}}
	}
	c:=http.Client{Timeout:60*time.Second,CheckRedirect:func(req *http.Request,via []*http.Request)error{
		if len(via)>3||req.URL.Scheme!="https"||(req.URL.Hostname()!="bnetcmsus-a.akamaihd.net"&&req.URL.Hostname()!="nie.res.netease.com"){return http.ErrUseLastResponse}
		return nil
	}}
	var problems []string
	for _,url:=range artworkSources[id]{
		req,e:=http.NewRequest("GET",url,nil);if e!=nil{continue}
		req.Header.Set("Accept","image/png,image/jpeg")
		if strings.Contains(url,"akamaihd.net"){req.Header.Set("Referer","https://news.blizzard.com/")}
		req.Header.Set("User-Agent","Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
		b,e:=readArtworkHTTP(&c,req,10*time.Second)
		if e!=nil {
			// Use Windows internet settings (including the configured proxy) instead of repeating the same Go transport.
			b,e=readArtworkWindows(url)
		}
		if e!=nil{problems=append(problems,launcherText("Загрузка изображения: ")+e.Error());continue}
		img:=decodeArtwork(b);if img==nil{problems=append(problems,launcherText("Формат или размер изображения не поддерживается"));continue}
		if e:=saveDownloadedArtwork(dir,id,b);e!=nil{return img,launcherText("Фон загружен, но не сохранён: ")+e.Error()}
		return img,""
	}
	if len(problems)==0{return nil,launcherText("Нет доступного оригинального изображения")}
	return nil,strings.Join(problems,"; ")
}
func makeArtworkFrame(img image.Image)*artworkFrame{
	if img==nil{return nil}
	b:=img.Bounds();sw,sh:=b.Dx(),b.Dy()
	w,h:=sw,sh
	if w>1920{h=max(1,h*1920/w);w=1920}
	if h>1440{w=max(1,w*1440/h);h=1440}
	px:=make([]uint32,w*h)
	for y:=0;y<h;y++{for x:=0;x<w;x++{
		r,g,b0,_:=img.At(b.Min.X+x*sw/w,b.Min.Y+y*sh/h).RGBA()
		c:=uint32(r>>8)<<16|uint32(g>>8)<<8|uint32(b0>>8)
		xp,yp:=float64(x)/float64(max(1,w-1)),float64(y)/float64(max(1,h-1))
		shade:=0.30+0.38*(1-xp)+0.30*yp
		px[y*w+x]=mixPixel(c,0x15151f,shade)
	}}
	return &artworkFrame{w,h,px}
}
func requestArtwork(id string){
	if prefs.DisableArtwork||artworkFrames[id]!=nil||artworkRequested[id]||time.Since(artworkLastTry[id])<30*time.Second{return}
	artworkRequested[id]=true
	artworkLastTry[id]=time.Now()
	artworkGeneration[id]++
	generation:=artworkGeneration[id]
	window:=hwnd
	go func(){img,e:=loadArtwork(id);artworkResults<-artworkResult{id:id,frame:makeArtworkFrame(img),err:e,generation:generation};user.NewProc("PostMessageW").Call(window,0x8013,0,0)}()
}
func finishArtwork(){
	select{
	case result:=<-artworkResults:
		if result.generation!=artworkGeneration[result.id]{advanceArtworkPrefetch(result.id);return}
		delete(artworkRequested,result.id)
		delete(artworkImporting,result.id)
		artworkErrors[result.id]=result.err
		if result.frame!=nil{
			// A successful download/decode must not throttle subsequent disk reads.
			// The active-only frame cache may evict this frame on a profile switch.
			delete(artworkLastTry,result.id)
			if result.id==activeArtworkKey(){artworkFrames=map[string]*artworkFrame{result.id:result.frame}}
		}
		if result.imported&&result.frame!=nil&&result.err==""{
			customArtworkAvailable[result.id]=true
			old:=prefs
			prefs.ArtworkMode="individual";if result.id=="global"{prefs.ArtworkMode="global"}else{prefs.ArtworkIgnored=copyIgnored(prefs.ArtworkIgnored);delete(prefs.ArtworkIgnored,customFileID(result.id))}
			prefs.DisableArtwork=false
			if e:=persistPrefs();e!=nil{prefs=old;artworkErrors[result.id]=e.Error();message(launcherText("Файл сохранён, но настройки не изменены: ")+e.Error(),0x30)}
		}
		if result.frame==nil&&(result.id=="global"||strings.HasPrefix(result.id,"custom-"))&&!result.imported{customArtworkAvailable[result.id]=false;requestSelectedArtwork()}
		if result.id==activeArtworkKey()&&result.frame!=nil{artworkFrames=map[string]*artworkFrame{result.id:result.frame}}
		if result.imported{requestSelectedArtwork()}
		if result.id==activeArtworkKey()||result.imported{
			textSet(info,lastDetails+localized("\r\nФон: ", "\r\nArtwork: ")+launcherText(artworkStatus(activeProfile.ID)))
			artworkLabel()
			user.NewProc("RedrawWindow").Call(hwnd,0,0,0x185)
		}
		if result.imported&&result.err!=""{message(launcherText("Не удалось сохранить фон.\r\n")+result.err,0x30)}
		advanceArtworkPrefetch(result.id)
		refreshArtworkModal()
	default:
	}
}
func expansionTitle(id string)string{
	switch id{case "retail":return "Midnight";case "forever":return "Forever";case "mop":return "Mists of Pandaria";case "anniversary":return "Burning Crusade";case "era":return "Classic Era";case "titan":return "Titan Reforged"}
	return "World of Warcraft"
}

// The decoded, darkened bitmap is prepared once in the worker. GDI scales it
// to cover the client area on repaint, with no full-window per-pixel allocation.
var cachedArtSource *artworkFrame
var cachedArtW,cachedArtH int
var cachedArtPixels []uint32
func artworkSurface(w,h int)[]uint32{
	frame:=artworkFrames[activeArtworkKey()]
	if prefs.DisableArtwork||frame==nil||w<=0||h<=0{cachedArtSource=nil;cachedArtPixels=nil;return nil}
	if cachedArtSource!=frame||cachedArtW!=w||cachedArtH!=h{
		cachedArtSource=frame;cachedArtW,cachedArtH=w,h
		cachedArtPixels=coverPixels(frame.pixels,frame.w,frame.h,w,h)
	}
	return cachedArtPixels
}
func paintExpansionBackground(dc uintptr,w,h int){
	if px:=artworkSurface(w,h);len(px)>0{blitPixels(dc,0,0,int32(w),int32(h),px)}
}
func artworkButtonBackdrop(h uintptr)func(int,int)uint32{
	if h!=homeBtn&&h!=settingsBtn&&h!=profileBtn&&h!=editionSelectBtn{return nil}
	r:=getClient(hwnd);w,hh:=int(r.Right),int(r.Bottom)
	px:=artworkSurface(w,hh)
	pos,ok:=positionedControls[h]
	if len(px)==0||!ok{return nil}
	return func(x,y int)uint32{
		x+=pos.X;y+=pos.Y
		if x<0||y<0||x>=w||y>=hh{return 0x181824}
		return px[y*w+x]
	}
}

func drawProfileSelector(d *drawItem,p gameProfile,label string,fg,bg uintptr){
	s:=max(1,uiScale)
	u:=func(v int)int{return max(1,v*s/100)}
	left,top,right,bottom:=int(d.Rect.Left),int(d.Rect.Top),int(d.Rect.Right),int(d.Rect.Bottom)
	icon:=u(24)
	x,y:=left+u(10),top+(bottom-top-icon)/2
	drawGameIcon(d.DC,p,x,y,icon,fg,bg)
	cx:=right-u(28)
	drawNativeIcon(d.DC,"chevron",int32(cx),int32(top+(bottom-top-u(18))/2),int32(u(18)),fg,bg)
	start:=x+icon+u(8)
	drawSurfaceText(d.DC,label,uiRect{start,top,max(1,cx-start-u(5)),bottom-top},buttonFont,fg,0x8824)
}

func drawEditionSelector(d *drawItem,label string,fg,bg uintptr){
	s:=max(1,uiScale)
	u:=func(v int)int{return max(1,v*s/100)}
	left,top,right,bottom:=int(d.Rect.Left),int(d.Rect.Top),int(d.Rect.Right),int(d.Rect.Bottom)
	cx:=right-u(28)
	drawNativeIcon(d.DC,"chevron",int32(cx),int32(top+(bottom-top-u(18))/2),int32(u(18)),fg,bg)
	drawSurfaceText(d.DC,label,uiRect{left+u(12),top,max(1,cx-left-u(18)),bottom-top},buttonFont,fg,0x8824)
}

func artworkStatus(id string)string{
	if prefs.DisableArtwork{return "Выключен в настройках"}
	if id==activeProfile.ID{id=activeArtworkKey()}
	if artworkFrames[id]!=nil{if e:=artworkErrors[id];e!=""{return e};return "Изображение загружено"}
	if artworkRequested[id]{return launcherText("Загрузка изображения")}
	if e:=artworkErrors[id];e!=""{return e}
	return launcherText("Ожидание загрузки")
}

func importArtworkFile(id,path string)(*artworkFrame,error){
	f,e:=os.Open(path)
	if e!=nil{return nil,e}
	b,e:=io.ReadAll(io.LimitReader(f,maxArtBytes+1));f.Close()
	if e!=nil{return nil,e}
	img:=decodeArtwork(b)
	if img==nil{return nil,fmt.Errorf("%s", launcherText("Нужен корректный JPG или PNG (до 24 МБ и 16 мегапикселей)"))}
	dir:=filepath.Join(base,"Artwork")
	if e=os.MkdirAll(dir,0755);e!=nil{return nil,e}
	tmp,e:=os.CreateTemp(dir,"import-*.tmp")
	if e!=nil{return nil,e}
	name:=tmp.Name()
	defer os.Remove(name)
	_,e=tmp.Write(b);ce:=tmp.Close()
	if e==nil{e=ce}
	if e!=nil{return nil,e}
	if e=os.Rename(name,filepath.Join(dir,id+".user"));e!=nil{return nil,e}
	return makeArtworkFrame(img),nil
}

var customArtworkAvailable=map[string]bool{}
var artworkSummaryOpen bool
func customFileID(key string)string{return strings.TrimPrefix(key,"custom-")}
func copyIgnored(m map[string]bool)map[string]bool{n:=map[string]bool{};for k,v:=range m{n[k]=v};return n}
func initArtworkPreferences(){
	legacy:=false
	for _,p:=range gameProfiles{if st,e:=os.Stat(filepath.Join(base,"Artwork",p.ID+".user"));e==nil&&st.Mode().IsRegular(){customArtworkAvailable["custom-"+p.ID]=true;legacy=true}}
	if st,e:=os.Stat(filepath.Join(base,"Artwork","global.user"));e==nil&&st.Mode().IsRegular(){customArtworkAvailable["global"]=true}
	prefs.ArtworkMode=backgroundMode(prefs.ArtworkMode,prefs.DisableArtwork,legacy)
	prefs.DisableArtwork=prefs.ArtworkMode=="off"
}
func activeArtworkKey()string{return artworkKey(prefs.ArtworkMode,activeProfile.ID,customArtworkAvailable,prefs.ArtworkIgnored)}
func requestSelectedArtwork(){
	key:=activeArtworkKey()
	if key==""{artworkFrames=map[string]*artworkFrame{};return}
	if artworkFrames[key]==nil{artworkFrames=map[string]*artworkFrame{};requestArtwork(key)}
}
func applyArtworkMode(){
	requestSelectedArtwork()
	if !prefs.DisableArtwork{
		if !hasLocalArtwork(filepath.Join(base,"Artwork"),activeProfile.ID){requestArtwork(activeProfile.ID)}
		prepareDefaultArtwork()
		if !artworkRequested[activeProfile.ID]{advanceArtworkPrefetch("")}
	}
	artworkLabel()
	user.NewProc("RedrawWindow").Call(hwnd,0,0,0x185)
}
func setArtworkMode(mode string)bool{
	if len(artworkImporting)>0{return false}
	old:=prefs
	prefs.ArtworkMode=mode;prefs.DisableArtwork=mode=="off"
	if e:=persistPrefs();e!=nil{prefs=old;message(e.Error(),0x30);return false}
	applyArtworkMode()
	return true
}
func chooseArtwork(){showArtworkMenu()}
func importArtwork(key string){
	if len(artworkImporting)>0{return}
	path:=chooseFile(launcherText("Изображения (*.jpg;*.jpeg;*.png)\x00*.jpg;*.jpeg;*.png\x00\x00"),launcherText("Выбрать изображение фона"),downloads())
	if path==""{return}
	artworkGeneration[key]++
	generation:=artworkGeneration[key]
	artworkImporting[key]=true;artworkRequested[key]=true
	window:=hwnd
	go func(){
		frame,e:=importArtworkFile(customFileID(key),path)
		errText:="";if e!=nil{errText=e.Error()}
		artworkResults<-artworkResult{id:key,frame:frame,err:errText,generation:generation,imported:true}
		user.NewProc("PostMessageW").Call(window,0x8013,0,0)
	}()
}
func showArtworkMenu(){
	if len(artworkImporting)>0{message(launcherText("Изображение проверяется и сохраняется."),0x40);return}
	for {
		icon:=func(mode,base string)string{if prefs.ArtworkMode==mode{return "selected:"+base};return base}
		description:=launcherText("Оригинальные изображения дополнений.")
		if prefs.ArtworkMode=="original"{description=fmt.Sprintf(launcherText("%d из %d загружено · статус загрузки"),localArtworkCount(),len(gameProfiles))}
		choice,ok:=showStyledMessage(launcherText("Оформление\r\n\r\nТекущий режим: ")+launcherText(artworkModeLabel(prefs.ArtworkMode)),0x40,
			modalChoice{221,artworkModeLabel("original"),description,icon("original","file")},
			modalChoice{222,artworkModeLabel("global"),launcherText("Одно изображение для всего лаунчера."),icon("global","folder")},
			modalChoice{223,artworkModeLabel("individual"),launcherText("Отдельное изображение для каждой игры."),icon("individual","file")},
			modalChoice{224,artworkModeLabel("off"),launcherText("Стандартное тёмное оформление."),icon("off","close")})
		if !ok{return}
		switch choice{
		case 221:
			if prefs.ArtworkMode=="original"{showArtworkDownloads()}else{setArtworkMode("original")}
		case 222:
			if customArtworkAvailable["global"]{
				c,_:=showStyledMessage(launcherText("Общий фон\r\n\r\nСохранённое изображение доступно."),0x40,modalChoice{225,launcherText("Использовать сохранённый"),launcherText("Применить для всех игр."),"check"},modalChoice{226,launcherText("Выбрать изображение"),launcherText("Заменить пользовательский фон."),"folder"})
				if c==225{setArtworkMode("global")}else if c==226{importArtwork("global");return}
			}else{importArtwork("global");return}
		case 223:if showIndividualArtwork(){return}
		case 224:setArtworkMode("off")
		default:return
		}
	}
}
// Returns true when file import takes over. Reset never deletes an image or
// changes other game preferences, and does not activate a dormant mode.
func showIndividualArtwork()bool{
	for {
		var rows []modalChoice
		for i,p:=range gameProfiles{
			d:=individualArtworkLabel(customArtworkAvailable["custom-"+p.ID],prefs.ArtworkIgnored[p.ID])
			rows=append(rows,modalChoice{uintptr(230+i),p.Label,d,"file"})
		}
		c,ok:=showStyledMessage(launcherText("Индивидуальные фоны\r\n\r\nВыбор дополнения. Для остальных сохраняется оригинальный фон."),0x40,rows...)
		if !ok||c<230||int(c-230)>=len(gameProfiles){return false}
		p:=gameProfiles[int(c-230)];key:="custom-"+p.ID
		saved,ignored:=customArtworkAvailable[key],prefs.ArtworkIgnored[p.ID]
		choices:=[]modalChoice{{240,launcherText("Выбрать изображение"),launcherText("Файл JPG или PNG."),"folder"}}
		if saved{
			choices=append(choices,modalChoice{241,launcherText("Использовать сохранённый"),launcherText("Применить пользовательское изображение."),"check"})
			if !ignored{choices=append(choices,modalChoice{242,launcherText("Вернуть оригинальный фон"),launcherText("Только для этой игры. Свой файл сохранится."),"reset"})}
		}
		x,_:=showStyledMessage(launcherText("Фон дополнения\r\n\r\n")+p.Label+"\r\n"+individualArtworkLabel(saved,ignored),0x40,choices...)
		if x==240{importArtwork(key);return true}
		if x==241||x==242{
			old:=prefs
			prefs.ArtworkIgnored=copyIgnored(prefs.ArtworkIgnored)
			if x==242{
				prefs.ArtworkIgnored[p.ID]=true
				if e:=persistPrefs();e!=nil{prefs=old;message(e.Error(),0x30)}else{applyArtworkMode()}
			}else{
				delete(prefs.ArtworkIgnored,p.ID)
				if !setArtworkMode("individual"){prefs=old}
			}
		}
	}
}
func localArtworkCount()int{
	dir:=filepath.Join(base,"Artwork");count:=0
	for _,p:=range gameProfiles{if hasLocalArtwork(dir,p.ID){count++}}
	return count
}
func artworkDownloadSummary()string{
	dir:=filepath.Join(base,"Artwork")
	var lines []string;count:=0
	for _,p:=range gameProfiles{
		status:=launcherText("В очереди")
		if hasLocalArtwork(dir,p.ID){status=launcherText("Загружен");count++}else if artworkRequested[p.ID]{status=launcherText("Загрузка…")}else if artworkErrors[p.ID]!=""{status=launcherText("Не загружен")}
		lines=append(lines,p.Short+" — "+status)
	}
	return fmt.Sprintf(launcherText("Загружено: %d из %d\r\n\r\n"),count,len(gameProfiles))+strings.Join(lines,"\r\n")
}
func refreshArtworkModal(){if artworkSummaryOpen&&modalWindow!=0&&modalBody!=0{textSet(modalBody,artworkDownloadSummary())}}
func showArtworkDownloads(){
	artworkSummaryOpen=true
	choice:=modalChoice{243,launcherText("Повторить недостающие загрузки"),launcherText("Сохранённые изображения не скачиваются повторно."),"refresh"}
	if prefs.DisableArtwork{choice=modalChoice{244,launcherText("Включить тематические фоны"),launcherText("Разрешить загрузку недостающих изображений."),"check"}}
	c,_:=showStyledMessage(launcherText("Тематические фоны\r\n\r\n")+artworkDownloadSummary(),0x40,choice)
	artworkSummaryOpen=false
	if c==244{if !setArtworkMode("original"){return}}
	if c==243||c==244{
		artworkPrefetchPending=nil;artworkPrefetchStarted=false;artworkPrefetchID=""
		for _,p:=range gameProfiles{delete(artworkLastTry,p.ID);delete(artworkErrors,p.ID)}
		applyArtworkMode()
	}
}


func drawEditionCard(d *drawItem,ed editionInfo,fg uintptr){
	u:=func(v int)int{return max(1,v*uiScale/100)}
	left,top,right:=int(d.Rect.Left),int(d.Rect.Top),int(d.Rect.Right)
	x:=left+u(14);w:=max(1,right-x-u(14))
	title:=ed.Name
	if activeEdition==ed.Name{title+="  ✓"}
	drawSurfaceText(d.DC,title,uiRect{x,top+u(6),w,u(23)},primaryFont,fg,0x8824)
	drawSurfaceText(d.DC,ed.Description,uiRect{x,top+u(30),w,u(21)},uiFont,fg,0x8824)
	drawSurfaceText(d.DC,ed.Usage,uiRect{x,top+u(52),w,u(21)},uiFont,rgb(166,169,193),0x8824)
}

// First-run preparation of missing official backgrounds: one queued profile
// at a time, no periodic retries, no resident service, no game process writes.
func prepareDefaultArtwork(){
	if prefs.DisableArtwork||artworkPrefetchStarted{return}
	artworkPrefetchStarted=true
	for _,p:=range gameProfiles{if p.ID!=activeProfile.ID{artworkPrefetchPending=append(artworkPrefetchPending,p.ID)}}
	if !artworkRequested[activeProfile.ID]{advanceArtworkPrefetch("")}
}
func advanceArtworkPrefetch(finished string){
	if artworkPrefetchID!=""&&artworkPrefetchID==finished{artworkPrefetchID=""}
	if prefs.DisableArtwork||artworkRequested[activeProfile.ID]{return}
	if artworkPrefetchID!=""{return}
	artworkPrefetchID=""
	for len(artworkPrefetchPending)>0{
		id:=artworkPrefetchPending[0]
		artworkPrefetchPending=artworkPrefetchPending[1:]
		if artworkRequested[id]||artworkFrames[id]!=nil{continue}
		if hasLocalArtwork(filepath.Join(base,"Artwork"),id){continue}
		requestArtwork(id)
		if artworkRequested[id]{artworkPrefetchID=id;return}
	}
}

func drawSettingSwitch(d *drawItem,label string,fg,bg uintptr,on bool){
	u:=func(v int)int{return max(1,v*uiScale/100)}
	left,top,right,bottom:=int(d.Rect.Left),int(d.Rect.Top),int(d.Rect.Right),int(d.Rect.Bottom)
	w,h:=u(36),u(20)
	x,y:=right-u(12)-w,top+(bottom-top-h)/2
	track:=rgb(78,77,93);if on{track=rgb(119,78,185)}
	blitPixels(d.DC,int32(x),int32(y),int32(w),int32(h),roundedPixels(w,h,float64(h)/2,dibColor(bg),dibColor(track),0,false))
	knob:=u(14);kx:=x+u(3);if on{kx=x+w-u(3)-knob}
	blitPixels(d.DC,int32(kx),int32(y+(h-knob)/2),int32(knob),int32(knob),roundedPixels(knob,knob,float64(knob)/2,dibColor(track),0xf3f1fa,0,false))
	drawSurfaceText(d.DC,label,uiRect{left+u(12),top,max(1,x-left-u(20)),bottom-top},buttonFont,fg,0x8824)
}
