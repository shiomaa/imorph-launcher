package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

const fixtureLink = "https://mega.nz/file/ABCDEFGH#EBAQEBAQEBALQDzHwpZH2hAREhMUFRYXA0k2zM6bSdU"
const fixtureAttr = "XzFXgieBIqsyS2HOqDKtEpauyEEZ5OxVijpv0bVkNx9WjrdnYXBZ0eUVwYNjf0q1"
const fixtureGame = "12.1.7.71586"
const fixtureMorph = "1.5.393"
const fixtureName = "iMorph-1.5.393[12.1.7.71586].zip"

func encryptedFixture(t *testing.T) []byte {
	t.Helper()
	plain := make([]byte, 2500003)
	for i := range plain {
		plain[i] = byte((i*17 + 13) % 251)
	}
	key := make([]byte, 16)
	iv := make([]byte, 16)
	for i := range key {
		key[i] = byte(i)
	}
	for i := 0; i < 8; i++ {
		iv[i] = byte(i + 16)
	}
	b, _ := aes.NewCipher(key)
	cipher.NewCTR(b, iv).XORKeyStream(plain, plain)
	if fmt.Sprintf("%x", sha256.Sum256(plain)) != "206a15d65a677963758e7ea1113554a0f508bc0f1505b3d33388a960e480c3f3" {
		t.Fatal("independent fixture mismatch")
	}
	return plain
}
func TestMegaLinks(t *testing.T) {
	for _, s := range []string{fixtureLink, strings.Replace(fixtureLink, "/file/ABCDEFGH#", "/#!ABCDEFGH!", 1), "https://mega.nz/file/HGFEDCBA#EBAQEBAQEBALQDzHwpZH2hAREhMUFRYXA0k2zM6bSdU"} {
		if _, _, e := parseMegaLink(s); e != nil {
			t.Fatal(e)
		}
	}
	for _, s := range []string{"http" + fixtureLink[5:], strings.Replace(fixtureLink, "mega.nz", "mega.nz.evil.com", 1), strings.Replace(fixtureLink, "file/", "folder/", 1), strings.Split(fixtureLink, "#")[0], fixtureLink + "x"} {
		if _, _, e := parseMegaLink(s); e == nil {
			t.Fatal("accepted", s)
		}
	}
}
func TestMegaName(t *testing.T) {
	_, k, _ := parseMegaLink(fixtureLink)
	b, _ := megaCipher(k)
	name, e := megaName(fixtureAttr, b)
	if e != nil || name != fixtureName {
		t.Fatal(name, e)
	}
	if _, e := megaName("x", b); e == nil {
		t.Fatal("bad attributes accepted")
	}
}
func TestMegaDecrypt(t *testing.T) {
	_, k, _ := parseMegaLink(fixtureLink)
	enc := encryptedFixture(t)
	var out bytes.Buffer
	last := 0
	if e := decryptMega(bytes.NewReader(enc), &out, int64(len(enc)), k, func(p int) {
		if p < last || p > 100 {
			t.Fatal(p)
		}
		last = p
	}); e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(out.Bytes())
	if hex.EncodeToString(sum[:]) != "c62236b07d231f771ff74e7ffc5a0e2d5cb08f7723762c3542c501ec929b6179" || last != 100 {
		t.Fatal("wrong bytes or progress")
	}
}
func TestMegaCorruption(t *testing.T) {
	_, k, _ := parseMegaLink(fixtureLink)
	enc := encryptedFixture(t)
	enc[100] ^= 1
	for _, v := range [][]byte{enc, enc[:len(enc)-1], append(enc, 1)} {
		if e := decryptMega(bytes.NewReader(v), io.Discard, 2500003, k, nil); e == nil {
			t.Fatal("accepted invalid transfer")
		}
	}
}

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestDownloadMega(t *testing.T) {
	enc := encryptedFixture(t)
	for _, mode := range []string{"success", "bad-mac", "wrong-build", "wrong-morph", "quota", "bad-host", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			downloadCalls := 0
			c := &http.Client{Transport: testTransport(func(r *http.Request) (*http.Response, error) {
				if r.Method == "POST" {
					v := fmt.Sprintf(`[{"g":"https://download.userstorage.mega.co.nz/file","s":%d,"at":"%s"}]`, len(enc), fixtureAttr)
					if mode == "bad-host" {
						v = strings.Replace(v, "download.userstorage.mega.co.nz", "evil.example", 1)
					}
					if mode == "quota" {
						v = "[-17]"
					}
					return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(v)), Header: make(http.Header)}, nil
				}
				downloadCalls++
				b := append([]byte(nil), enc...)
				if mode == "bad-mac" {
					b[123] ^= 1
				}
				return &http.Response{StatusCode: 200, ContentLength: int64(len(b)), Body: io.NopCloser(bytes.NewReader(b)), Header: make(http.Header)}, nil
			})}
			g, m := fixtureGame, fixtureMorph
			if mode == "wrong-build" {
				g = "12.1.7.1"
			}
			if mode == "wrong-morph" {
				m = "1.5.999"
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			p, e := downloadMega(ctx, c, fixtureLink, dir, g, m, func(int) {
				if mode == "cancel" {
					cancel()
				}
			})
			files, _ := os.ReadDir(dir)
			if mode == "success" {
				if e != nil || len(files) != 1 || !strings.HasSuffix(p, fixtureName) {
					t.Fatal(p, e, files)
				}
			} else {
				if e == nil || len(files) != 0 {
					t.Fatal("unsafe result", p, e, files)
				}
				if (mode == "wrong-build" || mode == "wrong-morph" || mode == "bad-host" || mode == "quota") && downloadCalls != 0 {
					t.Fatal("unexpected download")
				}
			}
		})
	}
}
func TestSiteBaseLinks(t *testing.T) {
	a := `<h5>Retail</h5><p>WoW ` + fixtureGame + ` · iMorph v` + fixtureMorph + `</p>`
	link := `<a href="` + fixtureLink + `">Base</a>`
	classic := `<h5>Classic</h5><p>WoW 5.5.4.71317 · iMorph v1.5.353</p>`
	for _, v := range []struct{ p, w string }{{a + link + classic + link, fixtureLink}, {a + classic + link, ""}, {a + link + link, ""}, {strings.Replace(a, "Retail", "Retail Outdated", 1) + link, ""}, {a + `<a href="` + fixtureLink + `">Menu</a>`, ""}, {a + `<!--` + link + `-->`, ""}, {a + link + a + link, fixtureLink}} {
		if got := siteBaseLink(v.p, fixtureGame, fixtureMorph); got != v.w {
			t.Fatalf("got %q expected %q", got, v.w)
		}
	}
}

