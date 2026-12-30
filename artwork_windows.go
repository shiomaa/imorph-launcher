//go:build windows

package main

import (
	"fmt"
	"net/url"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

func readArtworkWindows(raw string)([]byte,error){
	u,e:=url.Parse(raw)
	if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||u.Fragment!=""||(u.Hostname()!="bnetcmsus-a.akamaihd.net"&&u.Hostname()!="nie.res.netease.com"){return nil,fmt.Errorf("%s", diagnosticText("Неподдерживаемый источник изображения"))}
	api:=syscall.NewLazyDLL("wininet.dll")
	open:=api.NewProc("InternetOpenW")
	closeHandle:=api.NewProc("InternetCloseHandle")
	agent,_:=syscall.UTF16PtrFromString("iMorph Launcher artwork")
	session,_,err:=open.Call(uintptr(unsafe.Pointer(agent)),0,0,0,0)
	runtime.KeepAlive(agent)
	if session==0{return nil,fmt.Errorf("WinINet: %v",err)}
	defer closeHandle.Call(session)
	ms:=uint32(10000)
	for _,option:=range []uintptr{2,5,6}{
		api.NewProc("InternetSetOptionW").Call(session,option,uintptr(unsafe.Pointer(&ms)),4)
	}
	address,_:=syscall.UTF16PtrFromString(raw)
	headers,_:=syscall.UTF16FromString("Accept: image/png,image/jpeg\r\n")
	started:=time.Now()
	// SECURE | NO_AUTO_REDIRECT | NO_COOKIES | NO_AUTH | NO_UI.
	h,_,err:=api.NewProc("InternetOpenUrlW").Call(session,uintptr(unsafe.Pointer(address)),uintptr(unsafe.Pointer(&headers[0])),uintptr(len(headers)-1),0x00800000|0x00200000|0x00080000|0x00040000|0x00000200,0)
	runtime.KeepAlive(address);runtime.KeepAlive(headers)
	if h==0{return nil,fmt.Errorf("WinINet: %v",err)}
	defer closeHandle.Call(h)
	var status uint32
	n:=uint32(4)
	ok,_,err:=api.NewProc("HttpQueryInfoW").Call(h,19|0x20000000,uintptr(unsafe.Pointer(&status)),uintptr(unsafe.Pointer(&n)),0)
	if ok==0||status!=200{return nil,fmt.Errorf("WinINet: HTTP %d (%v)",status,err)}
	out:=make([]byte,0,256<<10)
	buf:=make([]byte,32<<10)
	read:=api.NewProc("InternetReadFile")
	for {
		if time.Since(started)>60*time.Second{return nil,fmt.Errorf("%s", diagnosticText("WinINet: истекло время загрузки"))}
		var got uint32
		ok,_,err:=read.Call(h,uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)),uintptr(unsafe.Pointer(&got)))
		if ok==0{return nil,fmt.Errorf("WinINet: %v",err)}
		if got==0{break}
		if int(got)>len(buf)||len(out)+int(got)>maxArtBytes{return nil,fmt.Errorf("%s", diagnosticText("Изображение больше 24 МБ"))}
		out=append(out,buf[:int(got)]...)
	}
	if decodeArtwork(out)==nil{return nil,fmt.Errorf("%s", diagnosticText("Сервер не вернул корректный PNG/JPEG"))}
	return out,nil
}
