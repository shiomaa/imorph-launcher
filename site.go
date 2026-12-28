package main

import (
	"errors"
	"html"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Release struct {
	Game, Morph, Latest string
	Outdated            bool
	BaseURL             string
}

var errSiteFormat = errors.New("Не удалось распознать список релизов игры на сайте")
var scripts = regexp.MustCompile(`(?is)<(?:script|style)\b[^>]*>.*?</(?:script|style)\s*>`)
var tags = regexp.MustCompile(`(?s)<[^>]+>`)
var spaces = regexp.MustCompile(`\s+`)

// Retail cards may contain an Outdated badge and a separate Latest build.
var releaseSuffix = `\s+(?:(Outdated)(?:\s*\([^)]{1,40}\))?\s+)?WoW\s+(\d+\.\d+\.\d+\.\d+)\s*(?:[·•|]\s*)?iMorph\s+v?(\d+\.\d+\.\d+)(?:\s*[·•|]?\s*Latest:\s*(\d+\.\d+\.\d+\.\d+))?`

func parseSite(s string) ([]Release, error) { return parseSiteFor(s, "Retail") }
func parseSiteFor(s, product string) ([]Release, error) {
	pattern := regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(product) + releaseSuffix)
	clean := func(v string) string {
		v = html.UnescapeString(tags.ReplaceAllString(v, " "))
		return strings.TrimSpace(spaces.ReplaceAllString(strings.ReplaceAll(v, "\u00a0", " "), " "))
	}
	s = comments.ReplaceAllString(scripts.ReplaceAllString(s, " "), " ")
	var out []Release
	add := func(v string) {
		m := pattern.FindStringSubmatch(clean(v))
		if m == nil {
			return
		}
		out = append(out, Release{Game: m[2], Morph: m[3], Latest: m[4], Outdated: m[1] != "" || (m[4] != "" && m[4] != m[2])})
	}
	headings := releaseHeading.FindAllStringIndex(s, -1)
	if len(headings) == 0 {
		add(s)
	} else {
		for i, h := range headings {
			name := clean(s[h[0]:h[1]])
			if !strings.EqualFold(name, product) && !strings.HasPrefix(strings.ToLower(name), strings.ToLower(product)+" outdated") {
				continue
			}
			end := len(s)
			if i+1 < len(headings) {
				end = headings[i+1][0]
			}
			add(s[h[0]:end])
		}
	}
	if len(out) == 0 {
		return nil, errSiteFormat
	}
	return out, nil
}

func hasGame(r []Release, g string) bool {
	for _, v := range r {
		if !v.Outdated && v.Game == g {
			return true
		}
	}
	return false
}
func published(r []Release, g, m string) bool {
	for _, v := range r {
		if !v.Outdated && v.Game == g && v.Morph == m {
			return true
		}
	}
	return false
}
func bestRelease(r []Release, g string) Release {
	best := r[0]
	rank := func(v Release) int {
		if !v.Outdated && v.Game == g {
			return 2
		}
		if !v.Outdated {
			return 1
		}
		return 0
	}
	for _, v := range r[1:] {
		if rank(v) > rank(best) || (rank(v) == rank(best) && versionGreater(v.Morph, best.Morph)) {
			best = v
		}
	}
	return best
}
func siteErrorLabel(e error) string {
	if errors.Is(e, errSiteFormat) {
		return "формат страницы не распознан"
	}
	if strings.HasPrefix(e.Error(), "HTTP ") {
		return e.Error()
	}
	return "ошибка сети / чтения"
}
func versionGreater(a, b string) bool {
	aa, bb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(aa) && i < len(bb); i++ {
		x, _ := strconv.Atoi(aa[i])
		y, _ := strconv.Atoi(bb[i])
		if x != y {
			return x > y
		}
	}
	return false
}

// A newer published release for the same game supersedes the registered one.
// Manual Discord confirmation is a fallback, not an override of an explicit outdated badge.
func releaseAllowed(r []Release, g, m, source string) bool {
	for _, v := range r {
		if v.Game == g && (v.Morph == m && v.Outdated || !v.Outdated && versionGreater(v.Morph, m)) {
			return false
		}
	}
	return published(r, g, m) || source == "discord-manual"
}

// A session-local cache of successful publisher metadata, isolated by game
// and edition. It never caches file integrity or the running game state.
const releaseCacheTTL = 5*time.Minute
type releaseCacheKey struct { Profile, Edition string }
type releaseCacheEntry struct { Releases []Release; CheckedAt time.Time }
type releaseCache struct { mu sync.Mutex; entries map[releaseCacheKey]releaseCacheEntry }
func(c *releaseCache) put(k releaseCacheKey,r []Release,now time.Time){
	if len(r)==0{return}
	c.mu.Lock();defer c.mu.Unlock()
	if c.entries==nil{c.entries=make(map[releaseCacheKey]releaseCacheEntry)}
	if old,ok:=c.entries[k];ok&&old.CheckedAt.After(now){return}
	c.entries[k]=releaseCacheEntry{append([]Release(nil),r...),now}
}
func(c *releaseCache) get(k releaseCacheKey,now time.Time)([]Release,time.Time,bool){
	c.mu.Lock();defer c.mu.Unlock()
	entry,ok:=c.entries[k]
	age:=now.Sub(entry.CheckedAt)
	if !ok||age<0||age>=releaseCacheTTL{return nil,time.Time{},false}
	return append([]Release(nil),entry.Releases...),entry.CheckedAt,true
}
