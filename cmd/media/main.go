package main

import (
	"context"
	"github.com/google/uuid"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"
)

var slots = make(chan struct{}, 1)

func main() {
	srv := http.Server{Addr: ":8070", Handler: http.HandlerFunc(convert), ReadTimeout: 70 * time.Second, WriteTimeout: 100 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
func convert(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.NotFound(w, r)
		return
	}
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	default:
		http.Error(w, "Uploads are busy. Try again shortly.", 429)
		return
	}
	fail := func(s string) { http.Error(w, s, 422) }
	tmp, e := os.CreateTemp("", "hense")
	if e != nil {
		fail("Cannot process upload.")
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	n, e := io.Copy(tmp, io.LimitReader(r.Body, (50<<20)+1))
	if e != nil || n > 50<<20 || n < 12 {
		fail("Choose a file up to 50 MB.")
		return
	}
	header := make([]byte, 512)
	tmp.ReadAt(header, 0)
	tmp.Seek(0, 0)
	id := uuid.NewString()
	base := "/tmp/" + id + "."
	ext := "jpg"
	defer func() { os.Remove(base + ext) }()
	switch http.DetectContentType(header) {
	case "image/jpeg", "image/png":
		cfg, _, e := image.DecodeConfig(tmp)
		if e != nil || n > 10<<20 || int64(cfg.Width)*int64(cfg.Height) > 24000000 {
			fail("Choose a JPG or PNG up to 10 MB and 24 megapixels.")
			return
		}
		tmp.Seek(0, 0)
		img, _, e := image.Decode(tmp)
		if e != nil {
			fail("Could not read the image.")
			return
		}
		out, e := os.Create(base + ext)
		if e != nil {
			fail("Cannot process upload.")
			return
		}
		e = jpeg.Encode(out, img, &jpeg.Options{Quality: 90})
		out.Close()
		if e != nil {
			fail("Cannot process upload.")
			return
		}
	case "video/mp4", "video/webm":
		ext = "mp4"
		if http.DetectContentType(header) == "video/webm" {
			ext = "webm"
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		format := "mov"
		if ext == "webm" {
			format = "matroska"
		}
		cmd := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-nostdin", "-protocol_whitelist", "file", "-f", format, "-i", tmp.Name(), "-map", "0:V:0", "-map", "0:a:0?", "-map_metadata", "-1", "-map_chapters", "-1", "-c", "copy", base+ext)
		if cmd.Run() != nil {
			os.Remove(base + ext)
			fail("Could not process this video. Try MP4 or WebM.")
			return
		}
	default:
		fail("Choose a JPG, PNG, MP4 or WebM file.")
		return
	}

	file, e := os.Open(base + ext)
	if e != nil {
		fail("Cannot process upload.")
		return
	}
	defer file.Close()
	info, e := file.Stat()
	if e != nil || info.Size() == 0 || info.Size() > 50<<20 {
		fail("File too large or empty.")
		return
	}
	w.Header().Set("X-Format", ext)
	http.ServeContent(w, r, "upload."+ext, time.Time{}, file)
}
