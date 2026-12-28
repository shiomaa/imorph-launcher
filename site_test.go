package main

import (
	"errors"
	"testing"
)

func TestOutdated(t *testing.T) {
	s := `<h5>Retail <span>Outdated (22h)</span></h5><p>WoW 12.1.7.71535&nbsp; · &nbsp;iMorph v1.5.379 · Latest: 12.1.7.71586</p><a>Base</a><h5>Forever</h5><p>WoW 1.60.1.71542 · iMorph v1.5.381</p><h5>Retail Outdated (22h)</h5><p>WoW 12.1.7.71423 · iMorph v1.5.355 · Latest: 12.1.7.71586</p>`
	r, e := parseSite(s)
	if e != nil || len(r) != 2 {
		t.Fatalf("%+v %v", r, e)
	}
	if r[0].Latest != "12.1.7.71586" || !r[0].Outdated || hasGame(r, "12.1.7.71586") || published(r, "12.1.7.71535", "1.5.379") || bestRelease(r, "12.1.7.71586").Morph != "1.5.379" {
		t.Fatal(r)
	}
}
func TestCurrent(t *testing.T) {
	r, e := parseSite(`<h5>Retail</h5><div>WoW 12.1.7.71586 · iMorph v1.5.383</div><h5>Classic</h5><div>WoW 5.5.4.71317 · iMorph v1.5.353</div><h5>Retail Outdated</h5><div>WoW 12.1.7.71535 · iMorph v1.5.379</div>`)
	if e != nil || len(r) != 2 || !published(r, "12.1.7.71586", "1.5.383") || !hasGame(r, "12.1.7.71586") || hasGame(r, "5.5.4.71317") {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestUnknown(t *testing.T) {
	_, e := parseSite(`<html><h5>Forever</h5>WoW 1.60.1.71542 · iMorph v1.5.381</html>`)
	if !errors.Is(e, errSiteFormat) || siteErrorLabel(e) != "формат страницы не распознан" {
		t.Fatal(e)
	}
}
func TestLatestMismatchWithoutBadge(t *testing.T) {
	r, e := parseSite(`Retail WoW 12.1.7.71535 · iMorph v1.5.379 · Latest: 12.1.7.71586`)
	if e != nil || len(r) != 1 || !r[0].Outdated {
		t.Fatalf("%+v %v", r, e)
	}
}

func TestForeverCurrentAndHistory(t *testing.T){
	s:=`<h5>Retail</h5><p>WoW 12.1.7.71586 · iMorph v1.5.395</p><h5>Forever</h5><p>WoW 1.60.1.71619&nbsp; · &nbsp;iMorph v1.5.395</p><h5>Classic Titan</h5><p>WoW 3.80.2.71312 · iMorph v1.5.339</p><h5>Forever</h5><p>WoW 1.60.1.71619 · iMorph v1.5.346</p>`
	r,e:=parseSiteFor(s,"Forever")
	if e!=nil||len(r)!=2||!hasGame(r,"1.60.1.71619")||bestRelease(r,"1.60.1.71619").Morph!="1.5.395"{t.Fatal(r,e)}
}
