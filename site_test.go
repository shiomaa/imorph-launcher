package main

import (
	"time"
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

func TestReleasePageCacheAcrossProfilesAndEditions(t *testing.T){
	var c releasePageCache
	now:=time.Now()
	clock:=func()time.Time{return now}
	n:=0
	page:=`<h5>Retail</h5><p>WoW 12.1.7.71586 · iMorph v1.5.395</p><a href="`+fixtureLink+`">Base</a><a href="https://mega.nz/file/IJKLMNOP#EBAQEBAQEBALQDzHwpZH2hAREhMUFRYXA0k2zM6bSdU">Net</a><h5>Forever</h5><p>WoW 1.60.1.71619 · iMorph v1.5.396</p><a href="`+fixtureLink+`">Menu</a>`
	fetch:=func()(string,error){n++;return page,nil}
	for _,x:=range []struct{id,ed,game,link string}{{"retail","Base","12.1.7.71586",fixtureLink},{"retail","Net","12.1.7.71586","https://mega.nz/file/IJKLMNOP#EBAQEBAQEBALQDzHwpZH2hAREhMUFRYXA0k2zM6bSdU"},{"forever","Menu","1.60.1.71619",fixtureLink},{"retail","Base","12.1.7.71586",fixtureLink}}{
		body,at,_,e:=c.get(false,clock,fetch)
		p,_:=profileByID(x.id);r,re:=releasesFromPage(body,p,x.ed)
		if e!=nil||re!=nil||!at.Equal(now)||len(r)!=1||r[0].Game!=x.game||r[0].BaseURL!=x.link{t.Fatal(x,r,e,re)}
		r[0].Game="changed"
	}
	if n!=1{t.Fatal("duplicate HTTP fetch",n)}
	now=now.Add(releaseCacheTTL)
	if _,_,cached,e:=c.get(false,clock,fetch);e!=nil||cached||n!=2{t.Fatal("expiration",n,e)}
	if _,_,cached,e:=c.get(true,clock,fetch);e!=nil||cached||n!=3{t.Fatal("force",n,e)}
	if _,_,_,e:=c.get(true,clock,func()(string,error){return "<html>error</html>",nil});e==nil{t.Fatal("invalid page accepted")}
	now=now.Add(releaseCacheTTL)
	if body,_,_,e:=c.get(false,clock,func()(string,error){return "",errors.New("offline")});e==nil||body!=""{t.Fatal("expired cache used",e)}
}

func TestPublishedArchiveOrigin(t *testing.T){
	r:=[]Release{{Game:"g",Morph:"m",BaseURL:fixtureLink}}
	for _,v:=range []struct{g,m,link,want string}{
		{"g","m","","manual-zip"},{"g","m",fixtureLink,"website-link"},{"g","m","other","manual-link"},{"g","other",fixtureLink,"manual-link"},{"other","m",fixtureLink,"manual-link"},
	}{
		if got:=publishedArchiveOrigin(r,v.g,v.m,v.link);got!=v.want{t.Fatal(v,got)}
	}
	r[0].Outdated=true
	if publishedArchiveOrigin(r,"g","m",fixtureLink)!="manual-link"{t.Fatal("outdated link accepted")}
}
