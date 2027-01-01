package scraper

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const Version = "0.1.0"

type Config struct {
	UserAgent  string
	MaxBody    int64
	Timeout    time.Duration
}

type Client struct {
	http *http.Client
	max  int64
}

func NewClient(cfg Config) *Client {
	if cfg.UserAgent == "" {
		cfg.UserAgent = "ScraperDeBaixoRecurso/0.1 (+https://github.com/chirusanrestart/scraper-de-baixo-recurso)"
	}
	if cfg.MaxBody <= 0 {
		cfg.MaxBody = 8 << 20
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 25 * time.Second
	}
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: safeDialContext,
		MaxIdleConns: 16,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout: 30 * time.Second,
		TLSHandshakeTimeout: 8 * time.Second,
		ResponseHeaderTimeout: 12 * time.Second,
	}
	return &Client{
		max: cfg.MaxBody,
		http: &http.Client{
			Transport: tr,
			Timeout: cfg.Timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return errors.New("muitos redirecionamentos")
				}
				return validatePublicURL(req.URL)
			},
		},
	}
}

func safeDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	if ip := net.ParseIP(host); ip != nil {
		if !isPublicIP(ip) {
			return nil, fmt.Errorf("destino não público bloqueado")
		}
		return (&net.Dialer{Timeout: 8 * time.Second}).DialContext(ctx, network, address)
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, errors.New("host sem endereço IP")
	}
	for _, item := range ips {
		if !isPublicIP(item.IP) {
			return nil, fmt.Errorf("host resolve para endereço não público")
		}
	}
	var last error
	for _, item := range ips {
		conn, dialErr := (&net.Dialer{Timeout: 8 * time.Second}).DialContext(ctx, network, net.JoinHostPort(item.IP.String(), port))
		if dialErr == nil {
			return conn, nil
		}
		last = dialErr
	}
	return nil, last
}

func isPublicIP(ip net.IP) bool {
	return ip != nil && ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !ip.IsLinkLocalMulticast()
}

func validatePublicURL(u *url.URL) error {
	if u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return errors.New("somente URLs HTTP(S) válidas são aceitas")
	}
	if ip := net.ParseIP(u.Hostname()); ip != nil && !isPublicIP(ip) {
		return errors.New("destino não público bloqueado")
	}
	return nil
}

func (c *Client) get(ctx context.Context, raw string) ([]byte, string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, "", err
	}
	if err := validatePublicURL(u); err != nil {
		return nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "ScraperDeBaixoRecurso/0.1")
	req.Header.Set("Accept", "*/*")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > c.max {
		return nil, "", fmt.Errorf("resposta excede limite de %d bytes", c.max)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, c.max+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(body)) > c.max {
		return nil, "", fmt.Errorf("resposta excede limite de %d bytes", c.max)
	}
	return body, resp.Header.Get("Content-Type"), nil
}

func (c *Client) Download(ctx context.Context, raw, output string) error {
	if strings.TrimSpace(output) == "" {
		return errors.New("caminho de saída vazio")
	}
	body, _, err := c.get(ctx, raw)
	if err != nil {
		return err
	}
	tmp := output + ".part"
	if err := os.WriteFile(tmp, body, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, output)
}
