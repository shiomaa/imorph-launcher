package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Only known in-game addon directories with a matching top-level TOC in the
// verified archive are eligible. Never infer addon contents from the EXE/DLL.
type addonSpec struct {
	name  string
	files map[string]string
}

func addonSpecs(manifest map[string]string) ([]addonSpec, error) {
	var out []addonSpec
	for _, name := range []string{"iMorph", "iMorphNet", "iMorphMenu"} {
		var prefix string
		for _, n := range sortedNames(manifest) {
			if strings.EqualFold(n, name+"/"+name+".toc") {
				prefix = strings.Split(n, "/")[0] + "/"
				break
			}
		}
		if prefix == "" {
			continue
		}
		spec := addonSpec{name: strings.TrimSuffix(prefix, "/"), files: map[string]string{}}
		for n, sum := range manifest {
			if !strings.HasPrefix(strings.ToLower(n), strings.ToLower(prefix)) {
				continue
			}
			rel := n[len(prefix):]
			if !safeRel(n) || !safeRel(rel) {
				return nil, fmt.Errorf(diagnosticText("недопустимый путь аддона: %s"), n)
			}
			// A WoW addon does not require native Windows executable files.
			switch strings.ToLower(filepath.Ext(rel)) {
			case ".dll", ".exe", ".sys", ".bat", ".cmd", ".ps1", ".vbs", ".msi", ".scr", ".com", ".lnk", ".url":
				return nil, fmt.Errorf(diagnosticText("неожиданный исполняемый файл в аддоне: %s"), n)
			}
			spec.files[rel] = sum
		}
		out = append(out, spec)
	}
	return out, nil
}

func retailAddonRoot(wow string) (string, error) {
	root := filepath.Dir(wow)
	if e:=ordinaryDirectory(root,false);e!=nil{return "",e}
	if _, ok := profileForPath(wow); !ok {
		return "", fmt.Errorf("%s", diagnosticText("выбери исполняемый файл в папке поддерживаемого клиента WoW"))
	}
	if st, e := os.Stat(wow); e != nil || !st.Mode().IsRegular() {
		return "", fmt.Errorf("%s", diagnosticText("не найден Wow.exe"))
	}
	addons := filepath.Join(root, "Interface", "AddOns")
	if err := ordinaryDirectory(addons, true); err != nil {
		return "", err
	}
	return addons, nil
}

// Detect missing or changed managed files. Unrecognized or incomplete folders are not overwritten.
func missingAddons(root string, specs []addonSpec) ([]addonSpec, error) {
	var missing []addonSpec
	for _, spec := range specs {
		dest := filepath.Join(root, spec.name)
		st, e := os.Lstat(dest)
		if os.IsNotExist(e) {
			missing = append(missing, spec)
			continue
		}
		if e != nil {
			return nil, e
		}
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf(diagnosticText("проверь существующую папку %s"), dest)
		}
		toc := filepath.Join(dest, spec.name+".toc")
		// Support casing that differs between directory name and TOC on Windows.
		st, e = os.Lstat(toc)
		if e != nil || !st.Mode().IsRegular() {
			return nil, fmt.Errorf(diagnosticText("в существующей папке %s нет обычного файла .toc; она не изменена"), dest)
		}
		same, e := addonMatches(dest, spec)
		if e != nil {
			return nil, e
		}
		if !same {
			missing = append(missing, spec)
		}
	}
	return missing, nil
}

// Verify managed files without following symlinks. Extra files do not force an update.
func addonMatches(root string, spec addonSpec) (bool, error) {
	if e:=ordinaryDirectory(root,false);e!=nil{return false,e}
	same := true
	for _, n := range sortedNames(spec.files) {
		path := root
		absent := false
		for i, part := range strings.Split(n, "/") {
			path = filepath.Join(path, part)
			st, e := os.Lstat(path)
			if os.IsNotExist(e) {
				absent = true
				break
			}
			if e != nil {
				return false, e
			}
			if st.Mode()&os.ModeSymlink != 0 {
				return false, fmt.Errorf(diagnosticText("ссылка в папке аддона: %s"), path)
			}
			if i < len(strings.Split(n, "/"))-1 && !st.IsDir() {
				return false, fmt.Errorf(diagnosticText("необычный путь: %s"), path)
			}
			if i == len(strings.Split(n, "/"))-1 && !st.Mode().IsRegular() {
				return false, fmt.Errorf(diagnosticText("необычный файл: %s"), path)
			}
		}
		if absent {
			same = false
			continue
		}
		f, e := os.Open(path)
		if e != nil {
			return false, e
		}
		h := sha256.New()
		_, e = io.Copy(h, f)
		f.Close()
		if e != nil {
			return false, e
		}
		if !strings.EqualFold(fmt.Sprintf("%x", h.Sum(nil)), spec.files[n]) {
			same = false
		}
	}
	return same, nil
}

