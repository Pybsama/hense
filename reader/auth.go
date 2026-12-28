package reader

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-webauthn/webauthn/protocol"
	wa "github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"io"
	"log"
	"math/big"
	"net/mail"
	"net/smtp"
	"net/url"
	"os"
	"strings"
	"time"
)

type M = map[string]any
type Account struct {
	PublicID  string        `json:"publicId,omitempty"`
	Moderator bool          `json:"moderator,omitempty"`
	ID        string        `json:"-"`
	Revision  string        `json:"-"`
	Handle    string        `json:"handle"`
	Name      string        `json:"name"`
	Bio       string        `json:"bio"`
	Avatar    string        `json:"avatar"`
	Email     string        `json:"-"`
	Key       wa.Credential `json:"-"`
}

func (a Account) WebAuthnID() []byte                   { return []byte(a.ID) }
func (a Account) WebAuthnName() string                 { return a.Email }
func (a Account) WebAuthnDisplayName() string          { return a.Email }
func (a Account) WebAuthnCredentials() []wa.Credential { return []wa.Credential{a.Key} }
func fail(msg string) *web.Response                    { return web.JSON(M{"error": msg}).WithStatus(422) }
func problem(e error) *web.Response {
	log.Printf("operation failed: %T", e)
	return fail("Something went wrong. Please try again.")
}
func current(r *web.Request) *Account {
	rev, ok := r.Session().Get("member").(string)
	if !ok {
		return nil
	}
	a := new(Account)
	if db.From(r).QueryRowContext(r, "SELECT identity,revision,coalesce(handle,''),name,bio,avatar,moderator FROM users WHERE revision=$1 AND NOT suspended", rev).Scan(&a.ID, &a.Revision, &a.Handle, &a.Name, &a.Bio, &a.Avatar, &a.Moderator) != nil {
		return nil
	}
	return a
}
func codeHash(email, code string) string {
	h := hmac.New(sha256.New, []byte(os.Getenv("APP_KEY")))
	fmt.Fprint(h, email, "|", code)
	return fmt.Sprintf("%x", h.Sum(nil))
}

type enrollment struct {
	Email, ID, Purpose, Revision string
	Data                         wa.SessionData
}

