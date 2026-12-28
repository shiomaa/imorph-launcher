package main

import "testing"

func TestResponsiveLayout(t *testing.T) {
	for _, size := range [][2]int{{600, 322}, {644, 322}, {800, 500}, {2560, 1400}, {1200, 650}} {
		for _, extra := range []int{0, 220, 225, 235, 245, 365} {
			w, h := size[0], max(size[1], baseClientHeight+extra)
			l := makeLayout(w, h, extra)
			controls := []uiRect{{20, 12, 405, 32}, {488, 10, 136, 34}, {20, 64, 604, 39}, {66, 112, 512, 58}, {58, 177, 528, 47}, {428, 280, 196, 32}}
			switch extra {
			case 220:
				controls = append(controls, uiRect{20, 330, 604, 30}, uiRect{20, 364, 604, 50}, uiRect{20, 416, 604, 32}, uiRect{20, 454, 604, 26}, uiRect{20, 486, 297, 38})
			case 225:
				controls = append(controls, uiRect{20, 334, 604, 195})
			case 245:
				controls = append(controls, uiRect{20, 334, 604, 220})
			case 365:
				controls = append(controls, uiRect{20, 330, 604, 36}, uiRect{429, 377, 195, 36}, uiRect{20, 418, 195, 42}, uiRect{327, 556, 297, 36}, uiRect{20, 646, 604, 30})
			case 235:
				controls = append(controls, uiRect{20, 330, 195, 36}, uiRect{20, 510, 604, 30})
			}
			for _, r := range controls {
				p := l.place(r)
				if p.X < 0 || p.Y < 0 || p.X+p.W > w || p.Y+p.H > h {
					t.Fatalf("out of bounds %v at %dx%d extra %d: %v", r, w, h, extra, p)
				}
			}
			for n := 1; n <= 3; n++ {
				prev := uiRect{}
				for i := 0; i < n; i++ {
					p := l.secondary(i, n)
					if p.X < 0 || p.X+p.W > w || p.Y+p.H > h || i > 0 && prev.X+prev.W >= p.X {
						t.Fatalf("bad secondary: %v", p)
					}
					prev = p
				}
			}
			if l.place(uiRect{58, 177, 528, 47}).Y+47 > l.secondary(0, 1).Y {
				t.Fatal("primary overlap")
			}
		}
	}
	if makeLayout(1000, 500, 0).place(uiRect{58, 177, 528, 47}).W <= makeLayout(644, baseClientHeight, 0).place(uiRect{58, 177, 528, 47}).W {
		t.Fatal("width does not increase")
	}
}

func TestFullscreenKeepsReadableTypographyAndBoundedWidth(t *testing.T) {
	small := makeLayout(644, baseClientHeight, 0)
	large := makeLayout(2560, 1380, 0)
	if small.scale != 100 || large.scale != 100 {
		t.Fatalf("unexpected scales %d %d", small.scale, large.scale)
	}
	button := uiRect{58, 177, 528, 47}
	a, b := small.place(button), large.place(button)
	if b.H != a.H || b.W <= a.W || large.width > maxContentWidth {
		t.Fatalf("unexpected button geometry: %v %v", a, b)
	}
	if makeLayout(2560, 1380, 235).scale != 100 {
		t.Fatal("settings zoomed on maximize")
	}
}

func TestLayoutRespectsMonitorDPI(t *testing.T) {
	for _, dpi := range []int{96, 120, 144, 192} {
		l := makeLayoutForDPI(2560, 1600, 200, dpi)
		if l.scale != dpi*100/96 || l.width > maxContentWidth*dpi/96 {
			t.Fatalf("dpi %d: %+v", dpi, l)
		}
		p := l.place(uiRect{20, 475, 604, 34})
		if p.X < 0 || p.Y < 0 || p.X+p.W > 2560 || p.Y+p.H > 1600 {
			t.Fatalf("dpi %d: out of bounds %+v", dpi, p)
		}
	}
}

