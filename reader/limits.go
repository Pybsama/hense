package reader

import (
	"context"
	"database/sql"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"net"
	"os"
)

// Production binds only to loopback. Caddy overwrites this header on every request.
func budget(r *web.Request, email, action string) bool {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if os.Getenv("HENSE_BEHIND_CADDY") == "true" {
		if ip := net.ParseIP(r.Header.Get("X-Hense-IP")); ip != nil {
			host = ip.String()
		}
	}
	limit := 5
	if action == "verify" {
		limit = 15
	}
	return db.Transaction(r, func(ctx context.Context) error {
		d := db.From(ctx)
		for _, rule := range []struct {
			key string
			max int
		}{{"client:" + host, 10 * limit}, {"email:" + email, limit}} {
			bucket := codeHash(action, rule.key)
			if _, e := d.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,1))", bucket); e != nil {
				return e
			}
			var n int
			if e := d.QueryRowContext(ctx, "SELECT count(*) FROM auth_events WHERE bucket=$1 AND stamp>clock_timestamp()-interval '10 minutes'", bucket).Scan(&n); e != nil {
				return e
			}
			if n >= rule.max {
				return sql.ErrNoRows
			}
			if _, e := d.ExecContext(ctx, "INSERT INTO auth_events(bucket) VALUES($1)", bucket); e != nil {
				return e
			}
		}
		return nil
	}) == nil
}

func consumeCode(r *web.Request, email, sid, digest string) (string, error) {
	var purpose string
	err := db.Transaction(r, func(ctx context.Context) error {
		d := db.From(ctx)
		var match bool
		if e := d.QueryRowContext(ctx, `UPDATE codes SET attempts=attempts+1 WHERE email=$1 AND session_id=$2 AND issued>clock_timestamp()-interval '10 minutes' AND attempts<5 RETURNING digest=$3,purpose`, email, sid, digest).Scan(&match, &purpose); e != nil {
			return e
		}
		if !match {
			purpose = ""
			return nil
		}
		_, e := d.ExecContext(ctx, "DELETE FROM codes WHERE email=$1", email)
		return e
	})
	return purpose, err
}
