package ui

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func picture(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// claim is a tiny file that says it holds a huge picture.
func claim(w, h uint32) []byte {
	var b bytes.Buffer
	b.WriteString("\x89PNG\r\n\x1a\n")
	chunk := func(name string, data []byte) {
		_ = binary.Write(&b, binary.BigEndian, uint32(len(data)))
		data = append([]byte(name), data...)
		b.Write(data)
		_ = binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(data))
	}
	size := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, w), h)
	chunk("IHDR", append(size, 8, 2, 0, 0, 0))
	var pixels bytes.Buffer
	z := zlib.NewWriter(&pixels)
	_, _ = z.Write(make([]byte, 1<<20))
	z.Close()
	chunk("IDAT", pixels.Bytes())
	return b.Bytes()
}

func TestCover(t *testing.T) {
	files := map[string][]byte{"/good": picture(t, 640, 360), "/huge": claim(100_000, 100_000), "/wide": claim(1<<31-1, 1<<31-1), "/text": []byte("no picture")}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if data, ok := files[r.URL.Path]; ok {
			_, _ = w.Write(data)
			return
		}
		http.NotFound(w, r)
	}))
	defer s.Close()
	link := s.URL + "/song"
	if img := loadCover(s.URL+"/good", link); img == nil || img.Bounds().Dx() != 640 {
		t.Errorf("got %v", img)
	}
	begin := time.Now()
	for _, name := range []string{"/huge", "/wide", "/text", "/missing"} {
		if loadCover(s.URL+name, link) != nil {
			t.Errorf("%s was shown", name)
		}
	}
	if spent := time.Since(begin); spent > 5*time.Second {
		t.Errorf("it took %v to say no", spent)
	}
}

// A page on the internet has no business with the router at home.
func TestCoverStaysOutside(t *testing.T) {
	asked := 0
	home := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		_, _ = w.Write(picture(t, 10, 10))
	}))
	defer home.Close()
	at, _ := url.Parse(home.URL)
	for _, cover := range []string{home.URL, "http://localhost:" + at.Port(), "http://[::ffff:127.0.0.1]:" + at.Port()} {
		if loadCover(cover+"/reboot", "https://example.com/song") != nil {
			t.Errorf("%s was shown", cover)
		}
	}
	if asked > 0 {
		t.Errorf("the server at home was asked %d times", asked)
	}
	if loadCover(home.URL+"/cover", home.URL+"/song") == nil || asked != 1 {
		t.Error("a server at home may show its own covers")
	}

	// A proxy looks up names by itself, and may well be on this computer.
	proxy := func(*http.Request) (*url.URL, error) { return at, nil }
	client := outside("example.com", proxy)
	for address, want := range map[string]bool{"http://example.org/cover": true, "http://192.168.0.1/reboot": false, "http://router/reboot": false, "http://nas.local/x": false, "http://localhost./x": false} {
		res, err := client.Get(address)
		if (err == nil) != want {
			t.Errorf("%s through a proxy: %v", address, err)
		}
		if err == nil {
			res.Body.Close()
		}
	}
}
