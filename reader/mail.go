package reader

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"mime/multipart"
	"mime/quotedprintable"
	"net/http"
	"net/smtp"
	"net/textproto"
	"os"
	"time"
)

//go:embed emails/layout.html
var mailLayout string
var layout = template.Must(template.New("email").Parse(mailLayout))

type emailMessage struct{ Subject, Title, Intro, Code, Note string }

func verificationEmail(purpose, code string) emailMessage {
	if purpose == "recover" {
		return emailMessage{Subject: "Your Hense recovery code", Title: "Recover your account", Intro: "Enter this code on Hense to set up a new passkey. It expires in 10 minutes.", Code: code, Note: "If you didn’t request recovery, ignore this email. Never share this code with anyone."}
	}
	return emailMessage{Subject: "Verify your Hense email", Title: "Verify your email", Intro: "Enter this code on Hense to finish signing up. It expires in 10 minutes.", Code: code, Note: "If you didn’t sign up for Hense, you can ignore this email."}
}

func passkeyNotice() emailMessage {
	return emailMessage{Subject: "Your Hense passkeys changed", Title: "Your passkeys changed", Intro: "Account recovery is complete. Your new passkey is ready. We disabled your previous passkeys and signed you out of other sessions.", Note: "Wasn’t you? Secure your email account first, then use account recovery on Hense to replace the new passkey."}
}

func (m emailMessage) render() (string, string, error) {
	var html bytes.Buffer
	err := layout.ExecuteTemplate(&html, "layout", m)
	text := m.Title + "\n\n" + m.Intro + "\n\n"
	if m.Code != "" {
		text += m.Code + "\n\n"
	}
	return text + m.Note + "\n\nHense · https://hense.social/", html.String(), err
}

func localMessage(to, subject, text, html string) ([]byte, error) {
	var buf bytes.Buffer
	msg := multipart.NewWriter(&buf)
	fmt.Fprintf(&buf, "From: Hense <hello@hense.test>\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=%q\r\n\r\n", to, subject, msg.Boundary())
	for _, part := range []struct{ kind, content string }{{"plain", text}, {"html", html}} {
		w, err := msg.CreatePart(textproto.MIMEHeader{"Content-Type": {"text/" + part.kind + "; charset=utf-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
		if err != nil {
			return nil, err
		}
		q := quotedprintable.NewWriter(w)
		if _, err = q.Write([]byte(part.content)); err != nil {
			return nil, err
		}
		if err = q.Close(); err != nil {
			return nil, err
		}
	}
	if err := msg.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func deliver(ctx context.Context, to string, m emailMessage) error {
	text, html, err := m.render()
	if err != nil {
		return err
	}
	if os.Getenv("APP_ENV") == "local" {
		msg, err := localMessage(to, m.Subject, text, html)
		if err != nil {
			return err
		}
		return smtp.SendMail("mail:1025", nil, "hello@hense.test", []string{to}, msg)
	}
	key := os.Getenv("RESEND_API_KEY")
	if key == "" {
		return errors.New("email delivery not configured")
	}
	return sendResend(ctx, &http.Client{Timeout: 8 * time.Second}, key, to, m.Subject, text, html)
}

func sendResend(ctx context.Context, client *http.Client, key, to, subject, body, html string) error {
	data, err := json.Marshal(M{"from": "Hense <hello@hense.social>", "to": []string{to}, "subject": subject, "text": body, "html": html})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return errors.New("email delivery failed")
	}
	return nil
}
