package reader

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type mailTransport func(*http.Request) (*http.Response, error)

func (f mailTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestProductionMail(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("RESEND_API_KEY", "")
	if deliver(t.Context(), "member@example.test", "verify", "code") == nil {
		t.Fatal("missing key was accepted")
	}
	for _, status := range []int{200, 401, 429, 500} {
		client := &http.Client{Transport: mailTransport(func(r *http.Request) (*http.Response, error) {
			var payload struct {
				From, Subject, Text string
				To                  []string
			}
			if r.URL.String() != "https://api.resend.com/emails" || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer test" || json.NewDecoder(r.Body).Decode(&payload) != nil || payload.From != "Hense <hello@hense.social>" || len(payload.To) != 1 || payload.To[0] != "member@example.test" || payload.Subject != "verify" || payload.Text != "code" {
				t.Fatal("wrong email request")
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("{}"))}, nil
		})}
		err := sendResend(t.Context(), client, "test", "member@example.test", "verify", "code")
		if (err == nil) != (status == 200) {
			t.Fatalf("unexpected result for %d", status)
		}
	}
}
