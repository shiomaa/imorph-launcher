//go:build windows

package main

import (
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

// Native owned modal windows: no web view or additional runtime.
var modalWindow, modalYes, modalNo, modalTitle, modalBody uintptr
var modalFont, modalHeadingFont, modalButtonFont uintptr
var modalResult uintptr
var modalTone uintptr
var modalClassReady bool
var modalDiscordChoice bool
var modalCompact,modalStructured bool
var modalDetailsModel *detailsSummary
var modalCopyPayload string
type modalChoice struct { ID uintptr; Title, Description, Icon string }
var modalChoices map[uintptr]modalChoice
var modalOrder []uintptr
var modalFieldHandles []uintptr
var modalFieldValues []string
type modalField struct{Label,Value string}

func modalProc(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x10: // closing a confirmation never confirms it
		if modalDiscordChoice||len(modalChoices)>0 {modalResult=0} else if modalNo != 0 {
			modalResult = 7
		} else {
			modalResult = 1
		}
		user.NewProc("DestroyWindow").Call(h)
		return 0
	case 2:
		modalWindow = 0
		return 0
	case 0x111:
		if choice,ok:=modalChoices[l];ok&&w>>16==0{
			// Copy is an in-place action, not navigation. Preserve the modal,
			// its geometry, focus and scroll position.
			if modalCompact&&choice.ID==283&&modalCopyPayload!=""{
				if copyDiagnostic(modalCopyPayload){choice.Title="Скопировано"}else{choice.Title="Не скопировано"}
				modalChoices[l]=choice
				textSet(l,choice.Title)
				user.NewProc("InvalidateRect").Call(l,0,0)
				return 0
			}
			modalResult=choice.ID;user.NewProc("DestroyWindow").Call(h);return 0
		}
		if w>>16 == 0 && (l == modalYes || l == modalNo) && l != 0 {
			if l == modalNo {
				modalResult = 7
			} else if modalNo != 0 {
				modalResult = 6
			} else {
				modalResult = 1
			}
			if l==modalYes&&len(modalFieldHandles)>0{
				modalFieldValues=nil
				for _,field:=range modalFieldHandles{var b [4096]uint16;user.NewProc("GetWindowTextW").Call(field,uintptr(unsafe.Pointer(&b[0])),uintptr(len(b)));modalFieldValues=append(modalFieldValues,syscall.UTF16ToString(b[:]))}
			}
			user.NewProc("DestroyWindow").Call(h)
		}
		return 0
	case 0x138, 0x133, 0x134:
		col := rgb(222, 224, 237)
		if l == modalTitle {
			col = modalTone
		}
		gdi.NewProc("SetTextColor").Call(w, col)
		gdi.NewProc("SetBkMode").Call(w, 1)
		gdi.NewProc("SetBkColor").Call(w, rgb(24, 24, 36))
		if m==0x133||m==0x134{for _,field:=range modalFieldHandles{if l==field{gdi.NewProc("SetBkMode").Call(w,2);gdi.NewProc("SetBkColor").Call(w,rgb(43,42,63));return linkEditBrush}}}
		return backgroundBrush
	case 0x2B:
		if l == 0 {
			return 0
		}
		d := (*drawItem)(unsafe.Pointer(l))
		if modalStructured&&d.Hwnd==modalBody&&modalDetailsModel!=nil{drawDetailsPanel(d, *modalDetailsModel);return 1}
		choice,isChoice:=modalChoices[d.Hwnd]
		if !isChoice&&d.Hwnd != modalYes && d.Hwnd != modalNo {
			break
		}
		fill := rgb(100, 62, 174)
		if d.Hwnd == modalNo||isChoice||len(modalChoices)>0 {
			fill = rgb(43, 42, 63)
		}
		if modalCompact&&isChoice&&choice.ID==283{
			fill=rgb(100,62,174)
			if choice.Title=="Скопировано"{fill=rgb(43,42,63)}
		}
		selectedChoice:=isChoice&&strings.HasPrefix(choice.Icon,"selected:")
		if selectedChoice{fill=rgb(64,49,89)}
		if d.State&1 != 0 {
			fill = rgb((fill&255)*4/5, ((fill>>8)&255)*4/5, ((fill>>16)&255)*4/5)
		}
		width, height := d.Rect.Right-d.Rect.Left, d.Rect.Bottom-d.Rect.Top
		focus := d.State&0x10 != 0
		blitPixels(d.DC, d.Rect.Left, d.Rect.Top, width, height, roundedPixels(int(width), int(height), float64(height)/4, dibColor(rgb(24, 24, 36)), dibColor(fill), dibColor(rgb(190, 180, 230)), focus))
		if isChoice&&!modalCompact{
			u:=func(n int)int{return max(1,n*int(height)/64)}
			x,y:=int(d.Rect.Left),int(d.Rect.Top)
			drawNativeIcon(d.DC,strings.TrimPrefix(choice.Icon,"selected:"),int32(x+u(13)),int32(y+u(20)),int32(u(24)),rgb(190,170,230),fill)
			drawSurfaceText(d.DC,choice.Title,uiRect{x+u(49),y+u(6),int(width)-u(87),u(25)},modalButtonFont,rgb(242,240,249),0x8824)
			drawSurfaceText(d.DC,choice.Description,uiRect{x+u(49),y+u(31),int(width)-u(87),u(25)},modalFont,rgb(176,174,194),0x8824)
			if selectedChoice{
				drawNativeIcon(d.DC,"check",int32(x+int(width)-u(34)),int32(y+u(20)),int32(u(24)),rgb(147,224,184),fill)
			}else if choice.ID==221||choice.ID==224{
				drawSurfaceText(d.DC,"○",uiRect{x+int(width)-u(31),y,u(20),int(height)},modalButtonFont,rgb(176,174,194),0x825)
			}else{drawSurfaceText(d.DC,"›",uiRect{x+int(width)-u(31),y,u(20),int(height)},modalButtonFont,rgb(176,174,194),0x825)}
			return 1
		}
		var buf [128]uint16
		user.NewProc("GetWindowTextW").Call(d.Hwnd, uintptr(unsafe.Pointer(&buf[0])), 128)
		old, _, _ := gdi.NewProc("SelectObject").Call(d.DC, modalButtonFont)
		gdi.NewProc("SetBkMode").Call(d.DC, 1)
		fg:=rgb(242,240,249)
		if modalCompact&&isChoice&&choice.ID==283{
			if choice.Title=="Скопировано"{fg=rgb(101,214,163)}else if choice.Title=="Не скопировано"{fg=rgb(235,193,123)}
		}
		gdi.NewProc("SetTextColor").Call(d.DC, fg)
		r := d.Rect
		user.NewProc("DrawTextW").Call(d.DC, uintptr(unsafe.Pointer(&buf[0])), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x825)
		gdi.NewProc("SelectObject").Call(d.DC, old)
		runtime.KeepAlive(buf)
		return 1
	}
	v, _, _ := def.Call(h, m, w, l)
	return v
}

