package main

import (
	"io"
	"errors"
	"strings"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func testSigned(t *testing.T, r launcherRelease, key ed25519.PrivateKey) []byte {
	t.Helper()
	b, e := json.Marshal(r)
	if e != nil {
		t.Fatal(e)
	}
	out, e := json.Marshal(signedRelease{base64.StdEncoding.EncodeToString(b), base64.StdEncoding.EncodeToString(ed25519.Sign(key, b))})
	if e != nil {
		t.Fatal(e)
	}
	return out
}
func TestLauncherVersionOrder(t *testing.T) {
	for _, x := range []struct {
		a, b string
		want bool
	}{{"0.13", "0.12", true}, {"0.12.1", "0.12", true}, {"0.12.0", "0.12", false}, {"0.9", "0.12", false}, {"1.0", "0.12", true}, {"bad", "0.12", false}, {"0.012", "0.11", false}} {
		if newerLauncherVersion(x.a, x.b) != x.want {
			t.Fatal(x)
		}
	}
}
func TestSignedLauncherRelease(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	now := time.Now()
	r := launcherRelease{"0.13", "windows-amd64", "https://example.org/setup.exe", fmt.Sprintf("%x", sha256.Sum256([]byte("test"))), 4, now.Add(time.Hour).UTC().Format(time.RFC3339), "Changes"}
	raw := testSigned(t, r, priv)
	if got, e := parseSignedRelease(raw, pub, now); e != nil || got != r {
		t.Fatalf("%v %v", got, e)
	}
	other, _, _ := ed25519.GenerateKey(rand.Reader)
	if _, e := parseSignedRelease(raw, other, now); e == nil {
		t.Fatal("wrong key accepted")
	}
	var s signedRelease
	json.Unmarshal(raw, &s)
	s.Payload = base64.StdEncoding.EncodeToString([]byte("changed"))
	tampered, _ := json.Marshal(s)
	if _, e := parseSignedRelease(tampered, pub, now); e == nil {
		t.Fatal("tampered payload accepted")
	}
	for _, bad := range []launcherRelease{{Version: "0.13"}, func() launcherRelease { x := r; x.URL = "http://example.org"; return x }(), func() launcherRelease { x := r; x.Expires = now.Add(-time.Hour).Format(time.RFC3339); return x }(), func() launcherRelease { x := r; x.Platform = "linux"; return x }(), func() launcherRelease { x := r; x.Size = maxInstallerBytes + 1; return x }()} {
		if _, e := parseSignedRelease(testSigned(t, bad, priv), pub, now); e == nil {
			t.Fatalf("invalid accepted: %+v", bad)
		}
	}
}
func TestLauncherUpdateTransfer(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	now := time.Now()
	data := []byte("test installer fixture, not executable")
	var r launcherRelease
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/manifest" {
			w.Write(testSigned(t, r, priv))
			return
		}
		w.Write(data)
	}))
	defer server.Close()
	r = launcherRelease{"99.0.0", "windows-amd64", server.URL + "/setup", fmt.Sprintf("%x", sha256.Sum256(data)), int64(len(data)), now.Add(time.Hour).UTC().Format(time.RFC3339), "Test"}
	cfg := updateConfig{server.URL + "/manifest", base64.StdEncoding.EncodeToString(pub)}
	got, e := fetchLauncherRelease(context.Background(), server.Client(), cfg, now)
	if e != nil || got != r {
		t.Fatalf("%+v %v", got, e)
	}
	dir := t.TempDir()
	p, e := downloadLauncherInstaller(context.Background(), server.Client(), got, dir)
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil || string(b) != string(data) {
		t.Fatal("incorrect bytes")
	}
	for _, bad := range []launcherRelease{func() launcherRelease { x := r; x.SHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("wrong"))); return x }(), func() launcherRelease { x := r; x.Size++; return x }(), func() launcherRelease { x := r; x.Version = "0.11"; return x }()} {
		d := t.TempDir()
		if _, e := downloadLauncherInstaller(context.Background(), server.Client(), bad, d); e == nil {
			t.Fatal("bad release downloaded")
		}
		if _, e := os.Stat(filepath.Join(d, "launcher-setup.exe")); !os.IsNotExist(e) {
			t.Fatal("unverified installer left behind")
		}
	}
}
func TestSecureUpdateURL(t *testing.T) {
	for _, s := range []string{"http://example.org", "https://user:pass@example.org/x", "https://example.org/x#fragment", "file:///tmp/file", "https:///x"} {
		if secureUpdateURL(s) {
			t.Fatal(s)
		}
	}
	if !secureUpdateURL("https://example.org/release.json") {
		t.Fatal("valid HTTPS rejected")
	}
}

