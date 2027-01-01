package scraper

import (
 "net"
 "net/url"
 "testing"
)

func TestParsePlaylist(t *testing.T) {
 input := "#EXTM3U\n#EXTINF:-1 tvg-logo=\"logo.png\" group-title=\"News\",Canal\nhttps://example.com/live.m3u8\n"
 got := ParsePlaylist(input)
 if len(got) != 1 { t.Fatalf("esperava 1 item, recebeu %d", len(got)) }
 if got[0].Name != "Canal" || got[0].Group != "News" || got[0].URL != "https://example.com/live.m3u8" { t.Fatalf("item inesperado: %#v", got[0]) }
 if got[0].Logo != "logo.png" { t.Fatalf("logo inesperado: %q", got[0].Logo) }
}

func TestParsePlaylistIgnoresCommentsAndEmptyLines(t *testing.T) {
 got := ParsePlaylist("#EXTM3U\n\n#EXTVLCOPT:http-user-agent=test\n#EXTINF:-1,Canal 2\nhttps://example.com/2.m3u8\n")
 if len(got) != 1 || got[0].Name != "Canal 2" { t.Fatalf("resultado inesperado: %#v", got) }
}

func TestRejectPrivateIP(t *testing.T) {
 for _, raw := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.1", "::1", "169.254.1.1"} { if isPublicIP(net.ParseIP(raw)) { t.Fatalf("%s não deveria ser público", raw) } }
}

func TestAcceptPublicIP(t *testing.T) { if !isPublicIP(net.ParseIP("1.1.1.1")) { t.Fatal("IP público foi rejeitado") } }

func TestValidateURL(t *testing.T) {
 valid, _ := url.Parse("https://example.com/path")
 if err := validatePublicURL(valid); err != nil { t.Fatalf("URL HTTPS válida rejeitada: %v", err) }
 for _, raw := range []string{"file:///etc/passwd", "ftp://example.com/file", "http://127.0.0.1/"} { u, _ := url.Parse(raw); if err := validatePublicURL(u); err == nil { t.Fatalf("URL insegura aceita: %s", raw) } }
}

func TestResolveRelativeURL(t *testing.T) {
 base, _ := url.Parse("https://example.com/page/index.html")
 if got := resolve(base, "../image.jpg"); got != "https://example.com/image.jpg" { t.Fatalf("URL resolvida incorretamente: %s", got) }
 if got := resolve(base, ""); got != "" { t.Fatalf("referência vazia deveria permanecer vazia: %s", got) }
}
