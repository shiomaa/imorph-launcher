//go:build windows

package main

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// Every launcher and setup uses the same fixed machine-wide data root.
// Do not change this name with the release version or executable location.
const installationLockName = `Global\shiomaa.iMorphLauncher.GamingTools.82f18a30`

var errInstallationBusy = diagnosticError("Лаунчер или установщик уже открыт. Закрой его перед повторным запуском.")
var installationKernel = syscall.NewLazyDLL("kernel32.dll")

// The named mutex is used as an existence lease, not a thread-owned mutex.
// Creation is atomic; the handle is not inheritable. No waiting, lock file,
// background task, or thread affinity is needed. A crashed process loses its
// handle automatically. A colliding or inaccessible object fails closed.
func acquireInstallationLease(name string) (func(), error) {
	p, e := syscall.UTF16PtrFromString(name)
	if e != nil {
		return nil, e
	}
	h, _, last := installationKernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
	if h == 0 {
		return nil, fmt.Errorf(diagnosticText("Не удалось получить системную блокировку лаунчера: %w"), last)
	}
	if last == syscall.Errno(183) { // ERROR_ALREADY_EXISTS
		installationKernel.NewProc("CloseHandle").Call(h)
		return nil, errInstallationBusy
	}
	var once sync.Once
	return func() {
		once.Do(func() { installationKernel.NewProc("CloseHandle").Call(h) })
	}, nil
}
