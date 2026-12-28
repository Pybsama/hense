package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUploadLimitAndErrors(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	run := func() int {
		req := httptest.NewRequest("POST", "/", strings.NewReader("unrecognised media content"))
		w := httptest.NewRecorder()
		convert(w, req)
		return w.Code
	}
	slots <- struct{}{}
	status := run()
	<-slots
	if status != 429 {
		t.Fatal(status)
	}
	for range 2 {
		if status := run(); status != 422 {
			t.Fatal(status)
		}
	}
}
