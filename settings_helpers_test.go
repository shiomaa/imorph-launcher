package main

import (
	"strings"
	"testing"
)

func TestAuditSummary(t *testing.T) {
	raw := "bad line\r\n2026-12-20T04:16:00Z | Регистрация | iMorph 1.5.388 | WoW 12.1.7.71586 | website\r\nabc iMorph.dll\r\n2026-12-22T10:00:00Z | Установка | iMorph 1.5.390 | WoW 12.1.7.71586 | website\r\nBackup: C:\\Backup\r\n"
	s := auditSummary(raw, 1)
	if !strings.Contains(s, "1.5.390") || strings.Contains(s, "1.5.388") || strings.Contains(s, "Backup") {
		t.Fatal(s)
	}
	s = auditSummary(raw, 2)
	if !strings.Contains(s, "1.5.388") || strings.Index(s, "1.5.390") > strings.Index(s, "1.5.388") {
		t.Fatal(s)
	}
	if auditSummary("corrupt", 2) != "" || auditSummary(raw, 0) != "" {
		t.Fatal("empty result expected")
	}
}

func TestBackgroundModes(t *testing.T){
	a:=map[string]bool{"global":true,"custom-retail":true}
	for _,c:=range []struct{mode,id,want string}{
		{"original","retail","retail"},{"global","retail","global"},{"global","forever","global"},
		{"individual","retail","custom-retail"},{"individual","forever","forever"},{"off","retail",""},
	}{if got:=artworkKey(c.mode,c.id,a,nil);got!=c.want{t.Fatal(c,got)}}
	if artworkKey("individual","retail",a,map[string]bool{"retail":true})!="retail"{t.Fatal("individual reset")}
	if backgroundMode("",false,true)!="individual"||backgroundMode("",true,true)!="off"||backgroundMode("",false,false)!="original"{t.Fatal("legacy migration")}
}

func TestArtworkLabels(t *testing.T) {
	for mode,want:=range map[string]string{"original":"Тематические фоны","global":"Общий фон","individual":"Индивидуальные фоны","off":"Без изображения"}{
		if artworkModeLabel(mode)!=want{t.Fatal(mode)}
	}
	if individualArtworkLabel(true,true)!="Оригинальный фон · свой сохранён"||individualArtworkLabel(true,false)!="Пользовательский фон"||individualArtworkLabel(false,false)!="Оригинальный фон"{t.Fatal("individual reset status")}
}
