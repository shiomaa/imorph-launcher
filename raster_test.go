package main

import "testing"

func TestRoundedRaster(t *testing.T) {
	p := roundedPixels(80, 32, 12, 0x181824, 0x643eae, 0, false)
	if len(p) != 2560 || p[0] != 0x181824 || p[16*80+40] != 0x643eae {
		t.Fatal("bad shape")
	}
	partial := false
	for _, v := range p {
		if v != 0x181824 && v != 0x643eae {
			partial = true
		}
	}
	if !partial {
		t.Fatal("no antialiasing")
	}
}
func TestIconRaster(t *testing.T) {
	for _, n := range []int{20, 24, 48} {
		p := iconPixels(n, []iconStroke{{pts: []vec2{{3, 3}, {21, 21}}}}, 0x244a82, 0xffffff)
		if len(p) != n*n || p[0] != 0x244a82 || p[n/2*n+n/2] != 0xffffff {
			t.Fatal("bad stroke")
		}
		partial := false
		for _, v := range p {
			if v != 0x244a82 && v != 0xffffff {
				partial = true
			}
		}
		if !partial {
			t.Fatal("no antialiasing")
		}
	}
}

func TestProgressRaster(t *testing.T) {
	const bg, base, done = 0x181824, 0x3b2b63, 0x704bbe
	for _, pct := range []int{-5, 0, 25, 50, 100, 130} {
		p := roundedProgressPixels(100, 30, 12, bg, base, done, 0, false, pct)
		if len(p) != 3000 || p[0] != bg || p[99] != bg {
			t.Fatalf("corners %d", pct)
		}
		boundary := max(0, min(100, pct))
		for x := 0; x < 100; x++ {
			expected := uint32(base)
			if x < boundary {
				expected = done
			}
			if p[15*100+x] != expected {
				t.Fatalf("fill %d at %d", pct, x)
			}
		}
	}
}

func TestSmoothProgress(t *testing.T){
	last:=20
	for ms:=0;ms<=150;ms++{v:=smoothProgress(20,83,ms,150);if v<last||v>83{t.Fatal(v,last)};last=v}
	if last!=83||smoothProgress(0,90,0,150)!=0||smoothProgress(0,90,150,150)!=90{t.Fatal("endpoints")}
}