func makeModalFont(size, weight int) uintptr {
	face, _ := syscall.UTF16PtrFromString("Segoe UI")
	f, _, _ := gdi.NewProc("CreateFontW").Call(uintptr(-size), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 6, 0, uintptr(unsafe.Pointer(face)))
	runtime.KeepAlive(face)
	return f
}
func modalChild(h uintptr, cls, label string, x, y, w, height, id int, style, font uintptr) uintptr {
	c, _ := syscall.UTF16PtrFromString(cls)
	if cls == "BUTTON" || cls == "STATIC" {
		label = launcherLines(label)
	}
	t, _ := syscall.UTF16PtrFromString(label)
	v, _, _ := create.Call(0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), style|0x50000000, uintptr(x), uintptr(y), uintptr(w), uintptr(height), h, uintptr(id), 0, 0)
	runtime.KeepAlive(c)
	runtime.KeepAlive(t)
	if v != 0 {
		send.Call(v, 0x30, font, 1)
	}
	return v
}

func showStyledMessage(s string, flags uintptr, choices ...modalChoice) (uintptr, bool) {return showNativeDialog(s,flags,choices,nil)}
func showNativeDialog(s string, flags uintptr, choices []modalChoice, fields []modalField) (uintptr,bool){
	if hwnd == 0 || modalWindow != 0 || backgroundBrush == 0 {
		return 0, false
	}
	instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	cls, _ := syscall.UTF16PtrFromString("iMorphStyledMessage106")
	if !modalClassReady {
		cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
		c := wc{Instance: instance, Cursor: cursor, Background: backgroundBrush, Proc: syscall.NewCallback(modalProc), Class: uintptr(unsafe.Pointer(cls))}
		c.Size = uint32(unsafe.Sizeof(c))
		v, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&c)))
		runtime.KeepAlive(cls)
		if v == 0 {
			return 0, false
		}
		modalClassReady = true
	}
	confirm := flags&15 == 4
	modalCompact=flags&0x4000!=0
	modalStructured=false
	modalDiscordChoice=flags&0x2000!=0
	modalFieldValues=nil
	defer func(){modalDiscordChoice=false;modalChoices=nil;modalOrder=nil;modalFieldHandles=nil;modalCompact=false;modalStructured=false}()
	sourceMessage := s
	title, positive, negative := "iMorph Launcher", "Понятно", "Отмена"
	modalTone = rgb(147, 181, 255)
	switch flags & 0xf0 {
	case 0x10:
		title = "Не удалось выполнить действие"
		modalTone = rgb(248, 112, 127)
	case 0x30:
		title = "Обрати внимание"
		modalTone = rgb(245, 194, 104)
	case 0x40:
		title = "Информация"
		if head, body, ok := strings.Cut(s, "\r\n\r\n"); ok && (head == "История обновлений" || head=="Памятка iMorph" || head=="Подробнее") {
			title, s = head, body
		}
	}
	if confirm {
		title, positive = "Подтверждение", "Продолжить"
		if head, body, ok := strings.Cut(s, "\r\n\r\n"); ok && len([]rune(head)) <= 70 && strings.HasSuffix(head, "?") {
			title, s = head, body
		}
		if strings.HasPrefix(title, "Установить обновление") {
			positive = "Установить"
		}
		if strings.HasPrefix(title, "Восстановить") {
			positive = "Восстановить"
		}
	}
	if modalDiscordChoice {title,positive,negative="Discord","Открыть релизы","Изменить канал"}
	if len(choices)>0{title,positive="Установка iMorph","Закрыть";confirm=false;if head,body,ok:=strings.Cut(s,"\r\n\r\n");ok{title,s=head,body}}
	if len(fields)>0{title,positive,negative=launcherText("Привязка Discord"),"Сохранить","Отмена";confirm=true}
	if translated := launcherText(sourceMessage); translated != sourceMessage {
		if s == sourceMessage {
			s = translated
		} else if head, body, ok := strings.Cut(translated, "\r\n\r\n"); ok {
			title, s = head, body
		}
	}
	title, s = launcherLines(title), launcherLines(s)
	scale := max(100, min(175, uiScale))
	px := func(n int) int { return n * scale / 100 }
	monitor, _, _ := user.NewProc("MonitorFromWindow").Call(hwnd, 2)
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if v, _, _ := user.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&mi))); v == 0 {
		return 0, false
	}
	workW, workH := int(mi.Work.Right-mi.Work.Left), int(mi.Work.Bottom-mi.Work.Top)
	if modalCompact&&modalDetailsModel!=nil{
		scale=min(scale,max(55,(workH-60)*100/535),max(55,(workW-40)*100/560))
	}else if len(choices)>0||len(fields)>0{scale=min(scale,max(55,(workH-60)*100/(240+76*len(choices)+65*len(fields))))}
	modalFont, modalHeadingFont, modalButtonFont = makeModalFont(px(16), 400), makeModalFont(px(23), 700), makeModalFont(px(16), 600)
	defer func() {
		for _, f := range []uintptr{modalFont, modalHeadingFont, modalButtonFont} {
			if f != 0 {
				gdi.NewProc("DeleteObject").Call(f)
			}
		}
	}()
	if modalFont == 0 || modalHeadingFont == 0 || modalButtonFont == 0 {
		return 0, false
	}
	width := min(px(560), workW-40)
	margin := px(24)
	if width < 200 {
		return 0, false
	}
	measure := func(str string, font uintptr) int {
		dc, _, _ := user.NewProc("GetDC").Call(hwnd)
		if dc == 0 {
			return px(80)
		}
		old, _, _ := gdi.NewProc("SelectObject").Call(dc, font)
		r := rect{Right: int32(width - margin*2)}
		t, _ := syscall.UTF16PtrFromString(str)
		user.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(t)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0xc10)
		gdi.NewProc("SelectObject").Call(dc, old)
		user.NewProc("ReleaseDC").Call(hwnd, dc)
		runtime.KeepAlive(t)
		return int(r.Bottom - r.Top)
	}
	titleH := max(px(32), measure(title, modalHeadingFont)+px(4))
	naturalH := max(px(44), measure(s, modalFont)+px(10))
	choiceHeight:=px(65)*len(fields)
	if !modalCompact{choiceHeight+=len(choices)*px(74)}
	if modalCompact&&modalDetailsModel!=nil&&width>=px(500)&&workH>=px(535)+40{
		modalStructured=true
		naturalH=px(304)
		choiceHeight+=px(60)
	}
	maxBody := max(px(48), workH-px(175)-titleH-choiceHeight)
	if modalStructured&&naturalH>maxBody{
		modalStructured=false
		choiceHeight-=px(60)
		naturalH=max(px(44),measure(s,modalFont)+px(10))
		maxBody=max(px(48),workH-px(175)-titleH-choiceHeight)
	}
	bodyH := min(naturalH, maxBody)
	height := margin + titleH + px(10) + bodyH + px(16) + choiceHeight + px(42) + margin
	const style = 0x80C80000 // owned popup, caption and system menu
	r := rect{Right: int32(width), Bottom: int32(height)}
	user.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&r)), style, 0, 1)
	ow, oh := int(r.Right-r.Left), int(r.Bottom-r.Top)
	var owner rect
	user.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&owner)))
	x := max(int(mi.Work.Left), min(int(mi.Work.Right)-ow, int(owner.Left+owner.Right)/2-ow/2))
	y := max(int(mi.Work.Top), min(int(mi.Work.Bottom)-oh, int(owner.Top+owner.Bottom)/2-oh/2))
	caption, _ := syscall.UTF16PtrFromString("iMorph Launcher")
	modalWindow, _, _ = create.Call(1, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(caption)), style, uintptr(x), uintptr(y), uintptr(ow), uintptr(oh), hwnd, 0, instance, 0)
	runtime.KeepAlive(cls)
	runtime.KeepAlive(caption)
	if modalWindow == 0 {
		return 0, false
	}
	h := modalWindow
	var dark uint32 = 1
	var corner uint32 = 2
	dwm := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if dwm.Find() == nil {
		dwm.Call(h, 20, uintptr(unsafe.Pointer(&dark)), 4)
		dwm.Call(h, 33, uintptr(unsafe.Pointer(&corner)), 4)
	}
	modalTitle = modalChild(h, "STATIC", title, margin, margin, width-2*margin, titleH, 0, 0x80, modalHeadingFont)
	bodyY := margin + titleH + px(10)
	if modalStructured{
		// Native owner-drawn static retains the readable text as its accessible name.
		modalBody=modalChild(h,"STATIC",s,margin,bodyY,width-2*margin,bodyH,285,0x0d,modalFont)
	}else if naturalH > bodyH {
		modalBody = modalChild(h, "EDIT", s, margin, bodyY, width-2*margin, bodyH, 103, 0x00210044|0x800, modalFont)
	} else {
		modalBody = modalChild(h, "STATIC", s, margin, bodyY, width-2*margin, bodyH, 0, 0x80, modalFont)
	}
	by := bodyY + bodyH + px(16)
	for _,field:=range fields{
		modalChild(h,"STATIC",field.Label,margin,by,width-2*margin,px(22),0,0x80,modalFont)
		ed:=modalChild(h,"EDIT",field.Value,margin,by+px(25),width-2*margin,px(32),104+len(modalFieldHandles),0x810080,modalFont)
		if ed==0{user.NewProc("DestroyWindow").Call(h);return 0,false}
		modalFieldHandles=append(modalFieldHandles,ed);modalOrder=append(modalOrder,ed);by+=px(65)
	}
	bw := (width - 2*margin - px(10)) / 2
	if len(choices)>0{
		modalChoices=make(map[uintptr]modalChoice)
		if modalCompact{
			footer:=len(choices)
			if modalStructured{
				footer--
				half:=(width-2*margin-px(10))/2
				modalChild(h,"STATIC","Источник обновлений",margin,by,half,px(20),0,0x80,modalFont)
				modalChild(h,"STATIC","Последняя проверка",width-margin-half,by,half,px(20),0,0x82,modalFont)
				modalChild(h,"STATIC",detailValue(modalDetailsModel.Checked),width-margin-half,by+px(25),half,px(24),0,0x82,modalFont)
				for _,choice:=range choices{if choice.ID==284{
					btn:=modalChild(h,"BUTTON",choice.Title,margin,by+px(21),px(146),px(30),int(choice.ID),0x1000b,modalButtonFont)
					if btn==0{user.NewProc("DestroyWindow").Call(h);return 0,false}
					modalChoices[btn]=choice;modalOrder=append(modalOrder,btn)
				}}
				by+=px(60)
			}
			bw=(width-2*margin-footer*px(10))/(footer+1)
			i:=0
			for _,choice:=range choices{
				if modalStructured&&choice.ID==284{continue}
				btn:=modalChild(h,"BUTTON",choice.Title,margin+i*(bw+px(10)),by,bw,px(42),int(choice.ID),0x1000b,modalButtonFont)
				if btn==0{user.NewProc("DestroyWindow").Call(h);return 0,false}
				modalChoices[btn]=choice;modalOrder=append(modalOrder,btn);i++
			}
		}else{
			for _,choice:=range choices{
				btn:=modalChild(h,"BUTTON",choice.Title,margin,by,width-2*margin,px(64),int(choice.ID),0x1000b,modalButtonFont)
				if btn==0{user.NewProc("DestroyWindow").Call(h);return 0,false}
				modalChoices[btn]=choice;modalOrder=append(modalOrder,btn);by+=px(74)
			}
		}
	}
	modalYes = modalChild(h, "BUTTON", positive, width-margin-bw, by, bw, px(42), 101, 0x1000b, modalButtonFont)
	modalNo = 0
	if confirm {
		modalNo = modalChild(h, "BUTTON", negative, margin, by, bw, px(42), 102, 0x1000b, modalButtonFont)
	}
	if modalTitle == 0 || modalBody == 0 || modalYes == 0 || (confirm && modalNo == 0) {
		user.NewProc("DestroyWindow").Call(h)
		return 0, false
	}
	modalResult = 1
	if len(choices)>0||len(fields)>0{modalOrder=append(modalOrder,modalYes);if modalNo!=0{modalOrder=append(modalOrder,modalNo)}}
	if confirm {
		modalResult = 7
	}
	previousFocus, _, _ := user.NewProc("GetFocus").Call()
	enable.Call(hwnd, 0)
	user.NewProc("ShowWindow").Call(h, 5)
	user.NewProc("SetForegroundWindow").Call(h)
	focus := modalYes
	if confirm {
		focus = modalNo
	}
	if len(modalFieldHandles)>0{focus=modalFieldHandles[0]}
	user.NewProc("SetFocus").Call(focus)
	for modalWindow != 0 {
		var m msg
		v, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(v) <= 0 {
			if v == 0 {
				user.NewProc("PostQuitMessage").Call(m.W)
			}
			if modalWindow != 0 {
				user.NewProc("DestroyWindow").Call(h)
			}
			break
		}
		if m.Message == 0x100 {
			if m.W == 27 {
				user.NewProc("SendMessageW").Call(h, 0x10, 0, 0)
				continue
			}
			if m.W==9&&len(modalOrder)>0{
				f,_,_:=user.NewProc("GetFocus").Call();idx:=0
				for i,button:=range modalOrder{if f==button{idx=i;break}}
				step:=1;if state,_,_:=user.NewProc("GetKeyState").Call(0x10);state&0x8000!=0{step=-1}
				user.NewProc("SetFocus").Call(modalOrder[(idx+step+len(modalOrder))%len(modalOrder)]);continue
			}
			if m.W == 9 && confirm {
				f, _, _ := user.NewProc("GetFocus").Call()
				if f == modalYes {
					user.NewProc("SetFocus").Call(modalNo)
				} else {
					user.NewProc("SetFocus").Call(modalYes)
				}
				continue
			}
			if m.W == 13 {
				f, _, _ := user.NewProc("GetFocus").Call()
				if len(fields)>0&&f!=modalNo{f=modalYes}else if _,ok:=modalChoices[f];!ok&&f != modalYes && f != modalNo {
					f = focus
				}
				send.Call(f, 0xf5, 0, 0)
				continue
			}
		}
		user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
	enable.Call(hwnd, 1)
	user.NewProc("SetActiveWindow").Call(hwnd)
	if child, _, _ := user.NewProc("IsChild").Call(hwnd, previousFocus); child != 0 && launcherControlAvailable(previousFocus) {
		user.NewProc("SetFocus").Call(previousFocus)
	}
	modalYes, modalNo, modalTitle, modalBody = 0, 0, 0, 0
	return modalResult, true
}

