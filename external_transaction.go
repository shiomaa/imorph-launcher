package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// The external iMorph package is a separate transaction from addon preparation.
// No game directory or arbitrary absolute path is accepted from a journal.
const pendingExternalName = ".imorph-install-pending.json"
const maxStateBytes = 4 << 20
const maxPendingBytes = 12 << 20

type State struct {
	Game, Morph, DLL, EXE, WowPath string
	Source, RegisteredAt           string
	KeepOpen                       bool
	Files                          map[string]string
}

// Check each existing directory component, including the root. This is a
// preflight, not a guarantee against a concurrent filesystem substitution.
func ordinaryDirectory(path string, allowMissing bool) error {
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) {
		return fmt.Errorf("ожидался абсолютный путь: %s", path)
	}
	parent := filepath.Dir(path)
	if parent != path {
		if e := ordinaryDirectory(parent, allowMissing); e != nil { return e }
	}
	st, e := os.Lstat(path)
	if allowMissing && os.IsNotExist(e) { return nil }
	if e != nil { return e }
	if !st.IsDir() || st.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return fmt.Errorf("необычная папка: %s", path)
	}
	return nil
}

func readOrdinaryFile(path string, limit int64) ([]byte, bool, error) {
	if e := ordinaryDirectory(filepath.Dir(path), true); e != nil { return nil, false, e }
	st, e := os.Lstat(path)
	if os.IsNotExist(e) { return nil, false, nil }
	if e != nil { return nil, false, e }
	if !st.Mode().IsRegular() || st.Size() > limit {
		return nil, false, fmt.Errorf("недопустимый файл или размер: %s", path)
	}
	f, e := os.Open(path)
	if e != nil { return nil, false, e }
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil { return nil, false, e }
	if int64(len(b)) > limit { return nil, false, fmt.Errorf("файл слишком большой: %s", path) }
	return b, true, nil
}

func loadAt(path string) State {
	var s State
	b, exists, e := readOrdinaryFile(path, maxStateBytes)
	if e != nil || !exists || json.Unmarshal(b, &s) != nil { return State{} }
	return s
}

func atomicStateFile(path string, b []byte) error {
	dir := filepath.Dir(path)
	if e := ordinaryDirectory(dir, true); e != nil { return e }
	if e := os.MkdirAll(dir, 0755); e != nil { return e }
	if e := ordinaryDirectory(dir, false); e != nil { return e }
	if st, e := os.Lstat(path); e == nil && !st.Mode().IsRegular() {
		return fmt.Errorf("необычный файл: %s", path)
	} else if e != nil && !os.IsNotExist(e) { return e }
	f, e := os.CreateTemp(dir, ".imorph-state-*.tmp")
	if e != nil { return e }
	name := f.Name()
	defer os.Remove(name)
	_, e = f.Write(b)
	if e == nil { e = f.Sync() }
	ce := f.Close()
	if e == nil { e = ce }
	if e != nil { return e }
	return os.Rename(name, path)
}
func stateBytes(s State) ([]byte,error) {
	b,e := json.MarshalIndent(s, "", "  ")
	if e == nil && len(b)>maxStateBytes { e=errors.New("Регистрация файлов слишком большая") }
	return b,e
}
func saveStateAt(path string,s State) error {
	b,e := stateBytes(s); if e != nil { return e }
	return atomicStateFile(path,b)
}

