package reader

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/smtp"
	"os"
	"time"
)

func deliver(ctx context.Context, to, subject, body string) error {
	if os.Getenv("APP_ENV") == "local" {
		msg := "From: Hense <hello@hense.test>\r\nTo: " + to + "\r\nSubject: " + subject + "\r\n\r\n" + body + "\r\n"
		return smtp.SendMail("mail:1025", nil, "hello@hense.test", []string{to}, []byte(msg))
	}
	key := os.Getenv("RESEND_API_KEY")
	if key == "" {
		return errors.New("email delivery not configured")
	}
	return sendResend(ctx, &http.Client{Timeout: 8 * time.Second}, key, to, subject, body)
}

func sendResend(ctx context.Context, client *http.Client, key, to, subject, body string) error {
	data, err := json.Marshal(M{"from": "Hense <hello@hense.social>", "to": []string{to}, "subject": subject, "text": body})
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
