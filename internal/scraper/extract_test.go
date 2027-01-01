package scraper

import (
	"net"
	"testing"
)

func TestParsePlaylist(t *testing.T) {
	input := "#EXTM3U\n#EXTINF:-1 tvg-logo=\"logo.png\" group-title=\"News\",Canal\nhttps://example.com/live.m3u8\n"
	got := ParsePlaylist(input)
	if len(got) != 1 { t.Fatalf("esperava 1 item, recebeu %d", len(got)) }
	if got[0].Name != "Canal" || got[0].Group != "News" || got[0].URL != "https://example.com/live.m3u8" {
		t.Fatalf("item inesperado: %#v", got[0])
	}
}

func TestRejectPrivateIP(t *testing.T) {
	for _, raw := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.1", "::1", "169.254.1.1"} {
		if isPublicIP(net.ParseIP(raw)) { t.Fatalf("%s não deveria ser público", raw) }
	}
}

func TestAcceptPublicIP(t *testing.T) {
	if !isPublicIP(net.ParseIP("1.1.1.1")) { t.Fatal("IP público foi rejeitado") }
}
