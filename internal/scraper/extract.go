package scraper

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"golang.org/x/net/html"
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
	if err != nil {
		return nil, err
	}
	if mode == "playlist" {
		return ParsePlaylist(string(body)), nil
	}
	if !strings.Contains(strings.ToLower(contentType), "html") && !strings.Contains(strings.ToLower(contentType), "text/") {
		return nil, errors.New("a URL não retornou conteúdo textual/HTML")
	}
	pageURL, _ := url.Parse(raw)
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	result := PageResult{URL: raw}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			attrs := map[string]string{}
			for _, a := range n.Attr {
				attrs[strings.ToLower(a.Key)] = a.Val
			}
			switch strings.ToLower(n.Data) {
			case "title":
				if result.Title == "" && n.FirstChild != nil {
					result.Title = strings.TrimSpace(n.FirstChild.Data)
				}
			case "meta":
				if attrs["name"] == "description" || attrs["property"] == "og:description" {
					result.Description = attrs["content"]
				}
			case "link":
				if attrs["rel"] == "canonical" {
					result.Canonical = resolve(pageURL, attrs["href"])
				}
			case "img":
				if mode == "images" || mode == "extract" {
					if src := first(attrs["src"], attrs["data-src"]); src != "" {
						result.Images = appendUnique(result.Images, resolve(pageURL, src))
					}
				}
			case "video", "source":
				if src := attrs["src"]; src != "" {
					result.Media = appendUnique(result.Media, resolve(pageURL, src))
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	return result, nil
}

func resolve(base *url.URL, ref string) string {
	if ref == "" { return "" }
	u, err := url.Parse(ref)
	if err != nil { return "" }
	return base.ResolveReference(u).String()
}

func first(values ...string) string {
	for _, v := range values { if strings.TrimSpace(v) != "" { return v } }
	return ""
}

func appendUnique(values []string, value string) []string {
	if value == "" { return values }
	for _, v := range values { if v == value { return values } }
	return append(values, value)
}
