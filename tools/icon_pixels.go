// Build-time tool only. Convert the supplied JPEG into standard Windows icon
// frames. Small sizes use 32-bit DIBs; larger sizes use lossless PNG.
package main

import (
 "encoding/binary"
 "fmt"
 "image"
 "image/color"
 "image/jpeg"
 "image/png"
 "math"
 "os"
 "path/filepath"
)
func fail(e error){if e!=nil{panic(e)}}
func resize(src image.Image,n int)*image.NRGBA{
 dst:=image.NewNRGBA(image.Rect(0,0,n,n))
 b:=src.Bounds()
 for y:=0;y<n;y++{for x:=0;x<n;x++{
  fx:=(float64(x)+.5)*float64(b.Dx())/float64(n)-.5
  fy:=(float64(y)+.5)*float64(b.Dy())/float64(n)-.5
  fx=math.Max(0,math.Min(float64(b.Dx()-1),fx));fy=math.Max(0,math.Min(float64(b.Dy()-1),fy))
  x0,y0:=int(fx),int(fy);x1,y1:=min(x0+1,b.Dx()-1),min(y0+1,b.Dy()-1)
  tx,ty:=fx-float64(x0),fy-float64(y0)
  a:=color.NRGBAModel.Convert(src.At(b.Min.X+x0,b.Min.Y+y0)).(color.NRGBA)
  c:=color.NRGBAModel.Convert(src.At(b.Min.X+x1,b.Min.Y+y0)).(color.NRGBA)
  d:=color.NRGBAModel.Convert(src.At(b.Min.X+x0,b.Min.Y+y1)).(color.NRGBA)
  e:=color.NRGBAModel.Convert(src.At(b.Min.X+x1,b.Min.Y+y1)).(color.NRGBA)
  mix:=func(a,c,d,e uint8)uint8{return uint8(math.Round((1-ty)*((1-tx)*float64(a)+tx*float64(c))+ty*((1-tx)*float64(d)+tx*float64(e))))}
  dst.SetNRGBA(x,y,color.NRGBA{mix(a.R,c.R,d.R,e.R),mix(a.G,c.G,d.G,e.G),mix(a.B,c.B,d.B,e.B),255})
 }}
 return dst
}
func dib(im *image.NRGBA,n int)[]byte{
 maskStride:=((n+31)/32)*4
 p:=make([]byte,40+n*n*4+maskStride*n)
 binary.LittleEndian.PutUint32(p[0:],40)
 binary.LittleEndian.PutUint32(p[4:],uint32(n))
 binary.LittleEndian.PutUint32(p[8:],uint32(n*2))
 binary.LittleEndian.PutUint16(p[12:],1)
 binary.LittleEndian.PutUint16(p[14:],32)
 binary.LittleEndian.PutUint32(p[20:],uint32(n*n*4))
 k:=40
 for y:=n-1;y>=0;y--{for x:=0;x<n;x++{c:=im.NRGBAAt(x,y);p[k],p[k+1],p[k+2],p[k+3]=c.B,c.G,c.R,255;k+=4}}
 return p
}
func main(){
 if len(os.Args)!=3{panic("usage: icon_pixels source.jpg output-directory")}
 f,e:=os.Open(os.Args[1]);fail(e);src,e:=jpeg.Decode(f);f.Close();fail(e)
 if src.Bounds().Dx()!=56||src.Bounds().Dy()!=56{panic("unexpected icon source dimensions")}
 for _,n:=range []int{16,24,32,48,64,128,256}{
  im:=resize(src,n)
  p:=filepath.Join(os.Args[2],fmt.Sprintf("%d.bin",n))
  if n<256{fail(os.WriteFile(p,dib(im,n),0644));continue}
  out,e:=os.Create(p);fail(e);fail(png.Encode(out,im));fail(out.Close())
 }
}
