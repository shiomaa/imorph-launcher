package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func addonFixture(t *testing.T, name string) (string, string, map[string]string) {
	t.Helper()
	root := t.TempDir()
	source := filepath.Join(root, "source")
	game := filepath.Join(root, "_retail_")
	wow := filepath.Join(game, "Wow.exe")
	if e := os.MkdirAll(game, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(wow, []byte("fixture"), 0600); e != nil {
		t.Fatal(e)
	}
	data := map[string]string{"iMorph.dll": "dll fixture", "RuniMorph.exe": "exe fixture"}
	if name != "" {
		data[name+"/"+name+".toc"] = "## Interface: 123\nMain.lua"
		data[name+"/Main.lua"] = "-- fixture"
		data[name+"/Media/example.blp"] = "media"
	}
	manifest := map[string]string{}
	for n, contents := range data {
		p := filepath.Join(source, filepath.FromSlash(n))
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(contents), 0600); e != nil {
			t.Fatal(e)
		}
		manifest[n] = fmt.Sprintf("%x", sha256.Sum256([]byte(contents)))
	}
	return source, wow, manifest
}
func TestInstallMissingAddon(t *testing.T) {
	for _, name := range []string{"iMorph", "iMorphNet"} {
		t.Run(name, func(t *testing.T) {
			src, wow, m := addonFixture(t, name)
			_, missing, e := addonStatus(wow, m)
			if e != nil || !missing {
				t.Fatalf("missing=%v err=%v", missing, e)
			}
			installed, e := syncAddons(src, wow, m)
			if e != nil || len(installed) != 1 || installed[0] != name {
				t.Fatalf("%v %v", installed, e)
			}
			dst := filepath.Join(filepath.Dir(wow), "Interface", "AddOns", name)
			b, e := os.ReadFile(filepath.Join(dst, "Main.lua"))
			if e != nil || string(b) != "-- fixture" {
				t.Fatalf("%s %v", b, e)
			}
			if _, e := os.Stat(filepath.Join(dst, "Media", "example.blp")); e != nil {
				t.Fatal(e)
			}
			if _, e := os.Stat(filepath.Join(dst, "iMorph.dll")); !os.IsNotExist(e) {
				t.Fatal("DLL copied into addons")
			}
			_, missing, e = addonStatus(wow, m)
			if e != nil || missing {
				t.Fatalf("missing=%v err=%v", missing, e)
			}
			// Changed files are replaced; preserve the original folder outside AddOns.
			if e := os.WriteFile(filepath.Join(dst, "Main.lua"), []byte("user modified"), 0600); e != nil {
				t.Fatal(e)
			}
			installed, e = syncAddons(src, wow, m)
			if e != nil || len(installed) != 1 {
				t.Fatalf("%v %v", installed, e)
			}
			b, _ = os.ReadFile(filepath.Join(dst, "Main.lua"))
			if string(b) != "-- fixture" {
				t.Fatal("existing addon not updated")
			}
			backups, e := os.ReadDir(filepath.Join(filepath.Dir(wow), "Interface", "iMorphLauncherBackups"))
			if e != nil || len(backups) != 1 {
				t.Fatal(backups, e)
			}
			old, e := os.ReadFile(filepath.Join(filepath.Dir(wow), "Interface", "iMorphLauncherBackups", backups[0].Name(), "Main.lua"))
			if e != nil || string(old) != "user modified" {
				t.Fatal("backup not retained", e)
			}
			installed, e = syncAddons(src, wow, m)
			if e != nil || len(installed) != 0 {
				t.Fatal("unchanged folder rewritten", installed, e)
			}
		})
	}
}
func TestNoAddon(t *testing.T) {
	src, wow, m := addonFixture(t, "")
	names, e := syncAddons(src, wow, m)
	if e != nil || len(names) != 0 {
		t.Fatal(names, e)
	}
	if _, e := os.Stat(filepath.Join(filepath.Dir(wow), "Interface")); !os.IsNotExist(e) {
		t.Fatal("created empty game folder")
	}
}
func TestExistingIncompletePreserved(t *testing.T) {
	src, wow, m := addonFixture(t, "iMorph")
	p := filepath.Join(filepath.Dir(wow), "Interface", "AddOns", "iMorph")
	if e := os.MkdirAll(p, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(p, "keep.txt"), []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := syncAddons(src, wow, m); e == nil {
		t.Fatal("should report conflict")
	}
	if _, e := os.Stat(filepath.Join(p, "keep.txt")); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(p, "iMorph.toc")); !os.IsNotExist(e) {
		t.Fatal("modified existing folder")
	}
}
func TestTamperedSource(t *testing.T) {
	src, wow, m := addonFixture(t, "iMorph")
	if e := os.WriteFile(filepath.Join(src, "iMorph", "Main.lua"), []byte("changed"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := syncAddons(src, wow, m); e == nil {
		t.Fatal("accepted modified archive file")
	}
	if _, e := os.Stat(filepath.Join(filepath.Dir(wow), "Interface")); !os.IsNotExist(e) {
		t.Fatal("changed game before verification")
	}
}
func TestInvalidAddonEntries(t *testing.T) {
	_, _, m := addonFixture(t, "iMorph")
	m["iMorph/../WTF/file"] = "hash"
	if _, e := addonSpecs(m); e == nil {
		t.Fatal("accepted traversal")
	}
	delete(m, "iMorph/../WTF/file")
	m["iMorph/bad.exe"] = "hash"
	if _, e := addonSpecs(m); e == nil {
		t.Fatal("accepted executable")
	}
}
func TestRejectWrongGame(t *testing.T) {
	src, wow, m := addonFixture(t, "iMorph")
	if _, e := syncAddons(src, filepath.Join(filepath.Dir(filepath.Dir(wow)), "Wow.exe"), m); e == nil {
		t.Fatal("accepted invalid game directory")
	}
}

func TestNewPackageUpdatesOnlyRecognizedAddon(t *testing.T) {
	src, wow, m := addonFixture(t, "iMorphNet")
	if _, e := syncAddons(src, wow, m); e != nil {
		t.Fatal(e)
	}
	root := filepath.Join(filepath.Dir(wow), "Interface", "AddOns")
	other := filepath.Join(root, "iMorphManager", "keep.lua")
	wtf := filepath.Join(filepath.Dir(wow), "WTF", "keep.lua")
	extra := filepath.Join(root, "iMorphNet", "custom.lua")
	for _, p := range []string{other, wtf, extra} {
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte("keep"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	p := filepath.Join(src, "iMorphNet", "Main.lua")
	contents := []byte("-- new release")
	if e := os.WriteFile(p, contents, 0600); e != nil {
		t.Fatal(e)
	}
	m["iMorphNet/Main.lua"] = fmt.Sprintf("%x", sha256.Sum256(contents))
	if _, needed, e := addonStatus(wow, m); e != nil || !needed {
		t.Fatal(needed, e)
	}
	if _, e := syncAddons(src, wow, m); e != nil {
		t.Fatal(e)
	}
	if _, needed, e := addonStatus(wow, m); e != nil || needed {
		t.Fatal(needed, e)
	}
	for _, p := range []string{other, wtf} {
		b, e := os.ReadFile(p)
		if e != nil || string(b) != "keep" {
			t.Fatal(p, e)
		}
	}
	backups, e := os.ReadDir(filepath.Join(filepath.Dir(root), "iMorphLauncherBackups"))
	if e != nil || len(backups) != 1 {
		t.Fatal(backups, e)
	}
	b, e := os.ReadFile(filepath.Join(filepath.Dir(root), "iMorphLauncherBackups", backups[0].Name(), "custom.lua"))
	if e != nil || string(b) != "keep" {
		t.Fatal("custom file not backed up", e)
	}
}
func TestAddonBackupConflictPreservesInstalled(t *testing.T) {
	src, wow, m := addonFixture(t, "iMorph")
	if _, e := syncAddons(src, wow, m); e != nil {
		t.Fatal(e)
	}
	root := filepath.Join(filepath.Dir(wow), "Interface", "AddOns")
	old := filepath.Join(root, "iMorph", "Main.lua")
	if e := os.WriteFile(old, []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(filepath.Dir(root), "iMorphLauncherBackups"), []byte("conflict"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := syncAddons(src, wow, m); e == nil {
		t.Fatal("unexpected success")
	}
	b, e := os.ReadFile(old)
	if e != nil || string(b) != "old" {
		t.Fatal("old files lost", e)
	}
}

func TestSwitchAddonKeepsOldAndUnrelated(t *testing.T){
	src,wow,m:=addonFixture(t,"iMorphNet")
	root:=filepath.Join(filepath.Dir(wow),"Interface","AddOns")
	old:=filepath.Join(root,"iMorph")
	for _,p:=range []string{filepath.Join(old,"iMorph.toc"),filepath.Join(old,"Main.lua"),filepath.Join(root,"Other","keep.lua"),filepath.Join(filepath.Dir(wow),"WTF","keep.lua")}{
		if e:=os.MkdirAll(filepath.Dir(p),0755);e!=nil{t.Fatal(e)}
		if e:=os.WriteFile(p,[]byte("preserve"),0600);e!=nil{t.Fatal(e)}
	}
	if _,needed,e:=addonStatus(wow,m);e!=nil||!needed{t.Fatal(needed,e)}
	if _,e:=syncAddons(src,wow,m);e!=nil{t.Fatal(e)}
	if _,e:=os.Stat(old);!os.IsNotExist(e){t.Fatal("old addon active",e)}
	backupRoot:=filepath.Join(filepath.Dir(root),"iMorphLauncherBackups")
	d,e:=os.ReadDir(backupRoot);if e!=nil||len(d)!=1{t.Fatal(d,e)}
	for _,p:=range []string{filepath.Join(backupRoot,d[0].Name(),"iMorph","Main.lua"),filepath.Join(root,"Other","keep.lua"),filepath.Join(filepath.Dir(wow),"WTF","keep.lua")}{
		b,e:=os.ReadFile(p);if e!=nil||string(b)!="preserve"{t.Fatal(p,e)}
	}
	if _,needed,e:=addonStatus(wow,m);e!=nil||needed{t.Fatal(needed,e)}
}
func TestSwitchAddonRefusesUnrecognizedOpposite(t *testing.T){
	src,wow,m:=addonFixture(t,"iMorph")
	root:=filepath.Join(filepath.Dir(wow),"Interface","AddOns")
	old:=filepath.Join(root,"iMorphNet")
	if e:=os.MkdirAll(old,0755);e!=nil{t.Fatal(e)}
	if e:=os.WriteFile(filepath.Join(old,"keep"),[]byte("keep"),0600);e!=nil{t.Fatal(e)}
	if _,e:=syncAddons(src,wow,m);e==nil{t.Fatal("unrecognized conflict accepted")}
	if _,e:=os.Stat(filepath.Join(old,"keep"));e!=nil{t.Fatal(e)}
	if _,e:=os.Stat(filepath.Join(root,"iMorph"));!os.IsNotExist(e){t.Fatal("new folder created",e)}
}

func TestSwitchBackToBaseWhenTargetAlreadyMatches(t *testing.T){
	src,wow,m:=addonFixture(t,"iMorph")
	if _,e:=syncAddons(src,wow,m);e!=nil{t.Fatal(e)}
	root:=filepath.Join(filepath.Dir(wow),"Interface","AddOns")
	other:=filepath.Join(root,"iMorphNet")
	if e:=os.MkdirAll(other,0755);e!=nil{t.Fatal(e)}
	if e:=os.WriteFile(filepath.Join(other,"iMorphNet.toc"),[]byte("existing"),0600);e!=nil{t.Fatal(e)}
	if _,needed,e:=addonStatus(wow,m);e!=nil||!needed{t.Fatal(needed,e)}
	if _,e:=syncAddons(src,wow,m);e!=nil{t.Fatal(e)}
	if _,e:=os.Stat(other);!os.IsNotExist(e){t.Fatal("opposite addon remains active",e)}
	if _,needed,e:=addonStatus(wow,m);e!=nil||needed{t.Fatal(needed,e)}
}
func TestSwitchAddonBackupFailureDoesNotRemoveOld(t *testing.T){
	src,wow,m:=addonFixture(t,"iMorphNet")
	root:=filepath.Join(filepath.Dir(wow),"Interface","AddOns")
	old:=filepath.Join(root,"iMorph")
	if e:=os.MkdirAll(old,0755);e!=nil{t.Fatal(e)}
	if e:=os.WriteFile(filepath.Join(old,"iMorph.toc"),[]byte("old"),0600);e!=nil{t.Fatal(e)}
	if e:=os.WriteFile(filepath.Join(filepath.Dir(root),"iMorphLauncherBackups"),[]byte("blocked"),0600);e!=nil{t.Fatal(e)}
	if _,e:=syncAddons(src,wow,m);e==nil{t.Fatal("backup failure accepted")}
	b,e:=os.ReadFile(filepath.Join(old,"iMorph.toc"));if e!=nil||string(b)!="old"{t.Fatal("old addon lost",e)}
	if _,e:=os.Stat(filepath.Join(root,"iMorphNet"));!os.IsNotExist(e){t.Fatal("new addon installed on failure",e)}
}

func TestSuccessfulAddonUpdateDiscardsOnlyVerifiedOldCopy(t *testing.T){
	src,wow,m:=addonFixture(t,"iMorph")
	if _,e:=syncAddons(src,wow,m);e!=nil{t.Fatal(e)}
	old:=map[string]string{};for k,v:=range m{old[k]=v}
	b:=[]byte("-- new release")
	if e:=os.WriteFile(filepath.Join(src,"iMorph","Main.lua"),b,0600);e!=nil{t.Fatal(e)}
	m["iMorph/Main.lua"]=fmt.Sprintf("%x",sha256.Sum256(b))
	if _,e:=syncAddons(src,wow,m,old);e!=nil{t.Fatal(e)}
	if _,e:=os.Stat(filepath.Join(filepath.Dir(wow),"Interface","iMorphLauncherBackups"));!os.IsNotExist(e){t.Fatal("empty backup root retained",e)}
}
func TestKnownOppositeAddonDiscardedAfterSwitch(t *testing.T){
	src,wow,m:=addonFixture(t,"iMorph")
	if _,e:=syncAddons(src,wow,m);e!=nil{t.Fatal(e)}
	next,_,n:=addonFixture(t,"iMorphNet")
	if _,e:=syncAddons(next,wow,n,m);e!=nil{t.Fatal(e)}
	if _,e:=os.Stat(filepath.Join(filepath.Dir(wow),"Interface","iMorphLauncherBackups"));!os.IsNotExist(e){t.Fatal("backup retained",e)}
}

func TestMultiAddonFailureRollsBackNewAddon(t *testing.T){
	src,wow,m:=addonFixture(t,"iMorph")
	for n,b:=range map[string]string{"iMorphNet/iMorphNet.toc":"## Interface: 123","iMorphNet/Main.lua":"-- new"}{
		p:=filepath.Join(src,filepath.FromSlash(n))
		if e:=os.MkdirAll(filepath.Dir(p),0755);e!=nil{t.Fatal(e)}
		if e:=os.WriteFile(p,[]byte(b),0600);e!=nil{t.Fatal(e)}
		m[n]=fmt.Sprintf("%x",sha256.Sum256([]byte(b)))
	}
	root:=filepath.Join(filepath.Dir(wow),"Interface","AddOns")
	other:=filepath.Join(root,"iMorphNet")
	if e:=os.MkdirAll(other,0755);e!=nil{t.Fatal(e)}
	for n,b:=range map[string]string{"iMorphNet.toc":"## Interface: 123","Main.lua":"user old"}{
		if e:=os.WriteFile(filepath.Join(other,n),[]byte(b),0600);e!=nil{t.Fatal(e)}
	}
	// The first addon is newly installed; the second replacement must fail
	// when its backup directory cannot be created.
	block:=filepath.Join(filepath.Dir(root),"iMorphLauncherBackups")
	if e:=os.WriteFile(block,[]byte("keep"),0600);e!=nil{t.Fatal(e)}
	names,e:=syncAddons(src,wow,m)
	if e==nil||len(names)!=0{t.Fatal("failed transaction reported as installed",names,e)}
	if _,e:=os.Lstat(filepath.Join(root,"iMorph"));!os.IsNotExist(e){t.Fatal("first addon not rolled back",e)}
	if b,e:=os.ReadFile(filepath.Join(other,"Main.lua"));e!=nil||string(b)!="user old"{t.Fatal("old addon lost",e)}
	if b,e:=os.ReadFile(block);e!=nil||string(b)!="keep"{t.Fatal("unrelated file lost",e)}
}
func TestRollbackCompletedAddonPreservesUnknownFiles(t *testing.T){
	for _,changed:=range []bool{false,true}{
		t.Run(fmt.Sprint(changed),func(t *testing.T){
			root:=t.TempDir()
			dest:=filepath.Join(root,"AddOns","iMorph")
			old:=filepath.Join(root,"backup")
			for _,p:=range []string{dest,old}{if e:=os.MkdirAll(p,0755);e!=nil{t.Fatal(e)}}
			b:=[]byte("new")
			if e:=os.WriteFile(filepath.Join(dest,"Main.lua"),b,0600);e!=nil{t.Fatal(e)}
			if e:=os.WriteFile(filepath.Join(old,"Main.lua"),[]byte("old custom"),0600);e!=nil{t.Fatal(e)}
			m:=map[string]string{"Main.lua":fmt.Sprintf("%x",sha256.Sum256(b))}
			if changed{if e:=os.WriteFile(filepath.Join(dest,"extra.lua"),[]byte("keep"),0600);e!=nil{t.Fatal(e)}}
			e:=rollbackCompletedAddon(parkedAddon{path:old,dest:dest,files:m})
			if changed{
				if e==nil{t.Fatal("unknown data discarded")}
				if b,e:=os.ReadFile(filepath.Join(dest,"extra.lua"));e!=nil||string(b)!="keep"{t.Fatal("user file lost",e)}
				if _,e:=os.Stat(filepath.Join(old,"Main.lua"));e!=nil{t.Fatal("old copy lost",e)}
			}else{
				if e!=nil{t.Fatal(e)}
				if b,e:=os.ReadFile(filepath.Join(dest,"Main.lua"));e!=nil||string(b)!="old custom"{t.Fatal("old addon not restored",e)}
			}
		})
	}
}