// Stage verified files on the game volume. Replace only recognized addon folders.
// Existing folders are parked outside AddOns until verified success. Unknown or modified copies are retained. WTF is untouched.
func syncAddons(source, wow string, manifest map[string]string, previous ...map[string]string) ([]string, error) {
	specs, e := addonSpecs(manifest)
	if e != nil || len(specs) == 0 {
		return nil, e
	}
	if e = checkManifest(source, manifest); e != nil {
		return nil, e
	}
	root, e := retailAddonRoot(wow)
	if e != nil {
		return nil, e
	}
	if _, err := recoverAddons(root); err != nil {
		return nil, err
	}
	missing, err := missingAddons(root, specs)
	if err != nil {
		return nil, err
	}
	conflicts, err := conflictingAddons(root, specs)
	if err != nil {
		return nil, err
	}
	if len(missing) == 0 && len(conflicts) == 0 {
		return nil, nil
	}
	if err := ensureOrdinaryDirectory(root); err != nil {
		return nil, err
	}

	var tx addonTransaction
	var installed []string
	abort := func(cause error) ([]string, error) {
		_, err := recoverAddons(root)
		return nil, errors.Join(cause, err)
	}
	for _, dest := range conflicts {
		if err := parkConflictingAddon(root, dest, &tx); err != nil {
			return abort(err)
		}
	}
	for _, spec := range missing {
		if err := installOneAddon(source, root, spec, &tx); err != nil {
			return abort(err)
		}
		installed = append(installed, spec.name)
	}
	if err := os.Remove(addonJournalPath(root)); err != nil {
		return abort(err)
	}
	if len(installed) == 0 {
		installed = append(installed, specs[0].name)
	}
	// The journal is committed before cleaning verified backups. A crash
	// during cleanup can leave copies but cannot undo the successful install.
	for _, change := range tx.Changes {
		if change.Backup == "" {
			continue
		}
		backup := filepath.Join(filepath.Dir(root), filepath.FromSlash(change.Backup))
		for _, m := range append(previous, manifest) {
			known, err := addonSpecs(m)
			if err != nil {
				continue
			}
			removed := false
			for _, spec := range known {
				if strings.EqualFold(spec.name, change.Name) && discardManagedTree(backup, spec.files) {
					removed = true
					break
				}
			}
			if removed {
				if change.Stage == "" {
					removeEmptyAddonDirectory(filepath.Dir(backup))
				}
				break
			}
		}
	}
	removeEmptyAddonDirectory(filepath.Join(filepath.Dir(root), addonBackupDir))
	return installed, nil
}

