package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadProfilePreferences(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profiles.json")
	if prefs, err := readProfilePreferences(path); err != nil || prefs.Product != "" {
		t.Fatalf("missing preferences: %+v, %v", prefs, err)
	}
	for _, tt := range []struct {
		name, input, product string
		wantErr              bool
	}{
		{name: "existing preferences", input: `{"Product":"retail","Editions":{"retail":"Base"}}`, product: "retail"},
		{name: "partial type mismatch", input: `{"Product":"retail","KeepOpen":"false"}`, wantErr: true},
		{name: "truncated JSON", input: `{"Product":"retail"`, wantErr: true},
		{name: "oversized JSON", input: strings.Repeat(" ", maxStateBytes+1), wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tt.input), 0600); err != nil {
				t.Fatal(err)
			}
			prefs, err := readProfilePreferences(path)
			if (err != nil) != tt.wantErr || prefs.Product != tt.product {
				t.Fatalf("profile preferences = %+v, %v", prefs, err)
			}
		})
	}
}

func TestProfileSeparation(t *testing.T) {
	root := t.TempDir()
	seen := map[string]bool{}
	for _, p := range gameProfiles {
		for _, e := range []string{"Base", "Net", "Menu"} {
			install, state, audit := profilePaths(root, p, e)
			for _, x := range []string{install, state, audit} {
				if seen[x] {
					t.Fatal("collision", x)
				}
				seen[x] = true
			}
			if install != filepath.Join(root,"Profiles",p.ID,strings.ToLower(e),"iMorph"){
				t.Fatal("non-uniform profile path",install)
			}
		}
		for _, e := range p.Exes {
			path := filepath.Join(root, p.Folder, e)
			got, ok := profileForPath(path)
			if !ok || got.ID != p.ID {
				t.Fatal(path, got)
			}
		}
	}
	for _, p := range []string{filepath.Join(root, "_classic_era_", "Wow.exe"), filepath.Join(root, "_ptr_", "Wow.exe"), filepath.Join(root, "_retail_", "RuniMorph.exe")} {
		if _, ok := profileForPath(p); ok {
			t.Fatal("accepted", p)
		}
	}
}
func TestArchiveEditions(t *testing.T) {
	for _, v := range []struct{ name, ed string }{{"iMorph-1.5.353[5.5.4.71317].zip", "Base"}, {"iMorph-1.5.353 (net)[5.5.4.71317].zip", "Net"}, {"iMorph-1.5.353(menu)[5.5.4.71317].zip", "Menu"}} {
		a, ok := archiveDetails(v.name)
		if !ok || a.Edition != v.ed || a.Game != "5.5.4.71317" || a.Morph != "1.5.353" {
			t.Fatal(v, a)
		}
	}
	for _, name := range []string{"iMorph-1.5.353(foo)[5.5.4.71317].zip", "../iMorph-1.5.353[5.5.4.71317].zip", "iMorph-1.5.353[5.5.4.71317].zip.exe"} {
		if _, ok := archiveDetails(name); ok {
			t.Fatal(name)
		}
	}
}
func TestAllProductsAndLinks(t *testing.T) {
	var h strings.Builder
	for i, p := range gameProfiles {
		fmt.Fprintf(&h, "<h5>%s</h5><div>WoW 1.2.3.%d · iMorph v1.5.353</div>", p.Site, 70000+i)
		for j, e := range []string{"Base", "Net", "Menu"} {
			fmt.Fprintf(&h, `<a href="%s">%s</a>`, strings.Replace(fixtureLink, "ABCDEFGH", fmt.Sprintf("%08d", i*3+j), 1), e)
		}
	}
	h.WriteString("<h5>Classic Outdated</h5><p>WoW 1.2.3.69999 · iMorph v1.5.100</p>")
	for i, p := range gameProfiles {
		g := fmt.Sprintf("1.2.3.%d", 70000+i)
		r, e := parseSiteFor(h.String(), p.Site)
		if e != nil || !published(r, g, "1.5.353") {
			t.Fatal(p, r, e)
		}
		for k := range gameProfiles {
			if k != i && hasGame(r, fmt.Sprintf("1.2.3.%d", 70000+k)) {
				t.Fatal("cross-product", p, r)
			}
		}
		for j, ed := range []string{"Base", "Net", "Menu"} {
			want := strings.Replace(fixtureLink, "ABCDEFGH", fmt.Sprintf("%08d", i*3+j), 1)
			if got := siteEditionLink(h.String(), p.Site, ed, g, "1.5.353"); got != want {
				t.Fatal(p, ed, got, want)
			}
		}
	}
}
func TestDownloadRejectsWrongEdition(t *testing.T) {
	c := &http.Client{Transport: testTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" {
			t.Fatal("wrong edition should be rejected before transfer")
		}
		v := fmt.Sprintf(`[{"g":"https://download.userstorage.mega.co.nz/file","s":2500003,"at":"%s"}]`, fixtureAttr)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(v)), Request: r}, nil
	})}
	if _, e := downloadMegaEdition(context.Background(), c, fixtureLink, t.TempDir(), fixtureGame, fixtureMorph, "Net", nil); e == nil {
		t.Fatal("accepted Base as Net")
	}
}
func TestAddonsAllProfiles(t *testing.T) {
	src, _, manifest := addonFixture(t, "iMorph")
	for _, p := range gameProfiles {
		dir := filepath.Join(t.TempDir(), p.Folder)
		if e := os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
		wow := filepath.Join(dir, p.Exes[0])
		if e := os.WriteFile(wow, []byte("fixture"), 0600); e != nil {
			t.Fatal(e)
		}
		names, e := syncAddons(src, wow, manifest)
		if e != nil || len(names) != 1 {
			t.Fatal(p, e, names)
		}
		if _, e = os.Stat(filepath.Join(dir, "Interface", "AddOns", "iMorph", "iMorph.toc")); e != nil {
			t.Fatal(e)
		}
	}
}

