package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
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
				return nil, fmt.Errorf("недопустимый путь аддона: %s", n)
			}
			// A WoW addon does not require native Windows executable files.
			switch strings.ToLower(filepath.Ext(rel)) {
			case ".dll", ".exe", ".sys", ".bat", ".cmd", ".ps1", ".vbs", ".msi", ".scr", ".com", ".lnk", ".url":
				return nil, fmt.Errorf("неожиданный исполняемый файл в аддоне: %s", n)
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
		return "", fmt.Errorf("выбери исполняемый файл в папке поддерживаемого клиента WoW")
	}
	if st, e := os.Stat(wow); e != nil || !st.Mode().IsRegular() {
		return "", fmt.Errorf("не найден Wow.exe")
	}
	for _, dir := range []string{root, filepath.Join(root, "Interface"), filepath.Join(root, "Interface", "AddOns")} {
		st, e := os.Lstat(dir)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return "", e
		}
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("необычный путь к аддонам: %s", dir)
		}
	}
	return filepath.Join(root, "Interface", "AddOns"), nil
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
			return nil, fmt.Errorf("проверь существующую папку %s", dest)
		}
		toc := filepath.Join(dest, spec.name+".toc")
		// Support casing that differs between directory name and TOC on Windows.
		st, e = os.Lstat(toc)
		if e != nil || !st.Mode().IsRegular() {
			return nil, fmt.Errorf("в существующей папке %s нет обычного файла .toc; она не изменена", dest)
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
				return false, fmt.Errorf("ссылка в папке аддона: %s", path)
			}
			if i < len(strings.Split(n, "/"))-1 && !st.IsDir() {
				return false, fmt.Errorf("необычный путь: %s", path)
			}
			if i == len(strings.Split(n, "/"))-1 && !st.Mode().IsRegular() {
				return false, fmt.Errorf("необычный файл: %s", path)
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
	missing, e := missingAddons(root, specs)
	if e != nil{return nil,e}
	conflicts,e:=conflictingAddons(root,specs)
	if e!=nil{return nil,e}
	if len(missing)==0&&len(conflicts)==0{return nil,nil}
	if e = os.MkdirAll(root, 0755); e != nil {
		return nil, e
	}
	var installed []string
	var completed []parkedAddon
	parked:=map[string]string{}
	restore:=func(cause error)error{
		// Undo every completed replacement in reverse order, not just
		// conflicting folders. Preserve unknown files if rollback is blocked.
		for i:=len(completed)-1;i>=0;i--{
			if re:=rollbackCompletedAddon(completed[i]);re!=nil{cause=errors.Join(cause,re)}
		}
		for dest,backup:=range parked{
			if _,re:=os.Lstat(dest);!os.IsNotExist(re){
				cause=errors.Join(cause,fmt.Errorf("папка занята, прежний аддон сохранён: %s",backup))
				continue
			}
			if re:=os.Rename(backup,dest);re!=nil{
				cause=errors.Join(cause,fmt.Errorf("резервная копия прежнего аддона: %s; %w",backup,re))
				continue
			}
			_ = os.Remove(filepath.Dir(backup))
		}
		return cause
	}
	for _,dest:=range conflicts{
		backup,e:=parkConflictingAddon(root,dest)
		if e!=nil{return nil,restore(e)}
		parked[dest]=backup
	}
	for _, spec := range missing {
		e = installOneAddon(source, root, spec, &completed)
		if e != nil {
			return nil, restore(e)
		}
		installed = append(installed, spec.name)
	}
	if len(parked)>0&&len(installed)==0{installed=append(installed,specs[0].name)}
	for dest,backup:=range parked{completed=append(completed,parkedAddon{name:filepath.Base(dest),path:backup,nested:true})}
	// Only after the entire sync succeeded, discard exact known package copies.
	for _,b:=range completed{
		if b.path==""{continue}
		for _,m:=range append(previous,manifest){
			known,err:=addonSpecs(m);if err!=nil{continue}
			removed:=false
			for _,k:=range known{
				if strings.EqualFold(k.name,b.name)&&discardManagedTree(b.path,k.files){removed=true;break}
			}
			if removed{if b.nested{_ = os.Remove(filepath.Dir(b.path))};break}
		}
	}
	backupRoot:=filepath.Join(filepath.Dir(root),"iMorphLauncherBackups")
	if st,e:=os.Lstat(backupRoot);e==nil&&st.IsDir()&&st.Mode()&os.ModeSymlink==0{_ = os.Remove(backupRoot)}
	return installed, nil
}
type parkedAddon struct{
	name,path,dest string
	nested bool
	files map[string]string
}
// Park the known newly installed tree before restoring its predecessor.
// If it has changed, do not move or delete it. No unrelated data is touched.
func rollbackCompletedAddon(b parkedAddon)error{
	if !exactManagedTree(b.dest,b.files){
		return fmt.Errorf("новая папка изменилась: %s; прежняя копия: %s",b.dest,b.path)
	}
	holder,e:=os.MkdirTemp(filepath.Dir(filepath.Dir(b.dest)),".imorph-addon-rollback-")
	if e!=nil{return e}
	newTree:=filepath.Join(holder,"new")
	if e=os.Rename(b.dest,newTree);e!=nil{_ = os.Remove(holder);return e}
	if b.path!=""{
		if e=os.Rename(b.path,b.dest);e!=nil{
			if re:=os.Rename(newTree,b.dest);re!=nil{
				return fmt.Errorf("не удалось восстановить аддон: %v; новые файлы: %s; прежние: %s; %v",e,newTree,b.path,re)
			}
			_ = os.Remove(holder)
			return fmt.Errorf("прежняя копия сохранена: %s; %w",b.path,e)
		}
	}
	if !discardManagedTree(newTree,b.files){
		return fmt.Errorf("временная папка сохранена: %s",newTree)
	}
	_ = os.Remove(holder)
	return nil
}
func installOneAddon(source, root string, spec addonSpec, completed *[]parkedAddon) error {
	stage, e := os.MkdirTemp(filepath.Dir(root), ".imorph-addon-stage-")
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
			return fmt.Errorf("не совпадает контрольная сумма %s", n)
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
			return fmt.Errorf("не удалось проверить копию %s", n)
		}
	}
	dest := filepath.Join(root, spec.name)
	st, e := os.Lstat(dest)
	backup := ""
	if e == nil {
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("необычная папка: %s", dest)
		}
		toc, te := os.Lstat(filepath.Join(dest, spec.name+".toc"))
		if te != nil || !toc.Mode().IsRegular() {
			return fmt.Errorf("нет обычного .toc в %s", dest)
		}
		backupRoot := filepath.Join(filepath.Dir(root), "iMorphLauncherBackups")
		if e = os.Mkdir(backupRoot, 0755); e != nil && !os.IsExist(e) {
			return e
		}
		bst, be := os.Lstat(backupRoot)
		if be != nil || !bst.IsDir() || bst.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("необычная папка резервных копий: %s", backupRoot)
		}
		backup = filepath.Join(backupRoot, spec.name+"-"+time.Now().Format("20060102-150405.000000000"))
		if _, e = os.Lstat(backup); !os.IsNotExist(e) {
			return fmt.Errorf("путь резервной копии уже существует: %s", backup)
		}
		if e = os.Rename(dest, backup); e != nil {
			return e
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	rollback := func(cause error) error {
		if backup != "" {
			if re := os.Rename(backup, dest); re != nil {
				return fmt.Errorf("%v; не удалось восстановить папку: %v; резервная копия: %s", cause, re, backup)
			}
		}
		return cause
	}
	if e = os.Rename(stage, dest); e != nil {
		return rollback(e)
	}
	same, e := addonMatches(dest, spec)
	if e != nil || !same {
		if e == nil {
			e = fmt.Errorf("не совпадают файлы после установки")
		}
		if re := os.Rename(dest, stage); re != nil {
			return fmt.Errorf("%v; не удалось убрать новую папку: %v; резервная копия: %s", e, re, backup)
		}
		// The failed verification might include a concurrent user change.
		// Preserve the quarantined tree rather than deleting it recursively.
		keepStage=true
		return rollback(fmt.Errorf("%v; непроверенные новые файлы сохранены: %s",e,stage))
	}
	*completed=append(*completed,parkedAddon{name:spec.name,path:backup,dest:dest,files:spec.files})
	return nil
}