type externalPending struct {
	Schema int
	Profile, Edition, BackupName string
	Legacy, HadInstall, HadState bool
	OldState, NewState []byte
}
func (p externalPending) paths(base string)(install,state,backup string,err error) {
	profile,ok:=profileByID(p.Profile)
	if p.Schema!=1 || !ok || (p.Edition!="Base"&&p.Edition!="Net"&&p.Edition!="Menu") ||
		(p.Legacy&&(p.Profile!="retail"||p.Edition!="Base")) {
		err=errors.New("Неизвестный профиль в журнале установки"); return
	}
	prefix:="iMorph-"+p.Profile+"-"+strings.ToLower(p.Edition)+"-"
	if !safeRel(p.BackupName)||strings.Contains(p.BackupName,"/")||!strings.HasPrefix(p.BackupName,prefix)||len(p.BackupName)<=len(prefix) {
		err=errors.New("Недопустимый путь резервной копии в журнале"); return
	}
	dir:=canonicalProfileDir(base,profile,p.Edition)
	if p.Legacy { dir=base }
	install,state,_=pathsInProfile(dir)
	backup=filepath.Join(base,"Backup",p.BackupName)
	if len(p.OldState)>maxStateBytes||len(p.NewState)>maxStateBytes||(!p.HadState&&len(p.OldState)!=0) {
		err=errors.New("Недопустимый размер регистрации в журнале")
	}
	return
}
func dirExists(path string)(bool,error) {
	if e:=ordinaryDirectory(filepath.Dir(path),true); e!=nil { return false,e }
	if _,e:=os.Lstat(path); os.IsNotExist(e) { return false,nil } else if e!=nil { return false,e }
	if e:=ordinaryDirectory(path,false); e!=nil { return false,e }
	return true,nil
}
func beginExternal(base,install,state,backup string,profile gameProfile,edition string,next State)(externalPending,error) {
	var p externalPending
	p.Schema,p.Profile,p.Edition,p.BackupName=1,profile.ID,edition,filepath.Base(backup)
	p.Legacy=filepath.Clean(filepath.Dir(install))==filepath.Clean(base)
	i,s,b,e:=p.paths(base)
	if e!=nil { return p,e }
	if filepath.Clean(i)!=filepath.Clean(install)||filepath.Clean(s)!=filepath.Clean(state)||filepath.Clean(b)!=filepath.Clean(backup) {
		return p,errors.New("Путь установки не соответствует профилю")
	}
	journal:=filepath.Join(base,pendingExternalName)
	if _,e=os.Lstat(journal); !os.IsNotExist(e) { return p,errors.New("Предыдущая установка не завершена. Перезапусти лаунчер.") }
	if e=ordinaryDirectory(base,false);e!=nil{return p,e}
	if e=ordinaryDirectory(filepath.Dir(backup),false);e!=nil{return p,e}
	for _,path:=range []string{backup,backup+".json"} {
		if _,e=os.Lstat(path);!os.IsNotExist(e){return p,fmt.Errorf("путь резервной копии уже существует: %s",path)}
	}
	p.HadInstall,e=dirExists(install);if e!=nil{return p,e}
	p.OldState,p.HadState,e=readOrdinaryFile(state,maxStateBytes);if e!=nil{return p,e}
	p.NewState,e=stateBytes(next);if e!=nil{return p,e}
	raw,e:=json.Marshal(p);if e!=nil{return p,e}
	if len(raw)>maxPendingBytes{return p,errors.New("Журнал установки слишком большой")}
	// Atomic publication of the intent precedes all directory renames. The
	// shared installation lease excludes other cooperating writers.
	if e=atomicStateFile(journal,raw);e!=nil{return p,e}
	return p,nil
}
func clearExternal(base string)error{
	e:=os.Remove(filepath.Join(base,pendingExternalName))
	if os.IsNotExist(e){return nil}
	return e
}

// Recover only an unambiguous transaction. Do not remove any package or
// overwrite edited registration. On ambiguity leave every directory in place.
func recoverExternal(base string)(string,error){
	raw,exists,e:=readOrdinaryFile(filepath.Join(base,pendingExternalName),maxPendingBytes)
	if e!=nil||!exists{return "",e}
	var p externalPending
	if e=json.Unmarshal(raw,&p);e!=nil{return "",fmt.Errorf("Повреждён журнал незавершённой установки: %w",e)}
	install,state,backup,e:=p.paths(base);if e!=nil{return "",e}
	var next State
	if e=json.Unmarshal(p.NewState,&next);e!=nil||next.Game==""||next.Morph==""||len(next.Files)==0{
		return "",errors.New("Не удалось прочитать новую регистрацию")
	}
	installed,e:=dirExists(install);if e!=nil{return "",e}
	parked,e:=dirExists(backup);if e!=nil{return "",e}
	current,present,e:=readOrdinaryFile(state,maxStateBytes);if e!=nil{return "",e}
	oldState:=present==p.HadState&&bytes.Equal(current,p.OldState)
	newState:=present&&bytes.Equal(current,p.NewState)
	done:=func(note string)(string,error){return note,clearExternal(base)}
	if installed&&checkManifest(install,next.Files)==nil&&(oldState||newState)&&(!p.HadInstall||parked||newState){
		if !newState{if e=atomicStateFile(state,p.NewState);e!=nil{return "",e}}
		return done("Незавершённая установка проверена; регистрация восстановлена. Аддон будет проверен отдельно.")
	}
	if oldState {
		switch {
		case p.HadInstall&&installed&&!parked:
			return done("Предыдущая установка не была заменена.")
		case !p.HadInstall&&!installed&&!parked:
			return done("Прерванная установка отменена. Доступна повторная установка.")
		case p.HadInstall&&!installed&&parked:
			// Restore the parked tree only when its registration verifies.
			var old State
			if !p.HadState||json.Unmarshal(p.OldState,&old)!=nil||checkManifest(backup,old.Files)!=nil {
				break
			}
			if e=os.Rename(backup,install);e!=nil{return "",e}
			return done("Прежние файлы восстановлены. Совместимость с WoW будет проверена заново.")
		}
	}
	return "",fmt.Errorf("Неоднозначная незавершённая установка. Файлы сохранены. Профиль: %s; резервная копия: %s",install,backup)
}