func TestExpandedEditionsAllKnownProfiles(t *testing.T){
	for _,p:=range gameProfiles{
		for _,x:=range []struct{e,w,lower string}{{"Base","Net,Menu",""},{"Net","Menu","Base"},{"Menu","","Net,Base"}}{
			if got:=strings.Join(expandedEditions(p.ID,x.e),",");got!=x.w{t.Fatal(p.ID,x.e,got)}
			if got:=strings.Join(lowerEditions(p.ID,x.e),",");got!=x.lower{t.Fatal(p.ID,x.e,got)}
		}
	}
	if len(expandedEditions("unknown","Base"))!=0||len(lowerEditions("unknown","Menu"))!=0{t.Fatal("unknown profile accepted")}
}

func TestReuseReleaseRequiresCurrentPublishedBuild(t *testing.T){
	r:=[]Release{{Game:"12.1.7.71586",Morph:"1.5.395"}}
	g:="12.1.7.71586"
	if !reuseReleaseAllowed(g,g,"1.5.395",r){t.Fatal("valid release rejected")}
	if reuseReleaseAllowed(g,"12.0.1.66384","1.5.395",r)||reuseReleaseAllowed(g,g,"1.5.394",r)||reuseReleaseAllowed(g,g,"1.5.395",nil){t.Fatal("wrong or unverified release accepted")}
	if reuseReleaseAllowed(g,g,"1.5.395",append(r,Release{Game:g,Morph:"1.5.396"})){t.Fatal("obsolete edition reused")}
	if reuseReleaseAllowed(g,g,"1.5.395",[]Release{{Game:g,Morph:"1.5.395",Outdated:true}}){t.Fatal("outdated edition reused")}
}

func TestExpandedAddonIdentity(t *testing.T){
	if !hasExpandedAddon(map[string]string{"iMorphNet/iMorphNet.toc":"fixture"}){t.Fatal("Net addon missing")}
	if hasExpandedAddon(map[string]string{"iMorph/iMorph.toc":"fixture"})||hasExpandedAddon(nil)||hasExpandedAddon(map[string]string{"iMorphNet/iMorphNet.toc":"fixture","iMorph/iMorph.toc":"fixture"}){t.Fatal("ambiguous addon accepted")}
}

