package main

import (
	"strings"
	"time"
)

// The audit file retains technical hashes, but the UI shows recent human-readable operations.
func auditSummary(raw string, limit int) string {
	if limit <= 0 {
		return ""
	}
	var rows []string
	for _, line := range strings.Split(raw, "\n") {
		fields := strings.Split(strings.TrimSpace(line), " | ")
		if len(fields) != 5 {
			continue
		}
		stamp, err := time.Parse(time.RFC3339, fields[0])
		if err != nil {
			continue
		}
		action := launcherText(fields[1])
		if addons, ok := strings.CutPrefix(fields[1], "Обновление аддонов: "); ok {
			action = launcherText("Обновление аддонов: ") + addons
		}
		rows = append(rows, stamp.Local().Format("02.01.2006 15:04")+" — "+action+"\r\n"+fields[2]+" / "+fields[3])
	}
	var out []string
	for i := len(rows) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, rows[i])
	}
	return strings.Join(out, "\r\n\r\n")
}

func backgroundMode(mode string, disabled, legacyCustom bool) string {
	switch mode {case "original","global","individual","off":return mode}
	if disabled{return "off"}
	if legacyCustom{return "individual"}
	return "original"
}
func artworkKey(mode,id string,available,ignored map[string]bool)string{
	switch mode{
	case "off":return ""
	case "global":if available["global"]{return "global"}
	case "individual":if available["custom-"+id]&&!ignored[id]{return "custom-"+id}
	}
	return id
}

func artworkModeLabel(mode string) string {
	switch mode {
	case "global": return "Общий фон"
	case "individual": return "Индивидуальные фоны"
	case "off": return "Без изображения"
	default: return "Тематические фоны"
	}
}
func individualArtworkLabel(saved, ignored bool) string {
	if saved && !ignored {return "Пользовательский фон"}
	if saved && ignored {return "Оригинальный фон · свой сохранён"}
	return "Оригинальный фон"
}
