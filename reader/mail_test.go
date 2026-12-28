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
	if deliver(t.Context(), "member@example.test", verificationEmail("join", "012345")) == nil {
		t.Fatal("missing key was accepted")
	}
	for _, status := range []int{200, 401, 429, 500} {
		client := &http.Client{Transport: mailTransport(func(r *http.Request) (*http.Response, error) {
			var payload struct {
				From, Subject, Text, HTML string
				To                        []string
			}
			if r.URL.String() != "https://api.resend.com/emails" || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer test" || json.NewDecoder(r.Body).Decode(&payload) != nil || payload.From != "Hense <hello@hense.social>" || len(payload.To) != 1 || payload.To[0] != "member@example.test" || payload.Subject != "verify" || payload.Text != "code" || payload.HTML != "<p>code</p>" {
				t.Fatal("wrong email request")
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("{}"))}, nil
		})}
		err := sendResend(t.Context(), client, "test", "member@example.test", "verify", "code", "<p>code</p>")
		if (err == nil) != (status == 200) {
			t.Fatalf("unexpected result for %d", status)
		}
	}
}

func TestBrandedMail(t *testing.T) {
	for _, m := range []emailMessage{verificationEmail("join", "012345"), verificationEmail("recover", "012345"), passkeyNotice()} {
		plain, html, err := m.render()
		if err != nil {
			t.Fatal(err)
		}
		for _, fragment := range []string{m.Title, m.Intro, m.Note, "https://hense.social/"} {
			if !strings.Contains(plain, fragment) || !strings.Contains(html, fragment) {
				t.Fatalf("missing content for %s", m.Subject)
			}
		}
		if !strings.Contains(html, "https://hense.social/hense-mail.png") || !strings.Contains(html, "See what people are doing with AI.") {
			t.Fatal("missing header or footer")
		}
		if m.Code != "" {
			if strings.Count(html, m.Code) != 1 || strings.Count(plain, m.Code) != 1 || !strings.Contains(html, "10 minutes") {
				t.Fatal("incorrect code or expiry")
			}
		} else if strings.Contains(html, "class=\"digits\"") {
			t.Fatal("unexpected code box")
		}
	}
}
