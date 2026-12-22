package ui

import (
	"context"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// loadCover downloads artwork. It returns nil when there is none; a missing
// cover is not worth an error message.
func loadCover(url string) image.Image {
	if url == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil
	}
	img, _, err := image.Decode(io.LimitReader(res.Body, 20<<20))
	if err != nil {
		return nil
	}
	return tidy(img)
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
