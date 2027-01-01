package scraper

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type PageResult struct {
	URL         string   `json:"url"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Canonical   string   `json:"canonical,omitempty"`
	Images      []string `json:"images,omitempty"`
	Media       []string `json:"media,omitempty"`
}

func (c *Client) Run(ctx context.Context, mode, raw string) (any, error) {
	body, contentType, err := c.get(ctx, raw)
	if err != nil { return nil, err }
	if mode == "playlist" { return ParsePlaylist(string(body)), nil }
	if !strings.Contains(strings.ToLower(contentType), "html") && !strings.Contains(strings.ToLower(contentType), "text/") {
		return nil, errors.New("a URL não retornou conteúdo textual/HTML")
	}
	return parsePage(raw, body, mode)
}

func parsePage(raw string, body []byte, mode string) (PageResult, error) {
	base, err := url.Parse(raw)
	if err != nil { return PageResult{}, err }
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil { return PageResult{}, err }
	result := PageResult{URL: raw}
	result.Title = strings.TrimSpace(doc.Find("title").First().Text())
	result.Description, _ = doc.Find(`meta[name="description"], meta[property="og:description"]`).First().Attr("content")
	if href, ok := doc.Find(`link[rel="canonical"]`).First().Attr("href"); ok { result.Canonical = resolve(base, href) }
	if mode == "images" || mode == "extract" {
		doc.Find("img").Each(func(_ int, s *goquery.Selection) {
			src, _ := s.Attr("src")
			if src == "" { src, _ = s.Attr("data-src") }
			result.Images = appendUnique(result.Images, resolve(base, src))
		})
	}
	doc.Find("video[src], source[src]").Each(func(_ int, s *goquery.Selection) {
		src, _ := s.Attr("src")
		result.Media = appendUnique(result.Media, resolve(base, src))
	})
	return result, nil
}

func resolve(base *url.URL, ref string) string {
	if ref == "" { return "" }
	u, err := url.Parse(ref)
	if err != nil { return "" }
	return base.ResolveReference(u).String()
}

func appendUnique(values []string, value string) []string {
	if value == "" { return values }
	for _, v := range values { if v == value { return values } }
	return append(values, value)
}
