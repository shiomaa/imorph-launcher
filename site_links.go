package main

import (
	"html"
	"regexp"
	"strings"
)

var releaseHeading = regexp.MustCompile(`(?is)<h[1-6]\b[^>]*>.*?</h[1-6]\s*>`)
var anchorPattern = regexp.MustCompile(`(?is)<a\b([^>]*)>(.*?)</a\s*>`)
var hrefPattern = regexp.MustCompile(`(?i)(?:^|\s)href\s*=\s*(?:"([^"]*)"|'([^']*)')`)
var comments = regexp.MustCompile(`(?s)<!--.*?-->`)

// Fail closed if the website does not clearly associate a single Base link with the exact Retail release.
func siteBaseLink(page, game, morph string) string {
	return siteEditionLink(page, "Retail", "Base", game, morph)
}
func siteEditionLink(page, product, edition, game, morph string) string {
	page = comments.ReplaceAllString(scripts.ReplaceAllString(page, " "), " ")
	headings := releaseHeading.FindAllStringIndex(page, -1)
	result := ""
	matches := 0
	for i, h := range headings {
		heading := strings.TrimSpace(spaces.ReplaceAllString(strings.ReplaceAll(html.UnescapeString(tags.ReplaceAllString(page[h[0]:h[1]], " ")), "\u00a0", " "), " "))
		if !strings.EqualFold(heading, product) {
			continue
		}
		end := len(page)
		if i+1 < len(headings) {
			end = headings[i+1][0]
		}
		part := page[h[0]:end]
		rr, e := parseSiteFor(part, product)
		if e != nil || len(rr) != 1 || rr[0].Outdated || rr[0].Game != game || rr[0].Morph != morph {
			continue
		}
		matches++
		for _, a := range anchorPattern.FindAllStringSubmatch(part, -1) {
			if !strings.EqualFold(strings.TrimSpace(html.UnescapeString(tags.ReplaceAllString(a[2], " "))), edition) {
				continue
			}
			href := hrefPattern.FindStringSubmatch(a[1])
			if len(href) == 0 {
				return ""
			}
			link := href[1]
			if link == "" {
				link = href[2]
			}
			link = html.UnescapeString(link)
			if _, _, e := parseMegaLink(link); e != nil || result != "" {
				return ""
			}
			result = link
		}
	}
	if matches != 1 {
		return ""
	}
	return result
}
