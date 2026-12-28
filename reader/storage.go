package reader

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"
)

// Only the private gateway has S3 credentials. Local development uses disk.
var objects = &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var byteRange = regexp.MustCompile("^bytes=([0-9]+-[0-9]*|-[0-9]+)$")

func objectRequest(ctx context.Context, method, name string, body io.Reader, size int64, span string) (*http.Response, error) {
	if !uploadName.MatchString(name) {
		return nil, errors.New("invalid object name")
	}
	req, err := http.NewRequestWithContext(ctx, method, os.Getenv("MEDIA_GATEWAY")+"/"+name, body)
	if err != nil {
		return nil, err
	}
	req.ContentLength = size
	if byteRange.MatchString(span) {
		req.Header.Set("Range", span)
	}
	return objects.Do(req)
}

func storeMedia(ctx context.Context, name string, data io.Reader, size int64) error {
	if !uploadName.MatchString(name) {
		return errors.New("invalid object name")
	}
	if os.Getenv("MEDIA_GATEWAY") != "" {
		res, err := objectRequest(ctx, "PUT", name, data, size, "")
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode/100 != 2 {
			return errors.New("upload rejected")
		}
		return nil
	}
	path := filepath.Join("storage/uploads", name)
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	_, err = io.CopyN(out, data, size)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

func removeMedia(ctx context.Context, name string) error {
	if !uploadName.MatchString(name) {
		return errors.New("invalid object name")
	}
	if os.Getenv("MEDIA_GATEWAY") == "" {
		err := os.Remove(filepath.Join("storage/uploads", name))
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	res, err := objectRequest(ctx, "DELETE", name, nil, 0, "")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 && res.StatusCode != 404 {
		return errors.New("delete rejected")
	}
	return nil
}

func readMedia(ctx context.Context, name, method, span string) *web.Response {
	if !uploadName.MatchString(name) {
		return web.Abort(404)
	}
	if os.Getenv("MEDIA_GATEWAY") == "" {
		return web.File("storage/uploads/" + name)
	}
	res, err := objectRequest(ctx, method, name, nil, 0, span)
	if err != nil {
		return web.Abort(502)
	}
	switch res.StatusCode {
	case 200, 206:
	case 404, 416:
		res.Body.Close()
		return web.Abort(res.StatusCode).WithHeader("Content-Range", res.Header.Get("Content-Range"))
	default:
		res.Body.Close()
		return web.Abort(502)
	}
	if method == "HEAD" {
		res.Body.Close()
	}
	response := web.Stream(func(w io.Writer) error {
		defer res.Body.Close()
		_, err := io.Copy(w, res.Body)
		return err
	}).WithStatus(res.StatusCode)
	kind := map[string]string{"jpg": "image/jpeg", "mp4": "video/mp4", "webm": "video/webm"}[strings.TrimPrefix(filepath.Ext(name), ".")]
	response.WithHeader("Content-Type", kind).WithHeader("Accept-Ranges", "bytes")
	if res.ContentLength >= 0 {
		response.WithHeader("Content-Length", strconv.FormatInt(res.ContentLength, 10))
	}
	if res.StatusCode == 206 {
		response.WithHeader("Content-Range", res.Header.Get("Content-Range"))
	}
	return response
}
