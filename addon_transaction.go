package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const addonJournalName = ".imorph-addons-pending.json"
const addonBackupDir = "iMorphLauncherBackups"
const addonStagePrefix = ".imorph-addon-stage-"

// Paths in the journal are restricted to recognized names relative to Interface.
// An empty Stage describes an inactive addon being moved out of AddOns.
type addonChange struct {
	Name, Stage, Backup string
	Files               map[string]string
}

type addonTransaction struct {
	Schema  int
	Changes []addonChange
}

func addonJournalPath(root string) string {
	return filepath.Join(filepath.Dir(root), addonJournalName)
}

func addonRecoveryNeeded(root string) (bool, error) {
	_, err := os.Lstat(addonJournalPath(root))
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

func removeEmptyAddonDirectory(path string) {
	info, err := os.Lstat(path)
	if err == nil && info.IsDir() && info.Mode()&(os.ModeSymlink|os.ModeIrregular) == 0 {
		_ = os.Remove(path)
	}
}

func (tx addonTransaction) validate() error {
	if tx.Schema != 1 || len(tx.Changes) == 0 || len(tx.Changes) > 3 {
		return errors.New(localized("неподдерживаемый журнал аддонов", "unsupported addon journal"))
	}
	names, stages := map[string]bool{}, map[string]bool{}
	entryCount := 0
	for _, change := range tx.Changes {
		name := strings.ToLower(change.Name)
		switch name {
		case "imorph", "imorphnet", "imorphmenu":
		default:
			return errors.New(localized("неизвестный аддон в журнале", "unknown addon in the journal"))
		}
		if !safeRel(change.Name) || names[name] {
			return errors.New(localized("повторяющийся или недопустимый аддон в журнале", "duplicate or invalid addon in the journal"))
		}
		names[name] = true
		if change.Stage == "" {
			prefix := change.Name + "-inactive-"
			parts := strings.Split(change.Backup, "/")
			if len(change.Files) != 0 || !safeRel(change.Backup) || len(parts) != 3 ||
				!strings.HasPrefix(parts[1], prefix) || len(parts[1]) <= len(prefix) ||
				parts[0] != addonBackupDir || parts[2] != change.Name {
				return errors.New(localized("недопустимая резервная копия неактивного аддона", "invalid backup path for the inactive addon"))
			}
			continue
		}
		stage := strings.ToLower(change.Stage)
		if !safeRel(change.Stage) || !strings.HasPrefix(change.Stage, addonStagePrefix) ||
			len(stage) <= len(addonStagePrefix) || strings.Contains(stage, "/") || stages[stage] {
			return errors.New(localized("недопустимая временная папка аддона", "invalid addon staging folder"))
		}
		stages[stage] = true
		wantBackup := addonBackupDir + "/" + change.Name + "-" + strings.TrimPrefix(change.Stage, addonStagePrefix)
		if change.Backup != "" && change.Backup != wantBackup {
			return errors.New(localized("недопустимая резервная копия аддона", "invalid addon backup path"))
		}
		entryCount += len(change.Files)
		if len(change.Files) == 0 || entryCount > maxArchiveEntries {
			return errors.New(localized("недопустимый размер списка файлов аддонов", "addon file count is out of bounds"))
		}
		toc := false
		seen := map[string]bool{}
		for path, sum := range change.Files {
			key := strings.ToLower(path)
			digest, err := hex.DecodeString(sum)
			if !safeRel(path) || seen[key] || err != nil || len(digest) != sha256.Size {
				return errors.New(localized("недопустимый файл аддона в журнале", "invalid addon file in the journal"))
			}
			seen[key] = true
			toc = toc || key == name+".toc"
		}
		if !toc {
			return errors.New(localized("в журнале отсутствует файл .toc", "the journal is missing a .toc file"))
		}
	}
	return nil
}

func (tx *addonTransaction) record(root string, change addonChange) error {
	next := addonTransaction{Schema: 1, Changes: append(tx.Changes, change)}
	if err := next.validate(); err != nil {
		return err
	}
	data, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if len(data) > maxPendingBytes {
		return errors.New(localized("журнал аддонов слишком большой", "the addon journal is too large"))
	}
	if err := atomicDataFile(addonJournalPath(root), data); err != nil {
		return err
	}
	*tx = next
	return nil
}

type addonUndo struct {
	dest, backup, stage string
	moveNew, restoreOld bool
}

func (change addonChange) undoPlan(root string) (addonUndo, error) {
	undo := addonUndo{dest: filepath.Join(root, change.Name)}
	destExists, err := dirExists(undo.dest)
	if err != nil {
		return undo, err
	}
	if change.Backup != "" {
		undo.backup = filepath.Join(filepath.Dir(root), filepath.FromSlash(change.Backup))
		undo.restoreOld, err = dirExists(undo.backup)
		if err != nil {
			return undo, err
		}
		if undo.restoreOld {
			toc, err := os.Lstat(filepath.Join(undo.backup, change.Name+".toc"))
			if err != nil || !toc.Mode().IsRegular() {
				return undo, fmt.Errorf(localized("не удалось подтвердить резервную копию %s", "could not verify backup %s"), undo.backup)
			}
		} else if !destExists {
			return undo, fmt.Errorf(localized("не найдены аддон %s и его копия %s", "addon %s and its backup %s were not found"), undo.dest, undo.backup)
		}
	}
	if change.Stage == "" {
		if destExists && undo.restoreOld {
			return undo, fmt.Errorf(localized("папка %s занята, прежний аддон сохранён: %s", "folder %s is occupied; the previous addon is saved at %s"), undo.dest, undo.backup)
		}
		return undo, nil
	}
	undo.stage = filepath.Join(filepath.Dir(root), change.Stage)
	stageExists, err := dirExists(undo.stage)
	if err != nil {
		return undo, err
	}
	if undo.restoreOld && !destExists && !stageExists {
		return undo, fmt.Errorf(localized("не найдена временная папка аддона: %s", "addon staging folder was not found: %s"), undo.stage)
	}
	if destExists && (change.Backup == "" || undo.restoreOld) {
		if stageExists || !exactManagedTree(undo.dest, change.Files) {
			return undo, fmt.Errorf(localized("не удалось подтвердить новые файлы: %s", "could not verify the new files: %s"), undo.dest)
		}
		undo.moveNew = true
	} else if destExists && !stageExists {
		// The old folder has not been parked or has already been restored
		// only when the staged successor is still outside AddOns.
		return undo, fmt.Errorf(localized("не найдены временные файлы и резервная копия для %s", "the staged files and backup for %s were not found"), undo.dest)
	}
	return undo, nil
}

// Recover in reverse order. A moved-aside successor stays at its original
// stage path until the journal is removed, so a second interruption is safe.
// The caller holds the installation lease and checks game closure at runtime.
func recoverAddons(root string) (bool, error) {
	path := addonJournalPath(root)
	data, exists, err := readOrdinaryFile(path, maxPendingBytes)
	if err != nil || !exists {
		return exists, err
	}
	var tx addonTransaction
	if err := json.Unmarshal(data, &tx); err != nil {
		return true, fmt.Errorf(localized("повреждён журнал аддонов %s: %w", "addon journal %s is invalid: %w"), path, err)
	}
	if err := tx.validate(); err != nil {
		return true, fmt.Errorf("%s: %w", path, err)
	}
	plans := make([]addonUndo, len(tx.Changes))
	for i, change := range tx.Changes {
		plans[i], err = change.undoPlan(root)
		if err != nil {
			return true, fmt.Errorf(localized("журнал сохранён в %s: %w", "journal retained at %s: %w"), path, err)
		}
	}
	for i := len(plans) - 1; i >= 0; i-- {
		plan := plans[i]
		if plan.moveNew {
			if err := os.Rename(plan.dest, plan.stage); err != nil {
				return true, fmt.Errorf(localized("не удалось убрать новые файлы %s: %w", "could not move the new files from %s: %w"), plan.dest, err)
			}
		}
		if plan.restoreOld {
			if err := os.Rename(plan.backup, plan.dest); err != nil {
				return true, fmt.Errorf(localized("не удалось вернуть аддон из %s: %w", "could not restore the addon from %s: %w"), plan.backup, err)
			}
		}
	}
	if err := os.Remove(path); err != nil {
		return true, fmt.Errorf(localized("не удалось завершить восстановление %s: %w", "could not finish recovery of %s: %w"), path, err)
	}
	for i, plan := range plans {
		if plan.stage != "" {
			_ = discardManagedTree(plan.stage, tx.Changes[i].Files)
		} else {
			removeEmptyAddonDirectory(filepath.Dir(plan.backup))
		}
	}
	removeEmptyAddonDirectory(filepath.Join(filepath.Dir(root), addonBackupDir))
	return true, nil
}
