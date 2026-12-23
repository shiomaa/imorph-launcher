package main

import (
	"errors"
	"html"
	"regexp"
	"strconv"
	"strings"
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