func TestCurrentEditionLinksBeforeHistory(t *testing.T) {
	card:=`<h5>Retail</h5><p>WoW `+fixtureGame+` · iMorph v`+fixtureMorph+`</p>`
	start:=strings.Index(fixtureLink,"/file/")+len("/file/")
	other:=fixtureLink[:start]+"IJKLMNOP"+fixtureLink[start+8:]
	anchor:=func(ed,link string)string{return `<a href="`+link+`">`+ed+`</a>`}
	for _,ed:=range []string{"Base","Net","Menu"}{
		page:=card+anchor(ed,fixtureLink)+card+anchor(ed,other)
		if got:=siteEditionLink(page,"Retail",ed,fixtureGame,fixtureMorph);got!=fixtureLink{t.Fatal(ed,got)}
		if got:=siteEditionLink(card+anchor(ed,fixtureLink)+anchor(ed,other),"Retail",ed,fixtureGame,fixtureMorph);got!=""{t.Fatal("ambiguous card",ed)}
		if got:=siteEditionLink(card+anchor("wrong",fixtureLink)+card+anchor(ed,other),"Retail",ed,fixtureGame,fixtureMorph);got!=""{t.Fatal("unexpected fallback to history",ed)}
	}
}

func TestEditionLinksDoNotMix(t *testing.T){
	card:=`<h5>Retail</h5><p>WoW `+fixtureGame+` · iMorph v`+fixtureMorph+`</p>`
	ids:=[]string{"ABCDEFGH","IJKLMNOP","QRSTUVWX"}
	names:=[]string{"Base","Net","Menu"}
	start:=strings.Index(fixtureLink,"/file/")+len("/file/")
	links:=map[string]string{}
	for i,ed:=range names{
		link:=fixtureLink[:start]+ids[i]+fixtureLink[start+8:]
		links[ed]=link
		card+=`<a href="`+link+`">`+ed+`</a>`
	}
	for _,ed:=range names{
		if got:=siteEditionLink(card,"Retail",ed,fixtureGame,fixtureMorph);got!=links[ed]{t.Fatal(ed,got)}
	}
}

