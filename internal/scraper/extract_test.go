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

func TestParsePageExtractsBasicMetadataAndMedia(t *testing.T) {
	html := []byte(`<!doctype html><html><head><title> Página teste </title><meta name="description" content="Descrição"><link rel="canonical" href="/artigo"></head><body><img src="/a.jpg"><img data-src="/b.jpg"><video src="/v.mp4"></video></body></html>`)
	got, err := parsePage("https://example.com/pagina", html, "extract")
	if err != nil { t.Fatal(err) }
	if got.Title != "Página teste" || got.Description != "Descrição" { t.Fatalf("metadados incorretos: %#v", got) }
	if got.Canonical != "https://example.com/artigo" { t.Fatalf("canonical incorreto: %s", got.Canonical) }
	if len(got.Images) != 2 || got.Images[0] != "https://example.com/a.jpg" || got.Images[1] != "https://example.com/b.jpg" { t.Fatalf("imagens incorretas: %#v", got.Images) }
	if len(got.Media) != 1 || got.Media[0] != "https://example.com/v.mp4" { t.Fatalf("mídia incorreta: %#v", got.Media) }
}

func TestParsePageImagesMode(t *testing.T) {
	got, err := parsePage("https://example.com/", []byte(`<html><body><img src="/a.jpg"><video src="/v.mp4"></video></body></html>`), "images")
	if err != nil { t.Fatal(err) }
	if len(got.Images) != 1 || len(got.Media) != 1 { t.Fatalf("resultado inesperado: %#v", got) }
}

func TestRejectPrivateIP(t *testing.T) {
	for _, raw := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.1", "::1", "169.254.1.1"} {
		if isPublicIP(net.ParseIP(raw)) { t.Fatalf("%s não deveria ser público", raw) }
	}
}

func TestAcceptPublicIP(t *testing.T) {
	if !isPublicIP(net.ParseIP("1.1.1.1")) { t.Fatal("IP público foi rejeitado") }
}

func TestValidateURL(t *testing.T) {
	valid, _ := url.Parse("https://example.com/path")
	if err := validatePublicURL(valid); err != nil { t.Fatalf("URL HTTPS válida rejeitada: %v", err) }
	for _, raw := range []string{"file:///etc/passwd", "ftp://example.com/file", "http://127.0.0.1/"} {
		u, _ := url.Parse(raw)
		if err := validatePublicURL(u); err == nil { t.Fatalf("URL insegura aceita: %s", raw) }
	}
}

func TestResolveRelativeURL(t *testing.T) {
	base, _ := url.Parse("https://example.com/page/index.html")
	if got := resolve(base, "../image.jpg"); got != "https://example.com/image.jpg" { t.Fatalf("URL resolvida incorretamente: %s", got) }
	if got := resolve(base, ""); got != "" { t.Fatalf("referência vazia deveria permanecer vazia: %s", got) }
}