func TestSeparatePagesFit(t *testing.T) {
	for _, p := range []struct {
		extra int
		rects []uiRect
	}{{200, []uiRect{{20, 57, 604, 22}, {20, 84, 604, 40}, {429, 135, 195, 37}, {429, 179, 195, 44}, {20, 235, 604, 22}, {327, 262, 297, 40}, {20, 315, 604, 22}, {327, 429, 297, 36}, {20, 475, 604, 34}}}, {125, []uiRect{{20, 56, 604, 44}, {20, 104, 604, 49}, {20, 389, 604, 49}}}} {
		for _, s := range [][2]int{{600, baseClientHeight + p.extra}, {644, baseClientHeight + p.extra}, {1200, 800}, {2560, 1380}} {
			l := makeLayout(s[0], s[1], p.extra)
			for _, r := range p.rects {
				x := l.place(r)
				if x.X < 0 || x.Y < 0 || x.X+x.W > s[0] || x.Y+x.H > s[1] {
					t.Fatalf("%+v %+v", s, x)
				}
			}
		}
	}
	if panelExtra(true, false, false) != 0 {
		t.Fatal("wrong settings page height")
	}
}

func TestAdaptiveNavigation(t *testing.T) {
	for _, dpi := range []int{96, 144, 192} {
		for _, logicalWidth := range []int{644, 820, 1200, 2560} {
			w,h := logicalWidth*dpi/96, 800*dpi/96
			s := makeShellLayout(w,h,125,dpi)
			if s.sidebar != (logicalWidth >= 820) { t.Fatalf("unexpected sidebar: %+v",s) }
			for _,r := range []uiRect{s.home,s.settings,s.content.place(uiRect{20,55,604,58}),s.content.place(uiRect{20,480,604,40})} {
				if r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h { t.Fatalf("out of bounds: %+v",r) }
			}
			if s.sidebar && s.settings.X+s.settings.W >= s.content.x { t.Fatal("sidebar overlaps content") }
		}
	}
}

func TestHomeCardGeometry(t *testing.T) {
	for _, dpi := range []int{96,120,144,192} {
		for _, width := range []int{600,644,850,1200,2560} {
			w,h := width*dpi/96,baseClientHeight*dpi/96
			s := makeShellLayout(w,h,0,dpi)
			banner := s.content.place(uiRect{20,153,604,36})
			card := s.content.place(uiRect{20,198,604,322})
			if banner.Y+banner.H >= card.Y || card.X<0 || card.Y<0 || card.X+card.W>w || card.Y+card.H>h {
				t.Fatalf("bad home geometry at %d/%d: %+v %+v",width,dpi,banner,card)
			}
			for _,r := range []uiRect{{38,211,568,38},{42,250,560,42},{42,304,250,22},{300,304,302,22},{42,332,250,22},{300,332,302,22},{42,356,250,22},{300,356,302,22},{40,384,564,46},{40,439,260,32},{310,439,145,32},{465,439,139,32},{40,478,564,34}} {
				x:=s.content.place(r)
				if x.X<card.X || x.Y<card.Y || x.X+x.W>card.X+card.W || x.Y+x.H>card.Y+card.H {t.Fatalf("outside card: %+v",x)}
			}
		}
	}
}

func TestDPIHeightConstrained(t *testing.T) {
	l:=makeLayoutForDPI(2560,1380,200,192)
	if l.scale>=200 || l.scale!=1380*100/(baseClientHeight+200) {t.Fatalf("expected height-constrained DPI: %+v",l)}
}

func TestWideShellUsesAvailableSpace(t *testing.T){
	s:=makeShellLayout(850,510,0,96)
	l:=makeShellLayout(2560,1380,0,96)
	if l.content.width<=s.content.width || l.content.scale<=s.content.scale || l.content.scale>150 || l.content.y>40 {t.Fatalf("wide shell not responsive: %+v %+v",s,l)}
}

func TestSelectorAndSidebarBounds(t *testing.T){
	for _,dpi:=range []int{96,120,144,192}{
		for _,width:=range []int{644,820,900,1440,2560}{
			w,h:=width*dpi/96,800*dpi/96
			s:=makeShellLayout(w,h,0,dpi)
			a,b:=s.content.place(uiRect{20,153,386,36}),s.content.place(uiRect{420,153,204,36})
			last:=s.content.place(uiRect{30,432,584,40})
			if a.X+a.W>b.X||last.Y+last.H>h||b.X+b.W>w||s.home.X<0||s.settings.X<0{t.Fatal(s,a,b,last)}
		}
	}
}

func TestSettingsSectionInsets(t *testing.T){
	for _,dpi:=range []int{96,120,144,192}{
		for _,width:=range []int{600,820,900,1440,2560}{
			l:=makeShellLayout(width*dpi/96,baseClientHeight*dpi/96,0,dpi).content
			prevBottom:=-1
			for _,section:=range settingsSections{
				c:=l.place(section.Card)
				if c.Y<=prevBottom{t.Fatal("overlapping sections",c)}
				prevBottom=c.Y+c.H
				for _,item:=range append([]uiRect{section.Heading},section.Rows...){
					r:=l.place(item)
					if r.X<=c.X||r.Y<=c.Y||r.X+r.W>=c.X+c.W||r.Y+r.H>=c.Y+c.H{t.Fatal("missing card padding",r,c)}
				}
				h:=l.place(section.Heading)
				first:=l.place(section.Rows[0])
				if h.Y+h.H>=first.Y{t.Fatal("heading overlaps first row",h,first)}
			}
		}
	}
}

