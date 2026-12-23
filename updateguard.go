package main

import (
	"errors"
	"strings"
)

// Only a positive OS-level result allows replacing the external files.
func processGuardResult(output string, commandErr error) error {
	if commandErr != nil {
		return errors.New("Не удалось проверить, используется ли iMorph. Закрой WoW и повтори установку")
	}
	switch strings.TrimSpace(output) {
	case "CLEAR":
		return nil
	case "RUNNER":
		return errors.New("iMorph ещё запускается. Дождись завершения запуска или закрой его и повтори установку")
	case "LOADED":
		return errors.New("iMorph уже загружен в WoW. Закрой игру и повтори установку")
	default:
		return errors.New("Не удалось проверить, используется ли iMorph. Закрой WoW и повтори установку")
	}
}

func updateFailure(reason, backup string) string {
	if backup == "" {
		return reason
	}
	return reason + "\r\n\r\nРезервная копия: " + backup
}
