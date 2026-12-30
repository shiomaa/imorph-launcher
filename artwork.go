package main
import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)
const maxArtBytes=24<<20
func decodeArtwork(b []byte)image.Image{
	if len(b)==0||len(b)>maxArtBytes{return nil}
	cfg,_,e:=image.DecodeConfig(bytes.NewReader(b))
	if e!=nil||cfg.Width<1||cfg.Height<1||int64(cfg.Width)*int64(cfg.Height)>16000000{return nil}
	img,_,e:=image.Decode(bytes.NewReader(b))
	if e!=nil{return nil}
	return img
}

// Abort only a stalled read rather than requiring the full wallpaper to arrive
// in 12 seconds. The HTTP client separately limits each whole request.
type artworkReadProgress struct{r io.Reader;timer *time.Timer;idle time.Duration}
func(p artworkReadProgress)Read(b []byte)(int,error){
	n,e:=p.r.Read(b)
	if n>0{p.timer.Reset(p.idle)}
	return n,e
}
func readArtworkHTTP(c *http.Client,req *http.Request,idle time.Duration)([]byte,error){
	ctx,cancel:=context.WithCancel(req.Context())
	defer cancel()
	timer:=time.AfterFunc(idle,cancel)
	defer timer.Stop()
	res,e:=c.Do(req.WithContext(ctx))
	if e!=nil{return nil,e}
	defer res.Body.Close()
	if res.StatusCode!=200{return nil,fmt.Errorf("HTTP %d",res.StatusCode)}
	if res.ContentLength>maxArtBytes{return nil,fmt.Errorf("%s", diagnosticText("Изображение больше 24 МБ"))}
	timer.Reset(idle)
	b,e:=io.ReadAll(io.LimitReader(artworkReadProgress{res.Body,timer,idle},maxArtBytes+1))
	if e!=nil{return nil,e}
	if len(b)>maxArtBytes{return nil,fmt.Errorf("%s", diagnosticText("Изображение больше 24 МБ"))}
	return b,nil
}

func saveDownloadedArtwork(dir,id string,b []byte)error{
	if filepath.Base(id)!=id||id=="."||id==""||id==".."{return fmt.Errorf("invalid profile")}
	cfg,format,e:=image.DecodeConfig(bytes.NewReader(b))
	if e!=nil||cfg.Width<1||cfg.Height<1||int64(cfg.Width)*int64(cfg.Height)>16000000||len(b)>maxArtBytes{return fmt.Errorf("invalid image")}
	ext:=".png"
	if format=="jpeg"{ext=".jpg"}else if format!="png"{return fmt.Errorf("invalid image format")}
	if e=os.MkdirAll(dir,0755);e!=nil{return e}
	f,e:=os.CreateTemp(dir,"artwork-*.tmp")
	if e!=nil{return e}
	name:=f.Name()
	defer os.Remove(name)
	_,e=f.Write(b)
	ce:=f.Close()
	if e==nil{e=ce}
	if e!=nil{return e}
	return os.Rename(name,filepath.Join(dir,id+".download"+ext))
}

func hasLocalArtwork(dir,id string)bool{
	for _,ext:=range []string{".jpg",".png",".jpeg",".download.jpg",".download.png",".cache"}{
		f,e:=os.Open(filepath.Join(dir,id+ext));if e!=nil{continue}
		cfg,_,e:=image.DecodeConfig(io.LimitReader(f,128<<10));f.Close()
		if e==nil&&cfg.Width>0&&cfg.Height>0&&int64(cfg.Width)*int64(cfg.Height)<=16000000{return true}
	}
	return false
}
