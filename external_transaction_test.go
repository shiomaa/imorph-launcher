package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func externalFixture(t *testing.T,root,content string) State {
	t.Helper()
	if e:=os.MkdirAll(root,0755);e!=nil{t.Fatal(e)}
	s:=State{Game:"12.1.7.71586",Morph:content,Files:map[string]string{}}
	for _,n:=range []string{"iMorph.dll","RuniMorph.exe"}{
		b:=[]byte(content+" "+n)
		if e:=os.WriteFile(filepath.Join(root,n),b,0600);e!=nil{t.Fatal(e)}
		s.Files[n]=fmt.Sprintf("%x",sha256.Sum256(b))
	}
	return s
}
func TestRecoverExternal(t *testing.T){
	for _,mode:=range []string{"before move","old parked","new installed","committed","fresh interrupted","fresh installed","changed state","changed destination","damaged backup","legacy"}{
		t.Run(mode,func(t *testing.T){
			root:=t.TempDir();p,_:=profileByID("retail")
			dir:=canonicalProfileDir(root,p,"Base")
			if mode=="legacy"{dir=root}
			if e:=os.MkdirAll(dir,0755);e!=nil{t.Fatal(e)}
			install,state,_:=pathsInProfile(dir)
			backup:=filepath.Join(root,"Backup","iMorph-retail-base-fixture")
			if e:=os.MkdirAll(filepath.Dir(backup),0755);e!=nil{t.Fatal(e)}
			fresh:=mode=="fresh interrupted"||mode=="fresh installed"
			var old State
			if !fresh{
				old=externalFixture(t,install,"1.5.395")
				if e:=saveStateAt(state,old);e!=nil{t.Fatal(e)}
			}
			stage:=filepath.Join(root,"stage")
			next:=externalFixture(t,stage,"1.5.396")
			j,e:=beginExternal(root,install,state,backup,p,"Base",next);if e!=nil{t.Fatal(e)}
			if _,e=beginExternal(root,install,state,backup,p,"Base",next);e==nil{t.Fatal("second transaction accepted")}
			if !fresh&&mode!="before move" {
				if e=os.Rename(install,backup);e!=nil{t.Fatal(e)}
			}
			switch mode{
			case "new installed","committed","fresh installed","changed state","changed destination":
				if e=os.Rename(stage,install);e!=nil{t.Fatal(e)}
			}
			switch mode{
			case "committed":if e=atomicStateFile(state,j.NewState);e!=nil{t.Fatal(e)}
			case "changed state":if e=os.WriteFile(state,[]byte("user change"),0600);e!=nil{t.Fatal(e)}
			case "changed destination":if e=os.WriteFile(filepath.Join(install,"iMorph.dll"),[]byte("user change"),0600);e!=nil{t.Fatal(e)}
			case "damaged backup":if e=os.WriteFile(filepath.Join(backup,"iMorph.dll"),[]byte("user change"),0600);e!=nil{t.Fatal(e)}
			}
			note,e:=recoverExternal(root)
			blocked:=mode=="changed state"||mode=="changed destination"||mode=="damaged backup"
			if blocked{
				if e==nil{t.Fatal("ambiguous recovery accepted",note)}
				if _,e=os.Stat(filepath.Join(root,pendingExternalName));e!=nil{t.Fatal("journal lost",e)}
				if _,e=os.Stat(backup);e!=nil{t.Fatal("backup lost",e)}
				if mode=="changed state"{b,_:=os.ReadFile(state);if string(b)!="user change"{t.Fatal("state overwritten")}}
				if mode=="changed destination"{b,_:=os.ReadFile(filepath.Join(install,"iMorph.dll"));if string(b)!="user change"{t.Fatal("destination overwritten")}}
				return
			}
			if e!=nil||note==""{t.Fatal(note,e)}
			if _,e=os.Stat(filepath.Join(root,pendingExternalName));!os.IsNotExist(e){t.Fatal("journal retained",e)}
			switch mode{
			case "fresh interrupted":
				if _,e=os.Stat(install);!os.IsNotExist(e){t.Fatal("unexpected install",e)}
			case "new installed","committed","fresh installed":
				if e=checkManifest(install,next.Files);e!=nil{t.Fatal(e)}
				b,e:=os.ReadFile(state);if e!=nil||!bytes.Equal(b,j.NewState){t.Fatal("new state not saved",e)}
			default:
				if e=checkManifest(install,old.Files);e!=nil{t.Fatal(e)}
				b,e:=os.ReadFile(state);if e!=nil||!bytes.Equal(b,j.OldState){t.Fatal("old state changed",e)}
			}
			if note,e=recoverExternal(root);note!=""||e!=nil{t.Fatal("not idempotent",note,e)}
		})
	}
}
func TestExternalJournalRejectsInvalidPath(t *testing.T){
	root:=t.TempDir()
	p:=externalPending{Schema:1,Profile:"retail",Edition:"Base",BackupName:"../outside"}
	if _,_,_,e:=p.paths(root);e==nil{t.Fatal("path traversal accepted")}
}
func TestLoadAtRejectsMalformedOrOversized(t *testing.T){
	p:=filepath.Join(t.TempDir(),"state.json")
	for _,b:=range [][]byte{[]byte("{\"Morph\":\"1.5.395\",\"Files\":42}"),make([]byte,maxStateBytes+1)}{
		if e:=os.WriteFile(p,b,0600);e!=nil{t.Fatal(e)}
		if got:=loadAt(p);got.Morph!=""||got.Files!=nil{t.Fatal("partial state accepted")}
	}
}
