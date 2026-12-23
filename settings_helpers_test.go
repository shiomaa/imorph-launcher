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