func installOneAddon(source, root string, spec addonSpec, tx *addonTransaction) error {
	stage, e := os.MkdirTemp(filepath.Dir(root), addonStagePrefix)
	if e != nil {
		return e
	}
	keepStage:=false
	defer func(){if !keepStage{_ = os.RemoveAll(stage)}}()
	for _, n := range sortedNames(spec.files) {
		target := filepath.Join(stage, filepath.FromSlash(n))
		if e = os.MkdirAll(filepath.Dir(target), 0755); e != nil {
			return e
		}
		r, e := os.Open(filepath.Join(source, spec.name, filepath.FromSlash(n)))
		if e != nil {
			return e
		}
		w, e := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			r.Close()
			return e
		}
		h := sha256.New()
		_, e = io.Copy(io.MultiWriter(w, h), r)
		if e==nil{e=w.Sync()}
		ce := w.Close()
		r.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
		if !strings.EqualFold(fmt.Sprintf("%x", h.Sum(nil)), spec.files[n]) {
			return fmt.Errorf(diagnosticText("не совпадает контрольная сумма %s"), n)
		}
		f, e := os.Open(target)
		if e != nil {
			return e
		}
		h.Reset()
		_, e = io.Copy(h, f)
		f.Close()
		if e != nil {
			return e
		}
		if !strings.EqualFold(fmt.Sprintf("%x", h.Sum(nil)), spec.files[n]) {
			return fmt.Errorf(diagnosticText("не удалось проверить копию %s"), n)
		}
	}
	dest := filepath.Join(root, spec.name)
	exists, err := dirExists(dest)
	if err != nil {
		return err
	}
	change := addonChange{Name: spec.name, Stage: filepath.Base(stage), Files: spec.files}
	var backup string
	if exists {
		toc, err := os.Lstat(filepath.Join(dest, spec.name+".toc"))
		if err != nil || !toc.Mode().IsRegular() {
			return fmt.Errorf(diagnosticText("нет обычного .toc в %s"), dest)
		}
		if err := ensureOrdinaryDirectory(filepath.Join(filepath.Dir(root), addonBackupDir)); err != nil {
			return err
		}
		change.Backup = addonBackupDir + "/" + spec.name + "-" + strings.TrimPrefix(change.Stage, addonStagePrefix)
		backup = filepath.Join(filepath.Dir(root), filepath.FromSlash(change.Backup))
		if _, err := os.Lstat(backup); !os.IsNotExist(err) {
			return fmt.Errorf(diagnosticText("путь резервной копии недоступен или уже существует: %s"), backup)
		}
	}
	if err := tx.record(root, change); err != nil {
		return err
	}
	keepStage = true
	if exists {
		if err := os.Rename(dest, backup); err != nil {
			return err
		}
	}
	if err := os.Rename(stage, dest); err != nil {
		return err
	}
	same, err := addonMatches(dest, spec)
	if err != nil {
		return err
	}
	if !same {
		return fmt.Errorf("%s", diagnosticText("не совпадают файлы после установки"))
	}
	return nil
}

const addonSwitchStatus="нужна смена активного аддона"
const addonRecoveryStatus = "нужно восстановить прерванную установку аддонов"

func addonStatus(wow string, manifest map[string]string) (string, bool, error) {
	specs, e := addonSpecs(manifest)
	if e != nil {
		return "", false, e
	}
	root, e := retailAddonRoot(wow)
	if e == nil {
		if pending, err := addonRecoveryNeeded(root); err != nil || pending {
			return addonRecoveryStatus, pending, err
		}
	}
	if len(specs) == 0 {
		return "в архиве нет распознанного аддона", false, nil
	}
	if e != nil {
		return "", false, e
	}
	missing, e := missingAddons(root, specs)
	if e != nil {
		return "", false, e
	}
	conflicts,e:=conflictingAddons(root,specs)
	if e!=nil{return "",false,e}
	if len(conflicts)>0{return addonSwitchStatus,true,nil}
	if len(missing) > 0 {
		return "нужна установка или обновление", true, nil
	}
	return "файлы аддона совпадают с архивом", false, nil
}

func conflictingAddons(root string,specs []addonSpec)([]string,error){
	if len(specs)!=1{return nil,nil}
	wanted:=strings.ToLower(specs[0].name)
	if wanted!="imorph"&&wanted!="imorphnet"{return nil,nil}
	other:="iMorphNet";if wanted=="imorphnet"{other="iMorph"}
	dest:=filepath.Join(root,other)
	st,e:=os.Lstat(dest)
	if os.IsNotExist(e){return nil,nil}
	if e!=nil{return nil,e}
	if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return nil,fmt.Errorf(diagnosticText("Необычная папка: %s"),dest)}
	toc,e:=os.Lstat(filepath.Join(dest,other+".toc"))
	if e!=nil||!toc.Mode().IsRegular()||toc.Mode()&os.ModeSymlink!=0{return nil,fmt.Errorf(diagnosticText("Не распознан аддон %s; папка не изменена"),dest)}
	return []string{dest},nil
}
func parkConflictingAddon(root, dest string, tx *addonTransaction) error {
	backupRoot := filepath.Join(filepath.Dir(root), addonBackupDir)
	if err := ensureOrdinaryDirectory(backupRoot); err != nil {
		return err
	}
	name := filepath.Base(dest)
	holder, err := os.MkdirTemp(backupRoot, name+"-inactive-")
	if err != nil {
		return err
	}
	change := addonChange{Name: name, Backup: addonBackupDir + "/" + filepath.Base(holder) + "/" + name}
	if err := tx.record(root, change); err != nil {
		_ = os.Remove(holder)
		return err
	}
	return os.Rename(dest, filepath.Join(holder, name))
}