func TestGitHubReleaseSelection(t *testing.T) {
	makeRelease:=func(v string) githubRelease {
		tag:="v"+v+"-beta"
		name:="iMorphLauncher_Setup_"+v+".exe"
		return githubRelease{Tag:tag,Prerelease:true,Assets:[]githubAsset{{Name:name,State:"uploaded",URL:githubAssetRoot+tag+"/"+name,Digest:"sha256:"+fmt.Sprintf("%x",sha256.Sum256([]byte("fixture"))),Size:7}}}
	}
	a,b:=makeRelease("0.13.2"),makeRelease("0.14")
	bad:=makeRelease("0.15");bad.Assets[0].Digest=""
	draft:=makeRelease("0.16");draft.Draft=true
	foreign:=makeRelease("0.17");foreign.Assets[0].URL="https://example.org/setup.exe"
	got,e:=selectGitHubRelease([]githubRelease{a,draft,foreign,b,bad,makeRelease("0.12")},"0.13.1")
	if e!=nil || got.Version!="0.14" || got.URL!=b.Assets[0].URL {t.Fatalf("%+v %v",got,e)}
	got,e=selectGitHubRelease([]githubRelease{draft,foreign,bad,makeRelease("0.13.1")},"0.13.1")
	if e==nil || got.Version!="" {t.Fatalf("invalid update: %+v %v",got,e)}
}

func TestLauncherUpdateButtonAlwaysAvailable(t *testing.T){
	for _,x:=range []struct{available string;done,failed,checking bool;want string}{
		{"",false,false,false,"Проверить обновления лаунчера"},
		{"",false,false,true,"Проверить обновления лаунчера"},
		{"",true,true,false,"Проверить обновления лаунчера"},
		{"",true,false,false,"Проверить обновления лаунчера"},
		{"0.13.5",true,false,false,"Обновить лаунчер до 0.13.5"},
	}{
		b,s:=launcherUpdatePresentation("0.13.4",x.available,x.done,x.failed,x.checking)
		if b!=x.want||!strings.Contains(s,"0.13.4"){t.Fatal(b,s)}
	}
}

func TestLauncherProgressAndStall(t *testing.T){
	data:=make([]byte,10000)
	server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Content-Length",fmt.Sprint(len(data)))
		if r.URL.Path=="/stall"{
			w.Write(data[:1000]);w.(http.Flusher).Flush()
			<-r.Context().Done();return
		}
		for i:=0;i<len(data);i+=1000{w.Write(data[i:i+1000]);w.(http.Flusher).Flush()}
	}))
	defer server.Close()
	r:=launcherRelease{Version:"99.0.0",Platform:"windows-amd64",URL:server.URL+"/ok",SHA256:fmt.Sprintf("%x",sha256.Sum256(data)),Size:int64(len(data))}
	var progress []int
	if _,e:=downloadLauncherInstallerProgress(context.Background(),server.Client(),r,t.TempDir(),time.Second,func(p int){progress=append(progress,p)});e!=nil{t.Fatal(e)}
	if len(progress)==0||progress[len(progress)-1]!=100{t.Fatal(progress)}
	for i:=1;i<len(progress);i++{if progress[i]<=progress[i-1]{t.Fatal(progress)}}
	r.URL=server.URL+"/stall"
	dir:=t.TempDir()
	if _,e:=downloadLauncherInstallerProgress(context.Background(),server.Client(),r,dir,100*time.Millisecond,nil);!errors.Is(e,errInstallerIdle){t.Fatal(e)}
	if _,e:=os.Stat(filepath.Join(dir,"launcher-setup.exe"));!os.IsNotExist(e){t.Fatal("partial file remains")}
	ctx,cancel:=context.WithCancel(context.Background())
	defer cancel()
	dir=t.TempDir()
	if _,e:=downloadLauncherInstallerProgress(ctx,server.Client(),r,dir,time.Second,func(int){cancel()});!errors.Is(e,context.Canceled){t.Fatal(e)}
	if _,e:=os.Stat(filepath.Join(dir,"launcher-setup.exe"));!os.IsNotExist(e){t.Fatal("cancelled file remains")}
}

func TestRetryableUpdateErrors(t *testing.T){
	for _,e:=range []error{errInstallerIdle,context.DeadlineExceeded,io.ErrUnexpectedEOF,updateStatusError(503),updateStatusError(429)}{if !retryableUpdateError(e){t.Fatal(e)}}
	for _,e:=range []error{nil,context.Canceled,updateStatusError(403),updateStatusError(404),errors.New("SHA-256 mismatch")}{if retryableUpdateError(e){t.Fatal(e)}}
}
