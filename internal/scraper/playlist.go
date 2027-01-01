package scraper

import (
	"bufio"
	"strings"
)

type PlaylistItem struct {
	Name  string `json:"name,omitempty"`
	Logo  string `json:"logo,omitempty"`
	Group string `json:"group,omitempty"`
	URL   string `json:"url"`
}

func ParsePlaylist(input string) []PlaylistItem {
	var items []PlaylistItem
	var pending PlaylistItem
	scanner := bufio.NewScanner(strings.NewReader(input))
	scanner.Buffer(make([]byte, 4096), 2<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" { continue }
		if strings.HasPrefix(line, "#EXTINF:") {
			pending = PlaylistItem{}
			if i := strings.LastIndex(line, ","); i >= 0 { pending.Name = strings.TrimSpace(line[i+1:]) }
			pending.Logo = attribute(line, "tvg-logo")
			pending.Group = attribute(line, "group-title")
			continue
		}
		if strings.HasPrefix(line, "#") { continue }
		if strings.HasPrefix(line, "http://") || strings.HasPrefix(line, "https://") {
			pending.URL = line
			items = append(items, pending)
			pending = PlaylistItem{}
		}
	}
	return items
}

func attribute(line, key string) string {
	needle := key + "=\""
	start := strings.Index(line, needle)
	if start < 0 { return "" }
	start += len(needle)
	end := strings.Index(line[start:], "\"")
	if end < 0 { return "" }
	return line[start:start+end]
}
