package ui

import (
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// largest is how many pixels a cover may have. A small file can hold a picture
// that takes gigabytes once it is open.
const largest = 25_000_000

// loadCover downloads the artwork of a link. It returns nil when there is none;
// a missing cover is not worth an error message.
func loadCover(url, link string) image.Image {
	if url == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	client := outside(hostOf(link), http.ProxyFromEnvironment)
	defer client.CloseIdleConnections()
	res, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 20<<20))
	if err != nil {
		return nil
	}
	size, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || size.Width <= 0 || size.Height <= 0 || size.Width > largest/size.Height {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return tidy(img)
}

func hostOf(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

var errInside = errors.New("the address is inside of this network")

// outside returns a client that does not reach into the network at home. A page
// can name any address as its cover, and the devices there may trust requests
// that come from this computer. A server at home that the user pasted a link of
// may show its own covers.
func outside(friend string, proxy func(*http.Request) (*url.URL, error)) *http.Client {
	if presentable(friend) {
		friend = "" // its name may lead somewhere else the next time
	}
	near := &net.Dialer{Timeout: 10 * time.Second}
	// The check comes after the name was looked up and for every redirect, so
	// there is no way around it.
	far := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		if at, err := netip.ParseAddrPort(address); err != nil || !public(at.Addr()) {
			return errInside
		}
		return nil
	}}
	// A proxy of the user may be anywhere, and looks up the names by itself.
	var proxies sync.Map
	return &http.Client{Transport: &http.Transport{
		Proxy: func(r *http.Request) (*url.URL, error) {
			u, err := proxy(r)
			if u != nil {
				if host := strings.ToLower(r.URL.Hostname()); host != friend && !presentable(host) {
					return nil, errInside
				}
				proxies.Store(strings.ToLower(u.Hostname()), true)
			}
			return u, err
		},
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			host = strings.ToLower(host)
			if _, ok := proxies.Load(host); ok || host == friend {
				return near.DialContext(ctx, network, address)
			}
			return far.DialContext(ctx, network, address)
		},
		TLSHandshakeTimeout: 10 * time.Second,
		ForceAttemptHTTP2:   true,
	}}
}

// presentable tells whether a host looks like one on the internet, for when
// only the proxy knows its address.
func presentable(host string) bool {
	host = strings.TrimSuffix(host, ".")
	if at, err := netip.ParseAddr(host); err == nil {
		return public(at)
	}
	return strings.Contains(host, ".") && !strings.HasSuffix(host, ".local") && !strings.HasSuffix(host, ".localhost")
}

// shared is for customers of providers that have too few addresses.
var shared = netip.MustParsePrefix("100.64.0.0/10")

// public tells whether an address is on the internet.
func public(at netip.Addr) bool {
	at = at.Unmap()
	return at.IsGlobalUnicast() && !at.IsPrivate() && !shared.Contains(at)
}

// widest is more than any terminal needs for a cover.
const widest = 960

// tidy removes the black bars that YouTube adds to make some of its pictures
// 4:3, and scales the rest down.
func tidy(img image.Image) image.Image {
	b := img.Bounds()
	if b.Empty() {
		return nil
	}
	if bar := (b.Dy() - b.Dx()*9/16) / 2; bar > 0 && b.Dx()*3 == b.Dy()*4 &&
		dark(img, image.Rect(b.Min.X, b.Min.Y, b.Max.X, b.Min.Y+bar-1)) && dark(img, image.Rect(b.Min.X, b.Max.Y-bar+1, b.Max.X, b.Max.Y)) {
		b.Min.Y, b.Max.Y = b.Min.Y+bar, b.Max.Y-bar
	}
	w := min(widest, b.Dx())
	out := image.NewRGBA(image.Rect(0, 0, w, max(1, w*b.Dy()/b.Dx())))
	draw.CatmullRom.Scale(out, out.Bounds(), img, b, draw.Src, nil)
	return out
}

// dark tells whether a part of a picture is black.
func dark(img image.Image, r image.Rectangle) bool {
	const step = 5
	for y := r.Min.Y; y < r.Max.Y; y += step {
		for x := r.Min.X; x < r.Max.X; x += step {
			if r, g, b, _ := img.At(x, y).RGBA(); max(r, g, b) > 0x2000 {
				return false
			}
		}
	}
	return true
}
