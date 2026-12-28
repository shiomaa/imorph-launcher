package main
import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)
func TestArtworkDownloadAndCache(t *testing.T){
	for _,format:=range []string{"png","jpg"}{
		var encoded bytes.Buffer
		img:=image.NewRGBA(image.Rect(0,0,64,32))
		if format=="png"{if e:=png.Encode(&encoded,img);e!=nil{t.Fatal(e)}}else{if e:=jpeg.Encode(&encoded,img,nil);e!=nil{t.Fatal(e)}}
		server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Write(encoded.Bytes())}))
		req,_:=http.NewRequest("GET",server.URL,nil)
		b,e:=readArtworkHTTP(server.Client(),req,time.Second)
		server.Close()
		if e!=nil||decodeArtwork(b)==nil{t.Fatal(e)}
		dir:=t.TempDir()
		if e=saveDownloadedArtwork(dir,"retail",b);e!=nil{t.Fatal(e)}
		local,e:=os.ReadFile(filepath.Join(dir,"retail.download."+format))
		if e!=nil||!bytes.Equal(local,encoded.Bytes())||decodeArtwork(local)==nil{t.Fatal("cache mismatch",e)}
	}
}
func TestArtworkStalledDownload(t *testing.T){
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Write([]byte("partial"));w.(http.Flusher).Flush();<-r.Context().Done()}))
	defer server.Close()
	req,_:=http.NewRequest("GET",server.URL,nil)
	if _,e:=readArtworkHTTP(server.Client(),req,50*time.Millisecond);e==nil{t.Fatal("stall accepted")}
}

func TestArtworkCacheRecognizesRealImage(t *testing.T){
	dir:=t.TempDir()
	if hasLocalArtwork(dir,"retail"){t.Fatal("missing cache accepted")}
	if e:=os.WriteFile(filepath.Join(dir,"retail.png"),[]byte("HTML"),0600);e!=nil{t.Fatal(e)}
	if hasLocalArtwork(dir,"retail"){t.Fatal("invalid cache accepted")}
	var b bytes.Buffer
	if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,64,32)));e!=nil{t.Fatal(e)}
	if e:=saveDownloadedArtwork(dir,"retail",b.Bytes());e!=nil{t.Fatal(e)}
	if !hasLocalArtwork(dir,"retail")||hasLocalArtwork(dir,"forever"){t.Fatal("cache profile mismatch")}
}
