package reader

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMediaGateway(t *testing.T) {
	name := "01234567-89ab-cdef-0123-456789abcdef.mp4"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/"+name {
			t.Error("wrong storage path")
			w.WriteHeader(400)
			return
		}
		switch r.Method {
		case "PUT":
			data, _ := io.ReadAll(r.Body)
			if string(data) != "abcdef" || r.ContentLength != 6 {
				t.Error("incorrect upload")
			}
			w.WriteHeader(201)
		case "GET":
			if r.Header.Get("Range") != "bytes=2-4" {
				t.Error("missing video range")
			}
			w.Header().Set("Content-Range", "bytes 2-4/6")
			w.Header().Set("Content-Length", "3")
			w.WriteHeader(206)
			io.WriteString(w, "cde")
		case "DELETE":
			w.WriteHeader(404)
		default:
			t.Error("unexpected method")
		}
	}))
	defer server.Close()
	t.Setenv("MEDIA_GATEWAY", server.URL)
	if err := storeMedia(t.Context(), name, strings.NewReader("abcdef"), 6); err != nil {
		t.Fatal(err)
	}
	r := readMedia(t.Context(), name, "GET", "bytes=2-4")
	if r.Status != 206 || r.Header.Get("Content-Range") != "bytes 2-4/6" || r.Header.Get("Content-Type") != "video/mp4" {
		t.Fatal("range metadata lost")
	}
	if err := removeMedia(t.Context(), name); err != nil {
		t.Fatal(err)
	}
	if removeMedia(t.Context(), "../backups/config") == nil {
		t.Fatal("unexpected object path allowed")
	}
}
func TestMediaGatewayFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer server.Close()
	t.Setenv("MEDIA_GATEWAY", server.URL)
	name := "01234567-89ab-cdef-0123-456789abcdef.jpg"
	if storeMedia(t.Context(), name, strings.NewReader("abc"), 3) == nil || removeMedia(t.Context(), name) == nil {
		t.Fatal("storage failure ignored")
	}
	if readMedia(t.Context(), name, "GET", "").Status != 502 {
		t.Fatal("storage failure hidden")
	}
}