func TestPopularDisplayMatrix(t *testing.T){
	sizes:=[][2]int{{1280,720},{1366,768},{1920,1080},{2560,1440},{2560,1080},{3440,1440},{3840,2160}}
	pages:=[]struct{name string;extra int;controls []uiRect}{
		{"home",0,[]uiRect{{20,12,302,32},{20,130,386,20},{420,130,204,20},{20,153,386,36},{420,153,204,36},{20,198,604,322},{38,211,568,38},{42,250,560,42},{42,304,250,22},{300,304,302,22},{42,332,250,22},{300,332,302,22},{42,356,250,22},{300,356,302,22},{40,384,564,46},{40,439,260,32},{310,439,145,32},{465,439,139,32},{40,478,564,34}}},
		{"details",245,[]uiRect{{20,198,604,322},{20,542,604,220}}},
		{"link",220,[]uiRect{{20,538,604,30},{20,572,604,50},{20,624,604,32},{20,662,604,26},{20,694,297,38},{327,694,297,38}}},
		{"game",0,[]uiRect{{20,153,386,36},{420,153,204,36},{30,202,584,40},{30,432,584,40}}},
		{"variant",0,[]uiRect{{20,153,386,36},{420,153,204,36},{30,202,584,82},{30,294,584,82},{30,386,584,82}}},
		{"settings",0,nil},
	}
	for _,s:=range sizes{for _,dpi:=range []int{96,120,144,168,192}{for _,p:=range pages{
		w,h:=s[0]-16*dpi/96,s[1]-100*dpi/96
		l:=makeShellLayout(w,h,p.extra,dpi)
		inside:=func(r uiRect){t.Helper();if r.X<0||r.Y<0||r.W<=0||r.H<=0||r.X+r.W>w||r.Y+r.H>h{t.Fatalf("%dx%d dpi=%d page=%s out of bounds %+v",s[0],s[1],dpi,p.name,r)}}
		inside(l.home);inside(l.settings)
		for _,r:=range p.controls{inside(l.content.place(r))}
		if p.name=="settings"{for _,sec:=range settingsSections{inside(l.content.place(sec.Card));inside(l.content.place(sec.Heading));for _,r:=range sec.Rows{inside(l.content.place(r))}}}
		if l.sidebar&&l.home.X+l.home.W>=l.content.x{t.Fatal("sidebar overlaps")}
	}}}
}
var benchmarkLayout shellLayout
func BenchmarkShellLayout(b *testing.B){
	b.ReportAllocs()
	for i:=0;i<b.N;i++{benchmarkLayout=makeShellLayout(2560,1340,i%2*245,144)}
}

func TestPageSlideOffset(t *testing.T){
	last:=8
	for ms:=0;ms<=140;ms++{v:=pageSlideOffset(8,ms,140);if v<0||v>last{t.Fatal(v,last)};last=v}
	if last!=0||pageSlideOffset(0,10,140)!=0||pageSlideOffset(8,0,140)!=8{t.Fatal("endpoints")}
}

func TestFixedWindowDPIAndSmallWorkArea(t *testing.T){
	for _,dpi:=range []int{96,120,144,168,192}{
		for _,work:=range [][2]int{{1280,660},{1366,708},{1920,1020},{2560,1380},{3840,2100}}{
			w,h:=fixedWindowSize(dpi,work[0],work[1])
			if w>work[0]||h>work[1]||w<1||h<1{t.Fatal(w,h,work)}
			if work[0]>=900*dpi/96&&work[1]>=560*dpi/96&&(w!=900*dpi/96||h!=560*dpi/96){t.Fatal(w,h,dpi)}
			s:=makeShellLayout(w-8,h-30,0,dpi)
			for _,r:=range []uiRect{{20,198,604,322},{34,69,576,30},{34,176,576,36},{328,285,282,42},{40,478,564,34}}{
				p:=s.content.place(r);if p.X<0||p.Y<0||p.X+p.W>w-8||p.Y+p.H>h-30{t.Fatal(p,w,h)}
			}
		}
	}
}
