//go:build windows

package main

import (
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestLocalizedTextFitsWindowsDPI(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous := appLanguage
	defer func() { appLanguage = previous }()
	dc, _, _ := user.NewProc("GetDC").Call(0)
	if dc == 0 {
		t.Fatal("Windows GDI device context unavailable")
	}
	defer user.NewProc("ReleaseDC").Call(0, dc)
	defer func() {
		for _, handle := range []uintptr{uiFont, headingFont, statusFont, buttonFont, primaryFont, expansionFont} {
			gdi.NewProc("DeleteObject").Call(handle)
		}
		uiFont, headingFont, statusFont, buttonFont, primaryFont, expansionFont, uiScale = 0, 0, 0, 0, 0, 0, 0
	}()

	for _, language := range []uiLanguage{russian, english} {
		appLanguage = language
		for _, dpi := range []int{96, 120, 144, 168, 192} {
			t.Run(fmt.Sprintf("%s/%d%%", language, dpi*100/96), func(t *testing.T) {
				for _, work := range [][2]int{{1366, 728}, {1920, 1040}, {2560, 1400}} {
					width, height := fixedWindowSize(dpi, work[0], work[1])
					shell := makeShellLayout(width-16*dpi/96, height-39*dpi/96, 0, dpi)
					content := shell.content
					setScaledFonts(content.scale)
					if uiFont == 0 {
						t.Fatal("launcher fonts unavailable")
					}
					checkButton := func(label string, bounds uiRect, icon bool) {
						t.Helper()
						padding := 16
						if icon {
							padding += 30
						}
						assertWindowsTextFits(t, dc, buttonFont, launcherText(label), bounds.W-padding*content.scale/100, bounds.H, false)
					}
					checkButton("Главная", shell.home, true)
					checkButton("Настройки", shell.settings, true)
					checkButton("Закрывать после запуска", content.place(settingsSections[0].Rows[0]), false)
					for _, mode := range []string{"original", "global", "individual", "off"} {
						checkButton(launcherText("Оформление · ")+launcherText(artworkModeLabel(mode)), content.place(settingsSections[0].Rows[1]), true)
					}
					checkButton(localized("Язык · Русский", "Language · English"), content.place(settingsSections[0].Rows[2]), false)
					checkButton("Проверить обновления лаунчера", content.place(settingsSections[2].Rows[1]), true)
					title := content.place(uiRect{38, 211, 568, 38})
					body := content.place(uiRect{42, 250, 560, 42})
					button := content.place(uiRect{40, 384, 564, 46})
					assertWindowsTextFits(t, dc, statusFont, launcherText("Проверка ZIP-архива"), title.W, title.H, false)
					checkButton("Отменить проверку", button, true)
					for _, view := range []View{
						viewFor("", "", "", false, false, false, false, false),
						viewFor("1.2.3.4", "1.2.3.4", "5.6.7", true, true, true, true, false),
						viewFor("1.2.3.4", "", "", false, false, true, false, false),
						addonPreparationView(),
					} {
						assertWindowsTextFits(t, dc, statusFont, launcherText(view.Title), title.W, title.H, false)
						assertWindowsTextFits(t, dc, uiFont, launcherText(view.Body), body.W, body.H, true)
						checkButton(view.Button, button, true)
					}
				}

				for _, check := range []struct {
					text string
					w, h int
					wrap bool
				}{
					{setupWelcomeBody(), 550, 155, true},
					{setupOptionsBody(), 550, 66, true},
					{setupDoneBody(`C:\Games\iMorph Launcher`), 550, 155, true},
					{setupText("< Назад"), 91, 34, false},
					{setupText("Далее >"), 91, 34, false},
					{setupText("Установить"), 91, 34, false},
					{setupText("Отмена"), 91, 34, false},
					{setupText("Готово"), 91, 34, false},
				} {
					font := makeSetupMetricFont(t, 18*dpi/96)
					assertWindowsTextFits(t, dc, font, check.text, check.w*dpi/96, check.h*dpi/96, check.wrap)
					gdi.NewProc("DeleteObject").Call(font)
				}
			})
		}
	}
}

func makeSetupMetricFont(t *testing.T, height int) uintptr {
	t.Helper()
	face, _ := syscall.UTF16PtrFromString("Segoe UI")
	font, _, _ := gdi.NewProc("CreateFontW").Call(uintptr(height), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
	runtime.KeepAlive(face)
	if font == 0 {
		t.Fatal("setup font unavailable")
	}
	return font
}

func assertWindowsTextFits(t *testing.T, dc, font uintptr, text string, width, height int, wrap bool) {
	t.Helper()
	old, _, _ := gdi.NewProc("SelectObject").Call(dc, font)
	defer gdi.NewProc("SelectObject").Call(dc, old)
	value, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		t.Fatal(err)
	}
	bounds := rect{Right: int32(width)}
	flags := uintptr(0xc20) // DT_CALCRECT | DT_NOPREFIX | DT_SINGLELINE
	if wrap {
		flags = 0xc10 // DT_CALCRECT | DT_NOPREFIX | DT_WORDBREAK
	}
	measured, _, _ := user.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(value)), ^uintptr(0), uintptr(unsafe.Pointer(&bounds)), flags)
	runtime.KeepAlive(value)
	if measured == 0 || int(bounds.Right) > width || int(bounds.Bottom) > height {
		t.Errorf("text needs %dx%d in %dx%d: %q", bounds.Right, bounds.Bottom, width, height, text)
	}
}
