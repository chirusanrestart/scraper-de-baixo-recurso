package scraper

import "testing"

func TestParsePlaylist(t *testing.T) {
	input := "#EXTM3U\n#EXTINF:-1 tvg-logo=\"logo.png\" group-title=\"News\",Canal\nhttps://example.com/live.m3u8\n"
	got := ParsePlaylist(input)
	if len(got) != 1 { t.Fatalf("esperava 1 item, recebeu %d", len(got)) }
	if got[0].Name != "Canal" || got[0].Group != "News" || got[0].URL != "https://example.com/live.m3u8" {
		t.Fatalf("item inesperado: %#v", got[0])
	}
}

func TestRejectPrivateIP(t *testing.T) {
	if validate := isPublicIP([]byteToIP("127.0.0.1")); validate { t.Fatal("loopback não deve ser público") }
}

type byteToIP string
func (s byteToIP) String() string { return string(s) }