// Copy only on explicit request; the clipboard owns memory after SetClipboardData.
func copyDiagnostic(s string)bool{
	u,e:=syscall.UTF16FromString(s);if e!=nil{return false}
	h,_,_:=kernel.NewProc("GlobalAlloc").Call(2,uintptr(len(u)*2))
	if h==0{return false}
	owned:=true
	defer func(){if owned{kernel.NewProc("GlobalFree").Call(h)}}()
	p,_,_:=kernel.NewProc("GlobalLock").Call(h)
	if p==0{return false}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)),len(u)),u)
	kernel.NewProc("GlobalUnlock").Call(h)
	ok,_,_:=user.NewProc("OpenClipboard").Call(hwnd)
	if ok==0{return false}
	defer user.NewProc("CloseClipboard").Call()
	if ok,_,_:=user.NewProc("EmptyClipboard").Call();ok==0{return false}
	if ok,_,_:=user.NewProc("SetClipboardData").Call(13,h);ok==0{return false}
	owned=false
	return true
}

// Draw only when this modal is visible; no new animation or idle work.
func detailTone(tone string)uintptr{
	switch tone{case "ready":return rgb(101,214,163);case "update":return rgb(142,187,250);case "error":return rgb(239,136,152);default:return rgb(235,193,123)}
}
func drawDetailsPanel(d *drawItem,model detailsSummary){
	w,h:=int(d.Rect.Right-d.Rect.Left),int(d.Rect.Bottom-d.Rect.Top)
	if w<=0||h<=0{return}
	x,y:=int(d.Rect.Left),int(d.Rect.Top)
	u:=func(n int)int{return max(1,n*h/304)}
	bg,card:=rgb(24,24,36),rgb(36,36,48)
	muted,normal:=rgb(181,175,201),rgb(229,226,240)
	area:=rect{Left:d.Rect.Left,Top:d.Rect.Top,Right:d.Rect.Right,Bottom:d.Rect.Bottom}
	user.NewProc("FillRect").Call(d.DC,uintptr(unsafe.Pointer(&area)),backgroundBrush)
	status:=model.status()
	c:=detailTone(status.Tone)
	blitPixels(d.DC,int32(x),int32(y+u(4)),int32(u(44)),int32(u(44)),roundedPixels(u(44),u(44),float64(u(10)),dibColor(bg),dibColor(card),dibColor(card),false))
	drawNativeIcon(d.DC,status.Icon,int32(x+u(10)),int32(y+u(14)),int32(u(24)),c,card)
	drawSurfaceText(d.DC,status.Title,uiRect{x+u(56),y,w-u(56),u(24)},modalButtonFont,c,0x8824)
	drawSurfaceText(d.DC,status.Body,uiRect{x+u(56),y+u(25),w-u(56),u(39)},modalFont,muted,0x810)
	cardTop:=y+u(68);cardH:=h-u(68)
	blitPixels(d.DC,int32(x),int32(cardTop),int32(w),int32(cardH),roundedPixels(w,cardH,float64(u(12)),dibColor(bg),dibColor(card),dibColor(card),false))
	left,pad:=x+u(15),u(15)
	inner:=w-2*pad
	row:=func(yy int,label,value string,color uintptr){
		lw:=inner*46/100
		drawSurfaceText(d.DC,label,uiRect{left,y+u(yy),lw,u(23)},modalFont,muted,0x8824)
		drawSurfaceText(d.DC,value,uiRect{left+lw+u(6),y+u(yy),inner-lw-u(6),u(23)},modalFont,color,0x8826)
	}
	drawSurfaceText(d.DC,"World of Warcraft",uiRect{left,y+u(78),inner,u(22)},modalButtonFont,normal,0x8824)
	row(101,"Версия игры",detailValue(model.Game),normal)
	row(125,"Сборка",detailValue(model.Build),normal)
	line:=rect{Left:int32(left),Top:int32(y+u(154)),Right:int32(left+inner),Bottom:int32(y+u(154)+1)}
	br:=brush(rgb(57,56,71));if br!=0{user.NewProc("FillRect").Call(d.DC,uintptr(unsafe.Pointer(&line)),br);gdi.NewProc("DeleteObject").Call(br)}
	drawSurfaceText(d.DC,"iMorph",uiRect{left,y+u(161),inner/3,u(22)},modalButtonFont,normal,0x8824)
	drawSurfaceText(d.DC,model.variant(),uiRect{left+inner/3,y+u(161),inner-inner/3,u(22)},modalButtonFont,rgb(196,175,233),0x8826)
	installed:=model.Installed;if installed==""{installed="Не установлен"}
	row(185,"Установленная версия",installed,normal)
	row(209,"Доступная версия",detailValue(model.Latest),normal)
	files,ft:=model.integrity();row(233,"Целостность файлов",files,detailTone(ft))
	prep,pt:=model.readiness();row(257,"Состояние iMorph",prep,detailTone(pt))
}