func TestReuseEditionForeverAndOtherProfiles(t *testing.T){
	game,morph:="1.60.1.71619","1.5.395"
	selected:=[]Release{{Game:game,Morph:morph,BaseURL:fixtureLink}}
	candidate:=[]Release{{Game:game,Morph:morph,BaseURL:strings.Replace(fixtureLink,"ABCDEFGH","IJKLMNOP",1)}}
	files:=map[string]string{"iMorphNet/iMorphNet.toc":"fixture"}
	for _,p:=range gameProfiles{
		for _,x:=range []struct{want,have string;ok bool}{{"Base","Menu",true},{"Base","Net",true},{"Net","Menu",true},{"Menu","Net",false},{"Net","Base",false},{"Base","Base",false}}{
			if got:=reuseEditionAllowed(p.ID,x.want,x.have,game,game,morph,selected,candidate,files);got!=x.ok{t.Fatal(p.ID,x,got)}
		}
	}
	if reuseEditionAllowed("forever","Net","Menu",game,"12.1.7.71586",morph,selected,candidate,files){t.Fatal("cross-build reuse")}
	if reuseEditionAllowed("forever","Base","Menu",game,game,morph,selected,[]Release{{Game:game,Morph:morph}},files){t.Fatal("unconfirmed edition link")}
	if reuseEditionAllowed("forever","Base","Menu",game,game,morph,selected,append(candidate,Release{Game:game,Morph:"1.5.396"}),files){t.Fatal("obsolete edition reused")}
	if reuseEditionAllowed("forever","Net","Menu",game,game,morph,selected,candidate,map[string]string{"iMorph/iMorph.toc":"fixture"}){t.Fatal("wrong addon structure")}
	if reuseEditionAllowed("unknown","Base","Menu",game,game,morph,selected,candidate,files){t.Fatal("unknown profile")}
}

func TestPreferExpandedEditionAvoidsRedundantAddonSwitch(t *testing.T){
	for _,x:=range []struct{name string; exact,needs,fallback,ready,err,want bool}{
		{"ready exact",true,false,false,true,false,false},
		{"Base needs switch but Menu ready",true,true,false,true,false,true},
		{"both need addon",true,true,false,false,false,false},
		{"missing exact first fallback",false,false,false,false,false,true},
		{"missing exact prefer ready",false,false,true,true,false,true},
		{"keep first unready fallback",false,false,true,false,false,false},
		{"candidate addon error",false,false,false,true,true,false},
	}{
		if got:=preferExpandedEdition(x.exact,x.needs,x.fallback,x.ready,x.err);got!=x.want{t.Fatal(x,got)}
	}
}

