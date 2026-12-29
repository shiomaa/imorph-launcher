package main

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) (string, map[string]string) {
	t.Helper()
	d := t.TempDir()
	m := map[string]string{}
	for n, v := range map[string]string{"iMorph.dll": "dll", "RuniMorph.exe": "exe", "iMorph/iMorph.toc": "addon"} {
		p := filepath.Join(d, filepath.FromSlash(n))
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
		m[n] = fmt.Sprintf("%x", sha256.Sum256([]byte(v)))
	}
	return d, m
}
func TestManifest(t *testing.T) {
	d, m := fixture(t)
	if e := checkManifest(d, m); e != nil {
		t.Fatal(e)
	}
	os.WriteFile(filepath.Join(d, "iMorph", "iMorph.toc"), []byte("changed"), 0600)
	if e := checkManifest(d, m); e == nil || !strings.Contains(e.Error(), "iMorph/iMorph.toc") {
		t.Fatal(e)
	}
}
func TestMissing(t *testing.T) {
	d, m := fixture(t)
	os.Remove(filepath.Join(d, "iMorph.dll"))
	if e := checkManifest(d, m); e == nil {
		t.Fatal("missing accepted")
	}
}
func TestUnsafe(t *testing.T) {
	for _, n := range []string{"../x", "a/../x", "a\\b", "C:/x", "/x", "a/NUL.txt", "a/x.", "a/x ", "a/\n"} {
		if safeRel(n) {
			t.Fatal(n)
		}
	}
}
func TestLegacy(t *testing.T) {
	d, _ := fixture(t)
	if checkManifest(d, nil) == nil {
		t.Fatal("legacy accepted")
	}
}
func TestRestoreCopy(t *testing.T) {
	d, m := fixture(t)
	dest := t.TempDir()
	if e := copyManifest(d, dest, m); e != nil {
		t.Fatal(e)
	}
	if e := checkManifest(dest, m); e != nil {
		t.Fatal(e)
	}
}
func TestCaseDuplicate(t *testing.T) {
	d, m := fixture(t)
	m["IMORPH.DLL"] = m["iMorph.dll"]
	if checkManifest(d, m) == nil {
		t.Fatal("duplicate accepted")
	}
}
func TestReleaseSuperseded(t *testing.T) {
	r := []Release{{Game: "1", Morph: "1.5.388"}, {Game: "1", Morph: "1.5.389"}}
	if releaseAllowed(r, "1", "1.5.388", "discord-manual") {
		t.Fatal("older allowed")
	}
	if !releaseAllowed(r, "1", "1.5.389", "website") {
		t.Fatal("newer rejected")
	}
}
func TestExplicitOutdated(t *testing.T) {
	r := []Release{{Game: "1", Morph: "1.5.388", Outdated: true}}
	if releaseAllowed(r, "1", "1.5.388", "discord-manual") {
		t.Fatal("outdated allowed")
	}
	if !releaseAllowed(nil, "1", "1.5.388", "discord-manual") {
		t.Fatal("manual fallback rejected")
	}
}

func TestDiscardManagedTree(t *testing.T){
	for _,mode:=range []string{"exact","extra","changed","empty dir","missing","invalid manifest"}{
		t.Run(mode,func(t *testing.T){
			root,m:=fixture(t)
			switch mode{
			case "extra":if e:=os.WriteFile(filepath.Join(root,"custom.lua"),[]byte("keep"),0600);e!=nil{t.Fatal(e)}
			case "changed":if e:=os.WriteFile(filepath.Join(root,"iMorph.dll"),[]byte("keep"),0600);e!=nil{t.Fatal(e)}
			case "empty dir":if e:=os.Mkdir(filepath.Join(root,"extra"),0755);e!=nil{t.Fatal(e)}
			case "missing":if e:=os.Remove(filepath.Join(root,"iMorph.dll"));e!=nil{t.Fatal(e)}
			case "invalid manifest":m["../outside"]="invalid"
			}
			if got:=discardManagedTree(root,m);got!=(mode=="exact"){t.Fatal(mode,got)}
			if mode=="exact"{if _,e:=os.Lstat(root);!os.IsNotExist(e){t.Fatal("not removed",e)}}else{
				if _,e:=os.ReadFile(filepath.Join(root,"RuniMorph.exe"));e!=nil{t.Fatal("known file removed from unknown tree",e)}
			}
		})
	}
}

func TestManifestRejectsLinkedRootAndAncestor(t *testing.T){
	src,m:=fixture(t)
	parent:=t.TempDir()
	link:=filepath.Join(parent,"link")
	if e:=os.Symlink(src,link);e!=nil{t.Skip("symlinks unavailable: "+e.Error())}
	if checkManifest(link,m)==nil||exactManagedTree(link,m)||discardManagedTree(link,m){t.Fatal("linked root accepted")}
	if e:=checkManifest(src,m);e!=nil{t.Fatal("source changed",e)}
	outer:=t.TempDir()
	nested:=filepath.Join(outer,"nested")
	if e:=os.Mkdir(nested,0755);e!=nil{t.Fatal(e)}
	if e:=copyManifest(src,nested,m);e!=nil{t.Fatal(e)}
	ancestor:=filepath.Join(parent,"outer")
	if e:=os.Symlink(outer,ancestor);e!=nil{t.Fatal(e)}
	if checkManifest(filepath.Join(ancestor,"nested"),m)==nil{t.Fatal("linked ancestor accepted")}
}

func TestArchiveHeaderLimits(t *testing.T){
	makeFile:=func(n string)*zip.File{return &zip.File{FileHeader:zip.FileHeader{Name:n}}}
	for _,v:=range []struct{names []string;ok bool}{
		{[]string{"package/","package/iMorph.dll","package/RuniMorph.exe"},true},
		{[]string{"package/iMorph.dll","../outside"},false},
		{[]string{"package/iMorph.dll","package/IMORPH.DLL"},false},
		{[]string{"COM¹.txt"},false},{[]string{"CON .txt"},false},{[]string{"CONOUT$"},false},
	}{
		var entries []*zip.File;for _,n:=range v.names{entries=append(entries,makeFile(n))}
		if got:=validateArchiveHeaders(entries)==nil;got!=v.ok{t.Fatal(v,got)}
	}
	if validateArchiveHeaders(make([]*zip.File,maxArchiveEntries+1))==nil{t.Fatal("too many entries accepted")}
	f:=makeFile("link");f.SetMode(os.ModeSymlink|0777)
	if validateArchiveHeaders([]*zip.File{f})==nil{t.Fatal("symlink accepted")}
}