const addonSwitchStatus="нужна смена активного аддона"

func addonStatus(wow string, manifest map[string]string) (string, bool, error) {
	specs, e := addonSpecs(manifest)
	if e != nil {
		return "", false, e
	}
	if len(specs) == 0 {
		return "в архиве нет распознанного аддона", false, nil
	}
	root, e := retailAddonRoot(wow)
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
	if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return nil,fmt.Errorf("Необычная папка: %s",dest)}
	toc,e:=os.Lstat(filepath.Join(dest,other+".toc"))
	if e!=nil||!toc.Mode().IsRegular()||toc.Mode()&os.ModeSymlink!=0{return nil,fmt.Errorf("Не распознан аддон %s; папка не изменена",dest)}
	return []string{dest},nil
}
func parkConflictingAddon(root, dest string)(string,error){
	backupRoot:=filepath.Join(filepath.Dir(root),"iMorphLauncherBackups")
	if e:=os.Mkdir(backupRoot,0755);e!=nil&&!os.IsExist(e){return "",e}
	st,e:=os.Lstat(backupRoot)
	if e!=nil||!st.IsDir()||st.Mode()&os.ModeSymlink!=0{return "",fmt.Errorf("Необычная папка резервных копий: %s",backupRoot)}
	holder,e:=os.MkdirTemp(backupRoot,filepath.Base(dest)+"-inactive-")
	if e!=nil{return "",e}
	backup:=filepath.Join(holder,filepath.Base(dest))
	if e=os.Rename(dest,backup);e!=nil{os.Remove(holder);return "",e}
	return backup,nil
}