func Auth(r *web.Request) *web.Response {
	origin := os.Getenv("APP_URL")
	u, _ := url.Parse(origin)
	if r.Header.Get("Origin") != origin {
		return web.Abort(403)
	}
	w, err := wa.New(&wa.Config{RPDisplayName: "Hense", RPID: u.Hostname(), RPOrigins: []string{origin}, AuthenticatorSelection: protocol.AuthenticatorSelection{UserVerification: protocol.VerificationRequired}})
	if err != nil {
		return problem(err)
	}
	d := db.From(r)
	sid := r.Session().ID()
	action := r.PathValue("action")
	var req struct {
		Email, Code, Purpose, Key, Label string
		Credential                       json.RawMessage
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		return fail("Check your request.")
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	save := func(kind string, data enrollment, options any) *web.Response {
		b, _ := json.Marshal(data)
		_, e := d.ExecContext(r, "INSERT INTO challenges(session_id,purpose,payload) VALUES ($1,$2,$3) ON CONFLICT(session_id) DO UPDATE SET purpose=$2,payload=$3,expires=now()+interval '5 minutes'", sid, kind, string(b))
		if e != nil {
			return problem(e)
		}
		return web.JSON(options)
	}
	switch action {
	case "keys", "additional", "remove", "label":
		a := current(r)
		if a == nil {
			return web.Abort(401)
		}
		if action == "label" {
			label := strings.TrimSpace(req.Label)
			if len([]rune(label)) > 40 {
				return fail("Use up to 40 characters.")
			}
			result, e := d.ExecContext(r, "UPDATE passkeys SET label=$1 WHERE public_id::text=$2 AND account=$3", label, req.Key, a.ID)
			if e != nil {
				return problem(e)
			}
			if n, _ := result.RowsAffected(); n != 1 {
				return web.Abort(404)
			}
			return web.JSON(M{})
		}
		if action != "keys" {
			stamp, _ := r.Session().Get("verified").(string)
			at, e := time.Parse(time.RFC3339, stamp)
			if e != nil || time.Since(at) > 10*time.Minute {
				return fail("Sign out and sign back in to change passkeys.")
			}
		}
		if action == "remove" {
			var next string
			err := db.Transaction(r, func(ctx context.Context) error {
				tx := db.From(ctx)
				if e := tx.QueryRowContext(ctx, "UPDATE users SET revision=gen_random_uuid() WHERE identity=$1 AND revision=$2 RETURNING revision", a.ID, a.Revision).Scan(&next); e != nil {
					return e
				}
				result, e := tx.ExecContext(ctx, "DELETE FROM passkeys WHERE account=$1 AND public_id::text=$2 AND (SELECT count(*) FROM passkeys WHERE account=$1)>1", a.ID, req.Key)
				if e != nil {
					return e
				}
				if n, _ := result.RowsAffected(); n != 1 {
					return errors.New("last passkey")
				}
				return nil
			})
			if err != nil {
				return fail("Keep at least one passkey.")
			}
			r.Session().Put("member", next)
			return web.JSON(M{})
		}
		rows, e := d.QueryContext(r, "SELECT email,public_id,to_char(added AT TIME ZONE 'UTC','DD Mon YYYY HH24:MI'),label,credential FROM users JOIN passkeys ON account=identity WHERE identity=$1 ORDER BY added", a.ID)
		if e != nil {
			return problem(e)
		}
		defer rows.Close()
		keys := []M{}
		var exclusions []protocol.CredentialDescriptor
		for rows.Next() {
			var id, added, label string
			var raw []byte
			var key wa.Credential
			if rows.Scan(&a.Email, &id, &added, &label, &raw) != nil || json.Unmarshal(raw, &key) != nil {
				return fail("Could not read passkeys.")
			}
			keys = append(keys, M{"id": id, "added": added, "label": label})
			exclusions = append(exclusions, key.Descriptor())
		}
		if e = rows.Err(); e != nil {
			return problem(e)
		}
		if action == "keys" {
			return web.JSON(keys)
		}
		options, data, e := w.BeginRegistration(*a, wa.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired), wa.WithExclusions(exclusions))
		if e != nil {
			return problem(e)
		}
		return save("register", enrollment{a.Email, a.ID, "additional", a.Revision, *data}, options)
	case "logout":
		r.Session().Invalidate()
		return web.JSON(M{})
	case "send":
		addr, e := mail.ParseAddress(email)
		if e != nil || addr.Address != email || len(email) > 254 || !strings.Contains(email, "@") || (req.Purpose != "join" && req.Purpose != "recover") {
			return fail("Enter a valid email address.")
		}
		if !budget(r, email, action) {
			return fail("Too many requests. Try again in ten minutes.")
		}
		n, e := rand.Int(rand.Reader, big.NewInt(1000000))
		if e != nil {
			return problem(e)
		}
		code := fmt.Sprintf("%06d", n)
		result, e := d.ExecContext(r, `INSERT INTO codes(email,session_id,digest,purpose) VALUES ($1,$2,$3,$4)
 ON CONFLICT(email) DO UPDATE SET session_id=$2,digest=$3,purpose=$4,attempts=0,issued=now() WHERE codes.issued<now()-interval '30 seconds'`, email, sid, codeHash(email, code), req.Purpose)
		if e != nil {
			return problem(e)
		}
		if q, _ := result.RowsAffected(); q == 0 {
			return fail("Please wait 30 seconds before requesting another code.")
		}
		msg := "From: Hense <hello@hense.test>\r\nTo: " + email + "\r\nSubject: Verify your Hense email\r\n\r\nYour Hense code is " + code + ". It expires in 10 minutes.\r\n"
		if e = smtp.SendMail("mail:1025", nil, "hello@hense.test", []string{email}, []byte(msg)); e != nil {
			return fail("Local inbox unavailable. Try again shortly.")
		}
		return web.JSON(M{})
	case "verify":
		if !budget(r, email, action) {
			return fail("Too many attempts. Try again in ten minutes.")
		}
		purpose, e := consumeCode(r, email, sid, codeHash(email, req.Code))
		if e != nil || purpose == "" {
			return fail("Code expired or incorrect. Check your code or request another.")
		}
		var existing, verifiedRevision string
		if e = d.QueryRowContext(r, "SELECT coalesce(identity::text,''),coalesce(revision::text,'') FROM (SELECT 1) v LEFT JOIN users ON email=$1", email).Scan(&existing, &verifiedRevision); e != nil {
			return problem(e)
		}
		if purpose == "join" && existing != "" {
			return fail("You already have an account. Sign in or recover it.")
		}
		if purpose == "recover" && existing == "" {
			return fail("No account for this email. Join Hense first.")
		}
		if existing == "" {
			existing = uuid.NewString()
		}
		options, data, e := w.BeginRegistration(Account{Email: email, ID: existing}, wa.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired))
		if e != nil {
			return problem(e)
		}
		return save("register", enrollment{email, existing, purpose, verifiedRevision, *data}, options)
	case "begin":
		options, data, e := w.BeginDiscoverableLogin(wa.WithUserVerification(protocol.VerificationRequired))
		if e != nil {
			return problem(e)
		}
		return save("signin", enrollment{Data: *data}, options)
	case "signin", "register":
		var raw []byte
		var c enrollment
		if d.QueryRowContext(r, "DELETE FROM challenges WHERE session_id=$1 AND purpose=$2 AND expires>now() RETURNING payload", sid, action).Scan(&raw) != nil || json.Unmarshal(raw, &c) != nil {
			return fail("This request expired. Please start again.")
		}
		r.Body = io.NopCloser(bytes.NewReader(req.Credential))
		var revision string
		if action == "signin" {
			lookup := func(key, handle []byte) (wa.User, error) {
				var a Account
				var data []byte
				e := d.QueryRowContext(r, "SELECT identity,revision,email,credential FROM users JOIN passkeys ON account=identity WHERE passkeys.id=$1 AND identity::text=$2 AND NOT suspended", base64.RawURLEncoding.EncodeToString(key), string(handle)).Scan(&a.ID, &a.Revision, &a.Email, &data)
				if e != nil || json.Unmarshal(data, &a.Key) != nil {
					return nil, errors.New("unknown credential")
				}
				return a, nil
			}
			user, key, e := w.FinishPasskeyLogin(lookup, c.Data, r.Request)
			if e != nil || key.Authenticator.CloneWarning {
				return fail("Could not verify this passkey. Try again or recover your account.")
			}
			revision = user.(Account).Revision
			b, _ := json.Marshal(key)
			if _, e = d.ExecContext(r, "UPDATE passkeys SET credential=$1 WHERE id=$2", string(b), base64.RawURLEncoding.EncodeToString(key.ID)); e != nil {
				return problem(e)
			}
		} else {
			key, e := w.FinishRegistration(Account{Email: c.Email, ID: c.ID}, c.Data, r.Request)
			if e != nil {
				return fail("Could not verify the new passkey. Please restart.")
			}
			b, _ := json.Marshal(key)
			if c.Purpose == "additional" {
				a := current(r)
				if a == nil || a.ID != c.ID || a.Revision != c.Revision {
					return web.Abort(403)
				}
				revision = a.Revision
			}
			e = db.Transaction(r, func(ctx context.Context) error {
				q := "INSERT INTO users(identity,email,name,email_verified_at,created_at) VALUES($1,$2,'',now(),now()) RETURNING revision"
				if c.Purpose == "additional" {
					q = "SELECT revision FROM users WHERE identity=$1 AND NOT suspended AND email=$2 AND revision=$3 FOR UPDATE"
					if e := db.From(ctx).QueryRowContext(ctx, q, c.ID, c.Email, revision).Scan(&revision); e != nil {
						return e
					}
				} else {
					if c.Purpose == "recover" {
						q = "UPDATE users SET revision=gen_random_uuid() WHERE identity=$1 AND NOT suspended AND email=$2 AND revision::text=$3 RETURNING revision"
						if e := db.From(ctx).QueryRowContext(ctx, q, c.ID, c.Email, c.Revision).Scan(&revision); e != nil {
							return e
						}
					} else if e := db.From(ctx).QueryRowContext(ctx, q, c.ID, c.Email).Scan(&revision); e != nil {
						return e
					}
					if c.Purpose == "recover" {
						if _, e := db.From(ctx).ExecContext(ctx, "DELETE FROM passkeys WHERE account=$1", c.ID); e != nil {
							return e
						}
					}
				}
				_, e := db.From(ctx).ExecContext(ctx, "INSERT INTO passkeys(account,id,credential) VALUES($1,$2,$3)", c.ID, base64.RawURLEncoding.EncodeToString(key.ID), string(b))
				return e
			})
			if e != nil {
				if c.Purpose == "recover" {
					return fail("Recovery has expired. Start a new request.")
				}
				return problem(e)
			}
			if c.Purpose == "recover" {
				msg := "From: Hense <hello@hense.test>\r\nTo: " + c.Email + "\r\nSubject: Your Hense passkeys changed\r\n\r\nAccount recovery completed. Your previous passkeys and sessions have been disabled.\r\n"
				if e := smtp.SendMail("mail:1025", nil, "hello@hense.test", []string{c.Email}, []byte(msg)); e != nil {
					log.Print("Could not deliver recovery notice")
				}
			}
		}
		r.Session().Invalidate()
		r.Session().Put("member", revision)
		r.Session().Put("verified", time.Now().UTC().Format(time.RFC3339))
		return web.JSON(M{})
	}
	return web.Abort(404)
}