func legacyBaseFixture(t *testing.T,root string)map[string]string{
	t.Helper()
	install,state,audit:=pathsInProfile(root)
	if e:=os.MkdirAll(filepath.Join(install,"iMorph"),0755);e!=nil{t.Fatal(e)}
	files:=map[string]string{}
	for _,name:=range []string{"iMorph.dll","RuniMorph.exe","iMorph/iMorph.toc","user-extra.txt"}{
		b:=[]byte("synthetic "+name)
		if e:=os.WriteFile(filepath.Join(install,filepath.FromSlash(name)),b,0600);e!=nil{t.Fatal(e)}
		if name!="user-extra.txt"{files[name]=fmt.Sprintf("%x",sha256.Sum256(b))}
	}
	b,e:=json.Marshal(map[string]any{"Game":"12.1.7.71586","Morph":"1.5.395","Files":files,"WowPath":"preserve-me","KeepOpen":true})
	if e!=nil{t.Fatal(e)}
	if e=os.WriteFile(state,b,0600);e!=nil{t.Fatal(e)}
	if e=os.WriteFile(audit,[]byte("history"),0600);e!=nil{t.Fatal(e)}
	return files
}
func TestRetailBaseMigration(t *testing.T){
	root:=t.TempDir();p,_:=profileByID("retail")
	files:=legacyBaseFixture(t,root)
	old,state,audit:=pathsInProfile(root)
	before,_:=os.ReadFile(state)
	if got,_,_:=profilePaths(root,p,"Base");got!=old{t.Fatal("legacy path lost")}
	if _,e:=migrateRetailBase(root,false);e!=nil{t.Fatal(e)}
	if got,_,_:=profilePaths(root,p,"Base");got!=old{t.Fatal("migration while game running")}
	if note,e:=migrateRetailBase(root,true);e!=nil||note==""{t.Fatal(note,e)}
	install,newState,newAudit:=profilePaths(root,p,"Base")
	if install!=filepath.Join(root,"Profiles","retail","base","iMorph"){t.Fatal(install)}
	if e:=checkManifest(install,files);e!=nil{t.Fatal(e)}
	if b,e:=os.ReadFile(newState);e!=nil||string(b)!=string(before){t.Fatal("state not preserved",e)}
	if b,e:=os.ReadFile(newAudit);e!=nil||string(b)!="history"{t.Fatal("history not preserved",e)}
	if b,e:=os.ReadFile(filepath.Join(install,"user-extra.txt"));e!=nil||string(b)!="synthetic user-extra.txt"{t.Fatal("extra not preserved",e)}
	for _,path:=range []string{old,state,audit}{if _,e:=os.Lstat(path);!os.IsNotExist(e){t.Fatal("legacy still present",path,e)}}
	backups,e:=os.ReadDir(filepath.Join(root,"Backup"));if e!=nil||len(backups)!=1{t.Fatal(backups,e)}
	bi,bs,ba:=pathsInProfile(filepath.Join(root,"Backup",backups[0].Name()))
	if e:=checkManifest(bi,files);e!=nil{t.Fatal("backup",e)}
	if b,e:=os.ReadFile(bs);e!=nil||string(b)!=string(before){t.Fatal("backup state",e)}
	if b,e:=os.ReadFile(ba);e!=nil||string(b)!="history"{t.Fatal("backup history",e)}
	if _,e=migrateRetailBase(root,true);e!=nil{t.Fatal(e)}
}
func TestRetailBaseMigrationPreservesConflictsAndUnverified(t *testing.T){
	p,_:=profileByID("retail")
	for _,mode:=range []string{"unregistered","damaged","conflict","staging blocked"}{
		t.Run(mode,func(t *testing.T){
			root:=t.TempDir();legacyBaseFixture(t,root);old,state,_:=pathsInProfile(root)
			dest:=canonicalProfileDir(root,p,"Base")
			switch mode{
			case "unregistered":if e:=os.Remove(state);e!=nil{t.Fatal(e)}
			case "damaged":if e:=os.WriteFile(filepath.Join(old,"iMorph.dll"),[]byte("changed"),0600);e!=nil{t.Fatal(e)}
			case "conflict":if e:=os.MkdirAll(dest,0755);e!=nil{t.Fatal(e)};if e:=os.WriteFile(filepath.Join(dest,"keep.txt"),[]byte("keep"),0600);e!=nil{t.Fatal(e)}
			case "staging blocked":if e:=os.WriteFile(filepath.Join(root,"Profiles"),[]byte("keep"),0600);e!=nil{t.Fatal(e)}
			}
			_,e:=migrateRetailBase(root,true)
			if mode=="staging blocked"&&e==nil{t.Fatal("expected failure")}
			if _,e:=os.Stat(filepath.Join(old,"RuniMorph.exe"));e!=nil{t.Fatal("original lost",e)}
			if mode=="conflict"{
				if b,e:=os.ReadFile(filepath.Join(dest,"keep.txt"));e!=nil||string(b)!="keep"{t.Fatal("destination overwritten")}
			}else if got,_,_:=profilePaths(root,p,"Base");got!=old{t.Fatal("legacy fallback lost",got)}
		})
	}
}
func TestCleanProfileDoesNotCreateFolders(t *testing.T){
	root:=t.TempDir();p,_:=profileByID("retail")
	empty:=filepath.Join(root,"iMorph")
	if e:=os.Mkdir(empty,0755);e!=nil{t.Fatal(e)}
	if _,e:=migrateRetailBase(root,false);e!=nil{t.Fatal(e)}
	if _,e:=os.Lstat(empty);!os.IsNotExist(e){t.Fatal("empty legacy folder retained",e)}
	profilePaths(root,p,"Base")
	if _,e:=os.Lstat(filepath.Join(root,"Profiles"));!os.IsNotExist(e){t.Fatal("profiles created before install",e)}
}