func TestMegaManualProxy(t *testing.T){
	for _,x:=range []struct{cfg,bypass,want string}{
		{"127.0.0.1:8080","","http://127.0.0.1:8080"},
		{"http=127.0.0.1:80;https=127.0.0.1:10809","","http://127.0.0.1:10809"},
		{"127.0.0.1:8080","*.mega.co.nz",""},
		{"http=127.0.0.1:80","",""},
		{"https=socks5://127.0.0.1:1080","","socks5://127.0.0.1:1080"},
	}{
		req,_:=http.NewRequest("GET","https://g.api.mega.co.nz/cs",nil)
		p,e:=manualMegaProxy(x.cfg,x.bypass,req.URL)
		got:="";if p!=nil{got=p.String()}
		if e!=nil||got!=x.want{t.Fatal(x,got,e)}
	}
	req,_:=http.NewRequest("GET","https://g.api.mega.co.nz/cs",nil)
	if _,e:=manualMegaProxy("ftp://proxy.example","",req.URL);e==nil{t.Fatal("unsupported proxy accepted")}
}
func TestMegaRetryAndDiagnostic(t *testing.T){
	ctx:=context.Background()
	for _,x:=range []struct{status,wantCalls int}{{503,3},{509,1},{429,1},{403,1}}{
		n:=0
		_,e:=retryMega(ctx,0,func()(string,error){n++;return "",megaHTTPError("test",x.status)},nil)
		if e==nil||n!=x.wantCalls{t.Fatal(x,n,e)}
	}
	n:=0
	got,e:=retryMega(ctx,0,func()(string,error){n++;if n==1{return "",megaHTTPError("test",503)};return "archive",nil},nil)
	if got!="archive"||e!=nil||n!=2{t.Fatal(got,e,n)}
	req,_:=http.NewRequest("GET","https://g.api.mega.co.nz/SECRET?token=SECRET",nil)
	e=megaNetworkError("test",req,nil,fmt.Errorf("connection reset SECRET"))
	if !strings.Contains(e.Error(),"соединение сброшено")||strings.Contains(e.Error(),"SECRET"){t.Fatal(e)}
	n=0
	cancelCtx,cancel:=context.WithCancel(ctx)
	_,e=retryMega(cancelCtx,0,func()(string,error){n++;cancel();return "",megaHTTPError("test",503)},nil)
	if e==nil||n!=1{t.Fatal(n,e)}
}
func TestMegaRetryFreshArchive(t *testing.T){
	enc:=encryptedFixture(t)
	dir:=t.TempDir()
	n:=0
	c:=&http.Client{Transport:testTransport(func(r *http.Request)(*http.Response,error){
		if r.Method=="POST"{v:=fmt.Sprintf(`[{"g":"https://download.userstorage.mega.co.nz/file","s":%d,"at":"%s"}]`,len(enc),fixtureAttr);return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(v)),Header:make(http.Header)},nil}
		n++
		data:=enc;if n==1{data=enc[:200000]}
		return &http.Response{StatusCode:200,ContentLength:int64(len(enc)),Body:io.NopCloser(bytes.NewReader(data)),Header:make(http.Header)},nil
	})}
	p,e:=retryMega(context.Background(),0,func()(string,error){return downloadMega(context.Background(),c,fixtureLink,dir,fixtureGame,fixtureMorph,nil)},nil)
	files,_:=os.ReadDir(dir)
	if e!=nil||n!=2||len(files)!=1||!strings.HasSuffix(p,fixtureName){t.Fatal(n,p,e,files)}
}
